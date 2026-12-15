package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"

	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Mensagens dos casos de uso.
const (
	MsgSubscriptionBlocked = "A assinatura da escola não permite usar a IA."
	MsgInProgress          = store.MsgDuplicateKey // "Esta ação ainda está em andamento."
	MsgNoAccess            = "sem permissão para usar a IA"
	// MaxIdempotencyKey é o maior Idempotency-Key aceito (FR-70).
	MaxIdempotencyKey = 100
)

// target é a turma e disciplina de uma ação, já com acesso conferido.
type target struct {
	rc     reqctx.RequestContext
	access schoolapi.ClassSubjectAccess
	ctx    prompts.Context
	skills []prompts.Skill
}

func (t target) candidates() domain.Candidates { return prompts.Candidates(t.skills) }

// authorize confere o papel e o acesso à disciplina da turma (FR-65): 404 e 403
// vêm do SchoolClient.
func (s *Service) authorize(ctx context.Context, rc reqctx.RequestContext, classGroupID, subjectID string) (schoolapi.ClassSubjectAccess, error) {
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return schoolapi.ClassSubjectAccess{}, errs.NewForbidden(MsgNoAccess)
	}
	return s.School.ValidateClassSubjectAccess(ctx, rc.ActiveSchoolID, classGroupID, subjectID, rc.UserID, string(rc.Role))
}

// canConsume aplica a D-31: só assinatura ACTIVE usa a IA.
func (s *Service) canConsume(ctx context.Context, schoolID string) error {
	ok, err := s.Billing.CanConsumeAi(ctx, schoolID)
	if err != nil {
		return err
	}
	if !ok {
		return errs.NewPaymentRequired(MsgSubscriptionBlocked)
	}
	return nil
}

// loadTarget lê do catálogo os nomes para o prompt e as habilidades da série e
// disciplina (3 chamadas, sempre as mesmas: NF-13).
func (s *Service) loadTarget(ctx context.Context, rc reqctx.RequestContext, acc schoolapi.ClassSubjectAccess, subjectID string) (target, error) {
	subjects, err := s.Curriculum.GetSubjectsByIDs(ctx, []string{subjectID})
	if err != nil {
		return target{}, err
	}
	grades, err := s.Curriculum.GetGradeLevelsByIDs(ctx, []string{acc.GradeLevelID})
	if err != nil {
		return target{}, err
	}
	all, err := s.Curriculum.ListBnccSkills(ctx, acc.GradeLevelID, subjectID)
	if err != nil {
		return target{}, err
	}
	g := grades[acc.GradeLevelID]
	t := target{rc: rc, access: acc, ctx: prompts.Context{SubjectName: subjects[subjectID].Name, GradeName: g.Name,
		EducationStage: g.EducationStage, AgeGroup: g.AgeGroup}}
	t.skills = toSkills(all)
	return t, nil
}

func toSkills(in []curriculumapi.BnccSkill) []prompts.Skill {
	out := make([]prompts.Skill, 0, len(in))
	for _, s := range in {
		out = append(out, prompts.Skill{Code: strings.ToUpper(s.Code), Description: s.Description})
	}
	return out
}

// preferred devolve as habilidades pedidas com a descrição oficial; código fora
// da série e disciplina → 422 com details por código (FR-65).
func (t target) preferred(codes []string) ([]prompts.Skill, error) {
	byCode := map[string]prompts.Skill{}
	for _, s := range t.skills {
		byCode[s.Code] = s
	}
	var f errs.Fields
	out := make([]prompts.Skill, 0, len(codes))
	for _, c := range codes {
		s, ok := byCode[c]
		if !f.Check(ok, "preferredSkills."+c, domain.ReasonUnknownSkill) {
			continue
		}
		out = append(out, s)
	}
	return out, f.Err()
}

// checkKey valida o Idempotency-Key (FR-70): vazio ou 1 a 100 caracteres.
func checkKey(key string) error {
	if utf8.RuneCountInString(key) > MaxIdempotencyKey {
		return errs.NewInvalid("idempotencyKey", errs.ReasonTooLong)
	}
	return nil
}

// opPrefix liga as operações de uma mesma Idempotency-Key: enquanto houver
// reserva com o prefixo, a mesma chave responde 409 (FR-70). Cada tentativa
// ganha um operationId próprio (prefixo + ID novo) para o débito no ledger
// nunca colidir com o de uma execução anterior.
func opPrefix(rc reqctx.RequestContext, key string) string {
	if key == "" {
		return ""
	}
	h := sha256.Sum256([]byte(rc.ActiveSchoolID + "\x00" + rc.UserID + "\x00" + key))
	return "idem:" + hex.EncodeToString(h[:12]) + ":"
}

