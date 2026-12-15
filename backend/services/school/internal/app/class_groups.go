package app

import (
	"context"
	"fmt"

	curriculumapi "github.com/tonnarruda/didax/backend/services/curriculum/api"
	identityapi "github.com/tonnarruda/didax/backend/services/identity/api"
	schoolapi "github.com/tonnarruda/didax/backend/services/school/api"
	"github.com/tonnarruda/didax/backend/services/school/internal/domain"
	"github.com/tonnarruda/didax/backend/services/school/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/events"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Motivos de professor recusado numa disciplina (FR-41, AC-47, D-25). Seguem o
// formato dos motivos do catálogo (NOT_IN_MATRIX, INACTIVE).
const (
	ReasonNotMember        = "NOT_MEMBER"         // sem vínculo com a escola
	ReasonNotTeacher       = "NOT_TEACHER"        // vínculo com outro papel (D-25)
	ReasonTeacherNotActive = "TEACHER_NOT_ACTIVE" // vínculo convidado ou suspenso
)

// GradeRef é a série resumida da turma (FR-43).
type GradeRef struct {
	ID, Code, Name string
}

// TeacherRef é o professor de uma disciplina.
type TeacherRef struct {
	ID, Name string
}

// SubjectView é uma disciplina ativa da turma, enriquecida (FR-43).
type SubjectView struct {
	SubjectID     string
	Code          string
	Name          string
	WeeklyLessons int
	Teacher       *TeacherRef
}

// ClassGroupView é a turma como sai na API (FR-43, FR-44).
type ClassGroupView struct {
	domain.ClassGroup
	Grade    GradeRef
	Subjects []SubjectView
}

// CreateClassGroupInput é o POST …/class-groups (FR-41).
type CreateClassGroupInput struct {
	AcademicYearID string
	GradeLevelID   string
	Name           string
	Shift          domain.Shift
	Subjects       []domain.SubjectRequest
}

// CreateClassGroup cria a turma com as disciplinas (FR-41, FR-42). Ano de outra
// escola → 404; ano CLOSED → 409; série inativa, disciplina fora da matriz ou
// professor inválido → 422 com details por disciplina (DO-03); turma repetida → 409.
func (s *Service) CreateClassGroup(ctx context.Context, rc reqctx.RequestContext, in CreateClassGroupInput) (ClassGroupView, error) {
	schoolID, err := schoolScope(rc, domain.ActionManageClassGroup)
	if err != nil {
		return ClassGroupView{}, err
	}
	now := s.Clock.Now()
	cg, err := domain.NewClassGroup(domain.NewClassGroupInput{
		ID: s.IDs.NewID(), SchoolID: schoolID, AcademicYearID: in.AcademicYearID, GradeLevelID: in.GradeLevelID,
		Name: in.Name, Shift: in.Shift,
	}, now)
	if err != nil {
		return ClassGroupView{}, err
	}
	year, err := s.Repo.AcademicYearByID(ctx, schoolID, cg.AcademicYearID)
	if err != nil {
		return ClassGroupView{}, err
	}
	if err := year.AllowsClassGroupChanges(); err != nil {
		return ClassGroupView{}, err
	}
	if _, err := s.Curriculum.GetActiveGradeLevelByID(ctx, cg.GradeLevelID); err != nil {
		if errs.Is(err, errs.NotFound) || errs.Is(err, errs.Invalid) {
			return ClassGroupView{}, errs.NewInvalid("gradeLevelId", errs.ReasonNotFound)
		}
		return ClassGroupView{}, err
	}
	resolved, err := s.resolveSubjects(ctx, schoolID, cg.GradeLevelID, in.Subjects)
	if err != nil {
		return ClassGroupView{}, err
	}
	cg, err = s.Repo.InsertClassGroup(ctx, cg)
	if err != nil {
		return ClassGroupView{}, err
	}
	plan := domain.PlanSubjects(cg, nil, resolved, now, s.IDs.NewID)
	if err := s.Repo.SaveSubjects(ctx, plan.Upserts); err != nil {
		s.logger().ErrorContext(ctx, "turma criada sem as disciplinas", "class_group_id", cg.ID, "err", err)
		return ClassGroupView{}, err
	}
	views, err := s.enrich(ctx, []domain.ClassGroup{cg}, plan.Active)
	if err != nil {
		return ClassGroupView{}, err
	}
	return views[0], nil
}

// ReplaceSubjects é o PUT …/class-groups/{id}/subjects (FR-46): substitui o
// conjunto ativo, com as validações da FR-41, e publica ClassGroupSubjectsUpdated.
func (s *Service) ReplaceSubjects(ctx context.Context, rc reqctx.RequestContext, classGroupID string, reqs []domain.SubjectRequest) (ClassGroupView, error) {
	schoolID, err := schoolScope(rc, domain.ActionManageClassGroup)
	if err != nil {
		return ClassGroupView{}, err
	}
	cg, year, err := s.groupAndYear(ctx, schoolID, classGroupID)
	if err != nil {
		return ClassGroupView{}, err
	}
	if err := year.AllowsClassGroupChanges(); err != nil {
		return ClassGroupView{}, err
	}
	if err := cg.AllowsSubjectChanges(); err != nil {
		return ClassGroupView{}, err
	}
	resolved, err := s.resolveSubjects(ctx, schoolID, cg.GradeLevelID, reqs)
	if err != nil {
		return ClassGroupView{}, err
	}
	existing, err := s.Repo.SubjectsOf(ctx, schoolID, []string{cg.ID})
	if err != nil {
		return ClassGroupView{}, err
	}
	plan := domain.PlanSubjects(cg, existing, resolved, s.Clock.Now(), s.IDs.NewID)
	if err := s.Repo.SaveSubjects(ctx, plan.Upserts); err != nil {
		return ClassGroupView{}, err
	}
	// Direto no bus, sem outbox (BR-38): falha só vai para o log.
	if s.Bus != nil {
		ev := schoolapi.ClassGroupSubjectsUpdated{SchoolID: schoolID, ClassGroupID: cg.ID, ActiveSubjectIDs: plan.ActiveSubjectIDs()}
		if err := events.Publish(ctx, s.Bus, schoolapi.TopicClassGroupSubjectsUpdated, s.IDs.NewID(), ev); err != nil {
			s.logger().WarnContext(ctx, "ClassGroupSubjectsUpdated não entregue", "class_group_id", cg.ID, "err", err)
		}
	}
	views, err := s.enrich(ctx, []domain.ClassGroup{cg}, plan.Active)
	if err != nil {
		return ClassGroupView{}, err
	}
	return views[0], nil
}

// UpdateClassGroup é o PATCH …/class-groups/{id} (FR-47).
func (s *Service) UpdateClassGroup(ctx context.Context, rc reqctx.RequestContext, classGroupID string, ch domain.ClassGroupChange) (ClassGroupView, error) {
	if rc.ActiveSchoolID == "" {
		return ClassGroupView{}, errs.NewForbidden("escola ativa não informada")
	}
	if err := domain.CanChangeClassGroup(rc.Role, ch); err != nil {
		return ClassGroupView{}, err
	}
	cg, year, err := s.groupAndYear(ctx, rc.ActiveSchoolID, classGroupID)
	if err != nil {
		return ClassGroupView{}, err
	}
	if err := year.AllowsClassGroupChanges(); err != nil {
		return ClassGroupView{}, err
	}
	if err := cg.Apply(ch, s.Clock.Now()); err != nil {
		return ClassGroupView{}, err
	}
	if err := s.Repo.UpdateClassGroup(ctx, cg); err != nil {
		return ClassGroupView{}, err
	}
	subjects, err := s.Repo.SubjectsOf(ctx, cg.SchoolID, []string{cg.ID})
	if err != nil {
		return ClassGroupView{}, err
	}
	visible, _ := domain.VisibleSubjects(rc.Role, rc.UserID, subjects)
	views, err := s.enrich(ctx, []domain.ClassGroup{cg}, visible)
	if err != nil {
		return ClassGroupView{}, err
	}
	return views[0], nil
}

func (s *Service) groupAndYear(ctx context.Context, schoolID, classGroupID string) (domain.ClassGroup, domain.AcademicYear, error) {
	cg, err := s.Repo.ClassGroupByID(ctx, schoolID, classGroupID)
	if err != nil {
		return domain.ClassGroup{}, domain.AcademicYear{}, err
	}
	year, err := s.Repo.AcademicYearByID(ctx, schoolID, cg.AcademicYearID)
	if err != nil {
		return domain.ClassGroup{}, domain.AcademicYear{}, err
	}
	return cg, year, nil
}

// ListFilter é a busca do GET …/class-groups (FR-43).
type ListFilter struct {
	AcademicYearID string                  // vazio = ano ACTIVE
	Status         domain.ClassGroupStatus // vazio = ACTIVE
}

// ListClassGroups é o GET …/class-groups (FR-43, FR-45): o professor vê só as
// turmas em que dá aula e, nelas, só as próprias disciplinas. Número fixo de
// chamadas a outros serviços, qualquer que seja o número de turmas (NF-08).
func (s *Service) ListClassGroups(ctx context.Context, rc reqctx.RequestContext, f ListFilter) ([]ClassGroupView, error) {
	schoolID, err := schoolScope(rc, domain.ActionViewClassGroups)
	if err != nil {
		return nil, err
	}
	if f.Status == "" {
		f.Status = domain.ClassGroupActive
	}
	if !f.Status.Valid() {
		return nil, errs.NewInvalid("status", errs.ReasonNotAllowed)
	}
	if f.AcademicYearID == "" {
		active, found, err := s.Repo.ActiveAcademicYear(ctx, schoolID)
		if err != nil {
			return nil, err
		}
		if !found {
			return []ClassGroupView{}, nil
		}
		f.AcademicYearID = active.ID
	} else if _, err := s.Repo.AcademicYearByID(ctx, schoolID, f.AcademicYearID); err != nil {
		return nil, err
	}
	filter := store.ClassGroupFilter{SchoolID: schoolID, AcademicYearID: f.AcademicYearID, Status: f.Status}
	if !domain.SeesAllClassGroups(rc.Role) {
		if filter.IDs, err = s.Repo.ClassGroupIDsForTeacher(ctx, schoolID, rc.UserID); err != nil {
			return nil, err
		}
	}
	groups, err := s.Repo.ListClassGroups(ctx, filter)
	if err != nil {
		return nil, err
	}
	return s.visibleViews(ctx, rc, groups)
}

// GetClassGroup é o GET …/class-groups/{id} (FR-44, FR-45). Turma de outra
// escola ou fora do que o usuário vê → 404 (AC-48, AC-49).
func (s *Service) GetClassGroup(ctx context.Context, rc reqctx.RequestContext, classGroupID string) (ClassGroupView, error) {
	schoolID, err := schoolScope(rc, domain.ActionViewClassGroups)
	if err != nil {
		return ClassGroupView{}, err
	}
	cg, err := s.Repo.ClassGroupByID(ctx, schoolID, classGroupID)
	if err != nil {
		return ClassGroupView{}, err
	}
	views, err := s.visibleViews(ctx, rc, []domain.ClassGroup{cg})
	if err != nil {
		return ClassGroupView{}, err
	}
	if len(views) == 0 {
		return ClassGroupView{}, errs.NewNotFound(store.MsgClassGroupNotFound)
	}
	return views[0], nil
}

// visibleViews aplica a FR-45 às turmas e enriquece as que sobram.
func (s *Service) visibleViews(ctx context.Context, rc reqctx.RequestContext, groups []domain.ClassGroup) ([]ClassGroupView, error) {
	if len(groups) == 0 {
		return []ClassGroupView{}, nil
	}
	ids := make([]string, len(groups))
	for i, g := range groups {
		ids[i] = g.ID
	}
	subjects, err := s.Repo.SubjectsOf(ctx, rc.ActiveSchoolID, ids)
	if err != nil {
		return nil, err
	}
	byGroup := map[string][]domain.ClassGroupSubject{}
	for _, sub := range subjects {
		byGroup[sub.ClassGroupID] = append(byGroup[sub.ClassGroupID], sub)
	}
	var kept []domain.ClassGroup
	var visible []domain.ClassGroupSubject
	for _, g := range groups {
		vs, ok := domain.VisibleSubjects(rc.Role, rc.UserID, byGroup[g.ID])
		if !ok {
			continue
		}
		kept = append(kept, g)
		visible = append(visible, vs...)
	}
	return s.enrich(ctx, kept, visible)
}

// enrich monta as views com uma chamada de séries, uma de disciplinas e uma de
// usuários, qualquer que seja o número de turmas (NF-08). subjects são as
// disciplinas a mostrar, de qualquer das turmas.
func (s *Service) enrich(ctx context.Context, groups []domain.ClassGroup, subjects []domain.ClassGroupSubject) ([]ClassGroupView, error) {
	out := make([]ClassGroupView, 0, len(groups))
	if len(groups) == 0 {
		return out, nil
	}
	gradeIDs, subjectIDs, teacherIDs := distinct(), distinct(), distinct()
	for _, g := range groups {
		gradeIDs.add(g.GradeLevelID)
	}
	for _, sub := range subjects {
		subjectIDs.add(sub.SubjectID)
		teacherIDs.add(sub.TeacherUserID)
	}
	grades, err := s.Curriculum.GetGradeLevelsByIDs(ctx, gradeIDs.list)
	if err != nil {
		return nil, err
	}
	catalog := map[string]curriculumapi.Subject{}
	if len(subjectIDs.list) > 0 {
		if catalog, err = s.Curriculum.GetSubjectsByIDs(ctx, subjectIDs.list); err != nil {
			return nil, err
		}
	}
	users := map[string]identityapi.User{}
	if len(teacherIDs.list) > 0 {
		if users, err = s.usersByIDs(ctx, teacherIDs.list); err != nil {
			return nil, err
		}
	}
	byGroup := map[string][]SubjectView{}
	for _, sub := range subjects {
		v := SubjectView{SubjectID: sub.SubjectID, WeeklyLessons: sub.WeeklyLessons}
		if c, ok := catalog[sub.SubjectID]; ok {
			v.Code, v.Name = c.Code, c.Name
		}
		if sub.TeacherUserID != "" {
			v.Teacher = &TeacherRef{ID: sub.TeacherUserID, Name: users[sub.TeacherUserID].Name}
		}
		byGroup[sub.ClassGroupID] = append(byGroup[sub.ClassGroupID], v)
	}
	for _, g := range groups {
		grade := GradeRef{ID: g.GradeLevelID}
		if gl, ok := grades[g.GradeLevelID]; ok {
			grade.Code, grade.Name = gl.Code, gl.Name
		}
		subs := byGroup[g.ID]
		if subs == nil {
			subs = []SubjectView{}
		}
		out = append(out, ClassGroupView{ClassGroup: g, Grade: grade, Subjects: subs})
	}
	return out, nil
}

// usersByIDs busca os usuários em lotes de identityapi.MaxBatchIDs: uma chamada
// até 500 professores distintos, que é o caso de toda escola real.
func (s *Service) usersByIDs(ctx context.Context, ids []string) (map[string]identityapi.User, error) {
	out := map[string]identityapi.User{}
	for start := 0; start < len(ids); start += identityapi.MaxBatchIDs {
		end := min(start+identityapi.MaxBatchIDs, len(ids))
		part, err := s.Identity.GetUsersByIDs(ctx, ids[start:end])
		if err != nil {
			return nil, err
		}
		for k, v := range part {
			out[k] = v
		}
	}
	return out, nil
}

type idSet struct {
	seen map[string]bool
	list []string
}

func distinct() *idSet { return &idSet{seen: map[string]bool{}} }

func (s *idSet) add(id string) {
	if id != "" && !s.seen[id] {
		s.seen[id] = true
		s.list = append(s.list, id)
	}
}

// resolveSubjects valida as disciplinas pedidas (FR-41): formato, matriz da
// série (DO-03), professor TEACHER ativo na escola (D-25), e preenche a carga
// padrão da matriz. Todos os problemas saem juntos, por posição no pedido.
func (s *Service) resolveSubjects(ctx context.Context, schoolID, gradeLevelID string, reqs []domain.SubjectRequest) ([]domain.ResolvedSubject, error) {
	if err := domain.CheckSubjectRequests(reqs); err != nil {
		return nil, err
	}
	if len(reqs) == 0 {
		return nil, nil
	}
	var f errs.Fields
	field := func(i int, name string) string { return fmt.Sprintf("subjects[%d].%s", i, name) }
	index := map[string]int{}
	var ids []string
	for i, r := range reqs {
		if !sys.IsObjectIDHex(r.SubjectID) {
			f.Add(field(i, "subjectId"), errs.ReasonInvalid)
			continue
		}
		index[r.SubjectID] = i
		ids = append(ids, r.SubjectID)
	}
	if len(ids) > 0 {
		v, err := s.Curriculum.ValidateGradeAndSubjects(ctx, gradeLevelID, ids)
		if err != nil {
			return nil, err
		}
		for _, bad := range v.Invalid {
			f.Add(field(index[bad.SubjectID], "subjectId"), string(bad.Reason))
		}
	}
	s.checkTeachers(ctx, &f, schoolID, reqs, field)
	if err := f.Err(); err != nil {
		return nil, err
	}

	defaults := map[string]int{}
	for _, r := range reqs {
		if r.WeeklyLessons == nil {
			matrix, err := s.Curriculum.ListSubjectsByGradeLevel(ctx, gradeLevelID)
			if err != nil {
				return nil, err
			}
			for _, gs := range matrix {
				defaults[gs.ID] = gs.WeeklyLessonsDefault
			}
			break
		}
	}
	out := make([]domain.ResolvedSubject, len(reqs))
	for i, r := range reqs {
		lessons := defaults[r.SubjectID]
		if r.WeeklyLessons != nil {
			lessons = *r.WeeklyLessons
		}
		out[i] = domain.ResolvedSubject{SubjectID: r.SubjectID, TeacherUserID: r.TeacherUserID, WeeklyLessons: lessons}
	}
	return out, nil
}

// checkTeachers confere cada professor distinto uma vez (AC-47): vínculo com a
// escola, papel TEACHER e status ACTIVE.
func (s *Service) checkTeachers(ctx context.Context, f *errs.Fields, schoolID string, reqs []domain.SubjectRequest, field func(int, string) string) {
	reason := map[string]string{}
	for i, r := range reqs {
		if r.TeacherUserID == "" {
			continue
		}
		why, checked := reason[r.TeacherUserID]
		if !checked {
			why = s.teacherProblem(ctx, schoolID, r.TeacherUserID)
			reason[r.TeacherUserID] = why
		}
		if why != "" {
			f.Add(field(i, "teacherUserId"), why)
		}
	}
}

func (s *Service) teacherProblem(ctx context.Context, schoolID, userID string) string {
	if !sys.IsObjectIDHex(userID) {
		return errs.ReasonInvalid
	}
	m, err := s.Identity.VerifyMembership(ctx, userID, schoolID)
	switch {
	case err != nil:
		if !errs.Is(err, errs.NotFound) && !errs.Is(err, errs.Invalid) {
			s.logger().ErrorContext(ctx, "conferência de professor falhou", "user_id", userID, "err", err)
		}
		return ReasonNotMember
	case m.Role != identityapi.RoleTeacher:
		return ReasonNotTeacher
	case m.Status != identityapi.StatusActive:
		return ReasonTeacherNotActive
	}
	return ""
}

var _ schoolapi.SchoolClient = (*Service)(nil)

// ValidateClassSubjectAccess é o SchoolClient.ValidateClassSubjectAccess (§6.4).
func (s *Service) ValidateClassSubjectAccess(ctx context.Context, schoolID, classGroupID, subjectID, userID, role string) (schoolapi.ClassSubjectAccess, error) {
	cg, year, err := s.groupAndYear(ctx, schoolID, classGroupID)
	if errs.Is(err, errs.NotFound) {
		return schoolapi.ClassSubjectAccess{}, errs.NewNotFound(domain.MsgSubjectAccessNotFound)
	}
	if err != nil {
		return schoolapi.ClassSubjectAccess{}, err
	}
	subjects, err := s.Repo.SubjectsOf(ctx, schoolID, []string{cg.ID})
	if err != nil {
		return schoolapi.ClassSubjectAccess{}, err
	}
	var subject *domain.ClassGroupSubject
	for i := range subjects {
		if subjects[i].SubjectID == subjectID {
			subject = &subjects[i]
		}
	}
	if err := domain.CheckSubjectAccess(cg, year, subject, userID, reqctx.Role(role)); err != nil {
		return schoolapi.ClassSubjectAccess{}, err
	}
	return schoolapi.ClassSubjectAccess{GradeLevelID: cg.GradeLevelID, AcademicYearID: cg.AcademicYearID}, nil
}
