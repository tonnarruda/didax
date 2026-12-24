// Package corrections orquestra correções de atividades.
package corrections

import (
	"context"
	"errors"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia submissões do professor e envios do aluno.
type Service struct {
	repo        ports.CorrectionRepository
	assessments ports.AssessmentRepository
	classes     ports.ClassRepository
	ai          ports.CorrectionAI
	store       ports.BlobStorage
	clock       sys.Clock
	ids         sys.IDGen
	lock        GradeLock
	audit       ports.AuditRecorder
	// Correção por questão (P3).
	batchAI ports.OpenBatchAI
	cache   ports.OpenGradeCache
	jobs    ports.OpenGradeJobRepository
	notes   ports.NotificationStore
}

// GradeLock recusa corrigir nota de período fechado (SPEC-017 BL-07).
type GradeLock interface {
	CheckGrade(ctx context.Context, tenantID string, sub *correction.Submission) error
}

// WithGradeLock liga a trava do fechamento de período.
func (s *Service) WithGradeLock(l GradeLock) *Service {
	s.lock = l
	return s
}

func (s *Service) checkLock(ctx context.Context, tenantID string, sub *correction.Submission) error {
	if s.lock == nil {
		return nil
	}
	return s.lock.CheckGrade(ctx, tenantID, sub)
}

// ListFilter é o filtro de listagem.
type ListFilter = ports.CorrectionFilter

// New monta o serviço de correções.
// assessments, classes e store podem ser nil se o envio/importação não for usado.
func New(repo ports.CorrectionRepository, ai ports.CorrectionAI, clock sys.Clock, ids sys.IDGen, assessments ports.AssessmentRepository, classes ports.ClassRepository, store ports.BlobStorage) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids, assessments: assessments, classes: classes, store: store}
}

// Create cria uma submissão (professor) ou envio do aluno para si mesmo.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in correction.Input) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return s.createStudentSubmission(ctx, actor, in)
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar correções")
	}
	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.checkTeacherSubmission(ctx, actor, in); err != nil {
		return nil, err
	}
	// Lançada pela equipe Didax, a correção é do professor da prova: com outro
	// dono, ela sumiria da lista dele.
	if actor.RoleView() && s.assessments != nil {
		asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, value.AssessmentID)
		if err != nil {
			return nil, err
		}
		value.OwnerID = asm.OwnerID
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// checkTeacherSubmission valida o lançamento manual de uma submissão pelo
// professor. Sem isso, um professor criava submissão para a prova de outro e
// lia o gabarito pelo GET /exam, e ainda bloqueava o envio real do aluno com
// "você já enviou esta prova" (M1). Tudo responde not_found, sem revelar o que
// existe em outra conta.
func (s *Service) checkTeacherSubmission(ctx context.Context, actor lessonplan.Actor, in correction.Input) error {
	if s.assessments == nil || s.classes == nil {
		// Só em testes de unidade que montam o serviço sem avaliações e turmas.
		// main.go sempre liga os dois.
		return nil
	}
	notFound := lessonplan.NotFound("avaliação não encontrada")
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(in.AssessmentID))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return notFound
		}
		return err
	}
	if !actor.Owns(asm.OwnerID) {
		return notFound
	}
	classID := strings.TrimSpace(in.ClassID)
	if !containsID(asm.ClassIDs, classID) {
		return lessonplan.NotFound("turma não encontrada nesta avaliação")
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, classID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return lessonplan.NotFound("turma não encontrada nesta avaliação")
		}
		return err
	}
	if !class.HasStudent(strings.TrimSpace(in.StudentID)) {
		return lessonplan.NotFound("aluno não encontrado nesta turma")
	}
	// Atividade direcionada (F2-06): só quem a recebeu tem nota nela.
	if !asm.VisibleTo(strings.TrimSpace(in.StudentID)) {
		return lessonplan.Invalid("este aluno não recebeu esta atividade",
			lessonplan.FieldError{Field: "student_id", Reason: "not_targeted"})
	}
	return nil
}