// reserve reserva o custo da ação (BR-42). Escola sem carteira → 402 (nada a gastar).
func (s *Service) reserve(ctx context.Context, rc reqctx.RequestContext, a domain.Action, prefix string) (domain.Reservation, error) {
	op := prefix + s.IDs.NewID()
	var r domain.Reservation
	_, err := s.updateWallet(ctx, rc.ActiveSchoolID, func(w *domain.Wallet) error {
		if prefix != "" {
			for _, existing := range w.Reservations {
				if strings.HasPrefix(existing.OperationID, prefix) {
					return errs.NewConflict(MsgInProgress)
				}
			}
		}
		var err error
		r, err = w.Reserve(op, a, s.Clock.Now())
		return err
	})
	if errs.Is(err, errs.NotFound) {
		return domain.Reservation{}, errs.NewPaymentRequired(domain.MsgInsufficient)
	}
	return r, err
}

// release devolve a reserva da ação que falhou (BR-43), mesmo com o cliente já
// desconectado. Falha aqui fica para o varredor (BR-44).
func (s *Service) release(ctx context.Context, schoolID, op string) {
	ctx = context.WithoutCancel(ctx)
	if _, err := s.updateWallet(ctx, schoolID, func(w *domain.Wallet) error {
		_, _, err := w.Release(op, s.Clock.Now())
		return err
	}); err != nil {
		s.logger().ErrorContext(ctx, "reserva não devolvida (fica para o varredor)", "school_id", schoolID, "operation_id", op, "err", err)
	}
}

// settle conclui a cobrança de uma ação que deu certo: débito no ledger, depois
// retira a reserva (BR-43). O resultado já foi gravado antes: se o processo cair
// entre o resultado e o débito, o varredor devolve a reserva e a escola não paga
// (o erro favorece a escola). Devolve o disponível depois da ação.
func (s *Service) settle(ctx context.Context, rc reqctx.RequestContext, r domain.Reservation, planID string) int {
	ctx = context.WithoutCancel(ctx)
	if _, err := s.Repo.InsertLedger(ctx, domain.DebitEntry(rc.ActiveSchoolID, rc.UserID, r, planID, s.Clock.Now())); err != nil {
		s.logger().ErrorContext(ctx, "débito não gravado: reserva devolvida", "school_id", rc.ActiveSchoolID, "operation_id", r.OperationID, "err", err)
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return s.available(ctx, rc.ActiveSchoolID)
	}
	w, err := s.updateWallet(ctx, rc.ActiveSchoolID, func(w *domain.Wallet) error {
		_, err := w.Confirm(r.OperationID, s.Clock.Now())
		return err
	})
	if err != nil {
		s.logger().ErrorContext(ctx, "reserva não retirada (fica para o varredor)", "school_id", rc.ActiveSchoolID, "operation_id", r.OperationID, "err", err)
		return s.available(ctx, rc.ActiveSchoolID)
	}
	return w.Available()
}

func (s *Service) available(ctx context.Context, schoolID string) int {
	w, err := s.Repo.WalletBySchool(ctx, schoolID)
	if err != nil {
		return 0
	}
	w.Rollover(s.Clock.Now())
	return w.Available()
}

// recordCall grava a chamada ao modelo em ai_calls (BR-47), com ou sem erro.
func (s *Service) recordCall(ctx context.Context, rc reqctx.RequestContext, op string, a domain.Action, c llm.Call) {
	ctx = context.WithoutCancel(ctx)
	rec := store.CallRecord{SchoolID: rc.ActiveSchoolID, UserID: rc.UserID, OperationID: op, Action: a, Model: c.Model,
		OK: c.OK, Partial: c.Partial, ErrorKind: c.ErrorKind, InputTokens: c.InputTokens, OutputTokens: c.OutputTokens,
		CacheReadTokens: c.CacheReadTokens, CacheWriteTokens: c.CacheWriteTokens, CostMicroUSD: c.CostMicroUSD,
		Priced: c.Priced, DurationMs: c.Duration.Milliseconds(), CreatedAt: s.Clock.Now()}
	if err := s.Repo.InsertCall(ctx, rec); err != nil {
		s.logger().ErrorContext(ctx, "chamada ao modelo não registrada", "school_id", rc.ActiveSchoolID, "operation_id", op, "err", err)
	}
}

// generator devolve a IA ou 503 quando ela está desligada (sem chave, §4.4).
func (s *Service) generator() (llm.Generator, error) {
	if s.Generator == nil {
		return nil, errs.New(errs.Unavailable, domain.MsgUnavailable)
	}
	return s.Generator, nil
}

// actionCtx limita a ação ao prazo da §4.5 (BR-51).
func (s *Service) actionCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	if s.Timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, s.ActionDeadline())
}
