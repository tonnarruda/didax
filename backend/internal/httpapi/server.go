// Package httpapi expõe o módulo Plano de Aula por HTTP.
//
// Roteamento com o ServeMux do Go 1.22 — o módulo tem ~22 rotas e nenhuma
// necessidade que justifique um framework (plan.md D1).
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Server atende as rotas do módulo.
type Server struct {
	svc     *plans.Service
	classes *classes.Service
	auth    Authenticator
	bncc    *bncc.Catalog
	log     *slog.Logger
}

// NewServer monta o servidor. catalog pode ser nil (busca BNCC devolve lista vazia).
// classesSvc pode ser nil (rotas de turma respondem indisponível).
func NewServer(svc *plans.Service, auth Authenticator, log *slog.Logger, catalog *bncc.Catalog, classesSvc *classes.Service) *Server {
	if log == nil {
		log = slog.Default()
	}
	return &Server{svc: svc, classes: classesSvc, auth: auth, bncc: catalog, log: log}
}

// Handler devolve o roteador com os middlewares aplicados.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Health check e documentação ficam fora da autenticação: o orquestrador não
	// tem token, e o Swagger UI precisa buscar a especificação antes de haver
	// credencial.
	mux.HandleFunc("GET /v1/healthz", s.health)
	mux.HandleFunc("GET /v1/openapi.yaml", s.spec)
	mux.HandleFunc("GET /docs", s.docs)
	mux.HandleFunc("GET /docs/", s.docs)

	authed := http.NewServeMux()

	authed.HandleFunc("GET /v1/lesson-plans/onboarding", s.onboarding)
	authed.HandleFunc("GET /v1/bncc/skills", s.searchBNCC)

	authed.HandleFunc("POST /v1/lesson-plans", s.create)
	authed.HandleFunc("POST /v1/lesson-plans/generate", s.generate)
	authed.HandleFunc("GET /v1/lesson-plans", s.list)
	authed.HandleFunc("GET /v1/lesson-plans/{id}", s.get)
	authed.HandleFunc("PATCH /v1/lesson-plans/{id}", s.update)
	authed.HandleFunc("DELETE /v1/lesson-plans/{id}", s.trash)

	// "trash" é literal e vence "{id}" no ServeMux. Os IDs de plano são UUID,
	// então nenhum plano fica inalcançável por causa desta rota.
	authed.HandleFunc("POST /v1/lesson-plans/trash/empty", s.emptyTrash)
	authed.HandleFunc("DELETE /v1/lesson-plans/{id}/purge", s.purge)

	authed.HandleFunc("POST /v1/lesson-plans/{id}/publish", s.publish)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/duplicate", s.duplicate)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/archive", s.archive)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/unarchive", s.unarchive)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/restore", s.restore)

	authed.HandleFunc("PUT /v1/lesson-plans/{id}/favorite", s.favorite(true))
	authed.HandleFunc("DELETE /v1/lesson-plans/{id}/favorite", s.favorite(false))

	// A rota de diff precede a de {number} porque "diff" casaria como número
	// inválido — o ServeMux resolve pelo padrão mais específico, mas manter a
	// ordem explícita deixa a intenção clara para quem lê.
	authed.HandleFunc("GET /v1/lesson-plans/{id}/versions/diff", s.diffVersions)
	authed.HandleFunc("GET /v1/lesson-plans/{id}/versions", s.listVersions)
	authed.HandleFunc("GET /v1/lesson-plans/{id}/versions/{number}", s.getVersion)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/versions/{number}/restore", s.restoreVersion)

	authed.HandleFunc("POST /v1/lesson-plans/{id}/shares", s.share)
	authed.HandleFunc("DELETE /v1/lesson-plans/{id}/shares/{shareId}", s.unshare)

	authed.HandleFunc("GET /v1/lesson-plans/{id}/export", s.export)
	authed.HandleFunc("POST /v1/lesson-plans/{id}/ai/{action}", s.applyAI)

	authed.HandleFunc("POST /v1/classes", s.createClass)
	authed.HandleFunc("GET /v1/classes", s.listClasses)
	authed.HandleFunc("GET /v1/classes/{id}", s.getClass)
	authed.HandleFunc("PATCH /v1/classes/{id}", s.updateClass)
	authed.HandleFunc("DELETE /v1/classes/{id}", s.deleteClass)
	authed.HandleFunc("POST /v1/classes/{id}/students", s.addStudent)
	authed.HandleFunc("DELETE /v1/classes/{id}/students/{studentId}", s.removeStudent)

	mux.Handle("/", s.authenticate(authed))

	return s.recoverPanic(s.logRequests(mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) searchBNCC(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	subject := strings.TrimSpace(r.URL.Query().Get("subject"))
	grade := strings.TrimSpace(r.URL.Query().Get("grade"))
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			s.writeError(w, r, lessonplan.Invalid("limite inválido",
				lessonplan.FieldError{Field: "limit", Reason: "invalid"}))
			return
		}
		limit = n
	}
	items := s.bncc.Search(bncc.Query{
		Q: q, Subject: subject, Grade: grade, Limit: limit,
	})
	if items == nil {
		items = []bncc.Skill{}
	}
	// Resposta enxuta para o autocomplete do wizard.
	out := make([]map[string]string, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]string{
			"code": it.Code, "description": it.Description,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// ------------------------------------------------------------------ criação --

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Create(r.Context(), actorFrom(r.Context()), req.toInput())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPlanResponse(p))
}

