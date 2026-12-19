// Package scans é a folha de respostas com QR Code (SPEC-021): gera as folhas,
// recebe fotos e PDFs, lê as páginas com o OMR num worker e lança as notas
// pelo serviço de correções.
package scans

import (
	"context"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/answersheet"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Committer lança a folha lida como submissão (corrections.Service).
type Committer interface {
	HasSubmission(ctx context.Context, tenantID, assessmentID, studentID string) (bool, error)
	CreateFromSheet(ctx context.Context, actor lessonplan.Actor, in corrections.SheetInput) (*correction.Submission, error)
}

// Service orquestra folhas, lotes e leitura.
type Service struct {
	sheets      ports.AnswerSheetRepository
	repo        ports.ScanRepository
	assessments ports.AssessmentRepository
	classes     ports.ClassRepository
	store       ports.BlobStorage
	committer   Committer
	clock       sys.Clock
	ids         sys.IDGen
	tokenKey    []byte
	schools     SchoolFinder
	log         *slog.Logger
	gradesFinal bool
	// Página de respostas discursivas: a IA transcreve a letra do aluno e a
	// transcrição é cobrada por página (PRD correcao-unificada, RN-U05, U10).
	handwriting ports.HandwritingAI
	charger     TranscriptionCharger

	wake     chan struct{}
	commitMu sync.Mutex
}

// New monta o serviço. tokenKey vazia deixa as folhas indisponíveis (só em
// testes: o main.go carrega a chave do banco ou de SHEET_TOKEN_KEY).
func New(sheets ports.AnswerSheetRepository, repo ports.ScanRepository, assessments ports.AssessmentRepository,
	classes ports.ClassRepository, store ports.BlobStorage, committer Committer, clock sys.Clock, ids sys.IDGen, tokenKey []byte) *Service {
	return &Service{sheets: sheets, repo: repo, assessments: assessments, classes: classes, store: store,
		committer: committer, clock: clock, ids: ids, tokenKey: tokenKey, log: slog.New(slog.DiscardHandler),
		wake: make(chan struct{}, 1)}
}

// TranscriptionCharger cobra a transcrição de uma página de respostas
// discursivas (1 por página, chave idempotente) e devolve quando a IA falha.
type TranscriptionCharger interface {
	ChargeTranscription(ctx context.Context, tenantID, userID, key string) error
	RefundTranscription(ctx context.Context, tenantID, key string)
}

// WithHandwriting liga a leitura das páginas de respostas discursivas.
// charger nil: sem cobrança (testes).
func (s *Service) WithHandwriting(ai ports.HandwritingAI, charger TranscriptionCharger) *Service {
	s.handwriting, s.charger = ai, charger
	return s
}

// SchoolFinder acha a escola, para o nome no cabeçalho da folha.
type SchoolFinder interface {
	FindSchool(ctx context.Context, id string) (*school.School, error)
}

// WithSchools liga o nome da escola no cabeçalho da folha (opcional).
func (s *Service) WithSchools(f SchoolFinder) *Service {
	s.schools = f
	return s
}

// WithGradesFinal liga o lançamento concluído quando a folha traz a nota de
// todas as discursivas (RN-P2-06, SHEET_GRADES_FINAL). Desligado (padrão até
// a medição com folhas reais, F4), a correção fica pendente e pré-preenchida.
func (s *Service) WithGradesFinal(on bool) *Service {
	s.gradesFinal = on
	return s
}

// WithLogger liga o log do worker.
func (s *Service) WithLogger(l *slog.Logger) *Service {
	if l != nil {
		s.log = l
	}
	return s
}

func (s *Service) available() error {
	if len(s.tokenKey) == 0 {
		return lessonplan.Internal("folhas de resposta indisponíveis: chave do QR não carregada", nil)
	}
	return nil
}

// ownAssessment carrega a avaliação do professor. De outro dono: não encontrada.
func (s *Service) ownAssessment(ctx context.Context, actor lessonplan.Actor, id string) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores usam a folha de respostas")
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if asm.OwnerID != actor.UserID {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	return asm, nil
}

// classOf carrega a turma da avaliação.
func (s *Service) classOf(ctx context.Context, tenantID string, asm *assessment.Assessment, classID string) (*classroom.Class, error) {
	classID = strings.TrimSpace(classID)
	if classID == "" && len(asm.ClassIDs) == 1 {
		classID = asm.ClassIDs[0]
	}
	if classID == "" {
		return nil, lessonplan.Invalid("escolha a turma", lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	found := false
	for _, id := range asm.ClassIDs {
		found = found || id == classID
	}
	if !found {
		return nil, lessonplan.NotFound("turma não encontrada nesta avaliação")
	}
	return s.classes.FindClassByID(ctx, tenantID, classID)
}

// receivers são os alunos da turma que recebem a avaliação, em ordem alfabética.
func receivers(class *classroom.Class, asm *assessment.Assessment) []classroom.Student {
	var out []classroom.Student
	for _, st := range class.Students {
		if st.Anonymized() || !asm.VisibleTo(st.ID) {
			continue
		}
		out = append(out, st)
	}
	col := collate.New(language.BrazilianPortuguese, collate.IgnoreCase, collate.IgnoreDiacritics)
	sort.SliceStable(out, func(i, j int) bool { return col.CompareString(out[i].Name, out[j].Name) < 0 })
	return out
}

// Sheets garante uma folha por aluno da turma (SC-02) e devolve as folhas na
// ordem dos alunos. A prova mudou desde a última impressão: a folha ganha
// nonce novo e as antigas deixam de valer (SC-05).
func (s *Service) Sheets(ctx context.Context, actor lessonplan.Actor, assessmentID, classID string) (*assessment.Assessment, *classroom.Class, []*answersheet.Sheet, error) {
	if err := s.available(); err != nil {
		return nil, nil, nil, err
	}
	asm, err := s.ownAssessment(ctx, actor, assessmentID)
	if err != nil {
		return nil, nil, nil, err
	}
	// Valida a prova uma vez (questões que cabem na folha); as bolhas de cada
	// aluno saem abaixo, na ordem dele (prova embaralhada, 17/12/2026). A
	// ordem não muda a versão da folha: só o número de linhas a decide.
	items, err := answersheet.ItemsFor(asm)
	if err != nil {
		return nil, nil, nil, err
	}
	layout := answersheet.LayoutFor(items).Name
	// Folha v2 já gerada continua valendo enquanto as objetivas não mudarem:
	// a v3 não recusa a v2 (RN-P2-08), então reimprimir não troca o QR.
	v2Items, v2Err := answersheet.ObjectiveOnlyItems(asm)
	keepV2 := func(sh *answersheet.Sheet) bool {
		return layout == answersheet.LayoutV3 && sh.Layout == answersheet.LayoutV2 && v2Err == nil && answersheet.SameItems(sh.Items, v2Items)
	}
	class, err := s.classOf(ctx, actor.TenantID, asm, classID)
	if err != nil {
		return nil, nil, nil, err
	}
	students := receivers(class, asm)
	if len(students) == 0 {
		return nil, nil, nil, lessonplan.Invalid("a turma não tem alunos que recebem esta avaliação",
			lessonplan.FieldError{Field: "class_id", Reason: "no_students"})
	}
	existing, err := s.sheets.ListAnswerSheets(ctx, actor.TenantID, asm.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	byStudent := make(map[string]*answersheet.Sheet, len(existing))
	for _, sh := range existing {
		byStudent[sh.StudentID] = sh
	}
	now := s.clock.Now()
	out := make([]*answersheet.Sheet, 0, len(students))
	for _, st := range students {
		sh := byStudent[st.ID]
		items, err := answersheet.ItemsForStudent(asm, st.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		disc := answersheet.DiscItemsFor(asm, st.ID)
		if disc == nil {
			disc = []int{}
		}
		switch {
		case sh == nil:
			sh = &answersheet.Sheet{ID: s.ids.NewID("sht"), TenantID: actor.TenantID, OwnerID: actor.UserID,
				AssessmentID: asm.ID, ClassID: class.ID, StudentID: st.ID, StudentName: st.Name,
				Nonce: s.ids.NewID("n"), Layout: layout, Items: items, DiscItems: disc, CreatedAt: now, UpdatedAt: now}
			sh.TokenHash = answersheet.HashToken(answersheet.Token(s.tokenKey, sh.ID, sh.Nonce))
			if err := s.sheets.InsertAnswerSheet(ctx, sh); err != nil {
				if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
					return nil, nil, nil, err
				}
				// Outro download criou a folha ao mesmo tempo: usa a dele.
				all, lerr := s.sheets.ListAnswerSheets(ctx, actor.TenantID, asm.ID)
				if lerr != nil {
					return nil, nil, nil, lerr
				}
				for _, cand := range all {
					if cand.StudentID == st.ID {
						sh = cand
					}
				}
			}
		case keepV2(sh):
			if sh.ClassID != class.ID || sh.StudentName != st.Name {
				sh.ClassID, sh.StudentName, sh.UpdatedAt = class.ID, st.Name, now
				if err := s.sheets.UpdateAnswerSheet(ctx, sh); err != nil {
					return nil, nil, nil, err
				}
			}
		case !answersheet.SameItems(sh.Items, items) || !answersheet.SameDiscItems(sh, asm) || sh.Layout != layout ||
			sh.DiscItems == nil || sh.ClassID != class.ID || sh.StudentName != st.Name:
			// SameDiscItems pega a troca de ordem só das discursivas (prova só
			// discursiva não tem bolha para comparar), como ligar ou desligar o
			// embaralhamento.
			if !answersheet.SameItems(sh.Items, items) || !answersheet.SameDiscItems(sh, asm) || sh.Layout != layout {
				// Questões ou a ordem delas mudaram, ou a folha é de uma versão
				// antiga: QR novo e a versão atual. A folha impressa antes
				// deixa de valer.
				sh.Nonce = s.ids.NewID("n")
				sh.TokenHash = answersheet.HashToken(answersheet.Token(s.tokenKey, sh.ID, sh.Nonce))
				sh.Items, sh.Layout = items, layout
			}
			// Folha anterior ao embaralhamento passa a guardar as discursivas
			// (na ordem original, a mesma impressa): o QR não muda.
			sh.DiscItems = disc
			sh.ClassID, sh.StudentName, sh.UpdatedAt = class.ID, st.Name, now
			if err := s.sheets.UpdateAnswerSheet(ctx, sh); err != nil {
				return nil, nil, nil, err
			}
		}
		out = append(out, sh)
	}
	return asm, class, out, nil
}

// Wake acorda o worker (página nova na fila).
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func ownerActor(tenantID, ownerID string) lessonplan.Actor {
	return lessonplan.Actor{TenantID: tenantID, UserID: ownerID, Role: lessonplan.RoleProfessor}
}

func timePtr(t time.Time) *time.Time { return &t }
