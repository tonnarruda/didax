package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

func (s *Server) routeCampus() {
	if s.campus == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/classes", s.listClasses)
	s.mux.HandleFunc("POST /v1/classes", s.createClass)
	s.mux.HandleFunc("GET /v1/classes/{id}", s.getClass)
	s.mux.HandleFunc("PATCH /v1/classes/{id}", s.updateClass)
	s.mux.HandleFunc("PUT /v1/classes/{id}/status", s.setClassStatus)
	s.mux.HandleFunc("POST /v1/classes/{id}/teachers", s.assignTeacher)
	s.mux.HandleFunc("DELETE /v1/classes/{id}/teachers", s.unassignTeacher)
	s.mux.HandleFunc("POST /v1/classes/{id}/enrollments", s.enrollStudents)
	s.mux.HandleFunc("POST /v1/classes/{id}/students/access", s.inviteClassStudents)
	s.mux.HandleFunc("PUT /v1/classes/{id}/attendance", s.saveAttendance)
	s.mux.HandleFunc("GET /v1/classes/{id}/attendance", s.listAttendance)
	s.mux.HandleFunc("GET /v1/classes/{id}/gradebook", s.getGradebook)
	s.mux.HandleFunc("POST /v1/classes/{id}/gradebook/close", s.closeGradebook)
	s.mux.HandleFunc("POST /v1/classes/{id}/gradebook/reopen", s.reopenGradebook)
	s.mux.HandleFunc("GET /v1/classes/{id}/students/{studentId}/observations", s.listObservations)
	s.mux.HandleFunc("POST /v1/classes/{id}/students/{studentId}/observations", s.createObservation)
	s.mux.HandleFunc("GET /v1/school/students", s.listStudents)
	s.mux.HandleFunc("POST /v1/school/students", s.createStudent)
	s.mux.HandleFunc("GET /v1/school/students/{id}", s.getStudent)
	s.mux.HandleFunc("PATCH /v1/school/students/{id}", s.updateStudent)
	s.mux.HandleFunc("POST /v1/school/students/{id}/access", s.inviteStudent)
	s.mux.HandleFunc("POST /v1/enrollments/{id}/transfer", s.transferEnrollment)
	s.mux.HandleFunc("POST /v1/enrollments/{id}/end", s.endEnrollment)
	s.mux.HandleFunc("GET /v1/school/teachers", s.listTeachers)
	s.mux.HandleFunc("POST /v1/school/teachers/invites", s.inviteTeacher)
	s.mux.HandleFunc("POST /v1/school/teachers/{id}/invite", s.reissueTeacher)
	s.mux.HandleFunc("GET /v1/school/coordinators", s.listCoordinators)
	s.mux.HandleFunc("PUT /v1/school/coordinators/{id}/classes", s.setCoordinatorClasses)
	s.mux.HandleFunc("GET /v1/school/rollover", s.rolloverPreview)
	s.mux.HandleFunc("POST /v1/school/rollover", s.runRollover)
	s.mux.HandleFunc("GET /v1/terms", s.getTerm)
	s.mux.HandleFunc("PUT /v1/terms/{year}", s.putTerm)
}

func (s *Server) actor(r *http.Request) (campus.Actor, error) {
	sess, err := s.auth.SessionOnHost(r.Context(), sessionToken(r), requestHost(r))
	if err != nil {
		return campus.Actor{}, err
	}
	tenantID, err := s.auth.RequireTenant(r.Context(), sess.Token)
	if err != nil {
		return campus.Actor{}, err
	}
	actor := campus.Actor{TenantID: tenantID, UserID: sess.UserID, Role: sess.Role, Name: sess.Name}
	if sess.Kind == auth.KindAdmin {
		actor.Support = true
		actor.UserID = sess.OperatorID
		actor.Name = sess.Name
	}
	return actor, nil
}

func (s *Server) listClasses(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	items, err := s.campus.ListClasses(r.Context(), actor, r.URL.Query().Get("archived") == "1", year)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, classBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "current_year": year})
}

func (s *Server) createClass(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Grade string `json:"grade"`
		Year  int    `json:"year"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.CreateClass(r.Context(), actor, req.Name, req.Grade, req.Year)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, classBody(item))
}

func (s *Server) getClass(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.campus.GetClass(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, classBody(item))
}

func (s *Server) updateClass(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Grade string `json:"grade"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.UpdateClass(r.Context(), actor, r.PathValue("id"), req.Name, req.Grade)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, classBody(item))
}

func (s *Server) setClassStatus(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Status classroom.Status `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.SetClassStatus(r.Context(), actor, r.PathValue("id"), req.Status)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, classBody(item))
}

func (s *Server) assignTeacher(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		TeacherID string `json:"teacher_id"`
		Subject   string `json:"subject"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.AssignTeacher(r.Context(), actor, r.PathValue("id"), req.TeacherID, req.Subject); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) unassignTeacher(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.campus.UnassignTeacher(r.Context(), actor, r.PathValue("id"), r.URL.Query().Get("subject")); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listStudents(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.ListStudents(r.Context(), actor)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, studentBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createStudent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name             string `json:"name"`
		RegistrationCode string `json:"registration_code"`
		Email            string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.CreateStudent(r.Context(), actor, student.Input{Name: req.Name, RegistrationCode: req.RegistrationCode, Email: req.Email})
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, studentBody(item))
}