func (s *Server) generate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Generate(r.Context(), actorFrom(r.Context()), req.toWizard())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPlanResponse(p))
}

func (s *Server) duplicate(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Duplicate(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPlanResponse(p))
}

// ------------------------------------------------------------------ leitura --

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Get(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	q, err := parseQuery(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	page, err := s.svc.List(r.Context(), actorFrom(r.Context()), q)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]planResponse, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, newPlanResponse(p))
	}
	writeJSON(w, http.StatusOK, listResponse{
		Items: items, Total: page.Total, NextCursor: page.NextCursor,
	})
}

func (s *Server) onboarding(w http.ResponseWriter, r *http.Request) {
	ob, err := s.svc.Onboarding(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, onboardingResponse{
		FirstAccess: ob.FirstAccess, OwnedPlanCount: ob.OwnedPlanCount,
	})
}

// parseQuery lê os filtros da query string — FR-19 a FR-21.
func parseQuery(r *http.Request) (lessonplan.Query, error) {
	v := r.URL.Query()

	q := lessonplan.Query{
		Subject:      v.Get("subject"),
		Grade:        v.Get("grade"),
		ClassID:      v.Get("class_id"),
		Origin:       lessonplan.Origin(v.Get("origin")),
		Text:         v.Get("q"),
		FavoriteOnly: v.Get("favorite") == "true",
		SharedOnly:   v.Get("shared") == "true",
	}

	if raw := v.Get("year"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return q, lessonplan.Invalid("ano inválido",
				lessonplan.FieldError{Field: "year", Reason: "not_a_number"})
		}
		q.Year = n
	}
	if raw := v.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return q, lessonplan.Invalid("limite inválido",
				lessonplan.FieldError{Field: "limit", Reason: "not_a_number"})
		}
		q.Limit = n
	}
	for _, raw := range v["status"] {
		for _, s := range strings.Split(raw, ",") {
			if s = strings.TrimSpace(s); s != "" {
				q.Statuses = append(q.Statuses, lessonplan.Status(s))
			}
		}
	}

	cursor, err := lessonplan.DecodeCursor(v.Get("cursor"))
	if err != nil {
		return q, err
	}
	q.Cursor = cursor
	return q, nil
}

// ------------------------------------------------------------------- edição --

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req updateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.Update(r.Context(), actorFrom(r.Context()), id, req.toInput())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) favorite(value bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := planID(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		p, err := s.svc.SetFavorite(r.Context(), actorFrom(r.Context()), id, value)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, newPlanResponse(p))
	}
}

// ------------------------------------------------------------ ciclo de vida --

// transition é a assinatura comum das transições de estado do serviço.
type transition func(ctx context.Context, actor lessonplan.Actor, id string) (*lessonplan.Plan, error)

// lifecycle reduz a repetição dos handlers que só chamam uma transição.
func (s *Server) lifecycle(w http.ResponseWriter, r *http.Request, fn transition) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := fn(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) publish(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Publish)
}

func (s *Server) archive(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Archive)
}

func (s *Server) unarchive(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Unarchive)
}

