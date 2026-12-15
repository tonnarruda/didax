// Package assessments orquestra avaliações.
package assessments

import (
	"context"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia avaliações do professor.
type Service struct {
	repo    ports.AssessmentRepository
	classes ports.ClassRepository
	ai      ports.QuestionAI
	clock   sys.Clock
	ids     sys.IDGen
	// submissions é opcional: quando presente, impede mudar a correção de uma
	// prova que já recebeu envios (A7). Ligado em main.go via WithSubmissions.
	submissions ports.CorrectionRepository
	periods     PeriodResolver
	lock        ChangeLock
	catalog     ports.SkillCatalog
	saeb        ports.SkillCatalog // descritores do Saeb (SPEC-022 SA-02)
	audit       ports.AuditRecorder
	// plans lê os planos de aula escolhidos como base da prova (WithPlans).
	plans PlanReader
}

var assessmentStatusLabel = map[assessment.Status]string{
	assessment.StatusDraft:     "rascunho",
	assessment.StatusPublished: "publicada",
	assessment.StatusArchived:  "arquivada",
	assessment.StatusTrashed:   "na lixeira",
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// WithSubmissions liga a checagem de envios antes de alterar as questões.
func (s *Service) WithSubmissions(repo ports.CorrectionRepository) *Service {
	s.submissions = repo
	return s
}

// CreateInput contém os dados para criar uma avaliação.
type CreateInput = assessment.Input

// UpdateInput contém os campos alteráveis de uma avaliação.
type UpdateInput = assessment.Patch

// ListFilter contém os filtros da listagem.
type ListFilter = ports.AssessmentFilter

// HandoffSeed contém os dados recebidos de um plano.
type HandoffSeed = assessment.HandoffSeed

// GenerateInput contém o briefing para gerar uma avaliação.
type GenerateInput struct {
	Theme        string
	Subject      string
	Grade        string
	Count        int
	SkillCodes   []string
	ClassIDs     []string
	Rubric       string
	Difficulty   question.Difficulty
	Difficulties []question.Difficulty
	Types        []ports.QuestionTypeCount
	// PlanIDs são os planos de aula que servem de base à prova (até
	// MaxSourcePlans). Com planos, Theme é opcional: vira os títulos deles.
	PlanIDs []string
	// Os campos abaixo vêm da recuperação gerada pelo diagnóstico (F2-07).
	// Title, vazio, é o tema.
	Title          string
	StudentIDs     []string
	Kind           assessment.Kind
	CountsForGrade *bool
	Recovery       *assessment.Recovery
	InterventionID string
}

// New monta o serviço de avaliações. classes pode ser nil quando alunos não são suportados.
func New(repo ports.AssessmentRepository, ai ports.QuestionAI, clock sys.Clock, ids sys.IDGen, classes ports.ClassRepository) *Service {
	return &Service{repo: repo, classes: classes, ai: ai, clock: clock, ids: ids}
}

// SetCatalog liga a checagem dos códigos BNCC das questões no catálogo
// (F1-15). Sem catálogo, nada é conferido.
func (s *Service) SetCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// saebSuggestions guarda só os descritores que existem no catálogo. Sem
// catálogo, nada é sugerido.
func (s *Service) saebSuggestions(fromAI []string) []string {
	if s.saeb == nil {
		return nil
	}
	found, _ := ports.CheckSkillCodes(s.saeb, fromAI)
	return found
}

// SetSaebCatalog liga a checagem dos descritores do Saeb (SPEC-022 SA-02).
func (s *Service) SetSaebCatalog(c ports.SkillCatalog) *Service {
	s.saeb = c
	return s
}

// checkItemSkills confere os códigos BNCC de cada questão digitados pelo
// professor. tolerated são os códigos que a avaliação já tinha: dado anterior
// à checagem não bloqueia a edição de outra coisa. Devolve uma cópia, sem
// alterar o slice de quem chamou.
func (s *Service) checkItemSkills(items []assessment.AssessmentItem, tolerated, toleratedSaeb []string) ([]assessment.AssessmentItem, error) {
	if s.catalog == nil && s.saeb == nil {
		return items, nil
	}
	out := make([]assessment.AssessmentItem, len(items))
	for i, item := range items {
		if s.catalog != nil {
			codes, err := ports.ValidateSkillCodes(s.catalog, item.SkillCodes, tolerated, fmt.Sprintf("items.%d.skill_codes", i))
			if err != nil {
				return nil, err
			}
			item.SkillCodes = codes
			item.SuggestedSkillCodes, _ = ports.CheckSkillCodes(s.catalog, item.SuggestedSkillCodes)
		}
		if s.saeb != nil {
			codes, err := ports.ValidateSaebCodes(s.saeb, item.SaebCodes, toleratedSaeb, fmt.Sprintf("items.%d.saeb_codes", i))
			if err != nil {
				return nil, err
			}
			item.SaebCodes = codes
			item.SuggestedSaebCodes, _ = ports.CheckSkillCodes(s.saeb, item.SuggestedSaebCodes)
		}
		out[i] = item
	}
	return out, nil
}

// Create cria uma avaliação manual.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar avaliações")
	}
	items, err := s.checkItemSkills(in.Items, nil, nil)
	if err != nil {
		return nil, err
	}
	in.Items = items
	value, err := assessment.New(s.ids.NewID("asm"), actor.TenantID, actor.UserID, in, assessment.OriginManual, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.checkTargets(ctx, actor.TenantID, value.ClassIDs, value.StudentIDs); err != nil {
		return nil, err
	}
	if err := s.assignPeriod(ctx, value); err != nil {
		return nil, err
	}
	if err := s.repo.InsertAssessment(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Get busca uma avaliação visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindAssessmentByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		// Atividade direcionada (F2-06): quem não está na lista não a vê.
		if value.Status != assessment.StatusPublished || !hasClassOverlap(value.ClassIDs, classIDs) || !value.VisibleTo(actor.UserID) {
			return nil, lessonplan.NotFound("avaliação não encontrada")
		}
		return stripAnswers(value), nil
	}
	if !access.AllowsOn(actor, access.Assessment, access.View, value.OwnerID) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	s.effectivePeriod(ctx, value)
	return value, nil
}

// List lista as avaliações visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		all, err := s.repo.ListAssessments(ctx, actor.TenantID, "", filter)
		if err != nil {
			return nil, err
		}
		out := stripAnswersAll(filterStudentAssessments(all, classIDs, actor.UserID))
		s.effectivePeriod(ctx, out...)
		return out, nil
	}
	out, err := s.repo.ListAssessments(ctx, actor.TenantID, access.ListOwner(actor, access.Assessment), filter)
	if err != nil {
		return nil, err
	}
	out = access.InScope(actor, out, func(a lessonplan.Actor, v *assessment.Assessment) bool { return a.SeesOwner(v.OwnerID) })
	s.effectivePeriod(ctx, out...)
	return out, nil
}

