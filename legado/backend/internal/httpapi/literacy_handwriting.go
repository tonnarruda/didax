package httpapi

import (
	"io"
	"net/http"
	"strconv"

	appliteracy "github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Produção manuscrita (SPEC-023 Entrega F).

// maxHandwritingBody é o corpo máximo do upload: 4 fotos de 15 MB (ou um PDF
// de 20 MB) e a margem do multipart.
const maxHandwritingBody = 4*appliteracy.MaxImageBytes + (1 << 20)

func (s *Server) uploadHandwriting(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxHandwritingBody)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		s.writeError(w, r, lessonplan.Invalid("envio inválido ou grande demais (até 4 fotos de 15 MB ou um PDF de 20 MB)",
			lessonplan.FieldError{Field: "files", Reason: "invalid"}))
		return
	}
	headers := r.MultipartForm.File["files"]
	files := make([]appliteracy.UploadFile, 0, len(headers))
	for _, h := range headers {
		f, err := h.Open()
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("arquivo ilegível", lessonplan.FieldError{Field: "files", Reason: "invalid"}))
			return
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			s.writeError(w, r, lessonplan.Invalid("arquivo ilegível", lessonplan.FieldError{Field: "files", Reason: "invalid"}))
			return
		}
		files = append(files, appliteracy.UploadFile{Data: data, Name: h.Filename})
	}
	actor := actorFrom(r.Context())
	sub, err := s.literacy.UploadHandwriting(r.Context(), actor, r.PathValue("id"), files)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, isTeacherView(actor)))
}

func (s *Server) validateTranscription(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	sub, err := s.literacy.ValidateTranscription(r.Context(), actor, r.PathValue("id"), req.Content)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, isTeacherView(actor)))
}

func (s *Server) getHandwritingFile(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		s.writeError(w, r, lessonplan.NotFound("arquivo não encontrado"))
		return
	}
	data, ct, err := s.literacy.GetFile(r.Context(), actorFrom(r.Context()), r.PathValue("id"), n)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(data)
}

func (s *Server) teacherOpenSubmission(w http.ResponseWriter, r *http.Request) {
	sub, err := s.literacy.TeacherOpenSubmission(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.PathValue("student"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toLitSubmissionJSON(sub, true))
}
