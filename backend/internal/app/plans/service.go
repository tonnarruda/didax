// Package plans implementa os casos de uso do módulo Plano de Aula. Orquestra
// domínio, repositório, IA e telemetria; as regras estão no domínio.
package plans

import (
	"context"
	"errors"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"log/slog"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// DefaultTrashTTL são os 30 dias de retenção na lixeira — BR-07.
const DefaultTrashTTL = 30 * 24 * time.Hour

// Service reúne os casos de uso do módulo.
type Service struct {
	repo     ports.Repository
	ai       ports.PlanAI
	events   ports.Analytics
	clock    sys.Clock
	ids      sys.IDGen
	trashTTL time.Duration
	log      *slog.Logger
	handoffs ports.HandoffRepository
	terms    TermSource
	calendar ports.CalendarRepository
	schools  SchoolSource
	classes  ports.ClassRepository
	catalog  SkillCatalog
}

// TermSource é o calendário escolar (SPEC-017): nomes e datas dos períodos do
// ano letivo, ou o padrão quando a escola não cadastrou (FR-44).
type TermSource interface {
	ForTenant(ctx context.Context, tenantID string, year int) (*term.Term, error)
}

// SetTerms liga o calendário escolar ao plano anual (FR-44). Sem ele, os
// períodos levam nomes padrão e nenhuma data.
func (s *Service) SetTerms(t TermSource) { s.terms = t }

// Options configura o serviço.
type Options struct {
	// TrashTTL é a retenção na lixeira. Zero usa DefaultTrashTTL.
	TrashTTL time.Duration
	Logger   *slog.Logger
	Handoffs ports.HandoffRepository
}

// New monta o serviço.
func New(
	repo ports.Repository,
	ai ports.PlanAI,
	events ports.Analytics,
	clock sys.Clock,
	ids sys.IDGen,
	opts Options,
) *Service {
	ttl := opts.TrashTTL
	if ttl <= 0 {
		ttl = DefaultTrashTTL
	}
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		repo:     repo,
		ai:       ai,
		events:   events,
		clock:    clock,
		ids:      ids,
		trashTTL: ttl,
		log:      log,
		handoffs: opts.Handoffs,
	}
}

// ------------------------------------------------------------------ criação --

// CreateInput é o payload de criação manual — FR-01.
type CreateInput struct {
	Info    lessonplan.Info
	Content lessonplan.Content
}

// Create grava um plano montado fora da IA. Não tem rota HTTP: todo plano do
// professor nasce da IA (SPEC-024 PL-01); fica para seeds e testes.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*lessonplan.Plan, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Plan, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar planos de aula")
	}

	now := s.clock.Now()
	p, err := lessonplan.NewPlan(s.ids.NewUUID(), actor, lessonplan.OriginManual, in.Info, in.Content, now)
	if err != nil {
		return nil, err
	}

	if err := s.persistNew(ctx, p, lessonplan.ReasonCreated, actor); err != nil {
		return nil, err
	}

	s.track(ctx, ports.EventCreated, actor, p, map[string]any{"origin": string(p.Origin)})
	return p, nil
}

