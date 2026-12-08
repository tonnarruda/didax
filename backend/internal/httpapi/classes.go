package httpapi

import (
	"errors"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

type createClassRequest struct {
	Name    string `json:"name"`
	Grade   string `json:"grade"`
	Subject string `json:"subject"`
	// TeacherID: a administração cria a turma já com o professor (F1-04).
	TeacherID string `json:"teacher_id"`
	// Year é o ano letivo (F1-18): o atual ou o próximo; omitido vale o atual.
	Year int `json:"year"`
}

type assignTeacherRequest struct {
	TeacherID string `json:"teacher_id"`
	Subject   string `json:"subject"`
	// NewSubject renomeia a disciplina (só no PUT).
	NewSubject string `json:"new_subject"`
}

type updateClassRequest struct {
	Name      *string `json:"name"`
	Grade     *string `json:"grade"`
	Subject   *string `json:"subject"`
	Weekdays  *[]int  `json:"weekdays"`
	StartTime *string `json:"start_time"`
}

type addStudentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type attendanceMarkRequest struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

type attendanceRequest struct {
	Date  string                  `json:"date"`
	Marks []attendanceMarkRequest `json:"marks"`
	// Subject é a disciplina da chamada (F1-02); vazio vale a única do
	// professor na turma, ou a única da turma.
	Subject string `json:"subject"`
}

type attendanceMarkResponse struct {
	StudentID string `json:"student_id"`
	Present   bool   `json:"present"`
}

type attendanceResponse struct {
	ID        string                   `json:"id"`
	ClassID   string                   `json:"class_id"`
	Subject   string                   `json:"subject"`
	Date      string                   `json:"date"`
	Marks     []attendanceMarkResponse `json:"marks"`
	CreatedAt string                   `json:"created_at"`
	UpdatedAt string                   `json:"updated_at"`
}

type studentResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Anonymized: anonimizado (F4-03); as telas o tiram das listas de ação.
	Anonymized bool   `json:"anonymized,omitempty"`
	Email      string `json:"email,omitempty"`
	// Access é a situação da conta do aluno (none, pending, active, disabled).
	// Só na leitura da turma por quem a gerencia.
	Access    string `json:"access,omitempty"`
	CreatedAt string `json:"created_at"`
}

type classResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Grade string `json:"grade,omitempty"`
	// Subject junta as disciplinas ("Ciências, Geografia"), para as telas que
	// ainda mostram uma linha só; Teachers é o vínculo de cada uma (F1-02).
	Subject  string   `json:"subject,omitempty"`
	Subjects []string `json:"subjects"`
	// MySubjects são as disciplinas que o usuário escolhe ao criar plano,
	// avaliação ou material nesta turma: o professor, as que ele dá;
	// coordenação e direção, todas. Sem isso as telas comparavam a disciplina
	// escolhida com o rótulo juntado e não achavam a turma.
	MySubjects  []string                  `json:"my_subjects"`
	Teachers    []classAssignmentResponse `json:"teachers"`
	Permissions classPermissionsResponse  `json:"permissions"`
	// Status é a situação: active, ended ou archived (F1-03).
	Status string `json:"status"`
	// SchoolYear é o ano letivo (F1-18); PromotedFrom e PromotedTo ligam à
	// turma do ano anterior e à do ano seguinte, depois da virada.
	SchoolYear   int               `json:"school_year"`
	PromotedFrom string            `json:"promoted_from,omitempty"`
	PromotedTo   string            `json:"promoted_to,omitempty"`
	Students     []studentResponse `json:"students"`
	Weekdays     []int             `json:"weekdays"`
	StartTime    string            `json:"start_time"`
	CreatedAt    string            `json:"created_at"`
	UpdatedAt    string            `json:"updated_at"`
}

type classAssignmentResponse struct {
	TeacherID   string `json:"teacher_id"`
	TeacherName string `json:"teacher_name"`
	Subject     string `json:"subject"`
}

// classPermissionsResponse diz à tela o que o usuário pode fazer na turma
// (F1-02): a regra é do servidor; o frontend só mostra ou esconde.
type classPermissionsResponse struct {
	// Edit: nome, série, horário, alunos e excluir.
	Edit bool `json:"edit"`
	// Enroll: matricular alunos.
	Enroll bool `json:"enroll"`
	// Teachers: vincular e trocar professores.
	Teachers bool `json:"teachers"`
	// Status: encerrar, arquivar e reabrir (F1-03).
	Status bool `json:"status"`
}