func (s *Server) getStudent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, history, err := s.campus.GetStudent(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	body := studentBody(item)
	rows := make([]map[string]any, 0, len(history))
	for _, en := range history {
		rows = append(rows, enrollmentBody(en))
	}
	body["history"] = rows
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) updateStudent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name             string         `json:"name"`
		RegistrationCode string         `json:"registration_code"`
		Email            string         `json:"email"`
		Status           student.Status `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.UpdateStudent(r.Context(), actor, r.PathValue("id"), student.Input{Name: req.Name, RegistrationCode: req.RegistrationCode, Email: req.Email}, req.Status)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, studentBody(item))
}

func (s *Server) enrollStudents(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		StudentIDs []string `json:"student_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	items, err := s.campus.Enroll(r.Context(), actor, r.PathValue("id"), req.StudentIDs)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, enrollmentBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) transferEnrollment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ToClassID string `json:"to_class_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.Transfer(r.Context(), actor, r.PathValue("id"), req.ToClassID)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, enrollmentBody(item))
}

func (s *Server) endEnrollment(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Reason student.EndReason `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.EndEnrollment(r.Context(), actor, r.PathValue("id"), req.Reason)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, enrollmentBody(item))
}

func (s *Server) inviteStudent(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.campus.InviteStudent(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, inviteBody(item))
}

func (s *Server) inviteClassStudents(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.InviteClassStudents(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, inviteBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": out})
}

func (s *Server) listTeachers(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.ListTeachers(r.Context(), actor)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{"id": item.ID, "name": item.Name, "email": item.Email, "status": item.Status})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) inviteTeacher(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.InviteTeacher(r.Context(), actor, req.Name, req.Email)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, inviteBody(item))
}

func (s *Server) reissueTeacher(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.campus.ReissueTeacherInvite(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, inviteBody(item))
}

func (s *Server) listCoordinators(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.ListCoordinators(r.Context(), actor)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) setCoordinatorClasses(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		ClassIDs []string `json:"class_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.SetCoordinatorClasses(r.Context(), actor, r.PathValue("id"), req.ClassIDs); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) rolloverPreview(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("from_year"))
	item, err := s.campus.RolloverPreview(r.Context(), actor, year)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) runRollover(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		FromYear     int                    `json:"from_year"`
		Classes      []campus.RolloverClass `json:"classes"`
		CopyTeachers bool                   `json:"copy_teachers"`
		CopyStudents bool                   `json:"copy_students"`
		EndOld       bool                   `json:"end_old"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.RunRollover(r.Context(), actor, req.FromYear, req.Classes, req.CopyTeachers, req.CopyStudents, req.EndOld); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getTerm(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	item, err := s.campus.GetTerm(r.Context(), actor, year)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, termBody(item))
}

func (s *Server) putTerm(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	year, _ := strconv.Atoi(r.PathValue("year"))
	var req term.Term
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	req.Year = year
	if err := s.campus.SaveTerm(r.Context(), actor, req); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) saveAttendance(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Date    string                  `json:"date"`
		Subject string                  `json:"subject"`
		Marks   []campus.AttendanceMark `json:"marks"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.SaveAttendance(r.Context(), actor, r.PathValue("id"), req.Subject, req.Date, req.Marks); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listAttendance(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.ListAttendance(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getGradebook(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.campus.Gradebook(r.Context(), actor, r.PathValue("id"), r.URL.Query().Get("period_id"), r.URL.Query().Get("subject"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) closeGradebook(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		PeriodID string `json:"period_id"`
		Subject  string `json:"subject"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.CloseGradebook(r.Context(), actor, r.PathValue("id"), req.PeriodID, req.Subject); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) reopenGradebook(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		PeriodID string `json:"period_id"`
		Subject  string `json:"subject"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.campus.ReopenGradebook(r.Context(), actor, r.PathValue("id"), req.PeriodID, req.Subject, req.Reason); err != nil {
		writeCampusError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.campus.ListObservations(r.Context(), actor, r.PathValue("id"), r.PathValue("studentId"))
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.campus.AddObservation(r.Context(), actor, r.PathValue("id"), r.PathValue("studentId"), req.Text)
	if err != nil {
		writeCampusError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func classBody(item classroom.Class) map[string]any {
	teachers := make([]map[string]string, 0, len(item.Teachers))
	for _, teacher := range item.Teachers {
		teachers = append(teachers, map[string]string{"teacher_id": teacher.TeacherID, "subject": teacher.Subject})
	}
	return map[string]any{
		"id": item.ID, "name": item.Name, "grade": item.Grade, "status": item.Status,
		"year": item.Year(), "teachers": teachers, "coordinators": item.Coordinators,
	}
}

func studentBody(item student.Student) map[string]any {
	return map[string]any{
		"id": item.ID, "name": item.Name, "registration_code": item.RegistrationCode,
		"email": item.Email, "status": item.Status, "user_id": item.UserID,
	}
}

func enrollmentBody(item student.Enrollment) map[string]any {
	return map[string]any{
		"id": item.ID, "student_id": item.StudentID, "class_id": item.ClassID,
		"year": item.SchoolYear, "status": item.Status, "end_reason": item.EndReason,
	}
}

func inviteBody(item campus.InviteLink) map[string]any {
	return map[string]any{
		"user_id": item.UserID, "name": item.Name, "login": item.Login,
		"token": item.Token, "link": "/convite#token=" + item.Token, "expires_at": item.ExpiresAt.UTC(),
	}
}

func termBody(item term.Term) map[string]any {
	periods := make([]map[string]string, 0, len(item.Periods))
	for _, period := range item.Periods {
		periods = append(periods, map[string]string{"id": period.ID, "name": period.Name, "start": period.Start, "end": period.End})
	}
	return map[string]any{"year": item.Year, "periods": periods, "min_grade": item.MinGrade, "min_attendance": item.MinAttendance}
}

func writeCampusError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, campus.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, campus.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, campus.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, campus.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
