// Package investigations orquestra a investigação adaptativa do Radar (R3): o
// professor prepara e libera um conjunto de questões por habilidade, inicia a
// investigação de um aluno, e o aluno responde uma questão por vez.
//
// Regras:
//   - só o professor prepara e inicia (RD-5); quem criou o conjunto edita, e os
//     outros professores da disciplina usam;
//   - a IA só gera antes, para o professor revisar: nenhuma questão nasce
//     durante a investigação;
//   - o que o aluno recebe não traz gabarito, acerto, habilidade nem
//     dificuldade (student.go).
package investigations

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Bank é o banco de questões da escola (questions.Service).
type Bank interface {
	List(ctx context.Context, actor lessonplan.Actor, f questions.ListFilter) ([]*question.Question, error)
	Get(ctx context.Context, actor lessonplan.Actor, id string) (*question.Question, error)
	Generate(ctx context.Context, actor lessonplan.Actor, in questions.GenerateInput) ([]*question.Question, error)
}

// Interventions confere a intervenção que a investigação reavalia.
type Interventions interface {
	ForActivity(ctx context.Context, actor lessonplan.Actor, id string) (*intervention.Intervention, *classroom.Class, error)
}

// Service lê e grava conjuntos e investigações.
type Service struct {
	repo    ports.InvestigationRepository
	classes ports.ClassRepository
	bank    Bank
	clock   sys.Clock
	ids     sys.IDGen
	links   ports.SkillLinkRepository
	facts   ports.SkillFactReader
	catalog ports.SkillCatalog
	itv     Interventions
	audit   ports.AuditRecorder
	enters  func(ctx context.Context, studentIDs []string) (map[string]bool, error)
}

// New monta o serviço.
func New(repo ports.InvestigationRepository, classes ports.ClassRepository, bank Bank, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, classes: classes, bank: bank, clock: clock, ids: ids}
}

// WithSkillLinks liga os pré-requisitos aprovados.
func (s *Service) WithSkillLinks(r ports.SkillLinkRepository) *Service { s.links = r; return s }

// WithFacts liga as notas por habilidade: questão já respondida vai para o fim.
func (s *Service) WithFacts(r ports.SkillFactReader) *Service { s.facts = r; return s }

// WithCatalog liga a descrição oficial das habilidades.
func (s *Service) WithCatalog(c ports.SkillCatalog) *Service { s.catalog = c; return s }

// WithInterventions liga a investigação feita como reavaliação.
func (s *Service) WithInterventions(i Interventions) *Service { s.itv = i; return s }

// WithStudentAccess liga quem já entra no Didax: sem conta, a atividade nunca
// seria vista, e a investigação ficaria esperando para sempre.
func (s *Service) WithStudentAccess(f func(ctx context.Context, studentIDs []string) (map[string]bool, error)) *Service {
	s.enters = f
	return s
}

// WithAudit liga o histórico da escola.
func (s *Service) WithAudit(a ports.AuditRecorder) *Service { s.audit = a; return s }

// KitDetail é o conjunto para a tela.
type KitDetail struct {
	*investigation.Kit
	Description string
	// PrerequisiteTexts são as descrições dos pré-requisitos, por código.
	PrerequisiteTexts map[string]string
	CanEdit           bool
}

func (s *Service) kitDetail(actor lessonplan.Actor, k *investigation.Kit) *KitDetail {
	d := &KitDetail{Kit: k, Description: s.text(k.SkillCode), PrerequisiteTexts: map[string]string{}, CanEdit: canPrepare(actor) == nil && actor.Owns(k.OwnerID)}
	for _, p := range k.Prerequisites {
		d.PrerequisiteTexts[p] = s.text(p)
	}
	return d
}

func (s *Service) text(code string) string {
	if s.catalog == nil {
		return ""
	}
	_, d, _ := s.catalog.SkillDescription(code)
	return d
}

func canPrepare(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if actor.Role != lessonplan.RoleProfessor {
		return lessonplan.Forbidden("só o professor prepara e inicia a investigação")
	}
	return nil
}

