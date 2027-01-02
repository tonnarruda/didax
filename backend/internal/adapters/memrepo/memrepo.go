// Package memrepo é um ports.Repository em memória.
//
// Serve a dois propósitos: é o repositório dos testes de caso de uso e de
// contrato, e permite subir a API sem MongoDB para desenvolvimento local
// (MONGO_URI vazia). Os dados são perdidos ao encerrar o processo.
package memrepo

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/fx"
	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Repo é o repositório em memória. Seguro para uso concorrente.
type Repo struct {
	// Letramento (SPEC-023), criado na primeira chamada.
	litOnce  sync.Once
	litStore *literacyStore
	fluOnce  sync.Once
	fluStore *fluencyStore
	mu       sync.RWMutex
	// schoolAudit é o histórico de alterações da escola (F0-06).
	schoolAuditMu sync.Mutex
	schoolAudit   []audit.Entry
	// idem guarda as requisições de IA idempotentes, com trava própria.
	idemMu   sync.Mutex
	idem     map[string]*idemEntry
	plans    map[string]*lessonplan.Plan    // chave: tenantID + "/" + planID
	versions map[string]*lessonplan.Version // chave: planID + ":" + número
	classes  map[string]*classroom.Class    // chave: tenantID + "/" + classID
	// Cadastro do aluno e matrícula (SPEC-025), criados na primeira gravação.
	students          map[string]*student.Student    // chave: tenantID + "/" + studentID
	enrollments       map[string]*student.Enrollment // chave: tenantID + "/" + enrollmentID
	settings          map[string]*domainsettings.Settings
	avatars           map[string]*domainsettings.Avatar
	terms             map[string]*term.Term
	closures          map[string]*gradebook.Closure
	results           []gradebook.StudentResult
	events            map[string]*calevent.Event
	attendance        map[string]*attendance.AttendanceSession
	questions         map[string]*question.Question
	assessments       map[string]*assessment.Assessment
	materials         map[string]*material.Material
	submissions       map[string]*correction.Submission
	observations      map[string]*observation.Observation
	interventions     map[string]*intervention.Intervention
	snoozes           map[string]nextstep.Snooze
	kits              map[string]*investigation.Kit
	investigations    map[string]*investigation.Investigation
	suggestions       map[string]*intervention.Suggestion
	skillLinks        map[string]*skilllink.Link
	quizzes           *quizMem
	live              *liveMem
	scans             *scanMem
	users             map[string]*identity.User
	usersByID         map[string]*identity.User
	usersByUsername   map[string]*identity.User
	invites           map[string]identity.Invite
	schools           map[string]*school.School
	operators         map[string]*operator.Operator
	fxRates           []fx.Rate
	records           map[string]map[string]memRecord
	recordSeq         int
	aiRoutes          []airoute.Table
	modelPrices       []modelprice.Price
	audit             []operator.AuditEntry
	aiUsage           map[aiUsageKey]aiUsageCount
	aiCallLog         []ports.AICall
	refresh           map[string]ports.RefreshSession
	refreshFamily     map[string][]string
	accessDeny        map[string]time.Time
	userCutoff        map[string]time.Time
	aiThreads         map[string]*aichat.Thread
	handoffs          map[string]*lessonplan.Handoff
	notificationReads map[string]bool
	notifications     map[string]*notification.Notification
	guardianLinks     map[string]*guardian.Link
	// fairUseMicroUSD é o limite do alerta de uso justo (SPEC-022 UJ-02).
	fairUseMicroUSD int64
	// Propostas comerciais do backoffice (preenchidas sob demanda).
	proposals   map[string]proposal.Proposal
	proposalSeq int
	priceTable  *proposal.PriceTable
	// Contratos e cobranças (SPEC-024), preenchidos sob demanda.
	contracts []contract.Contract
	charges   map[string]contract.Charge
	ledger    []contract.Entry
	topups    []ports.AnthropicTopup
	// Pacotes de correções do Letramento.
	packs    map[string]correctionpack.Pack // chave: ID do pacote
	packUses map[string]correctionpack.Use  // chave: tenant|chave
	// weekly: ações de IA por pessoa e semana (tenant|usuário|semana).
	weekly         map[string]int
	aiBudgets      map[string]ports.AIBudget
	aiBudgetMonths map[string]ports.AIBudgetMonth
}