// Generate cria um plano a partir do wizard, via IA — FR-02, FR-04, BR-03.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in lessonplan.WizardInput) (*lessonplan.Plan, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Plan, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar planos de aula")
	}

	wizard := in.Normalize()
	if err := wizard.Validate(); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if wizard.IsAnnual() {
		wizard.PeriodKind, wizard.TermPeriods = s.termPeriods(ctx, actor.TenantID, now.Year(), wizard.PeriodKind, wizard.PeriodNumber)
	}

	// Plano do ano inteiro: a IA recebe as habilidades da série que precisa
	// cobrir (QA IA-PROFESSOR A-11).
	wizard.RequiredSkills = s.yearSkills(wizard)

	// A falha da IA não deixa rastro: nenhum plano é criado (FR-34, TC-N01).
	gen, removed, err := s.generateValid(ctx, wizard)
	if err != nil {
		return nil, err
	}

	info := lessonplan.Info{
		Title:           firstNonEmpty(gen.Title, wizard.SuggestedTitle()),
		Subject:         wizard.Subject,
		Grade:           wizard.Grade,
		ClassIDs:        wizard.ClassIDs,
		DurationMinutes: wizard.DurationMinutes,
	}

	p, err := lessonplan.NewPlan(s.ids.NewUUID(), actor, lessonplan.OriginAI, info, gen.Content, now)
	if err != nil {
		return nil, err
	}
	// Qualidade da IA (F2-10): a mesma funcionalidade do custo.
	feature := usage.FeaturePlanGenerate
	if wizard.IsAnnual() {
		feature = usage.FeaturePlanAnnual
	}
	p.StartAITrack(string(feature), now)
	// O PDF do livro e os períodos do calendário servem só à geração: o
	// arquivo não é guardado (FR-45), e os períodos já estão no plano.
	stored := wizard
	stored.BookFile = nil
	stored.RefFile = nil
	stored.TermPeriods = nil
	stored.RequiredSkills = nil
	p.WizardInput = &stored
	p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, wizard.Theme)

	if err := s.persistNew(ctx, p, lessonplan.ReasonCreated, actor); err != nil {
		return nil, err
	}
	p.BNCCRemoved = removed // depois de gravar: só informa a resposta

	s.track(ctx, ports.EventCreated, actor, p, map[string]any{"origin": string(p.Origin)})
	s.track(ctx, ports.EventGeneratedAI, actor, p, map[string]any{
		"subject":     wizard.Subject,
		"grade":       wizard.Grade,
		"theme":       wizard.Theme,
		"methodology": string(wizard.Methodology),
		"kind":        string(wizard.Kind),
		"base":        string(wizard.Base),
	})
	return p, nil
}

// maxGenerateAttempts limita as chamadas por geração. A saída inválida do
// modelo é intermitente (QA IA-PROFESSOR A-01: etapa vazia, esqueleto de
// "placeholder", campo vazio); uma nova chamada costuma vir boa. Três, como
// na revisão (maxRevisionAttempts). O professor é cobrado
// uma vez só, pela rota; a chamada extra é custo do Didax.
const maxGenerateAttempts = 3

// generateValid chama a IA e devolve uma geração que passou na validação do
// domínio, repetindo uma vez quando a saída vem inválida. Outras falhas
// (indisponibilidade, recusa) voltam na hora.
func (s *Service) generateValid(ctx context.Context, wizard lessonplan.WizardInput) (lessonplan.Generated, []string, error) {
	var last error
	// best guarda o plano anual completo a que só faltou cobrir habilidades
	// da série: se nenhuma tentativa cobrir tudo, o professor recebe o que
	// mais cobriu, em vez de um erro (o plano em si está válido).
	var best *coverageMiss
	for attempt := 1; attempt <= maxGenerateAttempts; attempt++ {
		gen, removed, err := s.generateOnce(ctx, wizard)
		if err == nil {
			return gen, removed, nil
		}
		var miss *coverageMiss
		if errors.As(err, &miss) {
			if best == nil || len(miss.missing) < len(best.missing) {
				best = miss
			}
		} else if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
			return lessonplan.Generated{}, nil, err
		}
		s.log.WarnContext(ctx, "geração da IA recusada", "kind", string(wizard.Kind),
			"attempt", attempt, "reason", aiValidationMessage(err))
		last = err
	}
	if best != nil {
		s.log.WarnContext(ctx, "plano anual entregue sem cobrir todas as habilidades da série",
			"missing", strings.Join(best.missing, ","))
		return best.gen, best.removed, nil
	}
	return lessonplan.Generated{}, nil, last
}

// coverageMiss é o plano anual válido a que faltaram habilidades da série.
type coverageMiss struct {
	gen     lessonplan.Generated
	removed []string
	missing []string
}

func (m *coverageMiss) Error() string {
	return "faltam habilidades da série no plano anual: " + strings.Join(m.missing, ", ")
}

