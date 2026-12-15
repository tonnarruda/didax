package app

import (
	"context"
	"sync"
	"time"

	billingapi "github.com/tonnarruda/didax/backend/services/billing/api"
	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// counter conta chamadas por método (NF-08).
type counter struct {
	mu    sync.Mutex
	calls map[string]int
}

func (c *counter) hit(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.calls == nil {
		c.calls = map[string]int{}
	}
	c.calls[name]++
}

func (c *counter) count(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls[name]
}

func (c *counter) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = nil
}

// fakeCurriculum imita o CurriculumClient com as regras do contrato.
type fakeCurriculum struct {
	counter
	grades   map[string]curriculumapi.GradeLevel
	subjects map[string]curriculumapi.Subject
	matrix   map[string]map[string]int // série → disciplina → carga padrão
}

var _ curriculumapi.CurriculumClient = (*fakeCurriculum)(nil)

func (f *fakeCurriculum) GetActiveGradeLevelByID(_ context.Context, id string) (curriculumapi.GradeLevel, error) {
	f.hit("GetActiveGradeLevelByID")
	if !sys.IsObjectIDHex(id) {
		return curriculumapi.GradeLevel{}, errs.NewInvalid("gradeLevelId", errs.ReasonInvalid)
	}
	g, ok := f.grades[id]
	if !ok || !g.IsActive {
		return curriculumapi.GradeLevel{}, errs.NewNotFound("série não encontrada")
	}
	return g, nil
}

func (f *fakeCurriculum) ListSubjectsByGradeLevel(_ context.Context, id string) ([]curriculumapi.GradeSubject, error) {
	f.hit("ListSubjectsByGradeLevel")
	var out []curriculumapi.GradeSubject
	for sid, lessons := range f.matrix[id] {
		if s := f.subjects[sid]; s.IsActive {
			out = append(out, curriculumapi.GradeSubject{Subject: s, WeeklyLessonsDefault: lessons})
		}
	}
	return out, nil
}

func (f *fakeCurriculum) ValidateGradeAndSubjects(_ context.Context, gradeID string, ids []string) (curriculumapi.Validation, error) {
	f.hit("ValidateGradeAndSubjects")
	if g, ok := f.grades[gradeID]; !ok || !g.IsActive {
		return curriculumapi.Validation{}, errs.NewInvalid("gradeLevelId", errs.ReasonNotFound)
	}
	v := curriculumapi.Validation{Valid: true}
	for _, id := range ids {
		s, ok := f.subjects[id]
		_, inMatrix := f.matrix[gradeID][id]
		var reason curriculumapi.InvalidReason
		switch {
		case !ok:
			reason = curriculumapi.ReasonNotFound
		case !s.IsActive:
			reason = curriculumapi.ReasonInactive
		case !inMatrix:
			reason = curriculumapi.ReasonNotInMatrix
		default:
			continue
		}
		v.Valid = false
		v.Invalid = append(v.Invalid, curriculumapi.InvalidSubject{SubjectID: id, Reason: reason})
	}
	return v, nil
}

func (f *fakeCurriculum) GetSubjectsByIDs(_ context.Context, ids []string) (map[string]curriculumapi.Subject, error) {
	f.hit("GetSubjectsByIDs")
	out := map[string]curriculumapi.Subject{}
	for _, id := range ids {
		if s, ok := f.subjects[id]; ok {
			out[id] = s
		}
	}
	return out, nil
}

func (f *fakeCurriculum) GetGradeLevelsByIDs(_ context.Context, ids []string) (map[string]curriculumapi.GradeLevel, error) {
	f.hit("GetGradeLevelsByIDs")
	out := map[string]curriculumapi.GradeLevel{}
	for _, id := range ids {
		if g, ok := f.grades[id]; ok {
			out[id] = g
		}
	}
	return out, nil
}

func (f *fakeCurriculum) ListBnccSkills(context.Context, string, string) ([]curriculumapi.BnccSkill, error) {
	return nil, nil
}

// fakeIdentity imita o IdentityClient.
type fakeIdentity struct {
	counter
	mu        sync.Mutex
	members   map[[2]string]identityapi.Membership // (userID, schoolID)
	users     map[string]identityapi.User
	invites   []identityapi.InviteRequest
	inviteErr map[string]error // por papel
}

func (f *fakeIdentity) member(userID, schoolID, role, status string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members[[2]string{userID, schoolID}] = identityapi.Membership{UserID: userID, SchoolID: schoolID, Role: role, Status: status}
}

func (f *fakeIdentity) VerifyMembership(_ context.Context, userID, schoolID string) (identityapi.Membership, error) {
	f.hit("VerifyMembership")
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.members[[2]string{userID, schoolID}]
	if !ok {
		return identityapi.Membership{}, errs.NewNotFound("vínculo não encontrado")
	}
	return m, nil
}

func (f *fakeIdentity) GetUsersByIDs(_ context.Context, ids []string) (map[string]identityapi.User, error) {
	f.hit("GetUsersByIDs")
	out := map[string]identityapi.User{}
	for _, id := range ids {
		if u, ok := f.users[id]; ok {
			out[id] = u
		}
	}
	return out, nil
}

func (f *fakeIdentity) InviteMember(_ context.Context, req identityapi.InviteRequest) (identityapi.Invite, error) {
	f.hit("InviteMember")
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.inviteErr[req.Role]; err != nil {
		return identityapi.Invite{}, err
	}
	f.invites = append(f.invites, req)
	return identityapi.Invite{
		InviteID: "inv", Link: "https://app.didax.test/convite/tok-" + req.Role, ExpiresAt: t0.Add(336 * time.Hour),
		UserID: "u-" + req.Role, Username: "user." + req.Role,
	}, nil
}

// fakeBilling imita o SubscriptionReader.
type fakeBilling struct {
	counter
	subs map[string]billingapi.Subscription
}

func (f *fakeBilling) GetSubscriptions(_ context.Context, ids []string) (map[string]billingapi.Subscription, error) {
	f.hit("GetSubscriptions")
	out := map[string]billingapi.Subscription{}
	for _, id := range ids {
		if s, ok := f.subs[id]; ok {
			out[id] = s
		}
	}
	return out, nil
}

// fakeSeats imita o SeatCounter.
type fakeSeats struct {
	counter
	used map[string]int
}

func (f *fakeSeats) UsedTeacherSeats(_ context.Context, ids []string) (map[string]int, error) {
	f.hit("UsedTeacherSeats")
	out := map[string]int{}
	for _, id := range ids {
		out[id] = f.used[id]
	}
	return out, nil
}
