package httpapi

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

func (s *Server) fluencyReady(w http.ResponseWriter, r *http.Request) bool {
	if s.fluency == nil {
		s.writeError(w, r, lessonplan.Internal("fluência leitora indisponível", nil))
		return false
	}
	return true
}

func (s *Server) registerFluencyRoutes(mux *http.ServeMux) {
	s.route(mux, "POST /v1/fluency/texts", ownFluencia, s.fluencyHandler(s.createFluencyText))
	s.route(mux, "GET /v1/fluency/texts", ownFluencia, s.fluencyHandler(s.listFluencyTexts))
	s.route(mux, "POST /v1/fluency/materials/generate", ownFluencia, s.fluencyHandler(s.limitAI(usage.FeatureFluencyMaterial, s.generateFluencyMaterial)))
	s.route(mux, "POST /v1/fluency/texts/{id}/publish", ownFluencia, s.fluencyHandler(s.publishFluencyText))
	s.route(mux, "PATCH /v1/fluency/texts/{id}", ownFluencia, s.fluencyHandler(s.reviseFluencyText))
	s.route(mux, "GET /v1/fluency/sessions", ownFluencia, s.fluencyHandler(s.listFluencySessions))
	s.route(mux, "POST /v1/fluency/sessions", ownFluencia, s.fluencyHandler(s.createFluencySession))
	s.route(mux, "GET /v1/fluency/sessions/{id}", ownFluencia, s.fluencyHandler(s.getFluencySession))
	s.route(mux, "POST /v1/fluency/sessions/{id}/upload-url", ownFluencia, s.fluencyHandler(s.fluencyUploadURL))
	s.route(mux, "PUT /v1/fluency/sessions/{id}/audio", ownFluencia, s.fluencyHandler(s.putFluencyAudio))
	s.route(mux, "POST /v1/fluency/sessions/{id}/complete-upload", ownFluencia, s.fluencyHandler(s.completeFluencyUpload))
	s.route(mux, "GET /v1/fluency/sessions/{id}/review", ownFluencia, s.fluencyHandler(s.getFluencyReview))
	s.route(mux, "PATCH /v1/fluency/sessions/{id}/review", ownFluencia, s.fluencyHandler(s.patchFluencyReview))
	s.route(mux, "POST /v1/fluency/sessions/{id}/consolidate", ownFluencia, s.fluencyHandler(s.consolidateFluency))
	s.route(mux, "POST /v1/fluency/sessions/{id}/cancel", ownFluencia, s.fluencyHandler(s.cancelFluency))
	s.route(mux, "POST /v1/fluency/sessions/{id}/reprocess", ownFluencia, s.fluencyHandler(s.reprocessFluency))
	s.route(mux, "GET /v1/fluency/review-queue", ownFluencia, s.fluencyHandler(s.listFluencyQueue))
	s.route(mux, "GET /v1/fluency/text-versions/{id}", ownFluencia, s.fluencyHandler(s.getFluencyTextVersion))
	s.route(mux, "GET /v1/fluency/sessions/{id}/audio", ownFluencia, s.fluencyHandler(s.getFluencyAudio))
	s.route(mux, "GET /v1/fluency/dashboard", ownFluencia, s.fluencyHandler(s.getFluencyDashboard))
	s.route(mux, "GET /v1/fluency/students/{id}/progress", ownFluencia, s.fluencyHandler(s.getFluencyStudentProgress))
	s.route(mux, "GET /v1/fluency/thresholds", ownFluencia, s.fluencyHandler(s.getFluencyThresholds))
	s.route(mux, "POST /v1/fluency/thresholds", ownFluencia, s.fluencyHandler(s.publishFluencyThresholds))
}

func (s *Server) fluencyHandler(h func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.fluencyReady(w, r) {
			return
		}
		h(w, r)
	}
}