// yearSkills são as habilidades específicas da série (código com o ano, ex.:
// EF06MA..) no componente, para o plano do ano inteiro. Vazio no plano de
// aula, no de um período só, sem catálogo pesquisável ou sem série numérica.
func (s *Service) yearSkills(w lessonplan.WizardInput) []lessonplan.BNCCRef {
	if !w.IsAnnual() || w.IsSinglePeriod() {
		return nil
	}
	search, ok := s.catalog.(ports.BNCCSearcher)
	if !ok {
		return nil
	}
	year := gradeYear(w.Grade)
	if year == "" {
		return nil
	}
	var out []lessonplan.BNCCRef
	for _, sk := range search.SearchSkills("", string(w.SchoolStage), w.Subject, w.Grade, 300) {
		if len(sk.Code) >= 4 && sk.Code[2:4] == year {
			out = append(out, lessonplan.BNCCRef{Code: sk.Code, Description: sk.Description})
		}
	}
	return out
}

// gradeYear devolve o ano com dois dígitos ("6º ano" → "06").
func gradeYear(grade string) string {
	var digits []rune
	for _, r := range grade {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		} else if len(digits) > 0 {
			break
		}
	}
	if len(digits) != 1 {
		return ""
	}
	return "0" + string(digits)
}

// missingYearSkills devolve os códigos obrigatórios que nenhuma unidade cita.
func missingYearSkills(a *lessonplan.Annual, required []lessonplan.BNCCRef) []string {
	have := map[string]bool{}
	for _, sk := range a.Skills() {
		have[strings.ToUpper(sk.Code)] = true
	}
	var out []string
	for _, r := range required {
		if !have[strings.ToUpper(r.Code)] {
			out = append(out, r.Code)
		}
	}
	return out
}

func (s *Service) generateOnce(ctx context.Context, wizard lessonplan.WizardInput) (lessonplan.Generated, []string, error) {
	gen, err := s.ai.Generate(ctx, wizard)
	if err != nil {
		return lessonplan.Generated{}, nil, wrapAIError(err)
	}
	if wizard.IsAnnual() != (gen.Content.Annual != nil) {
		return lessonplan.Generated{}, nil, lessonplan.AIInvalidOutput("a IA devolveu outro tipo de plano", nil)
	}
	if wizard.IsAnnual() {
		alignAnnual(gen.Content.Annual, wizard)
	}
	removed := s.checkBNCC(&gen.Content)
	lessonplan.FitStageDurations(gen.Content.Stages, wizard.DurationMinutes)
	if wizard.IsAnnual() {
		lessonplan.FitAnnualLessons(gen.Content.Annual)
	}
	if err := gen.Validate(); err != nil {
		return lessonplan.Generated{}, nil, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	if wizard.IsAnnual() && len(wizard.RequiredSkills) > 0 {
		if missing := missingYearSkills(gen.Content.Annual, wizard.RequiredSkills); len(missing) > 0 {
			miss := &coverageMiss{gen: gen, removed: removed, missing: missing}
			return lessonplan.Generated{}, nil, lessonplan.AIInvalidOutput(miss.Error(), miss)
		}
	}
	return gen, removed, nil
}

// Duplicate copia um plano existente — FR-03, BR-05.
func (s *Service) Duplicate(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	src, err := s.load(ctx, actor, id, lessonplan.CapDuplicate)
	if err != nil {
		return nil, err
	}
	if src.Status == lessonplan.StatusTrashed {
		return nil, lessonplan.Conflict("plano na lixeira não pode ser duplicado; restaure-o antes")
	}

	dup := src.Duplicate(s.ids.NewUUID(), actor, s.clock.Now())
	if err := s.persistNew(ctx, dup, lessonplan.ReasonDuplicated, actor); err != nil {
		return nil, err
	}

	s.track(ctx, ports.EventCreated, actor, dup, map[string]any{"origin": string(dup.Origin)})
	s.track(ctx, ports.EventDuplicated, actor, dup, map[string]any{"source_plan_id": src.ID})
	return dup, nil
}

// ------------------------------------------------------------------ leitura --

// Get devolve um plano — PM-02.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	return s.load(ctx, actor, id, lessonplan.CapView)
}

