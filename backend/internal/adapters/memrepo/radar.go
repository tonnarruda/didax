package memrepo

import (
	"context"
	"encoding/json"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/investigation"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// deepCopy separa o que o repositório guarda do que o chamador altera.
func deepCopy[T any](v *T) *T {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	out := new(T)
	if err := json.Unmarshal(b, out); err != nil {
		panic(err)
	}
	return out
}

func (r *Repo) SaveKit(_ context.Context, k *investigation.Kit) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.kits[k.TenantID+"/"+k.ID] = deepCopy(k)
	return nil
}

func (r *Repo) FindKit(_ context.Context, tenantID, id string) (*investigation.Kit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if k, ok := r.kits[tenantID+"/"+id]; ok {
		return deepCopy(k), nil
	}
	return nil, lessonplan.NotFound("conjunto de questões não encontrado")
}

func (r *Repo) ListKits(_ context.Context, tenantID, skill string) ([]*investigation.Kit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*investigation.Kit{}
	for _, k := range r.kits {
		if k.TenantID == tenantID && (skill == "" || k.SkillCode == skill) {
			out = append(out, deepCopy(k))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (r *Repo) InsertInvestigation(_ context.Context, x *investigation.Investigation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, o := range r.investigations {
		if o.TenantID == x.TenantID && o.StudentID == x.StudentID && o.SkillCode == x.SkillCode && o.Status == investigation.StatusOpen {
			return lessonplan.Conflict("o aluno já tem uma investigação em andamento nesta habilidade")
		}
	}
	r.investigations[x.TenantID+"/"+x.ID] = deepCopy(x)
	return nil
}

func (r *Repo) UpdateInvestigation(_ context.Context, x *investigation.Investigation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := x.TenantID + "/" + x.ID
	was, ok := r.investigations[key]
	if !ok {
		return lessonplan.NotFound("investigação não encontrada")
	}
	if was.Version != x.Version {
		return lessonplan.Conflict("a investigação mudou; tente de novo")
	}
	x.Version++
	r.investigations[key] = deepCopy(x)
	return nil
}

func (r *Repo) FindInvestigation(_ context.Context, tenantID, id string) (*investigation.Investigation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if x, ok := r.investigations[tenantID+"/"+id]; ok {
		return deepCopy(x), nil
	}
	return nil, lessonplan.NotFound("investigação não encontrada")
}

func (r *Repo) ListInvestigations(_ context.Context, tenantID string, f ports.InvestigationFilter) ([]*investigation.Investigation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*investigation.Investigation{}
	for _, x := range r.investigations {
		if x.TenantID != tenantID || (f.ClassIDs != nil && !slices.Contains(f.ClassIDs, x.ClassID)) || (f.StudentID != "" && x.StudentID != f.StudentID) ||
			(f.SkillCode != "" && x.SkillCode != f.SkillCode) || (f.InterventionID != "" && x.InterventionID != f.InterventionID) || (f.Status != "" && x.Status != f.Status) {
			continue
		}
		out = append(out, deepCopy(x))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (r *Repo) SaveSuggestion(_ context.Context, s *intervention.Suggestion) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.suggestions[s.TenantID+"/"+s.ID] = deepCopy(s)
	return nil
}

func (r *Repo) FindSuggestion(_ context.Context, tenantID, id string) (*intervention.Suggestion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if s, ok := r.suggestions[tenantID+"/"+id]; ok {
		return deepCopy(s), nil
	}
	return nil, lessonplan.NotFound("sugestão não encontrada")
}

func (r *Repo) SaveSkillLink(_ context.Context, l *skilllink.Link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skillLinks[l.ID] = deepCopy(l)
	return nil
}

func (r *Repo) AddSkillLinks(_ context.Context, links []*skilllink.Link) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, l := range links {
		if _, ok := r.skillLinks[l.ID]; !ok {
			r.skillLinks[l.ID] = deepCopy(l)
			n++
		}
	}
	return n, nil
}

func (r *Repo) FindSkillLink(_ context.Context, id string) (*skilllink.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if l, ok := r.skillLinks[id]; ok {
		return deepCopy(l), nil
	}
	return nil, lessonplan.NotFound("ligação não encontrada")
}

func (r *Repo) ListSkillLinks(_ context.Context, status skilllink.Status) ([]*skilllink.Link, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*skilllink.Link{}
	for _, l := range r.skillLinks {
		if status == "" || l.Status == status {
			out = append(out, deepCopy(l))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