func (s *Server) trash(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Trash)
}

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	s.lifecycle(w, r, s.svc.Restore)
}

// purge apaga o plano e o histórico em definitivo — FR-37.
func (s *Server) purge(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.svc.Purge(r.Context(), actorFrom(r.Context()), id); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// emptyTrash apaga em definitivo tudo o que está na lixeira do ator — FR-37.
func (s *Server) emptyTrash(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.EmptyTrash(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"purged": n})
}

// ------------------------------------------------------------------ versões --

func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	versions, err := s.svc.Versions(r.Context(), actorFrom(r.Context()), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]versionSummary, 0, len(versions))
	for _, v := range versions {
		items = append(items, newVersionSummary(v))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	number, err := pathInt(r, "number")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.svc.Version(r.Context(), actorFrom(r.Context()), id, number)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newVersionResponse(v))
}

func (s *Server) restoreVersion(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	number, err := pathInt(r, "number")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.svc.RestoreVersion(r.Context(), actorFrom(r.Context()), id, number)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newPlanResponse(p))
}

func (s *Server) diffVersions(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	from, err := queryInt(r, "from")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	to, err := queryInt(r, "to")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	diff, err := s.svc.DiffVersions(r.Context(), actorFrom(r.Context()), id, from, to)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newDiffResponse(diff))
}

// ------------------------------------------------------ compartilhamento -----

func (s *Server) share(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req shareRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	share, err := s.svc.Share(r.Context(), actorFrom(r.Context()), id, req.toInput())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newShareResponses([]lessonplan.Share{*share})[0])
}

func (s *Server) unshare(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	err = s.svc.Unshare(r.Context(), actorFrom(r.Context()), id, r.PathValue("shareId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------------------- export --

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	format := lessonplan.ExportFormat(r.URL.Query().Get("format"))
	out, err := s.svc.Export(r.Context(), actorFrom(r.Context()), id, format)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", out.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Body)
}

// ----------------------------------------------------------------------- IA --

func (s *Server) applyAI(w http.ResponseWriter, r *http.Request) {
	id, err := planID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req aiRequest
	// O corpo é opcional: as ações delegadas não precisam de nada além da rota.
	if r.ContentLength > 0 {
		if err := decodeJSON(r, &req); err != nil {
			s.writeError(w, r, err)
			return
		}
	}

	res, err := s.svc.ApplyAI(r.Context(), actorFrom(r.Context()), id, plans.AIInput{
		Action:          lessonplan.AIAction(r.PathValue("action")),
		Section:         lessonplan.Section(req.Section),
		Instruction:     req.Instruction,
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}

	// FR-33 — ação delegada devolve 202 e a semente do outro módulo.
	if res.Handoff != nil {
		writeJSON(w, http.StatusAccepted, aiHandoffBody{Handoff: newHandoffResponse(res.Handoff)})
		return
	}
	writeJSON(w, http.StatusOK, aiPlanBody{
		Plan: newPlanResponse(res.Plan), Summary: res.Summary,
	})
}

// ---------------------------------------------------------------- auxiliares --

func pathInt(r *http.Request, name string) (int, error) {
	raw := r.PathValue(name)
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, lessonplan.Invalid(name+" inválido",
			lessonplan.FieldError{Field: name, Reason: "not_a_number"})
	}
	return n, nil
}

func queryInt(r *http.Request, name string) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, lessonplan.Invalid(name+" é obrigatório",
			lessonplan.FieldError{Field: name, Reason: "required"})
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, lessonplan.Invalid(name+" inválido",
			lessonplan.FieldError{Field: name, Reason: "not_a_number"})
	}
	return n, nil
}

// ------------------------------------------------------------- middlewares ---

// logRequests registra método, rota, status e duração.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.InfoContext(r.Context(), "http",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Duration("duration", time.Since(start)))
	})
}

// recoverPanic evita que um pânico num handler derrube o processo inteiro e deixe
// o professor sem API.
func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.ErrorContext(r.Context(), "pânico no handler",
					slog.String("path", r.URL.Path), slog.Any("panic", v))
				writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorPayload{
					Code: string(lessonplan.CodeInternal), Message: "erro interno", Retryable: true,
				}})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.written {
		r.status = status
		r.written = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.written = true
	return r.ResponseWriter.Write(b)
}