// Update altera uma avaliação do ator.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar avaliações")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if in.Items != nil {
		var stored, storedSaeb []string
		for _, item := range value.Items {
			stored = append(stored, item.SkillCodes...)
			storedSaeb = append(storedSaeb, item.SaebCodes...)
		}
		items, err := s.checkItemSkills(*in.Items, stored, storedSaeb)
		if err != nil {
			return nil, err
		}
		in.Items = &items
	}
	if in.Items != nil && assessment.ItemsChangeGrading(value.Items, *in.Items) {
		if err := s.ensureNoSubmissions(ctx, value); err != nil {
			return nil, err
		}
	}
	if err := s.checkPeriodPatch(ctx, actor.TenantID, in.PeriodID); err != nil {
		return nil, err
	}
	if touchesGrade(value, in, value.PeriodID) {
		target := ""
		if in.PeriodID != nil {
			target = strings.TrimSpace(*in.PeriodID)
		}
		if err := s.checkChange(ctx, value, target); err != nil {
			return nil, err
		}
	}
	if err := value.Update(in, s.clock.Now()); err != nil {
		return nil, err
	}
	if in.StudentIDs != nil || in.ClassIDs != nil {
		if err := s.checkTargets(ctx, actor.TenantID, value.ClassIDs, value.StudentIDs); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateAssessment(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// checkTargets confere que cada aluno da atividade direcionada (F2-06) está
// matriculado em alguma das turmas escolhidas: trocar a turma sem trocar os
// alunos não pode deixar a atividade para ninguém.
func (s *Service) checkTargets(ctx context.Context, tenantID string, classIDs, studentIDs []string) error {
	if len(studentIDs) == 0 || s.classes == nil {
		return nil
	}
	enrolled := map[string]bool{}
	for _, id := range classIDs {
		c, err := s.classes.FindClassByID(ctx, tenantID, id)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				continue
			}
			return err
		}
		for _, st := range c.Students {
			enrolled[st.ID] = true
		}
	}
	for _, id := range studentIDs {
		if !enrolled[id] {
			return lessonplan.Invalid("há aluno escolhido que não está em nenhuma das turmas da avaliação",
				lessonplan.FieldError{Field: "student_ids", Reason: "not_enrolled"})
		}
	}
	return nil
}