// List devolve os planos visíveis ao ator — FR-19 a FR-21.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, q lessonplan.Query) (*lessonplan.Page, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	query := q.Normalize()
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, actor, query)
}

// Onboarding informa se o professor está no primeiro acesso — FR-26.
type Onboarding struct {
	FirstAccess    bool
	OwnedPlanCount int64
}

// Onboarding devolve o estado de primeiro acesso do ator.
func (s *Service) Onboarding(ctx context.Context, actor lessonplan.Actor) (Onboarding, error) {
	if err := actor.Validate(); err != nil {
		return Onboarding{}, err
	}
	if actor.RoleView() {
		return Onboarding{}, nil // não é o primeiro acesso de ninguém
	}
	n, err := s.repo.CountOwned(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return Onboarding{}, err
	}
	return Onboarding{FirstAccess: n == 0, OwnedPlanCount: n}, nil
}

// ------------------------------------------------------------------- edição --

// UpdateInput é o payload de edição — FR-13, FR-18.
type UpdateInput struct {
	ExpectedVersion int
	Patch           lessonplan.Patch
}

// ensureFavoriteOwner restringe o favorito ao dono do plano. O favorito é um
// campo único do plano: quem só via o plano (coordenação, aluno, colega com
// compartilhamento) ligava e desligava a estrela do dono e mudava a ordem dos
// recentes dele (M8, decisão D4). Favorito por usuário fica para depois.
func ensureFavoriteOwner(p *lessonplan.Plan, actor lessonplan.Actor) error {
	if !actor.Owns(p.OwnerID) {
		return lessonplan.Forbidden("só o autor do plano pode favoritá-lo")
	}
	return nil
}

// Update aplica uma alteração parcial — FR-13, FR-14, FR-18.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	if err := p.EnsureMutable(); err != nil {
		return nil, err
	}
	if err := s.checkExpectedVersion(p, in.ExpectedVersion); err != nil {
		return nil, err
	}
	if in.Patch.Favorite != nil {
		if err := ensureFavoriteOwner(p, actor); err != nil {
			return nil, err
		}
	}

	versioned, err := p.Apply(in.Patch, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, versioned, lessonplan.ReasonUpdated, actor); err != nil {
		return nil, err
	}

	if versioned {
		s.track(ctx, ports.EventUpdated, actor, p, map[string]any{"version": p.Version})
		s.track(ctx, ports.EventSaved, actor, p, map[string]any{"version": p.Version})
	}
	return p, nil
}

// SetFavorite marca ou desmarca o plano como favorito — FR-22.
//
// Não gera versão: é preferência do usuário, não alteração do documento.
func (s *Service) SetFavorite(ctx context.Context, actor lessonplan.Actor, id string, favorite bool) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	if err := ensureFavoriteOwner(p, actor); err != nil {
		return nil, err
	}
	p.SetFavorite(favorite, s.clock.Now())
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	return p, nil
}

// ---------------------------------------------------------- ciclo de vida ----

// Publish publica o plano — ST-02. Preferir Approve para o fluxo coordenador.
func (s *Service) Publish(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapPublish)
	if err != nil {
		return nil, err
	}
	if err := p.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	// Publicar gera snapshot: o histórico deve registrar o que foi publicado.
	if err := s.persistChange(ctx, p, true, lessonplan.ReasonPublished, actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventSaved, actor, p, map[string]any{"status": string(p.Status)})
	return p, nil
}

// ReviewInput é o comentário e o prazo da revisão pedagógica.
type ReviewInput struct {
	Comment string
	DueAt   *time.Time
}

// Approve publica o plano após revisão do coordenador (rascunho → publicado).
func (s *Service) Approve(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	return s.ApproveWithReview(ctx, actor, id, ReviewInput{})
}