func (s *Server) createFluencyText(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Grade     int      `json:"grade"`
		BNCCCodes []string `json:"bncc_codes"`
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Kind      string   `json:"kind"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	txt, err := s.fluency.CreateText(r.Context(), actorFrom(r.Context()), appfluency.CreateTextInput{
		Grade: in.Grade, BNCCCodes: in.BNCCCodes, Title: in.Title, Body: in.Body, Kind: fluency.MaterialKind(in.Kind),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, txt)
}

func (s *Server) listFluencyTexts(w http.ResponseWriter, r *http.Request) {
	grade, _ := strconv.Atoi(r.URL.Query().Get("grade"))
	items, err := s.fluency.ListTexts(r.Context(), actorFrom(r.Context()), grade)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) reviseFluencyText(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Grade     int      `json:"grade"`
		BNCCCodes []string `json:"bncc_codes"`
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Kind      string   `json:"kind"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	txt, err := s.fluency.ReviseText(r.Context(), actorFrom(r.Context()), r.PathValue("id"), appfluency.CreateTextInput{
		Grade: in.Grade, BNCCCodes: in.BNCCCodes, Title: in.Title, Body: in.Body, Kind: fluency.MaterialKind(in.Kind),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, txt)
}

func (s *Server) generateFluencyMaterial(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Grade int    `json:"grade"`
		Kind  string `json:"kind"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	got, err := s.fluency.GenerateMaterial(r.Context(), actorFrom(r.Context()), appfluency.GenerateMaterialInput{
		Grade: in.Grade, Kind: fluency.MaterialKind(in.Kind),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) publishFluencyText(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TextVersionID string `json:"text_version_id"`
	}
	_ = decodeJSONIfPresent(r, &in)
	ver, err := s.fluency.PublishText(r.Context(), actorFrom(r.Context()), r.PathValue("id"), in.TextVersionID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ver)
}

func (s *Server) createFluencySession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClassID            string   `json:"class_id"`
		StudentRef         string   `json:"student_ref"`
		WindowID           string   `json:"window_id"`
		TextVersionID      string   `json:"text_version_id"`
		Grade              int      `json:"grade"`
		AccessibilityFlags []string `json:"accessibility_flags"`
		ShowTimer          *bool    `json:"show_timer"`
		StartsAt           string   `json:"starts_at"`
		DueAt              string   `json:"due_at"`
		AssessmentType     string   `json:"assessment_type"`
		Words              []string `json:"words"`
		Text               string   `json:"text"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	startsAt, err := parseFluencyTime(in.StartsAt, "starts_at")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	dueAt, err := parseFluencyTime(in.DueAt, "due_at")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	sess, err := s.fluency.CreateSession(r.Context(), actorFrom(r.Context()), appfluency.CreateSessionInput{
		ClassID: in.ClassID, StudentRef: in.StudentRef, WindowID: in.WindowID,
		TextVersionID: in.TextVersionID, Grade: in.Grade, AccessibilityFlags: in.AccessibilityFlags,
		ShowTimer: in.ShowTimer, StartsAt: startsAt, DueAt: dueAt,
		AssessmentType: fluency.MaterialKind(in.AssessmentType), Words: in.Words, Text: in.Text,
		IdempotencyKey: key,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sessionJSON(sess, actorFrom(r.Context()).Role == lessonplan.RoleStudent))
}

func (s *Server) getFluencySession(w http.ResponseWriter, r *http.Request) {
	sess, err := s.fluency.GetSession(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.fluencySessionPayload(r, sess))
}

func (s *Server) fluencyUploadURL(w http.ResponseWriter, r *http.Request) {
	ticket, err := s.fluency.IssueUploadURL(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"upload_url": ticket.URL,
		"method":     ticket.Method,
		"signature":  ticket.Signature,
		"expires_at": ticket.ExpiresAt,
		"tenant_id":  ticket.TenantID,
	})
}

func (s *Server) putFluencyAudio(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20+1))
	if err != nil {
		s.writeError(w, r, lessonplan.Invalid("áudio ilegível"))
		return
	}
	ct := r.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	id := r.PathValue("id")
	if sig := r.URL.Query().Get("sig"); sig != "" {
		exp, err := appfluency.ParseUploadExp(r.URL.Query().Get("exp"))
		tenant := r.URL.Query().Get("tenant")
		if err != nil || !s.fluency.VerifyUploadTicket(tenant, id, sig, exp) {
			s.writeError(w, r, lessonplan.Forbidden("URL de upload inválida ou expirada"))
			return
		}
	}
	if err := s.fluency.PutAudio(r.Context(), actorFrom(r.Context()), id, body, ct); err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) completeFluencyUpload(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Checksum string `json:"checksum"`
	}
	_ = decodeJSONIfPresent(r, &in)
	sess, err := s.fluency.CompleteUpload(r.Context(), actorFrom(r.Context()), r.PathValue("id"), in.Checksum)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionJSON(sess, actorFrom(r.Context()).Role == lessonplan.RoleStudent))
}

func (s *Server) getFluencyReview(w http.ResponseWriter, r *http.Request) {
	sess, err := s.fluency.ReviewView(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.fluencySessionPayload(r, sess))
}

func (s *Server) patchFluencyReview(w http.ResponseWriter, r *http.Request) {
	var in fluency.TeacherReview
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	sess, err := s.fluency.Review(r.Context(), actorFrom(r.Context()), r.PathValue("id"), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionJSON(sess, false))
}

func (s *Server) consolidateFluency(w http.ResponseWriter, r *http.Request) {
	sess, err := s.fluency.Consolidate(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionJSON(sess, false))
}