func (s *Service) createStudentSubmission(ctx context.Context, actor lessonplan.Actor, in correction.Input) (*correction.Submission, error) {
	if s.assessments == nil || s.classes == nil {
		return nil, lessonplan.Internal("módulo de envio do aluno indisponível", nil)
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(in.AssessmentID))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, lessonplan.NotFound("avaliação não encontrada")
		}
		return nil, err
	}
	classIDs, err := s.studentClassIDs(ctx, actor)
	if err != nil {
		return nil, err
	}
	if asm.Status != assessment.StatusPublished || !hasClassOverlap(asm.ClassIDs, classIDs) || !asm.VisibleTo(actor.UserID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	// Turma ausente ou que não é do aluno: usa a que ele tem em comum com a
	// prova. Clientes antigos mandavam a primeira turma da prova e barravam
	// quem estava em outra (A2).
	classID := strings.TrimSpace(in.ClassID)
	if classID == "" || !containsID(classIDs, classID) || !containsID(asm.ClassIDs, classID) {
		classID = firstOverlap(asm.ClassIDs, classIDs)
	}
	if classID == "" || !containsID(classIDs, classID) || !containsID(asm.ClassIDs, classID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}

	existing, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{
		AssessmentID: asm.ID, StudentID: actor.UserID,
	})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, lessonplan.Conflict("você já enviou esta prova")
	}

	name := strings.TrimSpace(actor.Name)
	if name == "" {
		name = actor.UserID
	}
	in.AssessmentID = asm.ID
	in.ClassID = classID
	in.StudentID = actor.UserID
	in.StudentName = name

	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, asm.OwnerID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.Enrolls(actor) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func hasClassOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

func firstOverlap(a, b []string) string {
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return id
		}
	}
	return ""
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

// Get busca uma submissão visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindSubmissionByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		if value.StudentID == actor.UserID {
			// Nota parcial (correção pelo gabarito em prova mista) não aparece
			// para o aluno antes de o professor concluir.
			return value.HideUngraded(), nil
		}
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	// Correção é da turma: além do dono, o recorte da coordenação pela turma (F1-01b).
	if !access.AllowsOn(actor, access.Correction, access.View, value.OwnerID) || !actor.SeesClass(value.ClassID) {
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	return value, nil
}

// GetExam carrega a prova da submissão. Aluno só vê gabarito se status=graded.
func (s *Service) GetExam(ctx context.Context, actor lessonplan.Actor, submissionID string) (*assessment.Assessment, error) {
	sub, err := s.Get(ctx, actor, submissionID)
	if err != nil {
		return nil, err
	}
	if s.assessments == nil {
		return nil, lessonplan.Internal("módulo de avaliações indisponível", nil)
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, sub.AssessmentID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, lessonplan.NotFound("avaliação não encontrada")
		}
		return nil, err
	}
	if lessonplan.IsStudent(actor) && sub.Status != correction.StatusGraded {
		return stripExamAnswers(asm), nil
	}
	return asm, nil
}

func stripExamAnswers(a *assessment.Assessment) *assessment.Assessment {
	if a == nil {
		return nil
	}
	out := *a
	out.ClassIDs = append([]string(nil), a.ClassIDs...)
	out.Items = make([]assessment.AssessmentItem, len(a.Items))
	for i, item := range a.Items {
		item.Answer = ""
		item.Choices = append([]string(nil), item.Choices...)
		item.SkillCodes = append([]string(nil), item.SkillCodes...)
		out.Items[i] = item
	}
	return &out
}

// List lista submissões visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		filter.StudentID = actor.UserID
		items, err := s.repo.ListSubmissions(ctx, actor.TenantID, "", filter)
		if err != nil {
			return nil, err
		}
		for i, item := range items {
			items[i] = item.HideUngraded()
		}
		return items, nil
	}
	list, err := s.repo.ListSubmissions(ctx, actor.TenantID, access.ListOwner(actor, access.Correction), filter)
	if err != nil {
		return nil, err
	}
	// Correção é da turma: a coordenação vê as das turmas dela (F1-01b).
	return access.InScope(actor, list, func(a lessonplan.Actor, v *correction.Submission) bool { return a.SeesClass(v.ClassID) }), nil
}