// ApproveWithReview publica o plano e grava o comentário pedagógico opcional.
func (s *Service) ApproveWithReview(ctx context.Context, actor lessonplan.Actor, id string, in ReviewInput) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapApprove)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if err := p.RecordReview(in.Comment, in.DueAt, actor.UserID, now); err != nil {
		return nil, err
	}
	if err := p.Publish(now); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, true, lessonplan.ReasonApproved, actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventSaved, actor, p, map[string]any{
		"status":  string(p.Status),
		"action":  "approved",
		"by_role": string(actor.Role),
	})
	return p, nil
}

// ReturnForRevision devolve o rascunho ao professor com comentário obrigatório.
func (s *Service) ReturnForRevision(ctx context.Context, actor lessonplan.Actor, id string, in ReviewInput) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapApprove)
	if err != nil {
		return nil, err
	}
	if err := p.ReturnForRevision(in.Comment, in.DueAt, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventSaved, actor, p, map[string]any{
		"status":  string(p.Status),
		"action":  "returned",
		"by_role": string(actor.Role),
	})
	return p, nil
}

// SubmitForReview coloca o rascunho na fila de aprovação do coordenador.
func (s *Service) SubmitForReview(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return nil, err
	}
	if err := p.SubmitForReview(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventSaved, actor, p, map[string]any{
		"status":  string(p.Status),
		"action":  "submitted_for_review",
		"by_role": string(actor.Role),
	})
	return p, nil
}

// Archive arquiva o plano — FR-23, BR-06.
func (s *Service) Archive(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapArchive)
	if err != nil {
		return nil, err
	}
	if err := p.Archive(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	return p, nil
}

// Unarchive desarquiva o plano — FR-23.
func (s *Service) Unarchive(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapArchive)
	if err != nil {
		return nil, err
	}
	if err := p.Unarchive(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	return p, nil
}

// Trash envia o plano para a lixeira — FR-24, BR-07, PM-05.
func (s *Service) Trash(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapDelete)
	if err != nil {
		return nil, err
	}
	if err := p.Trash(s.clock.Now(), s.trashTTL); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventDeleted, actor, p, map[string]any{
		"soft":        true,
		"purge_after": p.PurgeAfter,
	})
	return p, nil
}

// Restore devolve o plano da lixeira — FR-24, PM-05.
func (s *Service) Restore(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapDelete)
	if err != nil {
		return nil, err
	}
	if err := p.Restore(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.persistChange(ctx, p, false, "", actor); err != nil {
		return nil, err
	}
	s.track(ctx, ports.EventRestored, actor, p, map[string]any{"status": string(p.Status)})
	return p, nil
}

// Purge apaga o plano e todo o seu histórico, em definitivo — FR-37.
//
// Só funciona sobre plano que já está na lixeira: apagar conteúdo de forma
// irreversível exige dois passos deliberados. Exclusivo do dono e do
// administrador (PM-05).
//
// Diferente da exclusão para a lixeira, esta apaga também as versões (BR-04a).
func (s *Service) Purge(ctx context.Context, actor lessonplan.Actor, id string) error {
	p, err := s.load(ctx, actor, id, lessonplan.CapDelete)
	if err != nil {
		return err
	}
	if err := p.EnsurePurgeable(); err != nil {
		return err
	}
	if err := s.purge(ctx, p, actor.UserID, "manual"); err != nil {
		return err
	}
	return nil
}

// EmptyTrash apaga em definitivo tudo o que está na lixeira do ator — FR-37.
//
// Devolve quantos planos foram removidos.
func (s *Service) EmptyTrash(ctx context.Context, actor lessonplan.Actor) (int, error) {
	if err := actor.Validate(); err != nil {
		return 0, err
	}
	// O papel de professor vê a lixeira de todos: esvaziar apagaria de vez, de
	// uma só vez, os planos da escola inteira.
	if actor.RoleView() {
		return 0, lessonplan.Forbidden("esta lixeira tem os planos de todos os professores: exclua um por um")
	}

	// Percorre a lixeira em páginas: esvaziar sempre lê a primeira página, e cada
	// purga a encurta, então o laço termina quando não sobra nada visível.
	purged := 0
	for {
		page, err := s.repo.List(ctx, actor, lessonplan.Query{
			Statuses: []lessonplan.Status{lessonplan.StatusTrashed},
			Limit:    lessonplan.MaxLimit,
		}.Normalize())
		if err != nil {
			return purged, err
		}
		if len(page.Items) == 0 {
			return purged, nil
		}

		progressed := false
		for _, p := range page.Items {
			// Só apaga o que este ator poderia apagar individualmente: esvaziar a
			// lixeira não pode virar um atalho para contornar PM-05.
			if !p.Can(actor, lessonplan.CapDelete) {
				continue
			}
			if err := s.purge(ctx, p, actor.UserID, "empty_trash"); err != nil {
				return purged, err
			}
			purged++
			progressed = true
		}
		// Sem progresso, a página é toda de planos que o ator não pode apagar —
		// insistir seria laço infinito.
		if !progressed {
			return purged, nil
		}
	}
}

