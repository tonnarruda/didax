package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// Alunos faturáveis (DIDAX-COM-005 §3.1 e §3.2): uma foto das matrículas
// ativas da escola a cada mês, gravada uma vez e nunca reescrita. A foto não
// muda o contrato sozinha (decisão do Ton, 2026-12-23, enquanto o jurídico
// não valida a política de alteração): quando ela difere dos alunos do
// contrato, o backoffice mostra a diferença e o operador aplica, com
// auditoria, a partir da competência seguinte.

// KindBillableCounts guarda as fotos: ID = escola + ":" + AAAA-MM.
const KindBillableCounts = "billable_counts"

// ActionBillableApply: operador aplicou a foto ao contrato.
const (
	ActionBillableApply   = "alunos_faturaveis.aplicar"
	ActionBillableDismiss = "alunos_faturaveis.manter"
)

// BillableCount é a foto de um mês.
type BillableCount struct {
	ID       string `json:"id"`
	SchoolID string `json:"school_id"`
	// Period é a competência (AAAA-MM) da foto.
	Period string `json:"period"`
	// Students: matrículas ativas no momento da foto.
	Students int `json:"students"`
	// ContractID, ContractVersion e ContractStudents: o contrato por aluno
	// vigente na hora da foto.
	ContractID       string    `json:"contract_id"`
	ContractVersion  int       `json:"contract_version"`
	ContractStudents int       `json:"contract_students"`
	TakenAt          time.Time `json:"taken_at"`
	// Decision: vazio enquanto ninguém decidiu; "aplicada" ou "mantida".
	Decision   string    `json:"decision,omitempty"`
	DecidedBy  string    `json:"decided_by,omitempty"`
	DecidedAt  time.Time `json:"decided_at,omitempty"`
	DecideNote string    `json:"decide_note,omitempty"`
	// AppliedFrom: competência a partir da qual o valor novo vale.
	AppliedFrom string `json:"applied_from,omitempty"`
}

// Decisões sobre a foto.
const (
	BillableApplied = "aplicada"
	BillableKept    = "mantida"
)

// Pending diz se a foto difere do contrato e ninguém decidiu.
func (b BillableCount) Pending() bool {
	return b.Decision == "" && b.Students != b.ContractStudents
}

func billableID(schoolID, period string) string { return schoolID + ":" + period }

// TakeBillableCounts tira a foto do mês corrente de cada escola com contrato
// por aluno que ainda não tem. Idempotente: roda de hora em hora e grava no
// primeiro passe do mês (normalmente o dia 1, horário de Brasília). Devolve
// quantas fotos gravou.
func (s *Service) TakeBillableCounts(ctx context.Context) (int, error) {
	if s.contracts == nil || s.records == nil {
		return 0, nil
	}
	list, err := s.contracts.CurrentContracts(ctx)
	if err != nil {
		return 0, err
	}
	now := s.clock.Now()
	period := monthOf(now)
	today := s.today()
	n := 0
	for _, c := range list {
		if c.Mode != proposal.ModePerStudent || c.Expired(today) || c.StartsOn > today {
			continue
		}
		var existing BillableCount
		if err := s.records.GetRecord(ctx, KindBillableCounts, billableID(c.SchoolID, period), &existing); err == nil {
			continue
		} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return n, err
		}
		// A mesma contagem que a tela do contrato mostra como "ativos hoje" e
		// usa na divergência: alunos ativos no cadastro (inativos,
		// transferidos e arquivados ficam fora). Não é o "com turma": aluno
		// ativo ainda sem turma também é faturável.
		active := s.schoolLicensing(ctx, c.SchoolID, 0, 0).Registered
		b := BillableCount{
			ID: billableID(c.SchoolID, period), SchoolID: c.SchoolID, Period: period, Students: active,
			ContractID: c.ID, ContractVersion: c.Version, ContractStudents: c.Students, TakenAt: now,
		}
		if err := s.records.InsertRecord(ctx, KindBillableCounts, b.ID, b); err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeConflict {
				continue // outra instância gravou antes
			}
			return n, err
		}
		n++
	}
	return n, nil
}

