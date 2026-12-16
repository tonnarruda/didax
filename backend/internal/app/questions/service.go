// Package questions orquestra o banco de questões.
package questions

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia questões do professor.
type Service struct {
	repo    ports.QuestionRepository
	ai      ports.QuestionAI
	clock   sys.Clock
	ids     sys.IDGen
	catalog ports.SkillCatalog
	// classes liga o banco por disciplina: o professor vê também as questões
	// da escola nas disciplinas que dá. Sem ele, só as próprias.
	classes ports.ClassRepository
	users   ports.UserDirectory
}

// WithSubjectSharing liga o banco por disciplina (ver classes).
func (s *Service) WithSubjectSharing(classes ports.ClassRepository, users ports.UserDirectory) *Service {
	s.classes, s.users = classes, users
	return s
}

// subjectsOf são as disciplinas do professor nas turmas ativas; nil quando
// não se aplica (outro papel ou banco por disciplina desligado).
func (s *Service) subjectsOf(ctx context.Context, actor lessonplan.Actor) (map[string]bool, error) {
	if s.classes == nil || actor.Role != lessonplan.RoleProfessor {
		return nil, nil
	}
	list, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	return classroom.TeacherSubjects(list, actor.UserID), nil
}

// visible: as regras de sempre (dono, coordenação, direção) ou a disciplina
// da questão é uma das que o professor dá.
func visible(actor lessonplan.Actor, subjects map[string]bool, v *question.Question) bool {
	if access.AllowsOn(actor, access.Question, access.View, v.OwnerID) {
		return true
	}
	k := classroom.SubjectKey(v.Subject)
	return k != "" && subjects[k]
}

// CanView aplica a regra do banco a uma questão já lida (importar no quiz).
func (s *Service) CanView(ctx context.Context, actor lessonplan.Actor, v *question.Question) (bool, error) {
	subjects, err := s.subjectsOf(ctx, actor)
	if err != nil {
		return false, err
	}
	return visible(actor, subjects, v), nil
}

// Mine diz se a questão é do ator (só o autor edita e exclui).
func Mine(actor lessonplan.Actor, v *question.Question) bool { return v.OwnerID == actor.UserID }

// OwnerNames devolve o nome dos autores, para mostrar de quem é a questão
// compartilhada. Vazio sem diretório.
func (s *Service) OwnerNames(ctx context.Context, actor lessonplan.Actor) map[string]string {
	out := map[string]string{}
	if s.users == nil {
		return out
	}
	users, err := s.users.ListUsersByTenant(ctx, actor.TenantID)
	if err != nil {
		return out
	}
	for _, u := range users {
		out[u.ID] = u.Name
	}
	return out
}

// SetCatalog liga a checagem dos códigos BNCC no catálogo (F1-15). Sem
// catálogo, nada é conferido.
func (s *Service) SetCatalog(c ports.SkillCatalog) *Service {
	s.catalog = c
	return s
}

// CreateInput contém os dados para criar uma questão.
type CreateInput = question.Input

// UpdateInput contém os campos alteráveis de uma questão.
type UpdateInput = question.Patch

// ListFilter contém os filtros da listagem.
type ListFilter = ports.QuestionFilter

// GenerateInput contém o briefing para geração.
type GenerateInput = ports.QuestionGeneration

// New monta o serviço de questões.
func New(repo ports.QuestionRepository, ai ports.QuestionAI, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids}
}