// subjects são as disciplinas do professor; nil para quem vê a escola.
func (s *Service) subjects(ctx context.Context, actor lessonplan.Actor) (map[string]bool, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if access.ScopeFor(actor, access.Intervention, access.View) == access.None {
		return nil, lessonplan.Forbidden("as investigações são dos professores, da coordenação e da direção")
	}
	if actor.Role != lessonplan.RoleProfessor || actor.RoleView() {
		return nil, nil
	}
	list, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	return classroom.TeacherSubjects(list, actor.UserID), nil
}

// Kits lista os conjuntos das disciplinas do ator; skill vazia não filtra.
func (s *Service) Kits(ctx context.Context, actor lessonplan.Actor, skill string) ([]*KitDetail, error) {
	subj, err := s.subjects(ctx, actor)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.ListKits(ctx, actor.TenantID, skilllink.Code(skill))
	if err != nil {
		return nil, err
	}
	out := []*KitDetail{}
	for _, k := range list {
		if subj == nil || subj[classroom.SubjectKey(k.Subject)] {
			out = append(out, s.kitDetail(actor, k))
		}
	}
	return out, nil
}

// Kit devolve um conjunto.
func (s *Service) Kit(ctx context.Context, actor lessonplan.Actor, id string) (*KitDetail, error) {
	k, err := s.kit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return s.kitDetail(actor, k), nil
}

func (s *Service) kit(ctx context.Context, actor lessonplan.Actor, id string) (*investigation.Kit, error) {
	subj, err := s.subjects(ctx, actor)
	if err != nil {
		return nil, err
	}
	k, err := s.repo.FindKit(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if subj != nil && !subj[classroom.SubjectKey(k.Subject)] {
		return nil, lessonplan.NotFound("conjunto de questões não encontrado")
	}
	return k, nil
}

func (s *Service) ownKit(ctx context.Context, actor lessonplan.Actor, id string) (*investigation.Kit, error) {
	if err := canPrepare(actor); err != nil {
		return nil, err
	}
	k, err := s.kit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !actor.Owns(k.OwnerID) {
		return nil, lessonplan.Forbidden("só quem criou o conjunto muda as questões")
	}
	return k, nil
}

// KitInput é o pedido de um conjunto novo.
type KitInput struct{ SkillCode, Subject, Grade string }

// CreateKit abre o conjunto da habilidade, com o que o banco já tem. Se o
// professor já tem um para ela, devolve o dele.
func (s *Service) CreateKit(ctx context.Context, actor lessonplan.Actor, in KitInput) (*KitDetail, error) {
	if err := canPrepare(actor); err != nil {
		return nil, err
	}
	subj, err := s.subjects(ctx, actor)
	if err != nil {
		return nil, err
	}
	codes, err := ports.ValidateSkillCodes(s.catalog, []string{skilllink.Code(in.SkillCode)}, nil, "skill_code")
	if err != nil {
		return nil, err
	}
	if len(codes) == 0 || codes[0] == "" {
		return nil, lessonplan.Invalid("escolha a habilidade", lessonplan.FieldError{Field: "skill_code", Reason: "required"})
	}
	in.Subject, in.Grade = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Grade)
	if in.Subject == "" || (subj != nil && !subj[classroom.SubjectKey(in.Subject)]) {
		return nil, lessonplan.Invalid("escolha uma disciplina que você dá", lessonplan.FieldError{Field: "subject", Reason: "invalid"})
	}
	if in.Grade == "" {
		return nil, lessonplan.Invalid("informe a série", lessonplan.FieldError{Field: "grade", Reason: "required"})
	}
	existing, err := s.repo.ListKits(ctx, actor.TenantID, codes[0])
	if err != nil {
		return nil, err
	}
	for _, k := range existing {
		if k.OwnerID == actor.UserID && classroom.SameSubject(k.Subject, in.Subject) {
			return s.kitDetail(actor, k), nil
		}
	}
	now := s.clock.Now()
	k := &investigation.Kit{ID: s.ids.NewID("kit"), TenantID: actor.TenantID, OwnerID: actor.UserID, OwnerName: actor.Name, SkillCode: codes[0],
		Subject: in.Subject, Grade: in.Grade, Prerequisites: []string{}, Questions: []investigation.KitQuestion{}, Status: investigation.KitDraft,
		CreatedAt: now, UpdatedAt: now}
	if s.links != nil {
		links, err := s.links.ListSkillLinks(ctx, skilllink.StatusApproved)
		if err != nil {
			return nil, err
		}
		for _, l := range skilllink.NewGraph(links).Requires(k.SkillCode) {
			if len(k.Prerequisites) < investigation.MaxPrerequisites {
				k.Prerequisites = append(k.Prerequisites, l.Requires)
			}
		}
	}
	bank, err := s.eligible(ctx, actor, k)
	if err != nil {
		return nil, err
	}
	for _, q := range bank {
		if roomFor(k, q) {
			if err := k.Add(q, now); err != nil {
				return nil, err
			}
		}
	}
	if err := s.repo.SaveKit(ctx, k); err != nil {
		return nil, err
	}
	s.recordKit(ctx, actor, k, "", "Em preparo")
	return s.kitDetail(actor, k), nil
}