func newClassResponse(c *classroom.Class, hideEmail bool) classResponse {
	students := make([]studentResponse, 0, len(c.Students))
	for _, s := range c.Students {
		email := s.Email
		if hideEmail {
			email = ""
		}
		students = append(students, studentResponse{
			ID: s.ID, Name: s.Name, Email: email, Anonymized: s.Anonymized(),
			CreatedAt: s.CreatedAt.UTC().Format(timeRFC3339),
		})
	}
	teachers := make([]classAssignmentResponse, 0, len(c.Teachers))
	for _, a := range c.Teachers {
		teachers = append(teachers, classAssignmentResponse{TeacherID: a.TeacherID, Subject: a.Subject})
	}
	return classResponse{
		ID: c.ID, Name: c.Name, Grade: c.Grade, Subject: c.SubjectLabel(), Subjects: c.Subjects(), MySubjects: c.Subjects(), Teachers: teachers,
		Students:   students,
		SchoolYear: c.Year(), PromotedFrom: c.PromotedFrom, PromotedTo: c.PromotedTo,
		Weekdays:  nonNilInts(c.Weekdays),
		StartTime: c.LessonStart(),
		CreatedAt: c.CreatedAt.UTC().Format(timeRFC3339),
		UpdatedAt: c.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

// classOut é a turma para o ator: nomes dos professores e o que ele pode
// fazer. names nil: busca os nomes desta turma.
func (s *Server) classOut(r *http.Request, c *classroom.Class, names map[string]string) classResponse {
	actor := actorFrom(r.Context())
	out := newClassResponse(c, lessonplan.IsStudent(actor))
	if names == nil {
		names = s.classes.TeacherNames(r.Context(), c)
	}
	for i := range out.Teachers {
		out.Teachers[i].TeacherName = names[out.Teachers[i].TeacherID]
	}
	// Turma encerrada ou arquivada: só a situação muda (F1-03).
	active := c.IsActive()
	out.Status = string(c.Status.Effective())
	out.MySubjects = mySubjects(c, actor)
	out.Permissions = classPermissionsResponse{Edit: active && c.CanEdit(actor), Enroll: active && c.CanEnroll(actor),
		Teachers: active && access.ScopeOf(actor.Role, access.Class, access.Manage) == access.Tenant, Status: c.CanEdit(actor)}
	return out
}

// mySubjects: o professor vê as disciplinas que dá na turma; quem não dá
// nenhuma (coordenação, direção, ou professor sem vínculo) vê todas.
func mySubjects(c *classroom.Class, actor lessonplan.Actor) []string {
	if actor.Role == lessonplan.RoleProfessor {
		if own := c.SubjectsOf(actor.UserID); len(own) > 0 {
			return own
		}
	}
	return c.Subjects()
}

func (s *Server) assignTeacher(w http.ResponseWriter, r *http.Request) {
	s.changeTeachers(w, r, func(req assignTeacherRequest) (*classroom.Class, error) {
		return s.classes.AssignTeacher(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AssignInput{TeacherID: req.TeacherID, Subject: req.Subject})
	})
}

func (s *Server) replaceTeacher(w http.ResponseWriter, r *http.Request) {
	s.changeTeachers(w, r, func(req assignTeacherRequest) (*classroom.Class, error) {
		return s.classes.ReplaceTeacher(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AssignInput{TeacherID: req.TeacherID, Subject: req.Subject, NewSubject: req.NewSubject})
	})
}

func (s *Server) unassignTeacher(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	c, err := s.classes.UnassignSubject(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("subject"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classWithAccess(r, c))
}

func (s *Server) changeTeachers(w http.ResponseWriter, r *http.Request, change func(assignTeacherRequest) (*classroom.Class, error)) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req assignTeacherRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := change(req)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classWithAccess(r, c))
}

func (s *Server) setClassStatus(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := s.classes.SetStatus(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classroom.Status(req.Status))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classWithAccess(r, c))
}