// New cria um repositório vazio.
func New() *Repo {
	return &Repo{
		plans:             map[string]*lessonplan.Plan{},
		versions:          map[string]*lessonplan.Version{},
		classes:           map[string]*classroom.Class{},
		settings:          map[string]*domainsettings.Settings{},
		avatars:           map[string]*domainsettings.Avatar{},
		terms:             map[string]*term.Term{},
		closures:          map[string]*gradebook.Closure{},
		events:            map[string]*calevent.Event{},
		attendance:        map[string]*attendance.AttendanceSession{},
		questions:         map[string]*question.Question{},
		assessments:       map[string]*assessment.Assessment{},
		materials:         map[string]*material.Material{},
		submissions:       map[string]*correction.Submission{},
		observations:      map[string]*observation.Observation{},
		interventions:     map[string]*intervention.Intervention{},
		snoozes:           map[string]nextstep.Snooze{},
		kits:              map[string]*investigation.Kit{},
		investigations:    map[string]*investigation.Investigation{},
		suggestions:       map[string]*intervention.Suggestion{},
		skillLinks:        map[string]*skilllink.Link{},
		quizzes:           newQuizMem(),
		live:              newLiveMem(),
		scans:             newScanMem(),
		users:             map[string]*identity.User{},
		usersByID:         map[string]*identity.User{},
		usersByUsername:   map[string]*identity.User{},
		invites:           map[string]identity.Invite{},
		schools:           map[string]*school.School{},
		operators:         map[string]*operator.Operator{},
		aiUsage:           map[aiUsageKey]aiUsageCount{},
		packs:             map[string]correctionpack.Pack{},
		packUses:          map[string]correctionpack.Use{},
		refresh:           map[string]ports.RefreshSession{},
		refreshFamily:     map[string][]string{},
		accessDeny:        map[string]time.Time{},
		aiThreads:         map[string]*aichat.Thread{},
		handoffs:          map[string]*lessonplan.Handoff{},
		notificationReads: map[string]bool{},
		notifications:     map[string]*notification.Notification{},
		guardianLinks:     map[string]*guardian.Link{},
	}
}

func planKey(tenantID, id string) string     { return tenantID + "/" + id }
func versionKey(planID string, n int) string { return planID + ":" + itoa(n) }

// Insert grava um plano novo.
func (r *Repo) Insert(_ context.Context, p *lessonplan.Plan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(p.TenantID, p.ID)
	if _, exists := r.plans[key]; exists {
		return lessonplan.Conflict("plano já existe")
	}
	r.plans[key] = clonePlan(p)
	return nil
}

// Update grava sob lock otimista na revisão — FR-18.
func (r *Repo) Update(_ context.Context, p *lessonplan.Plan, expectedRevision int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(p.TenantID, p.ID)
	cur, ok := r.plans[key]
	if !ok {
		return lessonplan.NotFound("plano não encontrado")
	}
	if cur.Revision != expectedRevision {
		return lessonplan.VersionConflict(expectedRevision, cur.Revision)
	}
	r.plans[key] = clonePlan(p)
	return nil
}

// FindByID devolve o plano do tenant.
func (r *Repo) FindByID(_ context.Context, tenantID, id string) (*lessonplan.Plan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.plans[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("plano não encontrado")
	}
	return clonePlan(p), nil
}

// Delete apaga o documento do plano.
func (r *Repo) Delete(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(tenantID, id)
	if _, ok := r.plans[key]; !ok {
		return lessonplan.NotFound("plano não encontrado")
	}
	delete(r.plans, key)
	return nil
}

// CountOwned conta os planos do professor, lixeira incluída — FR-26.
func (r *Repo) CountOwned(_ context.Context, tenantID, ownerID string) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var n int64
	for _, p := range r.plans {
		if p.TenantID == tenantID && p.OwnerID == ownerID {
			n++
		}
	}
	return n, nil
}

// FindPurgeable devolve os planos com prazo de lixeira expirado — FR-25.
func (r *Repo) FindPurgeable(_ context.Context, now time.Time, limit int) ([]*lessonplan.Plan, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*lessonplan.Plan
	for _, p := range r.plans {
		if p.PurgeDue(now) {
			out = append(out, clonePlan(p))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// List aplica visibilidade e filtros — FR-19 a FR-21.
func (r *Repo) List(_ context.Context, actor lessonplan.Actor, q lessonplan.Query) (*lessonplan.Page, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []*lessonplan.Plan
	for _, p := range r.plans {
		if !p.Can(actor, lessonplan.CapView) {
			continue
		}
		if !matchesQuery(p, actor, q) {
			continue
		}
		matched = append(matched, clonePlan(p))
	}

	// Ordenação total: updated_at desc, ID desc como desempate, para que o
	// cursor nunca perca nem repita item.
	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].UpdatedAt.Equal(matched[j].UpdatedAt) {
			return matched[i].UpdatedAt.After(matched[j].UpdatedAt)
		}
		return matched[i].ID > matched[j].ID
	})

	total := int64(len(matched))

	if q.Cursor != nil {
		cut := 0
		for i, p := range matched {
			if afterCursor(p, *q.Cursor) {
				cut = i
				break
			}
			cut = i + 1
		}
		matched = matched[cut:]
	}

	page := &lessonplan.Page{Total: total}
	if len(matched) > q.Limit {
		last := matched[q.Limit-1]
		page.NextCursor = lessonplan.Cursor{UpdatedAt: last.UpdatedAt, ID: last.ID}.Encode()
		matched = matched[:q.Limit]
	}
	page.Items = matched
	return page, nil
}