// Grade corrige uma submissão.
func (s *Service) Grade(ctx context.Context, actor lessonplan.Actor, id string, score float64, feedback string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkLock(ctx, actor.TenantID, value); err != nil {
		return nil, err
	}
	if err := correction.ValidateScore(score); err != nil {
		return nil, err
	}
	if err := s.ensureTotalGradeAllowed(ctx, actor.TenantID, value); err != nil {
		return nil, err
	}
	before := stateOf(value)
	if err := value.Grade(score, feedback, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	s.recordGrade(ctx, actor, value, before, s.assessmentTitle(ctx, actor.TenantID, value.AssessmentID), audit.OriginApp)
	return value, nil
}

// ensureTotalGradeAllowed recusa a nota total digitada quando a prova tem
// questões: ela descartaria a nota por questão e a cópia das habilidades, que
// o diagnóstico usa (F0-08, decisão de 2026-12-03). Prova sem questões, ou que
// não existe mais, segue aceitando a nota total.
func (s *Service) ensureTotalGradeAllowed(ctx context.Context, tenantID string, value *correction.Submission) error {
	if s.assessments == nil {
		return nil
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, tenantID, value.AssessmentID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if len(asm.Items) > 0 {
		return lessonplan.Conflict("esta prova é corrigida questão a questão: dê os pontos de cada discursiva em vez da nota total")
	}
	return nil
}

// AutoGrade corrige pelo gabarito, na escala 0–10 conforme os pesos.
//
//   - Só objetivas (mcq / true_false): nota final, sem IA.
//   - Com discursiva: a IA compara o sentido de cada resposta com o gabarito e
//     sugere os pontos (máximo se compatível, parcial se incompleta); a nota é
//     calculada aqui e fica pré-preenchida, com a submissão pendente, para o
//     professor revisar e salvar (decisão de 2026-11-29). Discursiva em branco
//     vale 0 sem chamar a IA.
func (s *Service) AutoGrade(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, error) {
	value, asm, err := s.loadForAutoGrade(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	before := stateOf(value)
	origin := audit.OriginAnswerKey
	keys := allKeysFromAssessmentItems(asm.Items)
	if isObjectiveOnly(asm.Items) {
		_, detail := correction.ScoreOutOfTen(objectiveKeysFromAssessmentItems(asm.Items), value.Answers)
		items := correction.ScoreItems(keys, value.Answers, nil, nil, nil)
		if err := value.GradeItems(items, mergeGradeFeedback(value.Feedback, detail), true, now); err != nil {
			return nil, err
		}
	} else {
		sent := openItemsToGrade(asm.Items, value.Answers)
		// Discursiva já corrigida na escola (mesma questão e mesma resposta)
		// sai do cache, sem IA (RN-P3-26). Só o resto vai para a IA.
		cached, toAI, err := s.splitCached(ctx, actor.TenantID, asm, sent)
		if err != nil {
			return nil, err
		}
		var res ports.OpenGradeResult
		if len(toAI) > 0 {
			if s.ai == nil {
				return nil, lessonplan.AIUnavailable(nil)
			}
			res, err = s.ai.GradeOpenAnswers(ctx, ports.OpenGradeInput{
				Title: asm.Title, Subject: asm.Subject, Grade: asm.Grade, Items: toAI,
			})
			if err != nil {
				return nil, lessonplan.PreserveAIError(err)
			}
			origin = audit.OriginAI
		}
		if res.OpenPoints == nil {
			res.OpenPoints = map[int]float64{}
		}
		if res.Comments == nil {
			res.Comments = map[int]string{}
		}
		sources := map[int]correction.ScoreSource{}
		for idx, e := range cached {
			res.OpenPoints[idx], res.Comments[idx] = e.Points, e.Comment
			if e.Source == opengrade.SourceTeacher {
				sources[idx] = correction.SourceTeacher
			}
		}
		open := openPointsFor(asm.Items, sent, res.OpenPoints)
		comments := commentsFor(sent, res.Comments)
		items := correction.ScoreItems(keys, value.Answers, open, comments, sources)
		for i := range items {
			if e, ok := cached[items[i].ItemIndex]; ok {
				items[i].CacheSource, items[i].CacheTeacher = correction.ScoreSource(e.Source), e.TeacherID
			}
		}
		detail := correction.SummaryFromItems(items, false)
		if err := value.GradeItems(items, mergeGradeFeedback(value.Feedback, detail), false, now); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	s.recordGrade(ctx, actor, value, before, asm.Title, origin)
	return value, nil
}

// GradeItems conclui a correção questão a questão: objetivas pelo gabarito e
// discursivas com os pontos dados pelo professor (open, por índice da questão).
// A nota total é a soma, nunca digitada (decisão de 2026-11-29: o professor
// ajusta a questão, não o total, para o aluno ver uma divisão que bate com a
// nota). Toda discursiva precisa de pontos entre 0 e o peso.
func (s *Service) GradeItems(ctx context.Context, actor lessonplan.Actor, id string, open map[int]float64, feedback string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	if s.assessments == nil {
		return nil, lessonplan.Internal("módulo de avaliações indisponível", nil)
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkLock(ctx, actor.TenantID, value); err != nil {
		return nil, err
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, value.AssessmentID)
	if err != nil {
		return nil, err
	}
	if len(asm.Items) == 0 {
		return nil, lessonplan.Invalid("a prova não tem questões", lessonplan.FieldError{Field: "items", Reason: "empty"})
	}
	if err := validateOpenPoints(asm.Items, open); err != nil {
		return nil, err
	}
	// Comentário da IA só fica se o professor manteve os pontos dela; ponto
	// alterado vira do professor e o comentário antigo sai (ficaria desatualizado).
	prior := make(map[int]correction.ItemScore, len(value.ItemScores))
	for _, it := range value.ItemScores {
		prior[it.ItemIndex] = it
	}
	comments := map[int]string{}
	sources := map[int]correction.ScoreSource{}
	for i, p := range open {
		if old, ok := prior[i]; ok && old.Source == correction.SourceAI && old.Points == p {
			comments[i], sources[i] = old.Comment, correction.SourceAI
			continue
		}
		// Nota do professor que veio do cache e foi mantida: o comentário dele fica.
		if old, ok := prior[i]; ok && old.Source == correction.SourceTeacher && old.CacheSource != "" && old.Points == p {
			comments[i] = old.Comment
		}
		sources[i] = correction.SourceTeacher
	}
	items := correction.ScoreItems(allKeysFromAssessmentItems(asm.Items), value.Answers, open, comments, sources)
	// O resumo automático da devolutiva ("Correção automática: ... Nota X/10")
	// é refeito com os pontos finais: sem isso o aluno via a nota sugerida e o
	// comentário de uma questão que o professor já tinha ajustado. Se o
	// professor apagou o resumo, ele não volta.
	if hasAutoSummary(feedback) {
		feedback = mergeGradeFeedback(feedback, correction.SummaryFromItems(items, true))
	}
	before := stateOf(value)
	now := s.clock.Now()
	if err := value.GradeItems(items, feedback, true, now); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	s.recordGrade(ctx, actor, value, before, asm.Title, audit.OriginApp)
	// A nota que o professor deu passa a valer para a mesma resposta nas
	// outras turmas da escola (RN-P3-13). Só online: na folha e na foto o
	// texto da resposta não é o que o aluno escreveu no app.
	if value.Origin == correction.OriginOnline {
		s.saveTeacherEntries(ctx, teacherEntriesFor(actor.TenantID, actor.UserID, asm, value, open, comments, now))
	}
	return value, nil
}

// ItemScoreView é a nota de uma questão como a API mostra. Points nil: a
// questão não tem nota individual (discursiva de correção antiga).
type ItemScoreView struct {
	ItemIndex int
	Points    *float64
	Max       float64
	Comment   string
	Source    correction.ScoreSource
	// Reviewed e Cache: correção por questão (P3). Cache é "ai", "self" ou
	// "teacher" quando a nota veio do cache de resultado (RN-P3-15).
	Reviewed bool
	Cache    string
}

// ItemScores devolve a nota de cada questão da submissão. Aluno só vê depois
// de concluída. Correção antiga (sem divisão gravada): objetivas recalculadas
// pelo gabarito e discursivas sem nota individual. Prova que não carrega
// devolve nil (a tela mostra só a nota total).
func (s *Service) ItemScores(ctx context.Context, actor lessonplan.Actor, sub *correction.Submission) []ItemScoreView {
	if sub == nil || (lessonplan.IsStudent(actor) && sub.Status != correction.StatusGraded) {
		return nil
	}
	if len(sub.ItemScores) > 0 {
		out := make([]ItemScoreView, 0, len(sub.ItemScores))
		for _, it := range sub.ItemScores {
			p := it.Points
			v := ItemScoreView{ItemIndex: it.ItemIndex, Points: &p, Max: it.Max, Comment: it.Comment, Source: it.Source, Reviewed: it.Reviewed}
			if it.Source == correction.SourcePending {
				// Respondida e ainda sem nota: o campo do professor fica vazio.
				v.Points = nil
			}
			if !lessonplan.IsStudent(actor) {
				v.Cache = cacheLabel(it.CacheSource, it.CacheTeacher, actor.UserID)
			}
			out = append(out, v)
		}
		return out
	}
	if s.assessments == nil {
		return nil
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, sub.TenantID, sub.AssessmentID)
	if err != nil || len(asm.Items) == 0 {
		return nil
	}
	scored := correction.ScoreItems(allKeysFromAssessmentItems(asm.Items), sub.Answers, nil, nil, nil)
	out := make([]ItemScoreView, 0, len(scored))
	for _, it := range scored {
		v := ItemScoreView{ItemIndex: it.ItemIndex, Max: it.Max, Source: it.Source}
		if it.Source == correction.SourceAnswerKey {
			p := it.Points
			v.Points = &p
		} else {
			v.Source = ""
		}
		out = append(out, v)
	}
	return out
}

// AutoGradeNeedsAI diz se "Corrigir pelo gabarito" desta submissão vai chamar
// a IA (há discursiva respondida). O handler usa antes de cobrar: prova só
// objetiva, ou com as discursivas em branco, não cobra. Devolve o mesmo erro
// que o AutoGrade daria (permissão, trava, bloqueio), sem cobrar.
func (s *Service) AutoGradeNeedsAI(ctx context.Context, actor lessonplan.Actor, id string) (bool, error) {
	value, asm, err := s.loadForAutoGrade(ctx, actor, id)
	if err != nil {
		return false, err
	}
	if isObjectiveOnly(asm.Items) {
		return false, nil
	}
	_, toAI, err := s.splitCached(ctx, actor.TenantID, asm, openItemsToGrade(asm.Items, value.Answers))
	if err != nil {
		return false, err
	}
	return len(toAI) > 0, nil
}

// splitCached separa as discursivas respondidas que já têm nota no cache de
// resultado da escola (RN-P3-26) das que vão para a IA.
func (s *Service) splitCached(ctx context.Context, tenantID string, asm *assessment.Assessment, sent []ports.OpenGradeItem) (map[int]opengrade.Entry, []ports.OpenGradeItem, error) {
	if s.cache == nil || len(sent) == 0 {
		return nil, sent, nil
	}
	keys := make([]string, len(sent))
	for i, it := range sent {
		keys[i] = opengrade.CacheKey(tenantID, questionOf(asm.Items[it.ItemIndex]), opengrade.Normalize(it.StudentAnswer))
	}
	entries, err := s.validEntries(ctx, tenantID, keys)
	if err != nil {
		return nil, nil, err
	}
	cached := map[int]opengrade.Entry{}
	var toAI []ports.OpenGradeItem
	for i, it := range sent {
		if e, ok := entries[keys[i]]; ok {
			cached[it.ItemIndex] = e
			continue
		}
		toAI = append(toAI, it)
	}
	return cached, toAI, nil
}

func (s *Service) loadForAutoGrade(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, *assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return nil, nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	if s.assessments == nil {
		return nil, nil, lessonplan.Internal("módulo de avaliações indisponível", nil)
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, nil, err
	}
	if err := s.checkLock(ctx, actor.TenantID, value); err != nil {
		return nil, nil, err
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, value.AssessmentID)
	if err != nil {
		return nil, nil, err
	}
	if err := autoGradeBlock(asm.Items, value.Status); err != nil {
		return nil, nil, err
	}
	if err := sheetGradeBlock(value); err != nil {
		return nil, nil, err
	}
	return value, asm, nil
}

// AutoGradeBlocks diz, por ID de submissão, por que "Corrigir pelo gabarito"
// não se aplica a ela (texto vazio: pode corrigir). A regra é autoGradeBlock;
// o frontend só exibe. Devolve nil para quem não corrige. Prova que não carrega
// fica sem bloqueio: o AutoGrade decide no clique.
func (s *Service) AutoGradeBlocks(ctx context.Context, actor lessonplan.Actor, subs []*correction.Submission) map[string]string {
	if !access.Allows(actor, access.Correction, access.Manage) || s.assessments == nil {
		return nil
	}
	items := map[string][]assessment.AssessmentItem{}
	out := make(map[string]string, len(subs))
	for _, sub := range subs {
		asmItems, ok := items[sub.AssessmentID]
		if !ok {
			asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, sub.AssessmentID)
			if err == nil {
				asmItems = asm.Items
			}
			items[sub.AssessmentID] = asmItems
		}
		if asmItems == nil {
			out[sub.ID] = ""
			continue
		}
		out[sub.ID] = ""
		var blocked *lessonplan.Error
		if errors.As(autoGradeBlock(asmItems, sub.Status), &blocked) || errors.As(sheetGradeBlock(sub), &blocked) {
			out[sub.ID] = blocked.Message
		}
	}
	return out
}

// SuggestFeedback sugere feedback por IA sem alterar a submissão.
func (s *Service) SuggestFeedback(ctx context.Context, actor lessonplan.Actor, id string) (string, error) {
	if err := actor.Validate(); err != nil {
		return "", err
	}
	if !access.Allows(actor, access.Correction, access.Manage) {
		return "", lessonplan.Forbidden("apenas professores podem sugerir feedback")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return "", err
	}
	if s.ai == nil {
		return "", lessonplan.AIUnavailable(nil)
	}
	feedback, err := s.ai.SuggestFeedback(ctx, ports.FeedbackInput{StudentName: "Aluno", Answers: value.Answers})
	if err != nil {
		return "", lessonplan.PreserveAIError(err)
	}
	return feedback, nil
}
