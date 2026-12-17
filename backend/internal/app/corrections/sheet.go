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
	// Part identifica a página do caderno ("Folha de respostas" ou
	// "Respostas discursivas 1"…) e Items as questões que ela traz. As
	// páginas do mesmo aluno completam a mesma correção, em qualquer ordem
	// (PRD correcao-unificada, RN-U09); a mesma página duas vezes é
	// duplicata. Vazio: "Folha de respostas" com todas as objetivas.
	Part  string
	Items []int
}

// PartBubbles é a folha de bolhas do caderno.
const PartBubbles = "Folha de respostas"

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
	part := strings.TrimSpace(in.Part)
	if part == "" {
		part = PartBubbles
	}
	in.Attachment.Name = part + " · " + in.Attachment.Name
	existing, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{AssessmentID: in.AssessmentID, StudentID: in.StudentID})
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	var value *correction.Submission
	created := len(existing) == 0
	if created {
		value, err = correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, correction.Input{
			AssessmentID: in.AssessmentID, ClassID: in.ClassID, StudentID: in.StudentID, StudentName: in.StudentName,
			Answers: in.Answers, Origin: correction.OriginImport, Attachments: []correction.Attachment{in.Attachment},
		}, now)
		if err != nil {
			return nil, err
		}
	} else {
		value = existing[0]
		if value.Status == correction.StatusGraded || value.Origin != correction.OriginImport || hasPart(value, part) {
			return nil, ErrAlreadySubmitted
		}
		value.Answers = mergeAnswers(value.Answers, in.Answers, in.Items)
		value.Attachments = append(value.Attachments, in.Attachment)
	}
	if err := s.checkLock(ctx, actor.TenantID, value); err != nil {
		return nil, err
	}
	before := stateOf(value)
	keys := allKeysFromAssessmentItems(asm.Items)
	// A folha não chama IA. Discursiva com nota pintada (folha v3 antiga)
	// vem da folha; discursiva escrita na página de respostas fica "a
	// corrigir" para a correção por questão; sem resposta escrita, 0.
	prior := map[int]correction.ItemScore{}
	for _, it := range value.ItemScores {
		prior[it.ItemIndex] = it
	}
	sources := make(map[int]correction.ScoreSource, len(keys))
	open := map[int]float64{}
	comments := map[int]string{}
	for _, k := range keys {
		if k.Type != "open" {
			continue
		}
		if p, ok := in.OpenPoints[k.ItemIndex]; ok {
			sources[k.ItemIndex], open[k.ItemIndex] = correction.SourceSheet, p
			continue
		}
		if it, ok := prior[k.ItemIndex]; ok && it.Source != correction.SourcePending && it.Source != correction.SourceTeacher && answerText(value, k.ItemIndex) != "" {
			sources[k.ItemIndex], open[k.ItemIndex], comments[k.ItemIndex] = it.Source, it.Points, it.Comment
			continue
		}
		if answerText(value, k.ItemIndex) != "" {
			sources[k.ItemIndex] = correction.SourcePending
		} else {
			sources[k.ItemIndex] = correction.SourceTeacher
		}
	}
	items := correction.ScoreItems(keys, value.Answers, open, comments, sources)
	final := isObjectiveOnly(asm.Items) || (in.FinalWithGrades && allOpenGraded(keys, in.OpenPoints))
	detail := correction.SummaryFromItems(items, final)
	if err := value.GradeItems(items, mergeGradeFeedback(value.Feedback, detail), final, now); err != nil {
		return nil, err
	}
	if created {
		err = s.repo.InsertSubmission(ctx, value)
	} else {
		err = s.repo.UpdateSubmission(ctx, value)
	}
	if err != nil {
		return nil, err
	}
	s.recordGrade(ctx, actor, value, before, asm.Title, audit.OriginSheet)
	return value, nil
}

// hasPart diz se a página do caderno já foi lançada nesta correção.
func hasPart(sub *correction.Submission, part string) bool {
	for _, a := range sub.Attachments {
		if strings.HasPrefix(a.Name, part+" · ") {
			return true
		}
	}
	return false
}

// mergeAnswers troca as respostas das questões que a página traz (items) pelas
// novas; as outras ficam. items vazio: todas as que vieram.
func mergeAnswers(old, add []correction.Answer, items []int) []correction.Answer {
	covered := map[int]bool{}
	for _, i := range items {
		covered[i] = true
	}
	for _, a := range add {
		covered[a.ItemIndex] = true
	}
	out := make([]correction.Answer, 0, len(old)+len(add))
	for _, a := range old {
		if !covered[a.ItemIndex] {
			out = append(out, a)
		}
	}
	return append(out, add...)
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