// BillableCounts lista as fotos da escola, da mais nova para a mais antiga.
func (s *Service) BillableCounts(ctx context.Context, schoolID string) ([]BillableCount, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var all []BillableCount
	if err := s.records.ListRecords(ctx, KindBillableCounts, &all); err != nil {
		return nil, err
	}
	out := []BillableCount{}
	for _, b := range all {
		if schoolID == "" || b.SchoolID == schoolID {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Period != out[j].Period {
			return out[i].Period > out[j].Period
		}
		return out[i].SchoolID < out[j].SchoolID
	})
	return out, nil
}

// DecideBillableCount aplica a foto ao contrato (apply) ou mantém os alunos
// do contrato. Aplicar grava uma versão nova do contrato com os alunos da
// foto, valendo da competência seguinte à da foto (§3.2); reduzir exige
// justificativa. contractVersion é a versão do contrato lida pelo operador.
func (s *Service) DecideBillableCount(ctx context.Context, schoolID, period string, apply bool, note string, contractVersion int) (*ContractView, error) {
	if err := s.needRecords(); err != nil {
		return nil, err
	}
	var b BillableCount
	if err := s.records.GetRecord(ctx, KindBillableCounts, billableID(schoolID, period), &b); err != nil {
		return nil, err
	}
	if b.Decision != "" {
		return nil, lessonplan.Conflict(fmt.Sprintf("a contagem de %s já foi %s por %s", period, b.Decision, b.DecidedBy))
	}
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > proposal.MaxNotes {
		return nil, lessonplan.Invalid("justificativa longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	cur, err := s.contracts.CurrentContract(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if cur.ID != b.ContractID {
		return nil, lessonplan.Conflict("o contrato mudou depois da contagem: a foto vale só para o contrato da época")
	}
	b.DecidedBy, b.DecidedAt, b.DecideNote = s.operatorName(ctx), s.clock.Now(), note
	var view *ContractView
	if apply {
		if b.Students < cur.Students && utf8.RuneCountInString(note) < proposal.MinJustification {
			return nil, lessonplan.Invalid("a redução de alunos precisa da justificativa da escola",
				lessonplan.FieldError{Field: "note", Reason: "required"})
		}
		if b.Students < 1 {
			return nil, lessonplan.Invalid("a contagem não tem nenhum aluno ativo", lessonplan.FieldError{Field: "students", Reason: "out_of_range"})
		}
		t, _ := time.Parse("2006-01", period)
		from := t.AddDate(0, 1, 0).Format("2006-01")
		if now := monthOf(s.clock.Now()); from < now {
			from = now
		}
		students := b.Students
		edit := contract.Edit{Students: &students}
		view, _, err = s.UpdateContract(ctx, schoolID, contractVersion, edit, from, false)
		if err != nil {
			return nil, err
		}
		b.Decision, b.AppliedFrom = BillableApplied, from
	} else {
		b.Decision = BillableKept
	}
	if err := s.records.PutRecord(ctx, KindBillableCounts, b.ID, b); err != nil {
		return nil, err
	}
	action, detail := ActionBillableDismiss, fmt.Sprintf("contagem de %s: %d alunos ativos, contrato segue com %d", period, b.Students, b.ContractStudents)
	if apply {
		action = ActionBillableApply
		detail = fmt.Sprintf("contagem de %s: alunos %d → %d a partir de %s", period, b.ContractStudents, b.Students, b.AppliedFrom)
	}
	if note != "" {
		detail += " (" + note + ")"
	}
	if err := s.record(ctx, action, schoolID, b.ID, detail); err != nil {
		return nil, err
	}
	if view == nil {
		return s.SchoolContract(ctx, schoolID)
	}
	return view, nil
}