// PurgeTrash apaga os planos cujo prazo de retenção na lixeira expirou —
// FR-25, BR-07.
//
// Exposto como método para que o teste controle o relógio em vez de esperar 30
// dias (plan.md D10).
func (s *Service) PurgeTrash(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	now := s.clock.Now()
	due, err := s.repo.FindPurgeable(ctx, now, limit)
	if err != nil {
		return 0, err
	}

	purged := 0
	for _, p := range due {
		if err := s.purge(ctx, p, "system", "trash_ttl_expired"); err != nil {
			s.log.ErrorContext(ctx, "falha ao purgar plano da lixeira",
				slog.String("plan_id", p.ID), slog.String("error", err.Error()))
			continue
		}
		purged++
	}
	return purged, nil
}

// purge remove o histórico e depois o plano.
//
// A ordem importa e é o inverso da escrita (plan.md D3): sem transação, apagar o
// histórico primeiro faz uma nova tentativa convergir para a exclusão completa.
// Se fosse o contrário e a segunda escrita falhasse, sobrariam versões órfãs —
// dados que o professor pediu para apagar e que ninguém mais consegue alcançar
// pela API para tentar de novo.
func (s *Service) purge(ctx context.Context, p *lessonplan.Plan, actorID, reason string) error {
	versions, err := s.repo.DeleteVersions(ctx, p.TenantID, p.ID)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, p.TenantID, p.ID); err != nil {
		return err
	}

	s.events.Track(ctx, ports.Event{
		Name:     ports.EventDeleted,
		ActorID:  actorID,
		TenantID: p.TenantID,
		PlanID:   p.ID,
		Props: map[string]any{
			"soft":             false,
			"reason":           reason,
			"versions_deleted": versions,
		},
	})
	return nil
}

// --------------------------------------------------------------- interno -----

// load busca o plano e autoriza a capacidade, traduzindo falta de visibilidade
// em not_found (PM-06).
func (s *Service) load(ctx context.Context, actor lessonplan.Actor, id string, cap lessonplan.Capability) (*lessonplan.Plan, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, lessonplan.NotFound("plano não encontrado")
	}
	p, err := s.repo.FindByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if err := p.Authorize(actor, cap); err != nil {
		return nil, err
	}
	return p, nil
}

// checkExpectedVersion aplica FR-18 na versão que o cliente enxergava.
func (s *Service) checkExpectedVersion(p *lessonplan.Plan, expected int) error {
	if expected <= 0 {
		return lessonplan.Invalid("expected_version é obrigatório",
			lessonplan.FieldError{Field: "expected_version", Reason: "required"})
	}
	if expected != p.Version {
		return lessonplan.VersionConflict(expected, p.Version)
	}
	return nil
}

// persistNew grava um plano recém-criado e o seu primeiro snapshot.
func (s *Service) persistNew(ctx context.Context, p *lessonplan.Plan, reason string, actor lessonplan.Actor) error {
	p.Version = 1
	p.Revision = 1
	if err := s.repo.Insert(ctx, p); err != nil {
		return err
	}
	s.writeSnapshot(ctx, p, reason, actor)
	return nil
}