// roomFor diz se a questão preenche algo que falta.
func roomFor(k *investigation.Kit, q investigation.Question) bool {
	for _, sl := range k.Slots() {
		if sl.SkillCode == q.SkillCode && (sl.Difficulty == "" || sl.Difficulty == q.Difficulty) {
			return sl.Missing() > 0
		}
	}
	return false
}

// eligible são as questões do banco que servem ao conjunto e não estão nele.
func (s *Service) eligible(ctx context.Context, actor lessonplan.Actor, k *investigation.Kit) ([]investigation.Question, error) {
	list, err := s.bank.List(ctx, actor, questions.ListFilter{})
	if err != nil {
		return nil, err
	}
	out := []investigation.Question{}
	for _, q := range list {
		if !classroom.SameSubject(q.Subject, k.Subject) || slices.ContainsFunc(k.Questions, func(x investigation.KitQuestion) bool { return x.ID == q.ID }) {
			continue
		}
		if c, ok := copyOf(k, q); ok {
			out = append(out, c)
		}
	}
	return out, nil
}

// copyOf copia a questão do banco para o conjunto: múltipla escolha com
// gabarito claro, da habilidade ou de um pré-requisito dela.
func copyOf(k *investigation.Kit, q *question.Question) (investigation.Question, bool) {
	if q.Type != question.TypeMCQ || len(q.Choices) < 3 {
		return investigation.Question{}, false
	}
	answer := correction.ChoiceIndex(q.Answer, q.Choices)
	if answer < 0 {
		return investigation.Question{}, false
	}
	for _, want := range append([]string{k.SkillCode}, k.Prerequisites...) {
		if slices.ContainsFunc(q.SkillCodes, func(c string) bool { return skilllink.Code(c) == want }) {
			return investigation.Question{ID: q.ID, SkillCode: want, Difficulty: q.Difficulty, Prompt: q.Prompt,
				Choices: append([]string{}, q.Choices...), Answer: answer}, true
		}
	}
	return investigation.Question{}, false
}

// Bank lista as questões do banco que ainda podem entrar no conjunto.
func (s *Service) Bank(ctx context.Context, actor lessonplan.Actor, id string) ([]investigation.Question, error) {
	k, err := s.ownKit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return s.eligible(ctx, actor, k)
}

// KitPatch muda as questões do conjunto. Listas nil não mudam nada.
type KitPatch struct {
	Add        []string
	Remove     []string
	Reviewed   []string
	Unreviewed []string
	Edit       *investigation.Question
}

// UpdateKit aplica a mudança.
func (s *Service) UpdateKit(ctx context.Context, actor lessonplan.Actor, id string, p KitPatch) (*KitDetail, error) {
	k, err := s.ownKit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	for _, qid := range p.Add {
		q, err := s.bank.Get(ctx, actor, qid)
		if err != nil {
			return nil, err
		}
		c, ok := copyOf(k, q)
		if !ok {
			return nil, lessonplan.Invalid("só entra múltipla escolha desta habilidade ou de um pré-requisito, com uma alternativa certa",
				lessonplan.FieldError{Field: "add", Reason: "not_eligible"})
		}
		if err := k.Add(c, now); err != nil {
			return nil, err
		}
	}
	for _, qid := range p.Remove {
		if err := k.Remove(qid, now); err != nil {
			return nil, err
		}
	}
	if p.Edit != nil {
		if err := k.Edit(*p.Edit, now); err != nil {
			return nil, err
		}
	}
	for _, qid := range p.Reviewed {
		if err := k.SetReviewed(qid, true, now); err != nil {
			return nil, err
		}
	}
	for _, qid := range p.Unreviewed {
		if err := k.SetReviewed(qid, false, now); err != nil {
			return nil, err
		}
	}
	if err := s.repo.SaveKit(ctx, k); err != nil {
		return nil, err
	}
	return s.kitDetail(actor, k), nil
}

