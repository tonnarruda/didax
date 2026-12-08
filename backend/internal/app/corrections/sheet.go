package corrections

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SheetInput é uma folha de respostas lida e pronta para lançar (SPEC-021 SC-20).
type SheetInput struct {
	AssessmentID, ClassID, StudentID, StudentName string
	Answers                                       []correction.Answer
	// Attachment é a imagem da folha, já gravada no armazenamento de scans.
	Attachment correction.Attachment
}

// ErrAlreadySubmitted: o aluno já tem submissão nesta avaliação (SC-22).
var ErrAlreadySubmitted = lessonplan.Conflict("este aluno já tem correção nesta avaliação")

// HasSubmission diz se o aluno já tem submissão na avaliação.
func (s *Service) HasSubmission(ctx context.Context, tenantID, assessmentID, studentID string) (bool, error) {
	existing, err := s.repo.ListSubmissions(ctx, tenantID, "", ports.CorrectionFilter{AssessmentID: assessmentID, StudentID: studentID})
	if err != nil {
		return false, err
	}
	return len(existing) > 0, nil
}

// CreateFromSheet lança a folha lida como submissão corrigida pelo gabarito,
// pelo mesmo caminho do "Corrigir pelo gabarito": prova só objetiva fica
// concluída; com discursiva fica pendente para o professor dar os pontos delas.
// actor é o dono da avaliação (o worker age em nome dele).
func (s *Service) CreateFromSheet(ctx context.Context, actor lessonplan.Actor, in SheetInput) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem lançar correções")
	}
	if s.assessments == nil || s.classes == nil {
		return nil, lessonplan.Internal("módulo de avaliações/turmas indisponível", nil)
	}
	in.AssessmentID, in.ClassID, in.StudentID = strings.TrimSpace(in.AssessmentID), strings.TrimSpace(in.ClassID), strings.TrimSpace(in.StudentID)
	if err := s.checkTeacherSubmission(ctx, actor, correction.Input{AssessmentID: in.AssessmentID, ClassID: in.ClassID, StudentID: in.StudentID}); err != nil {
		return nil, err
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, in.AssessmentID)
	if err != nil {
		return nil, err
	}
	dup, err := s.HasSubmission(ctx, actor.TenantID, in.AssessmentID, in.StudentID)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, ErrAlreadySubmitted
	}
	now := s.clock.Now()
	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, correction.Input{
		AssessmentID: in.AssessmentID, ClassID: in.ClassID, StudentID: in.StudentID, StudentName: in.StudentName,
		Answers: in.Answers, Origin: correction.OriginImport, Attachments: []correction.Attachment{in.Attachment},
	}, now)
	if err != nil {
		return nil, err
	}
	if err := s.checkLock(ctx, actor.TenantID, value); err != nil {
		return nil, err
	}
	before := stateOf(value)
	keys := allKeysFromAssessmentItems(asm.Items)
	items := correction.ScoreItems(keys, value.Answers, nil, nil, nil)
	final := isObjectiveOnly(asm.Items)
	detail := correction.SummaryFromItems(items, final)
	if err := value.GradeItems(items, mergeGradeFeedback("", detail), final, now); err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	s.recordGrade(ctx, actor, value, before, asm.Title, audit.OriginSheet)
	return value, nil
}