// SubmissionCount devolve quantos envios a avaliação recebeu. Com envio, a
// tela trava o que muda a correção (tipo, alternativas, gabarito, pontos e
// número de questões), a mesma regra de Update. Sem o repositório, zero.
func (s *Service) SubmissionCount(ctx context.Context, value *assessment.Assessment) (int, error) {
	if s.submissions == nil || value == nil {
		return 0, nil
	}
	subs, err := s.submissions.ListSubmissions(ctx, value.TenantID, "", ports.CorrectionFilter{AssessmentID: value.ID})
	if err != nil {
		return 0, err
	}
	return len(subs), nil
}

// ensureNoSubmissions recusa mudar a correção de uma prova que já tem envio:
// as respostas são casadas por posição, e trocar questão, gabarito ou pontos
// corrigiria o aluno contra uma prova que ele não respondeu (A7).
func (s *Service) ensureNoSubmissions(ctx context.Context, value *assessment.Assessment) error {
	if s.submissions == nil {
		return nil
	}
	n, err := s.SubmissionCount(ctx, value)
	if err != nil {
		return err
	}
	if n > 0 {
		return lessonplan.Conflict(fmt.Sprintf(
			"a avaliação já recebeu %d envio(s): não dá para mudar questões, gabarito ou pontos. "+
				"Para outra versão, crie uma nova avaliação", n))
	}
	return nil
}

// Delete remove uma avaliação do ator.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem remover avaliações")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := s.checkChange(ctx, value, ""); err != nil {
		return err
	}
	return s.repo.DeleteAssessment(ctx, actor.TenantID, id)
}

// Publish publica uma avaliação em rascunho.
func (s *Service) Publish(ctx context.Context, actor lessonplan.Actor, id string) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem publicar avaliações")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	before := value.Status
	if err := value.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateAssessment(ctx, value); err != nil {
		return nil, err
	}
	if s.audit != nil {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.AssessmentPublic, ClassIDs: value.ClassIDs, Target: "assessment:" + value.ID,
			TargetLabel: value.Title, Changes: audit.Diff([]string{"Situação"},
				map[string]string{"Situação": assessmentStatusLabel[before]}, map[string]string{"Situação": assessmentStatusLabel[value.Status]})})
	}
	return value, nil
}