// parallelSlots: no máximo três dificuldades e dois pré-requisitos, todos de uma vez
// para caber no tempo de uma requisição.
const parallelSlots = 5

// GenerateMissing gera com IA o que falta. Tudo entra sem revisão. Se uma parte
// falhar, o que veio fica; só dá erro quando nada veio.
func (s *Service) GenerateMissing(ctx context.Context, actor lessonplan.Actor, id string) (*KitDetail, error) {
	k, err := s.ownKit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if k.Status == investigation.KitReleased {
		return nil, lessonplan.Invalid("reabra o conjunto para mudar as questões", lessonplan.FieldError{Field: "status", Reason: "released"})
	}
	var (
		mu     sync.Mutex
		fresh  []*question.Question
		failed []error
	)
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(parallelSlots)
	asked := 0
	for _, sl := range k.Slots() {
		n := sl.Missing()
		if n == 0 {
			continue
		}
		asked += n
		d := sl.Difficulty
		if d == "" {
			d = question.DifficultyMedium
		}
		theme := s.text(sl.SkillCode)
		if theme == "" {
			theme = sl.SkillCode
		}
		g.Go(func() error {
			got, err := s.bank.Generate(gctx, actor, questions.GenerateInput{Theme: theme, Subject: k.Subject, Grade: k.Grade, Count: n,
				SkillCodes: []string{sl.SkillCode}, Difficulty: d, Difficulties: []question.Difficulty{d},
				Types: []ports.QuestionTypeCount{{Type: question.TypeMCQ, Count: n}}})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed = append(failed, err)
				return nil
			}
			fresh = append(fresh, got...)
			return nil
		})
	}
	_ = g.Wait()
	if asked == 0 {
		return s.kitDetail(actor, k), nil
	}
	if len(fresh) == 0 && len(failed) > 0 {
		return nil, failed[0]
	}
	for _, err := range failed {
		slog.Default().WarnContext(ctx, "investigação: parte das questões não foi gerada", slog.String("error", err.Error()))
	}
	// A geração demora: lê de novo para não desfazer o que mudou nesse tempo.
	if k, err = s.ownKit(ctx, actor, id); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	for _, q := range fresh {
		if c, ok := copyOf(k, q); ok && roomFor(k, c) {
			if err := k.Add(c, now); err != nil {
				return nil, err
			}
		}
	}
	if err := s.repo.SaveKit(ctx, k); err != nil {
		return nil, err
	}
	return s.kitDetail(actor, k), nil
}

// Release libera o conjunto; Reopen o devolve a rascunho.
func (s *Service) Release(ctx context.Context, actor lessonplan.Actor, id string) (*KitDetail, error) {
	return s.turn(ctx, actor, id, func(k *investigation.Kit, now time.Time) error { return k.Release(now) }, "Em preparo", "Liberado")
}

// Reopen volta o conjunto a rascunho.
func (s *Service) Reopen(ctx context.Context, actor lessonplan.Actor, id string) (*KitDetail, error) {
	return s.turn(ctx, actor, id, func(k *investigation.Kit, now time.Time) error { k.Reopen(now); return nil }, "Liberado", "Em preparo")
}

func (s *Service) turn(ctx context.Context, actor lessonplan.Actor, id string, do func(*investigation.Kit, time.Time) error, before, after string) (*KitDetail, error) {
	k, err := s.ownKit(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := do(k, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.SaveKit(ctx, k); err != nil {
		return nil, err
	}
	s.recordKit(ctx, actor, k, before, after)
	return s.kitDetail(actor, k), nil
}

func (s *Service) recordKit(ctx context.Context, actor lessonplan.Actor, k *investigation.Kit, before, after string) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: audit.InvestigationKit, Target: "investigation_kit:" + k.ID, TargetLabel: "Questões de " + k.SkillCode,
		Changes: []audit.Change{{Field: "Situação", Before: before, After: after}}})
}

func isConflict(err error) bool {
	c := lessonplan.CodeOf(err)
	return c == lessonplan.CodeConflict || c == lessonplan.CodeVersionConflict
}
