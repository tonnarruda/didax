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
	// OpenPoints é a nota que o professor marcou na folha para cada
	// discursiva com linha de nota (layout v3), por índice da questão.
	OpenPoints map[int]float64
	// FinalWithGrades fecha a correção quando a folha traz a nota de todas
	// as discursivas da prova (RN-P2-06). Desligado, a correção fica pendente
	// com as notas pré-preenchidas até o professor salvar.
	FinalWithGrades bool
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
// concluída; com discursiva fica pendente para o professor dar os pontos delas,
// já pré-preenchidos com a nota marcada na folha (layout v3), quando houver.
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
	// Folha não chama IA: a discursiva com nota pintada vem da folha; a sem
	// linha de nota (ou de folha v2) fica com o professor, que ainda vai dar
	// a nota. Antes ela saía como "ai" com 0 ponto.
	sources := make(map[int]correction.ScoreSource, len(keys))
	for _, k := range keys {
		if k.Type != "open" {
			continue
		}
		sources[k.ItemIndex] = correction.SourceTeacher
		if _, ok := in.OpenPoints[k.ItemIndex]; ok {
			sources[k.ItemIndex] = correction.SourceSheet
		}
	}
	items := correction.ScoreItems(keys, value.Answers, in.OpenPoints, nil, sources)
	final := isObjectiveOnly(asm.Items) || (in.FinalWithGrades && allOpenGraded(keys, in.OpenPoints))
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

// allOpenGraded diz se toda discursiva da prova tem nota marcada na folha.
func allOpenGraded(keys []correction.ItemKey, open map[int]float64) bool {
	for _, k := range keys {
		if k.Type != "open" {
			continue
		}
		if _, ok := open[k.ItemIndex]; !ok {
			return false
		}
	}
	return true
}