// afterCursor informa se o plano vem depois da posição do cursor na ordenação.
func afterCursor(p *lessonplan.Plan, c lessonplan.Cursor) bool {
	if p.UpdatedAt.Before(c.UpdatedAt) {
		return true
	}
	if p.UpdatedAt.Equal(c.UpdatedAt) {
		return p.ID < c.ID
	}
	return false
}

func matchesQuery(p *lessonplan.Plan, actor lessonplan.Actor, q lessonplan.Query) bool {
	if len(q.Statuses) > 0 && !containsStatus(q.Statuses, p.Status) {
		return false
	}
	if q.Subject != "" && !strings.EqualFold(p.Info.Subject, q.Subject) {
		return false
	}
	if q.Grade != "" && !strings.EqualFold(p.Info.Grade, q.Grade) {
		return false
	}
	if q.ClassID != "" && !containsString(p.Info.ClassIDs, q.ClassID) {
		return false
	}
	if q.Year != 0 && p.Year != q.Year {
		return false
	}
	if q.Origin != "" && p.Origin != q.Origin {
		return false
	}
	if q.Kind != "" && p.Kind.OrLesson() != q.Kind {
		return false
	}
	if q.FavoriteOnly && !p.Favorite {
		return false
	}
	if q.AwaitingReview && !p.AwaitingReview {
		return false
	}
	if q.Returned && (p.OwnerID != actor.UserID || p.AwaitingReview || p.ReviewComment == "") {
		return false
	}
	if q.SharedOnly {
		// "Compartilhados comigo": visível por compartilhamento, não por posse.
		if p.OwnerID == actor.UserID || p.ShareAccessFor(actor) == "" {
			return false
		}
	}
	for _, tok := range q.SearchTokens() {
		if !containsString(p.SearchTerms, tok) {
			return false
		}
	}
	return true
}

// DeleteVersions apaga o histórico de um plano — FR-37.
func (r *Repo) DeleteVersions(_ context.Context, tenantID, planID string) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var n int64
	for key, v := range r.versions {
		if v.PlanID == planID && v.TenantID == tenantID {
			delete(r.versions, key)
			n++
		}
	}
	return n, nil
}

// ---------------------------------------------------------------- versões ----

// InsertVersion grava um snapshot. Idempotente por (plano, número).
func (r *Repo) InsertVersion(_ context.Context, v *lessonplan.Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := versionKey(v.PlanID, v.Number)
	if _, exists := r.versions[key]; exists {
		return ports.ErrVersionExists
	}
	r.versions[key] = cloneVersion(v)
	return nil
}

// ListVersions devolve o histórico, do mais recente para o mais antigo.
func (r *Repo) ListVersions(_ context.Context, tenantID, planID string) ([]*lessonplan.Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*lessonplan.Version
	for _, v := range r.versions {
		if v.PlanID == planID && v.TenantID == tenantID {
			out = append(out, cloneVersion(v))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number > out[j].Number })
	return out, nil
}

// FindVersion devolve um snapshot por número.
func (r *Repo) FindVersion(_ context.Context, tenantID, planID string, number int) (*lessonplan.Version, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.versions[versionKey(planID, number)]
	if !ok || v.TenantID != tenantID {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	return cloneVersion(v), nil
}

// ----------------------------------------------------------------- interno ---

// clonePlan copia o plano para que o chamador não mute o estado guardado — o
// repositório real devolve documentos desserializados, e o de memória precisa se
// comportar igual.
func clonePlan(p *lessonplan.Plan) *lessonplan.Plan {
	out := *p
	out.Info = p.Info.Clone()
	out.Content = p.Content.Clone()
	out.SearchTerms = append([]string(nil), p.SearchTerms...)
	if p.Shares != nil {
		out.Shares = append([]lessonplan.Share(nil), p.Shares...)
	}
	if p.WizardInput != nil {
		w := *p.WizardInput
		w.Skills = append([]lessonplan.BNCCRef(nil), p.WizardInput.Skills...)
		w.Attachments = append([]lessonplan.Attachment(nil), p.WizardInput.Attachments...)
		out.WizardInput = &w
	}
	out.BNCCRemoved = nil // transitório, como no Mongo
	out.AITrack = p.AITrack.Clone()
	if p.Adaptation != nil {
		a := *p.Adaptation
		out.Adaptation = &a
	}
	if p.Sequence != nil {
		seq := *p.Sequence
		out.Sequence = &seq
	}
	out.PublishedAt = copyTime(p.PublishedAt)
	out.ArchivedAt = copyTime(p.ArchivedAt)
	out.TrashedAt = copyTime(p.TrashedAt)
	out.PurgeAfter = copyTime(p.PurgeAfter)
	out.ReviewDueAt = copyTime(p.ReviewDueAt)
	return &out
}

func cloneVersion(v *lessonplan.Version) *lessonplan.Version {
	out := *v
	out.Info = v.Info.Clone()
	out.Content = v.Content.Clone()
	return &out
}

func copyTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func containsStatus(in []lessonplan.Status, s lessonplan.Status) bool {
	for _, v := range in {
		if v == s {
			return true
		}
	}
	return false
}

func containsString(in []string, s string) bool {
	for _, v := range in {
		if v == s {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
