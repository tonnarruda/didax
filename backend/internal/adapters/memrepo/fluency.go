package memrepo

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

type fluencyStore struct {
	mu         sync.RWMutex
	texts      map[string]*fluency.Text
	versions   map[string]*fluency.TextVersion
	sessions   map[string]*fluency.Session
	byIdem     map[string]string
	audit      []fluency.AuditLog
	thresholds map[string][]*fluency.ThresholdVersion
}

func (r *Repo) flu() *fluencyStore {
	r.fluOnce.Do(func() {
		r.fluStore = &fluencyStore{
			texts: map[string]*fluency.Text{}, versions: map[string]*fluency.TextVersion{},
			sessions: map[string]*fluency.Session{}, byIdem: map[string]string{},
			thresholds: map[string][]*fluency.ThresholdVersion{},
		}
	})
	return r.fluStore
}

func fluKey(tenant, id string) string { return tenant + "/" + id }

func (r *Repo) InsertText(_ context.Context, t *fluency.Text) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fluKey(t.TenantID, t.ID)
	if _, ok := s.texts[k]; ok {
		return lessonplan.Conflict("texto já existe")
	}
	cp := *t
	s.texts[k] = &cp
	return nil
}

func (r *Repo) UpdateText(_ context.Context, t *fluency.Text) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fluKey(t.TenantID, t.ID)
	if _, ok := s.texts[k]; !ok {
		return lessonplan.NotFound("texto não encontrado")
	}
	cp := *t
	s.texts[k] = &cp
	return nil
}

func (r *Repo) FindText(_ context.Context, tenantID, id string) (*fluency.Text, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.texts[fluKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("texto não encontrado")
	}
	cp := *t
	return &cp, nil
}

func (r *Repo) ListTexts(_ context.Context, tenantID string, grade int) ([]*fluency.Text, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*fluency.Text
	for _, t := range s.texts {
		if t.TenantID == tenantID && (grade == 0 || t.Grade == grade) {
			cp := *t
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *Repo) InsertTextVersion(_ context.Context, v *fluency.TextVersion) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fluKey(v.TenantID, v.TextVersionID)
	if _, ok := s.versions[k]; ok {
		return lessonplan.Conflict("text_version_id já existe")
	}
	cp := *v
	s.versions[k] = &cp
	return nil
}

func (r *Repo) FindTextVersion(_ context.Context, tenantID, versionID string) (*fluency.TextVersion, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.versions[fluKey(tenantID, versionID)]
	if !ok {
		return nil, lessonplan.NotFound("versão de texto não encontrada")
	}
	cp := *v
	return &cp, nil
}

func (r *Repo) InsertFluencySession(_ context.Context, sess *fluency.Session) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fluKey(sess.TenantID, sess.ID)
	if _, ok := s.sessions[k]; ok {
		return lessonplan.Conflict("sessão já existe")
	}
	idem := fluKey(sess.TenantID, sess.IdempotencyKey)
	if _, ok := s.byIdem[idem]; ok {
		return lessonplan.Conflict("idempotency_key já usada")
	}
	s.sessions[k] = cloneFluencySession(sess)
	s.byIdem[idem] = sess.ID
	return nil
}

func (r *Repo) UpdateFluencySession(_ context.Context, sess *fluency.Session) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	k := fluKey(sess.TenantID, sess.ID)
	if _, ok := s.sessions[k]; !ok {
		return lessonplan.NotFound("sessão não encontrada")
	}
	s.sessions[k] = cloneFluencySession(sess)
	return nil
}

func (r *Repo) FindFluencySession(_ context.Context, tenantID, id string) (*fluency.Session, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[fluKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	return cloneFluencySession(sess), nil
}

func (r *Repo) FindFluencySessionByIdempotency(_ context.Context, tenantID, key string) (*fluency.Session, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byIdem[fluKey(tenantID, key)]
	if !ok {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	return cloneFluencySession(s.sessions[fluKey(tenantID, id)]), nil
}

func (r *Repo) ListFluencySessions(_ context.Context, tenantID string, f ports.FluencySessionFilter) ([]*fluency.Session, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*fluency.Session
	for _, sess := range s.sessions {
		if sess.TenantID != tenantID {
			continue
		}
		if f.ClassID != "" && sess.ClassID != f.ClassID {
			continue
		}
		if f.StudentRef != "" && sess.StudentRef != f.StudentRef {
			continue
		}
		if f.State != "" && sess.State != f.State {
			continue
		}
		if f.WindowID != "" && sess.WindowID != f.WindowID {
			continue
		}
		out = append(out, cloneFluencySession(sess))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *Repo) ListFluencySessionsByState(_ context.Context, state fluency.SessionState) ([]*fluency.Session, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*fluency.Session
	for _, sess := range s.sessions {
		if sess.State == state {
			out = append(out, cloneFluencySession(sess))
		}
	}
	return out, nil
}

func (r *Repo) ListFluencySessionsDuePurge(_ context.Context, now time.Time) ([]*fluency.Session, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*fluency.Session
	for _, sess := range s.sessions {
		if sess.State == fluency.StateConsolidated && !sess.PurgeAt.IsZero() && !now.Before(sess.PurgeAt) {
			out = append(out, cloneFluencySession(sess))
		}
	}
	return out, nil
}

func (r *Repo) InsertFluencyAudit(_ context.Context, log fluency.AuditLog) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, log)
	return nil
}

func (r *Repo) InsertFluencyThreshold(_ context.Context, v *fluency.ThresholdVersion) error {
	s := r.flu()
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *v
	cp.Values = cloneThresholdValues(v.Values)
	s.thresholds[v.TenantID] = append(s.thresholds[v.TenantID], &cp)
	return nil
}

func (r *Repo) FindLatestFluencyThreshold(_ context.Context, tenantID string) (*fluency.ThresholdVersion, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.thresholds[tenantID]
	if len(list) == 0 {
		return nil, lessonplan.NotFound("tabela de limiares não encontrada")
	}
	latest := list[0]
	for _, v := range list[1:] {
		if v.Version > latest.Version {
			latest = v
		}
	}
	cp := *latest
	cp.Values = cloneThresholdValues(latest.Values)
	return &cp, nil
}

func cloneThresholdValues(th fluency.Thresholds) fluency.Thresholds {
	out := th
	out.PCPMGoalByGrade = map[int]float64{}
	for k, v := range th.PCPMGoalByGrade {
		out.PCPMGoalByGrade[k] = v
	}
	return out
}

func (r *Repo) ListFluencyAudit(_ context.Context, tenantID, sessionID string) ([]fluency.AuditLog, error) {
	s := r.flu()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []fluency.AuditLog
	for _, a := range s.audit {
		if a.SessionID == sessionID && (tenantID == "" || a.TenantID == tenantID) {
			out = append(out, a)
		}
	}
	return out, nil
}

func cloneFluencySession(s *fluency.Session) *fluency.Session {
	cp := *s
	cp.AccessibilityFlags = append([]string{}, s.AccessibilityFlags...)
	cp.Words = append([]string{}, s.Words...)
	if s.AIDraft != nil {
		d := *s.AIDraft
		d.Tokens = append([]fluency.Token{}, s.AIDraft.Tokens...)
		cp.AIDraft = &d
	}
	if s.Current != nil {
		d := *s.Current
		d.Tokens = append([]fluency.Token{}, s.Current.Tokens...)
		cp.Current = &d
	}
	if s.FinalSnapshot != nil {
		d := *s.FinalSnapshot
		d.Tokens = append([]fluency.Token{}, s.FinalSnapshot.Tokens...)
		cp.FinalSnapshot = &d
	}
	return &cp
}