// persistChange grava a alteração sob lock otimista e, se ela for versionável,
// o snapshot correspondente.
//
// A ordem é plano primeiro, snapshot depois — ver plan.md D3.
func (s *Service) persistChange(
	ctx context.Context,
	p *lessonplan.Plan,
	versioned bool,
	reason string,
	actor lessonplan.Actor,
) error {
	expectedRevision := p.Revision
	p.Revision++
	if versioned {
		p.Version++
	}

	if err := s.repo.Update(ctx, p, expectedRevision); err != nil {
		// Devolve o plano ao estado pré-tentativa para não deixar o chamador com
		// contadores que não foram persistidos.
		p.Revision = expectedRevision
		if versioned {
			p.Version--
		}
		return err
	}
	if versioned {
		s.writeSnapshot(ctx, p, reason, actor)
	}
	return nil
}

// writeSnapshot grava o snapshot da versão atual do plano.
//
// Não propaga erro: nesse ponto o plano já está persistido, e falhar a operação
// faria o cliente acreditar que a edição não valeu. Uma lacuna no histórico é
// registrada em log e reparável; ver plan.md D3.
func (s *Service) writeSnapshot(ctx context.Context, p *lessonplan.Plan, reason string, actor lessonplan.Actor) {
	v := lessonplan.NewVersion(s.ids.NewID("lpv"), p, p.Version, reason, actor, s.clock.Now())

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		err := s.repo.InsertVersion(ctx, v)
		if err == nil || errors.Is(err, ports.ErrVersionExists) {
			return
		}
		lastErr = err
	}
	s.log.ErrorContext(ctx, "lacuna no histórico: falha ao gravar snapshot de versão",
		slog.String("plan_id", p.ID),
		slog.Int("version", p.Version),
		slog.String("error", lastErr.Error()))
}

// track envia um evento analítico, sem nunca falhar a operação (FR-36).
func (s *Service) track(ctx context.Context, name string, actor lessonplan.Actor, p *lessonplan.Plan, props map[string]any) {
	s.events.Track(ctx, ports.Event{
		Name:     name,
		ActorID:  actor.UserID,
		TenantID: actor.TenantID,
		PlanID:   p.ID,
		Props:    props,
	})
}

// wrapAIError normaliza falhas do adaptador de IA em erro de domínio (FR-34).
func wrapAIError(err error) error {
	var domainErr *lessonplan.Error
	if errors.As(err, &domainErr) {
		return domainErr
	}
	return lessonplan.AIUnavailable(err)
}