func (s *Server) reprocessFluency(w http.ResponseWriter, r *http.Request) {
	sess, err := s.fluency.Reprocess(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionJSON(sess, false))
}

func (s *Server) cancelFluency(w http.ResponseWriter, r *http.Request) {
	sess, err := s.fluency.Cancel(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionJSON(sess, false))
}

func (s *Server) listFluencySessions(w http.ResponseWriter, r *http.Request) {
	items, err := s.fluency.ListSessions(r.Context(), actorFrom(r.Context()), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, sess := range items {
		out = append(out, s.fluencySessionPayload(r, sess))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) listFluencyQueue(w http.ResponseWriter, r *http.Request) {
	items, err := s.fluency.ListReviewQueue(r.Context(), actorFrom(r.Context()), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, sess := range items {
		out = append(out, sessionJSON(sess, false))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) fluencySessionPayload(r *http.Request, sess *fluency.Session) map[string]any {
	student := actorFrom(r.Context()).Role == lessonplan.RoleStudent
	out := sessionJSON(sess, student)
	if sess.MaterialBody != "" {
		out["text_body"] = sess.MaterialBody
		out["title"] = sess.MaterialTitle
		out["word_count"] = len(sess.Words)
		if out["word_count"] == 0 {
			out["word_count"] = fluency.CountWords(sess.MaterialBody)
		}
	} else if ver, err := s.fluency.GetTextVersion(r.Context(), actorFrom(r.Context()), sess.TextVersionID); err == nil {
		out["text_body"] = ver.Body
		out["title"] = ver.Title
		out["word_count"] = ver.WordCount
	}
	if !student {
		out["analysis_available"] = s.fluency.AnalysisAvailable()
		out["low_confidence"] = s.fluency.LowConfidence(r.Context(), sess.TenantID)
	}
	if student {
		out["accessibility_flags"] = sess.AccessibilityFlags
	}
	return out
}

func parseFluencyTime(raw, field string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, lessonplan.Invalid("data inválida", lessonplan.FieldError{Field: field, Reason: "invalid"})
	}
	return t, nil
}

func sessionJSON(sess *fluency.Session, student bool) map[string]any {
	out := map[string]any{
		"id": sess.ID, "state": sess.State, "class_id": sess.ClassID,
		"student_ref": sess.StudentRef, "text_version_id": sess.TextVersionID,
		"grade": sess.Grade, "window_id": sess.WindowID,
		"invalid_reason":  sess.InvalidReason,
		"assessment_type": string(fluency.NormalizeKind(sess.AssessmentType)),
		"show_timer":      sess.ShowTimer,
	}
	if !sess.StartsAt.IsZero() {
		out["starts_at"] = sess.StartsAt
	}
	if !sess.DueAt.IsZero() {
		out["due_at"] = sess.DueAt
	}
	if student {
		if !sess.CreatedAt.IsZero() {
			out["created_at"] = sess.CreatedAt
		}
		if accuracy, ok := studentAccuracy(sess); ok {
			out["accuracy_pct"] = accuracy
		}
		return out
	}
	out["ai_draft"] = sess.AIDraft
	out["current"] = sess.Current
	out["final_snapshot"] = sess.FinalSnapshot
	out["audio"] = sess.AudioMeta
	out["playback_url"] = "/v1/fluency/sessions/" + sess.ID + "/audio"
	out["created_at"] = sess.CreatedAt
	return out
}

func studentAccuracy(sess *fluency.Session) (float64, bool) {
	if sess == nil || sess.FinalSnapshot == nil {
		return 0, false
	}
	if sess.State != fluency.StateConsolidated && sess.State != fluency.StateAudioPurged {
		return 0, false
	}
	return sess.FinalSnapshot.Metrics.AccuracyPct, true
}

func (s *Server) getFluencyStudentProgress(w http.ResponseWriter, r *http.Request) {
	got, err := s.fluency.StudentProgress(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) getFluencyTextVersion(w http.ResponseWriter, r *http.Request) {
	ver, err := s.fluency.GetTextVersion(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ver)
}

func (s *Server) getFluencyAudio(w http.ResponseWriter, r *http.Request) {
	data, ct, err := s.fluency.Playback(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) getFluencyDashboard(w http.ResponseWriter, r *http.Request) {
	dash, err := s.fluency.Dashboard(r.Context(), actorFrom(r.Context()), r.URL.Query().Get("class_id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, dash)
}

func (s *Server) getFluencyThresholds(w http.ResponseWriter, r *http.Request) {
	ver, err := s.fluency.GetThresholds(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ver)
}

func (s *Server) publishFluencyThresholds(w http.ResponseWriter, r *http.Request) {
	var in fluency.Thresholds
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, r, err)
		return
	}
	ver, err := s.fluency.PublishThresholds(r.Context(), actorFrom(r.Context()), in)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, ver)
}