// Create cria uma questão.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Question, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar questões")
	}
	codes, err := ports.ValidateSkillCodes(s.catalog, in.SkillCodes, nil, "skill_codes")
	if err != nil {
		return nil, err
	}
	in.SkillCodes = codes
	in.SuggestedSkillCodes, _ = ports.CheckSkillCodes(s.catalog, in.SuggestedSkillCodes)
	value, err := question.New(s.ids.NewID("qst"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertQuestion(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Get busca uma questão do ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindQuestionByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	subjects, err := s.subjectsOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	if !visible(actor, subjects, value) {
		return nil, lessonplan.NotFound("questão não encontrada")
	}
	return value, nil
}

// List lista as questões do ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	subjects, err := s.subjectsOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	owner := access.ListOwner(actor, access.Question)
	if len(subjects) > 0 {
		// Banco por disciplina: lê a escola e filtra aqui (a disciplina é
		// texto livre, comparada pela chave).
		owner = ""
	}
	list, err := s.repo.ListQuestions(ctx, actor.TenantID, owner, filter)
	if err != nil {
		return nil, err
	}
	scoped := access.InScope(actor, list, func(a lessonplan.Actor, v *question.Question) bool {
		return a.SeesOwner(v.OwnerID) || Mine(a, v)
	})
	out := make([]*question.Question, 0, len(scoped))
	for _, v := range scoped {
		if visible(actor, subjects, v) {
			out = append(out, v)
		}
	}
	return out, nil
}

// Update altera uma questão do ator.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Question, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar questões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !access.AllowsOn(actor, access.Question, access.Manage, value.OwnerID) {
		return nil, lessonplan.Forbidden("só quem criou a questão pode alterá-la")
	}
	if in.SkillCodes != nil {
		codes, err := ports.ValidateSkillCodes(s.catalog, *in.SkillCodes, value.SkillCodes, "skill_codes")
		if err != nil {
			return nil, err
		}
		in.SkillCodes = &codes
	}
	if in.SuggestedSkillCodes != nil {
		suggested, _ := ports.CheckSkillCodes(s.catalog, *in.SuggestedSkillCodes)
		in.SuggestedSkillCodes = &suggested
	}
	if err := value.Update(in, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateQuestion(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Delete remove uma questão do ator.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Question, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem remover questões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if !access.AllowsOn(actor, access.Question, access.Manage, value.OwnerID) {
		return lessonplan.Forbidden("só quem criou a questão pode excluí-la")
	}
	return s.repo.DeleteQuestion(ctx, actor.TenantID, id)
}

// Generate gera e persiste questões a partir de um briefing.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in GenerateInput) ([]*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Question, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem gerar questões")
	}
	if strings.TrimSpace(in.Theme) == "" || strings.TrimSpace(in.Subject) == "" ||
		strings.TrimSpace(in.Grade) == "" || in.Count < 1 || in.Count > 50 {
		return nil, lessonplan.Invalid("briefing de geração inválido",
			lessonplan.FieldError{Field: "theme", Reason: "required"},
			lessonplan.FieldError{Field: "subject", Reason: "required"},
			lessonplan.FieldError{Field: "grade", Reason: "required"},
			lessonplan.FieldError{Field: "count", Reason: "between_1_and_50"})
	}
	if err := normalizeGeneration(&in); err != nil {
		return nil, err
	}
	codes, err := ports.ValidateSkillCodes(s.catalog, in.SkillCodes, nil, "skill_codes")
	if err != nil {
		return nil, err
	}
	in.SkillCodes = codes
	// Mesma regra das provas geradas: cada questão escolhe habilidade da
	// lista oficial do recorte (o prompt é o mesmo; sem a lista, a IA deixaria
	// skill_codes vazio).
	in.AllowedSkills = ports.SkillOptionsForBriefing(s.catalog, in.SkillCodes, in.Theme, in.Subject, in.Grade)
	// Não repetir o que o banco já tem (A-20).
	in.Avoid = s.bankPrompts(ctx, actor, in)
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	generated, err := s.ai.GenerateQuestions(ctx, in)
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	if len(generated) != in.Count {
		return nil, lessonplan.AIInvalidOutput("quantidade de questões divergente", nil)
	}
	out := make([]*question.Question, 0, len(generated))
	defaults := question.Input{Subject: in.Subject, Grade: in.Grade, Difficulty: in.Difficulty}
	for _, item := range generated {
		item = question.SanitizeAI(item, defaults)
		// Código que a IA inventou sai, como nos planos (P2.5). O que veio da
		// lista oficial da série ou do pedido do professor entra confirmado;
		// o resto fica como sugestão (F1-17, A-19).
		fromAI, _ := ports.CheckSkillCodes(s.catalog, item.SkillCodes)
		item.SkillCodes, item.SuggestedSkillCodes = question.SplitAISkills(fromAI, ports.AcceptedSkillCodes(in.SkillCodes, in.AllowedSkills))
		value, err := question.New(s.ids.NewID("qst"), actor.TenantID, actor.UserID, item, s.clock.Now())
		if err != nil {
			return nil, lessonplan.AIInvalidOutput("questão inválida", err)
		}
		if err := s.repo.InsertQuestion(ctx, value); err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

func normalizeGeneration(in *GenerateInput) error {
	if len(in.Difficulties) > 0 {
		ok := false
		for _, d := range in.Difficulties {
			if d == question.DifficultyEasy || d == question.DifficultyMedium || d == question.DifficultyHard {
				ok = true
				break
			}
		}
		if !ok {
			return lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulties", Reason: "invalid"})
		}
		in.Difficulty = in.ResolvedDifficulties()[0]
	} else {
		if in.Difficulty == "" {
			in.Difficulty = question.DifficultyMedium
		}
		if in.Difficulty != question.DifficultyEasy && in.Difficulty != question.DifficultyMedium && in.Difficulty != question.DifficultyHard {
			return lessonplan.Invalid("dificuldade inválida", lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
		}
	}
	if len(in.Types) == 0 {
		return nil
	}
	sum := 0
	for _, item := range in.Types {
		if item.Count < 0 {
			return lessonplan.Invalid("quantidade por tipo inválida", lessonplan.FieldError{Field: "types", Reason: "must_be_non_negative"})
		}
		if item.Type != question.TypeMCQ && item.Type != question.TypeOpen && item.Type != question.TypeTrueFalse {
			return lessonplan.Invalid("tipo de questão inválido", lessonplan.FieldError{Field: "types", Reason: "invalid"})
		}
		sum += item.Count
	}
	if sum != in.Count {
		return lessonplan.Invalid("soma dos tipos diverge da quantidade", lessonplan.FieldError{Field: "types", Reason: "must_sum_to_count"})
	}
	return nil
}

// maxAvoidPrompts limita os enunciados do banco que vão à IA para não repetir:
// o bastante para cobrir o tema sem encher o prompt.
const maxAvoidPrompts = 40

// bankPrompts são os enunciados do banco (mesma disciplina e série, o que o
// professor enxerga) que a geração não pode repetir: os do tema primeiro, até
// maxAvoidPrompts (QA IA-PROFESSOR A-20).
func (s *Service) bankPrompts(ctx context.Context, actor lessonplan.Actor, in GenerateInput) []string {
	list, err := s.List(ctx, actor, ListFilter{Subject: in.Subject, Grade: in.Grade})
	if err != nil || len(list) == 0 {
		return nil
	}
	stems := ports.ThemeStems(in.Theme)
	var related, others []string
	for _, q := range list {
		if ports.MentionsAll(q.Prompt, stems) {
			related = append(related, q.Prompt)
		} else {
			others = append(others, q.Prompt)
		}
	}
	out := append(related, others...)
	if len(out) > maxAvoidPrompts {
		out = out[:maxAvoidPrompts]
	}
	return out
}