// aiValidationMessage extrai uma mensagem legível da validação da geração.
func aiValidationMessage(err error) string {
	var domainErr *lessonplan.Error
	if errors.As(err, &domainErr) {
		if len(domainErr.Fields) > 0 {
			f := domainErr.Fields[0]
			return f.Field + " (" + f.Reason + ")"
		}
		return domainErr.Message
	}
	return err.Error()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// termPeriods resolve a divisão do plano e devolve os períodos que ele
// cobre: todos, no plano do ano; só o n-ésimo, no plano de um período.
//
// Sem divisão escolhida (plano do ano), vale a do calendário da escola, e
// bimestre se o calendário não tiver uma divisão conhecida. Os nomes e as
// datas vêm do calendário quando ele bate com a divisão (4 bimestres ou 3
// trimestres). Semestre não existe no calendário: sai dele, juntando metade
// dos períodos (ver semesters). Se nada bater, ou sem calendário, o plano usa
// nomes padrão sem datas: melhor que forçar datas de bimestre num plano por
// trimestre.
func (s *Service) termPeriods(ctx context.Context, tenantID string, year int, kind lessonplan.PeriodKind, number int) (lessonplan.PeriodKind, []lessonplan.AnnualPeriod) {
	var cal []term.Period
	if s.terms != nil {
		t, err := s.terms.ForTenant(ctx, tenantID, year)
		if err != nil && s.log != nil {
			s.log.WarnContext(ctx, "plano anual: calendário escolar indisponível", slog.String("error", err.Error()))
		}
		if err == nil && t != nil {
			cal = t.Periods
		}
	}
	if kind == "" {
		kind = lessonplan.PeriodBimester
		if k, ok := lessonplan.PeriodKindForCount(len(cal)); ok {
			kind = k
		}
	}

	all := make([]lessonplan.AnnualPeriod, kind.Count())
	for i := range all {
		all[i].Name = lessonplan.DefaultPeriodName(kind, i+1)
	}
	switch {
	case len(cal) == kind.Count():
		for i, p := range cal {
			all[i] = lessonplan.AnnualPeriod{Name: p.Name, Start: p.Start, End: p.End}
		}
	case kind == lessonplan.PeriodSemester:
		for i, r := range semesters(cal) {
			all[i].Start, all[i].End = r[0], r[1]
		}
	}
	if number > 0 {
		return kind, all[number-1 : number]
	}
	return kind, all
}

// semesters deriva os dois semestres do calendário da escola. Com número par
// de períodos, cada semestre junta uma metade (1º e 2º bimestres; 3º e 4º),
// respeitando as bordas da escola. Com número ímpar (trimestres), o ano letivo
// é partido ao meio pelas datas. Calendário vazio ou com datas inválidas não
// dá semestre: devolve nil e o plano fica sem datas.
func semesters(cal []term.Period) [][2]string {
	if len(cal) == 0 {
		return nil
	}
	first, last := cal[0], cal[len(cal)-1]
	if len(cal)%2 == 0 {
		half := len(cal) / 2
		return [][2]string{{first.Start, cal[half-1].End}, {cal[half].Start, last.End}}
	}
	const layout = "2006-01-02"
	start, err1 := time.Parse(layout, first.Start)
	end, err2 := time.Parse(layout, last.End)
	if err1 != nil || err2 != nil || end.Before(start) {
		return nil
	}
	days := int(end.Sub(start).Hours() / 24)
	mid := start.AddDate(0, 0, days/2)
	return [][2]string{
		{first.Start, mid.Format(layout)},
		{mid.AddDate(0, 0, 1).Format(layout), last.End},
	}
}

// alignAnnual impõe ao plano gerado o que o professor escolheu e o que vem
// do calendário: tipo de período, alcance, aulas por semana, nomes e datas.
// A IA propõe o conteúdo; a estrutura do ano não é decisão dela.
func alignAnnual(a *lessonplan.Annual, w lessonplan.WizardInput) {
	a.PeriodKind = w.PeriodKind
	a.PeriodNumber = w.PeriodNumber
	a.LessonsPerWeek = w.LessonsPerWeek
	if len(a.Periods) > len(w.TermPeriods) && len(w.TermPeriods) > 0 {
		a.Periods = a.Periods[:len(w.TermPeriods)]
	}
	for i := range a.Periods {
		if i < len(w.TermPeriods) {
			a.Periods[i].Name = w.TermPeriods[i].Name
			a.Periods[i].Start = w.TermPeriods[i].Start
			a.Periods[i].End = w.TermPeriods[i].End
		}
	}
}

// Clarify devolve as perguntas que a IA faria antes de gerar o plano (P2.1).
// Não cria nada; só o professor pode pedir.
func (s *Service) Clarify(ctx context.Context, actor lessonplan.Actor, in lessonplan.WizardInput) (lessonplan.ClarifyOutput, error) {
	if err := actor.Validate(); err != nil {
		return lessonplan.ClarifyOutput{}, err
	}
	if !access.Allows(actor, access.Plan, access.Manage) {
		return lessonplan.ClarifyOutput{}, lessonplan.Forbidden("apenas professores geram planos")
	}
	wizard := in.Normalize()
	if err := wizard.Validate(); err != nil {
		return lessonplan.ClarifyOutput{}, err
	}
	if wizard.IsAnnual() {
		return lessonplan.ClarifyOutput{Questions: []lessonplan.ClarifyQuestion{}}, nil
	}
	out, err := s.ai.Clarify(ctx, wizard)
	if err != nil {
		return lessonplan.ClarifyOutput{}, wrapAIError(err)
	}
	return out.Clean(), nil
}