// schoolCoordinators lista os coordenadores e as turmas de cada um (F1-01b).
func (s *Server) schoolCoordinators(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	list, err := s.classes.SchoolCoordinators(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, c := range list {
		items = append(items, map[string]any{"id": c.ID, "name": c.Name, "class_ids": c.ClassIDs})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// setCoordinatorClasses define as turmas de um coordenador, em lote (F1-01b).
func (s *Server) setCoordinatorClasses(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req struct {
		ClassIDs []string `json:"class_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if _, err := s.classes.SetCoordinatorClasses(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.ClassIDs); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.schoolCoordinators(w, r)
}

// schoolTeachers lista os professores da escola (coordenação e administração).
func (s *Server) schoolTeachers(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	list, err := s.classes.SchoolTeachers(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]string, 0, len(list))
	for _, t := range list {
		items = append(items, map[string]string{"id": t.ID, "name": t.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

const timeRFC3339 = "2006-01-02T15:04:05Z07:00"

func (s *Server) createClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req createClassRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := s.classes.Create(r.Context(), actorFrom(r.Context()), classes.CreateInput{
		Name: req.Name, Grade: req.Grade, Subject: req.Subject, TeacherID: req.TeacherID, Year: req.Year,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, s.classOut(r, c, nil))
}

func (s *Server) listClasses(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	items, err := s.classes.List(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// Arquivadas ficam fora da lista, a não ser com ?archived=1 (F1-03).
	withArchived := r.URL.Query().Get("archived") == "1"
	visible := items[:0:0]
	for _, c := range items {
		if c.Status.Effective() == classroom.StatusArchived && !withArchived {
			continue
		}
		visible = append(visible, c)
	}
	// Ano letivo (F1-18): o atual por padrão; ?year=all traz todos.
	current := s.classes.CurrentYear()
	year, err := yearParam(r.URL.Query().Get("year"), current)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	visible, years := classes.FilterYear(visible, year, current)
	names := s.classes.TeacherNames(r.Context(), visible...)
	out := make([]classResponse, 0, len(visible))
	for _, c := range visible {
		out = append(out, s.classOut(r, c, names))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "year": year, "years": years, "current_year": current})
}

func (s *Server) getClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	c, err := s.classes.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classWithAccess(r, c))
}

// classWithAccess monta a turma com a situação de acesso de cada aluno, para
// professor e coordenação. Aluno recebe a turma sem e-mails nem acesso.
func (s *Server) classWithAccess(r *http.Request, c *classroom.Class) classResponse {
	actor := actorFrom(r.Context())
	out := s.classOut(r, c, nil)
	if lessonplan.IsStudent(actor) {
		return out
	}
	ids := make([]string, 0, len(c.Students))
	for _, st := range c.Students {
		ids = append(ids, st.ID)
	}
	access, err := s.classes.StudentsAccess(r.Context(), ids)
	if err != nil {
		s.log.WarnContext(r.Context(), "turma: situação de acesso dos alunos falhou", slog.String("error", err.Error()))
		return out
	}
	for i := range out.Students {
		out.Students[i].Access = access[out.Students[i].ID]
	}
	return out
}

// studentInviteResponse é o convite do aluno, para o professor copiar o link.
type studentInviteResponse struct {
	StudentID string    `json:"student_id"`
	Name      string    `json:"name"`
	Login     string    `json:"login"`
	Username  string    `json:"username,omitempty"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

// studentInvite monta a resposta do convite. base vem de baseURL, resolvida
// antes de gravar: sem ela o handler gravava o aluno, a conta e o convite e só
// depois respondia 422, e a nova tentativa matriculava o aluno de novo.
func studentInvite(base string, inv *classes.StudentInvite) *studentInviteResponse {
	if inv == nil {
		return nil
	}
	return &studentInviteResponse{
		StudentID: inv.StudentID, Name: inv.Name, Login: inv.Login, Username: inv.Username,
		Link: inviteURL(base, inv.Token), ExpiresAt: inv.ExpiresAt.UTC(),
	}
}

// studentAccess cria a conta do aluno matriculado sem acesso, ou emite um
// convite novo (vale como troca de senha para quem já entrou).
func (s *Server) studentAccess(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	inv, err := s.classes.StudentAccess(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.PathValue("studentId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := studentInvite(base, inv)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// studentsAccessAll cria a conta de todos os alunos sem acesso da turma e
// devolve os convites (para copiar ou baixar) e quem ficou de fora.
func (s *Server) studentsAccessAll(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	base, err := s.baseURL(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	invites, failures, err := s.classes.StudentsAccessAll(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	type failure struct {
		StudentID string `json:"student_id"`
		Name      string `json:"name"`
		Message   string `json:"message"`
	}
	out := struct {
		Invites  []studentInviteResponse `json:"invites"`
		Failures []failure               `json:"failures"`
	}{Invites: []studentInviteResponse{}, Failures: []failure{}}
	for i := range invites {
		out.Invites = append(out.Invites, *studentInvite(base, &invites[i]))
	}
	for _, f := range failures {
		msg := f.Err.Error()
		var e *lessonplan.Error
		if errors.As(f.Err, &e) {
			msg = e.Message
		}
		out.Failures = append(out.Failures, failure{StudentID: f.StudentID, Name: f.Name, Message: msg})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) updateClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req updateClassRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	c, err := s.classes.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.UpdateInput{
		Name: req.Name, Grade: req.Grade, Subject: req.Subject,
		Weekdays: req.Weekdays, StartTime: req.StartTime,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classOut(r, c, nil))
}

func (s *Server) deleteClass(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	if err := s.classes.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addStudent(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req addStudentRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// A base do link do convite antes de gravar: falhar depois deixava o
	// aluno matriculado com 422, e a nova tentativa o matriculava de novo.
	// Sem contas de aluno não há convite, e a base não é exigida.
	var base string
	if s.classes.IssuesInvites() {
		var err error
		if base, err = s.baseURL(r); err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	c, inv, err := s.classes.Enroll(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AddStudentInput{
		Name: req.Name, Email: req.Email,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// A turma volta como sempre; com conta criada, o convite vem junto para o
	// professor copiar o link (o token só existe nesta resposta).
	invite := studentInvite(base, inv)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, struct {
		classResponse
		Invite *studentInviteResponse `json:"invite,omitempty"`
	}{s.classWithAccess(r, c), invite})
}

func (s *Server) removeStudent(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	c, err := s.classes.RemoveStudent(
		r.Context(),
		actorFrom(r.Context()),
		r.PathValue("id"),
		r.PathValue("studentId"),
	)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.classOut(r, c, nil))
}

func newAttendanceResponse(session *attendance.AttendanceSession) attendanceResponse {
	marks := make([]attendanceMarkResponse, 0, len(session.Marks))
	for _, mark := range session.Marks {
		marks = append(marks, attendanceMarkResponse{StudentID: mark.StudentID, Present: mark.Present})
	}
	return attendanceResponse{
		ID: session.ID, ClassID: session.ClassID, Subject: session.Subject, Date: session.Date, Marks: marks,
		CreatedAt: session.CreatedAt.UTC().Format(timeRFC3339),
		UpdatedAt: session.UpdatedAt.UTC().Format(timeRFC3339),
	}
}

func (s *Server) upsertAttendance(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	var req attendanceRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	marks := make([]attendance.Mark, 0, len(req.Marks))
	for _, mark := range req.Marks {
		marks = append(marks, attendance.Mark{StudentID: mark.StudentID, Present: mark.Present})
	}
	session, err := s.classes.UpsertAttendance(r.Context(), actorFrom(r.Context()), r.PathValue("id"), classes.AttendanceInput{
		Date: req.Date, Marks: marks, Subject: req.Subject,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newAttendanceResponse(session))
}

func (s *Server) listAttendance(w http.ResponseWriter, r *http.Request) {
	if s.classes == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de turmas indisponível", nil))
		return
	}
	sessions, err := s.classes.ListAttendance(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	// ?subject= filtra a chamada de uma disciplina (F1-02).
	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	_, filter := r.URL.Query()["subject"]
	items := make([]attendanceResponse, 0, len(sessions))
	for _, session := range sessions {
		if filter && !strings.EqualFold(session.Subject, subject) {
			continue
		}
		items = append(items, newAttendanceResponse(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func nonNilInts(in []int) []int {
	if in == nil {
		return []int{}
	}
	return in
}

// yearParam lê o ?year= da lista de turmas: vazio é o ano atual; "all", 0
// (todos os anos); senão, o ano pedido.
func yearParam(v string, current int) (int, error) {
	switch v = strings.TrimSpace(v); v {
	case "":
		return current, nil
	case "all":
		return 0, nil
	}
	y, err := strconv.Atoi(v)
	if err != nil || y < 2000 || y > 2100 {
		return 0, lessonplan.Invalid("ano letivo inválido", lessonplan.FieldError{Field: "year", Reason: "invalid"})
	}
	return y, nil
}