// Generate cria uma avaliação com questões geradas.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in GenerateInput) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem gerar avaliações")
	}
	briefs, err := s.planBriefs(ctx, actor, in.PlanIDs)
	if err != nil {
		return nil, err
	}
	themeFromTitles := strings.TrimSpace(in.Theme) == "" && len(briefs) > 0
	if themeFromTitles {
		in.Theme = themeFromPlans(briefs)
	}
	if strings.TrimSpace(in.Theme) == "" || strings.TrimSpace(in.Subject) == "" ||
		strings.TrimSpace(in.Grade) == "" || in.Count < 1 || in.Count > 50 {
		return nil, lessonplan.Invalid("briefing de geração inválido")
	}
	gen := ports.QuestionGeneration{
		Theme: in.Theme, Subject: in.Subject, Grade: in.Grade, Count: in.Count, SkillCodes: in.SkillCodes,
		Difficulty: in.Difficulty, Difficulties: in.Difficulties, Types: in.Types,
		Rubric: strings.TrimSpace(in.Rubric), Plans: briefs,
	}
	if len(in.Difficulties) > 0 {
		ok := false
		for _, d := range in.Difficulties {
			if d == question.DifficultyEasy || d == question.DifficultyMedium || d == question.DifficultyHard {
				ok = true
				break
			}
		}
		if !ok {
			return nil, lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulties", Reason: "invalid"})
		}
	} else if in.Difficulty != "" &&
		in.Difficulty != question.DifficultyEasy &&
		in.Difficulty != question.DifficultyMedium &&
		in.Difficulty != question.DifficultyHard {
		return nil, lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
	}
	diffs := gen.ResolvedDifficulties()
	primary := diffs[0]
	if len(in.Types) > 0 {
		sum := 0
		for _, item := range in.Types {
			sum += item.Count
		}
		if sum != in.Count {
			return nil, lessonplan.Invalid("soma dos tipos diverge da quantidade")
		}
	}
	codes, err := ports.ValidateSkillCodes(s.catalog, in.SkillCodes, nil, "skill_codes")
	if err != nil {
		return nil, err
	}
	gen.SkillCodes = codes
	// Toda questão gerada sai com habilidade BNCC, escolhida da lista oficial
	// do recorte (o adaptador confere e pede de novo se faltar). Sem
	// habilidade na BNCC para a disciplina e a série, a lista vem vazia e a
	// prova sai sem código: nunca se inventa.
	gen.AllowedSkills = ports.SkillOptionsForBriefing(s.catalog, gen.SkillCodes, in.Theme, in.Subject, in.Grade)
	gen.AllowedSaeb = ports.SaebOptionsFor(s.saeb, in.Subject, in.Grade)
	// Alunos direcionados conferidos antes de chamar a IA: erro de dado não
	// gasta geração.
	if err := s.checkTargets(ctx, actor.TenantID, in.ClassIDs, in.StudentIDs); err != nil {
		return nil, err
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	generated, err := s.ai.GenerateQuestions(ctx, gen)
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	if len(generated) != in.Count {
		return nil, lessonplan.AIInvalidOutput("quantidade de questões divergente", nil)
	}
	items := make([]assessment.AssessmentItem, 0, len(generated))
	defaults := question.Input{Subject: in.Subject, Grade: in.Grade, Difficulty: primary}
	for _, item := range generated {
		item = question.SanitizeAI(item, defaults)
		// Código que a IA inventou sai, como nos planos (P2.5). O resto vira
		// sugestão, salvo o que o professor pediu no briefing (F1-17).
		fromAI, _ := ports.CheckSkillCodes(s.catalog, item.SkillCodes)
		confirmed, suggested := question.SplitAISkills(fromAI, gen.SkillCodes)
		items = append(items, assessment.AssessmentItem{
			Prompt: item.Prompt, Type: item.Type, Choices: item.Choices, Answer: item.Answer, Points: 1,
			Difficulty: item.Difficulty, SkillCodes: confirmed, SuggestedSkillCodes: suggested,
			// Descritor do Saeb da IA é sempre sugestão (SA-04).
			SuggestedSaebCodes: s.saebSuggestions(item.SaebCodes),
		})
	}
	title := strings.TrimSpace(in.Title)
	if title == "" && themeFromTitles {
		// O assunto com todos os títulos ajuda a IA, mas como título da prova
		// fica longo demais para a lista: o primeiro plano e quantos mais.
		title = titleFromPlans(briefs)
	}
	if title == "" {
		title = in.Theme
	}
	value, err := assessment.New(s.ids.NewID("asm"), actor.TenantID, actor.UserID, assessment.Input{
		Title: title, Subject: in.Subject, Grade: in.Grade, ClassIDs: in.ClassIDs, StudentIDs: in.StudentIDs,
		Rubric: in.Rubric, Items: items, Kind: in.Kind, CountsForGrade: in.CountsForGrade, Recovery: in.Recovery, InterventionID: in.InterventionID,
	}, assessment.OriginAI, s.clock.Now())
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("avaliação inválida", err)
	}
	if err := s.assignPeriod(ctx, value); err != nil {
		return nil, err
	}
	if err := s.repo.InsertAssessment(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// CreateFromHandoff cria uma avaliação a partir de uma semente de plano.
// Com IdempotencyKey, retries da mesma tentativa devolvem o mesmo recurso;
// chaves distintas permitem novos handoffs do mesmo plano.
func (s *Service) CreateFromHandoff(ctx context.Context, actor lessonplan.Actor, seed HandoffSeed) (*assessment.Assessment, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Assessment, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar avaliações")
	}
	key := strings.TrimSpace(seed.IdempotencyKey)
	if key != "" {
		existing, err := s.repo.FindAssessmentByIdempotencyKey(ctx, actor.TenantID, actor.UserID, key)
		if err == nil {
			return existing, nil
		}
		if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
	}
	value, err := assessment.NewFromHandoff(s.ids.NewID("asm"), actor.TenantID, actor.UserID, seed, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.assignPeriod(ctx, value); err != nil {
		return nil, err
	}
	if err := s.repo.InsertAssessment(ctx, value); err != nil {
		if key != "" && lessonplan.CodeOf(err) == lessonplan.CodeConflict {
			existing, findErr := s.repo.FindAssessmentByIdempotencyKey(ctx, actor.TenantID, actor.UserID, key)
			if findErr == nil {
				return existing, nil
			}
		}
		return nil, err
	}
	return value, nil
}

func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	if s.classes == nil {
		return nil, nil
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func filterStudentAssessments(all []*assessment.Assessment, classIDs []string, studentID string) []*assessment.Assessment {
	out := make([]*assessment.Assessment, 0)
	for _, item := range all {
		if item.Status == assessment.StatusPublished && hasClassOverlap(item.ClassIDs, classIDs) && item.VisibleTo(studentID) {
			out = append(out, item)
		}
	}
	return out
}

// stripAnswers devolve cópia sem gabarito (não muta o agregado em memória/repo).
func stripAnswers(a *assessment.Assessment) *assessment.Assessment {
	if a == nil {
		return nil
	}
	out := *a
	out.ClassIDs = append([]string(nil), a.ClassIDs...)
	// O aluno não vê quem mais recebeu a atividade direcionada (F2-06).
	out.StudentIDs = nil
	// A foto do diagnóstico traz a situação de outros alunos (F2-07).
	out.Recovery = nil
	out.InterventionID = ""
	out.Items = make([]assessment.AssessmentItem, len(a.Items))
	for i, item := range a.Items {
		item.Answer = ""
		item.Choices = append([]string(nil), item.Choices...)
		item.SkillCodes = append([]string(nil), item.SkillCodes...)
		item.SuggestedSkillCodes = nil // revisão interna do professor (F1-17)
		item.SaebCodes = append([]string(nil), item.SaebCodes...)
		item.SuggestedSaebCodes = nil
		out.Items[i] = item
	}
	return &out
}

func stripAnswersAll(all []*assessment.Assessment) []*assessment.Assessment {
	out := make([]*assessment.Assessment, len(all))
	for i, item := range all {
		out[i] = stripAnswers(item)
	}
	return out
}

func hasClassOverlap(assessmentClassIDs, studentClassIDs []string) bool {
	if len(studentClassIDs) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(studentClassIDs))
	for _, id := range studentClassIDs {
		set[id] = struct{}{}
	}
	for _, id := range assessmentClassIDs {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}
