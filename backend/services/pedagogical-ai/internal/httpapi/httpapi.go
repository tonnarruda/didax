// Package httpapi expõe o pedagogical-ai por HTTP (SPEC-004 §6, D-36).
//
// Os handlers só traduzem HTTP ↔ caso de uso. Autenticação, escola ativa em
// /api/v1/ai/** e platform admin no backoffice são do gateway; papéis, acesso e
// cobrança, dos casos de uso.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/app"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Service é o que os handlers precisam dos casos de uso.
type Service interface {
	Wallet(ctx context.Context, rc reqctx.RequestContext) (app.WalletView, error)
	BackofficeWallet(ctx context.Context, schoolID string) (app.WalletView, error)
	Grant(ctx context.Context, operatorID, schoolID string, credits int, reason string) (app.WalletView, error)
	SearchSkills(ctx context.Context, rc reqctx.RequestContext, q app.SkillQuery) ([]prompts.Skill, error)
	Clarify(ctx context.Context, rc reqctx.RequestContext, in domain.Briefing) (app.ClarifyResult, error)
	Generate(ctx context.Context, rc reqctx.RequestContext, in app.GenerateInput) (app.PlanResult, error)
	Transform(ctx context.Context, rc reqctx.RequestContext, in app.TransformInput) (app.TransformResult, error)
	Adapt(ctx context.Context, rc reqctx.RequestContext, planID string, action domain.AIAction) (app.TransformResult, error)
	Adaptations(ctx context.Context, rc reqctx.RequestContext, planID string) (app.PlanPage, error)
	CreateManual(ctx context.Context, rc reqctx.RequestContext, in app.ManualPlanInput) (domain.Plan, error)
	ListPlans(ctx context.Context, rc reqctx.RequestContext, q app.PlanQuery) (app.PlanPage, error)
	GetPlan(ctx context.Context, rc reqctx.RequestContext, id string) (domain.Plan, error)
	UpdatePlan(ctx context.Context, rc reqctx.RequestContext, id string, e domain.Edit, expectedVersion int) (domain.Plan, error)
	DeletePlan(ctx context.Context, rc reqctx.RequestContext, id string) error
	ActionDeadline() time.Duration
}

// Rotas (§6, D-36).
const (
	RouteWallet           = "GET /api/v1/ai/wallet"
	RouteBackofficeWallet = "GET /api/v1/backoffice/schools/{schoolId}/ai-wallet"
	RouteGrant            = "POST /api/v1/backoffice/schools/{schoolId}/ai-wallet/grants"
	RouteSkills           = "GET /api/v1/ai/bncc-skills"
	RouteClarify          = "POST /api/v1/ai/lesson-plans/clarify"
	RouteGenerate         = "POST /api/v1/ai/lesson-plans/generate"
	RouteCreatePlan       = "POST /api/v1/ai/lesson-plans"
	RouteListPlans        = "GET /api/v1/ai/lesson-plans"
	RouteGetPlan          = "GET /api/v1/ai/lesson-plans/{id}"
	RouteUpdatePlan       = "PATCH /api/v1/ai/lesson-plans/{id}"
	RouteDeletePlan       = "DELETE /api/v1/ai/lesson-plans/{id}"
	RouteTransform        = "POST /api/v1/ai/lesson-plans/{id}/ai/{action}"
	RouteAdapt            = "POST /api/v1/ai/lesson-plans/{id}/adaptations"
	RouteAdaptations      = "GET /api/v1/ai/lesson-plans/{id}/adaptations"
)

// Limites do multipart (FR-64): o JSON do briefing e dois arquivos.
const (
	IdempotencyHeader = "Idempotency-Key"
	// deadlineMargin sobra além do prazo da ação para gravar e responder.
	deadlineMargin = 30 * time.Second
	// uploadDeadline é o tempo para receber o multipart (o servidor dá 30 s).
	uploadDeadline = 2 * time.Minute
	maxMultipart   = 2*domain.MaxFileBytes + httpx.MaxBodyBytes + 64<<10
)

// Handlers é o conjunto de handlers HTTP da IA.
type Handlers struct {
	svc Service
}

// New cria os handlers.
func New(svc Service) *Handlers { return &Handlers{svc: svc} }

// Mount registra as rotas no roteador do gateway.
func (h *Handlers) Mount(r *gateway.Router) {
	r.HandleFunc(RouteWallet, h.wallet)
	r.HandleFunc(RouteBackofficeWallet, h.backofficeWallet)
	r.HandleFunc(RouteGrant, h.grant)
	r.HandleFunc(RouteSkills, h.skills)
	r.HandleFunc(RouteClarify, h.clarify)
	r.HandleFunc(RouteGenerate, h.generate)
	r.HandleFunc(RouteCreatePlan, h.createPlan)
	r.HandleFunc(RouteListPlans, h.listPlans)
	r.HandleFunc(RouteGetPlan, h.getPlan)
	r.HandleFunc(RouteUpdatePlan, h.updatePlan)
	r.HandleFunc(RouteDeletePlan, h.deletePlan)
	r.HandleFunc(RouteTransform, h.transform)
	r.HandleFunc(RouteAdapt, h.adapt)
	r.HandleFunc(RouteAdaptations, h.adaptations)
}

// --- utilidades ------------------------------------------------------------------------

func rcOf(r *http.Request) reqctx.RequestContext {
	rc, _ := reqctx.From(r.Context())
	return rc
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.DecodeJSON(r, dst); err != nil {
		httpx.WriteError(w, r, err)
		return false
	}
	return true
}

func reply[T any](w http.ResponseWriter, r *http.Request, status int, v T, err error) {
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, status, v)
}

// extendDeadline dá à ação de IA o prazo dela (BR-51): o servidor corta a
// escrita em 60 s, e uma ação pode levar até 3 × AI_TIMEOUT.
func (h *Handlers) extendDeadline(w http.ResponseWriter) {
	rc := http.NewResponseController(w)
	now := time.Now()
	_ = rc.SetReadDeadline(now.Add(uploadDeadline))
	_ = rc.SetWriteDeadline(now.Add(h.svc.ActionDeadline() + deadlineMargin))
}

func queryInt(r *http.Request, name string) (int, error) {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, errs.NewInvalid(name, errs.ReasonInvalidType)
	}
	return n, nil
}

// --- carteira (FR-59..FR-61) -------------------------------------------------------------

func (h *Handlers) wallet(w http.ResponseWriter, r *http.Request) {
	rc := rcOf(r)
	v, err := h.svc.Wallet(r.Context(), rc)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !domain.SeesFullWallet(rc.Role) {
		httpx.WriteJSON(w, http.StatusOK, TeacherWalletJSON{Period: v.Period, Available: v.Available})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, walletJSON(v))
}

func backofficeJSON(v app.WalletView) BackofficeWalletJSON {
	return BackofficeWalletJSON{WalletJSON: walletJSON(v), MonthCostUSD: float64(v.MonthCostMicroUSD) / 1e6, UnpricedCalls: v.UnpricedCalls}
}

func (h *Handlers) backofficeWallet(w http.ResponseWriter, r *http.Request) {
	v, err := h.svc.BackofficeWallet(r.Context(), r.PathValue("schoolId"))
	reply(w, r, http.StatusOK, backofficeJSON(v), err)
}

type grantBody struct {
	Credits int    `json:"credits"`
	Reason  string `json:"reason"`
}

func (h *Handlers) grant(w http.ResponseWriter, r *http.Request) {
	var b grantBody
	if !decode(w, r, &b) {
		return
	}
	v, err := h.svc.Grant(r.Context(), rcOf(r).UserID, r.PathValue("schoolId"), b.Credits, b.Reason)
	reply(w, r, http.StatusCreated, walletJSON(v), err)
}

// --- habilidades (FR-67) ------------------------------------------------------------------

func (h *Handlers) skills(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := queryInt(r, "limit")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var codes []string
	for _, c := range strings.Split(q.Get("codes"), ",") {
		if c = strings.TrimSpace(c); c != "" {
			codes = append(codes, c)
		}
	}
	out, err := h.svc.SearchSkills(r.Context(), rcOf(r), app.SkillQuery{ClassGroupID: q.Get("classGroupId"),
		SubjectID: q.Get("subjectId"), Q: q.Get("q"), Codes: codes, Limit: limit})
	reply(w, r, http.StatusOK, struct {
		Items []SkillJSON `json:"items"`
	}{skillsJSON(out)}, err)
}

// --- esclarecer e gerar (FR-63..FR-70) ------------------------------------------------------

// readBriefing lê o briefing em JSON ou em multipart (FR-64): parte payload com
// o JSON, bookFile e referenceFile. O tipo do arquivo é conferido pelos bytes
// no domínio; aqui só se lê até um byte além do limite.
func readBriefing(w http.ResponseWriter, r *http.Request) (domain.Briefing, error) {
	mt, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "multipart/form-data" {
		var b BriefingJSON
		if err := httpx.DecodeJSON(r, &b); err != nil {
			return domain.Briefing{}, err
		}
		return b.domain(), nil
	}
	if params["boundary"] == "" {
		return domain.Briefing{}, errs.NewBadRequest("multipart sem boundary")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxMultipart)
	mr, err := r.MultipartReader()
	if err != nil {
		return domain.Briefing{}, errs.Wrap(errs.BadRequest, "multipart mal formado", err)
	}
	var (
		b          domain.Briefing
		gotPayload bool
		files      = map[string]*domain.File{}
	)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.Briefing{}, multipartErr(err)
		}
		name := part.FormName()
		switch name {
		case "payload":
			var bj BriefingJSON
			req := &http.Request{Body: io.NopCloser(part)}
			if err := httpx.DecodeJSON(req, &bj); err != nil {
				return domain.Briefing{}, err
			}
			b, gotPayload = bj.domain(), true
		case "bookFile", "referenceFile":
			if files[name] != nil {
				return domain.Briefing{}, errs.NewInvalid(name, "duplicated")
			}
			data, err := io.ReadAll(io.LimitReader(part, domain.MaxFileBytes+1))
			if err != nil {
				return domain.Briefing{}, multipartErr(err)
			}
			files[name] = &domain.File{Name: part.FileName(), Data: data}
		default:
			return domain.Briefing{}, errs.NewInvalid(name, errs.ReasonUnknownField)
		}
		_ = part.Close()
	}
	if !gotPayload {
		return domain.Briefing{}, errs.NewInvalid("payload", errs.ReasonRequired)
	}
	b.BookFile, b.ReferenceFile = files["bookFile"], files["referenceFile"]
	return b, nil
}

func multipartErr(err error) error {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return errs.NewBadRequest("corpo da requisição grande demais")
	}
	return errs.Wrap(errs.BadRequest, "multipart mal formado", err)
}

func (h *Handlers) clarify(w http.ResponseWriter, r *http.Request) {
	h.extendDeadline(w)
	b, err := readBriefing(w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := h.svc.Clarify(r.Context(), rcOf(r), b)
	reply(w, r, http.StatusOK, clarifyJSON(res), err)
}

func wantsStream(r *http.Request) bool {
	return r.URL.Query().Get("stream") == "1" || strings.Contains(r.Header.Get("Accept"), "text/event-stream")
}

func (h *Handlers) generate(w http.ResponseWriter, r *http.Request) {
	h.extendDeadline(w)
	b, err := readBriefing(w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in := app.GenerateInput{Briefing: b, IdempotencyKey: strings.TrimSpace(r.Header.Get(IdempotencyHeader))}
	var sse *eventStream
	if wantsStream(r) {
		sse = &eventStream{w: w, rc: http.NewResponseController(w)}
		in.Progress = sse.progress
	}
	res, err := h.svc.Generate(r.Context(), rcOf(r), in)
	status := http.StatusCreated
	if res.Replayed {
		status = http.StatusOK
	}
	if sse != nil && sse.started {
		sse.finish(r, status, planResultJSON(res, ""), err)
		return
	}
	reply(w, r, status, planResultJSON(res, ""), err)
}

// eventStream é a resposta em SSE da FR-69. Só começa no primeiro progresso:
// até lá, erro sai como JSON comum, com o status certo.
type eventStream struct {
	w       http.ResponseWriter
	rc      *http.ResponseController
	started bool
	failed  bool
}

func (s *eventStream) send(event string, v any) {
	if s.failed {
		return
	}
	data, err := json.Marshal(v)
	if err == nil {
		_, err = io.WriteString(s.w, "event: "+event+"\ndata: "+string(data)+"\n\n")
	}
	if err == nil {
		err = s.rc.Flush()
	}
	s.failed = err != nil // cliente foi embora: o resto é descartado
}

func (s *eventStream) progress(section string) {
	if !s.started {
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Accel-Buffering", "no") // proxy não segura o stream
		s.started = true                 // o 200 sai com o primeiro evento
	}
	s.send("progress", map[string]string{"section": section})
}

// StreamErrorJSON é o evento error do SSE.
type StreamErrorJSON struct {
	Error  httpx.ErrorPayload `json:"error"`
	Status int                `json:"status"`
}

func (s *eventStream) finish(r *http.Request, status int, v PlanResultJSON, err error) {
	if err == nil {
		s.send("plan", v)
		return
	}
	// mesma tradução do WriteError, sem reescrever o cabeçalho já enviado
	rec := newRecorder()
	httpx.WriteError(rec, r, err)
	var body httpx.ErrorBody
	_ = json.Unmarshal(rec.body, &body)
	s.send("error", StreamErrorJSON{Error: body.Error, Status: rec.status})
}

// recorder captura o que o WriteError escreveria.
type recorder struct {
	header http.Header
	status int
	body   []byte
}

func newRecorder() *recorder { return &recorder{header: http.Header{}} }

func (r *recorder) Header() http.Header         { return r.header }
func (r *recorder) WriteHeader(code int)        { r.status = code }
func (r *recorder) Write(b []byte) (int, error) { r.body = append(r.body, b...); return len(b), nil }

// --- ações sobre o plano (FR-71..FR-73) ---------------------------------------------------

type transformBody struct {
	ExpectedVersion *int   `json:"expectedVersion"`
	Section         string `json:"section"`
	Instruction     string `json:"instruction"`
}

func (h *Handlers) transform(w http.ResponseWriter, r *http.Request) {
	h.extendDeadline(w)
	var b transformBody
	if !decode(w, r, &b) {
		return
	}
	if b.ExpectedVersion == nil {
		httpx.WriteError(w, r, errs.NewInvalid("expectedVersion", errs.ReasonRequired))
		return
	}
	res, err := h.svc.Transform(r.Context(), rcOf(r), app.TransformInput{PlanID: r.PathValue("id"),
		Action: domain.AIAction(r.PathValue("action")), Section: domain.Section(b.Section), Instruction: b.Instruction,
		ExpectedVersion: *b.ExpectedVersion})
	reply(w, r, http.StatusOK, planResultJSON(res.PlanResult, res.Summary), err)
}

type adaptBody struct {
	Action string `json:"action"`
}

func (h *Handlers) adapt(w http.ResponseWriter, r *http.Request) {
	h.extendDeadline(w)
	var b adaptBody
	if !decode(w, r, &b) {
		return
	}
	res, err := h.svc.Adapt(r.Context(), rcOf(r), r.PathValue("id"), domain.AIAction(b.Action))
	status := http.StatusCreated
	if res.Replayed {
		status = http.StatusOK
	}
	reply(w, r, status, planResultJSON(res.PlanResult, res.Summary), err)
}

func (h *Handlers) adaptations(w http.ResponseWriter, r *http.Request) {
	page, err := h.svc.Adaptations(r.Context(), rcOf(r), r.PathValue("id"))
	reply(w, r, http.StatusOK, planPageJSON(page), err)
}

// --- planos gravados (FR-74..FR-76) ---------------------------------------------------------

type manualBody struct {
	ClassGroupID    string       `json:"classGroupId"`
	SubjectID       string       `json:"subjectId"`
	Kind            string       `json:"kind"`
	Title           string       `json:"title"`
	DurationMinutes int          `json:"durationMinutes"`
	Content         *ContentJSON `json:"content"`
	Annual          *AnnualJSON  `json:"annual"`
}

func (h *Handlers) createPlan(w http.ResponseWriter, r *http.Request) {
	var b manualBody
	if !decode(w, r, &b) {
		return
	}
	in := app.ManualPlanInput{ClassGroupID: b.ClassGroupID, SubjectID: b.SubjectID, ManualInput: domain.ManualInput{
		Kind: domain.Kind(b.Kind), Title: b.Title, DurationMinutes: b.DurationMinutes, Annual: b.Annual.domain()}}
	if b.Content != nil {
		in.Content = b.Content.domain()
	}
	p, err := h.svc.CreateManual(r.Context(), rcOf(r), in)
	reply(w, r, http.StatusCreated, planJSON(p, true), err)
}

func (h *Handlers) listPlans(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := queryInt(r, "limit")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, err := h.svc.ListPlans(r.Context(), rcOf(r), app.PlanQuery{ClassGroupID: q.Get("classGroupId"),
		SubjectID: q.Get("subjectId"), Kind: domain.Kind(q.Get("kind")), Origin: domain.Origin(q.Get("origin")),
		Cursor: q.Get("cursor"), Limit: limit})
	reply(w, r, http.StatusOK, planPageJSON(page), err)
}

func (h *Handlers) getPlan(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.GetPlan(r.Context(), rcOf(r), r.PathValue("id"))
	reply(w, r, http.StatusOK, planJSON(p, true), err)
}

type patchBody struct {
	ExpectedVersion *int         `json:"expectedVersion"`
	Title           *string      `json:"title"`
	DurationMinutes *int         `json:"durationMinutes"`
	Content         *ContentJSON `json:"content"`
	Annual          *AnnualJSON  `json:"annual"`
}

func (h *Handlers) updatePlan(w http.ResponseWriter, r *http.Request) {
	var b patchBody
	if !decode(w, r, &b) {
		return
	}
	if b.ExpectedVersion == nil {
		httpx.WriteError(w, r, errs.NewInvalid("expectedVersion", errs.ReasonRequired))
		return
	}
	e := domain.Edit{Title: b.Title, DurationMinutes: b.DurationMinutes, Annual: b.Annual.domain()}
	if b.Content != nil {
		c := b.Content.domain()
		e.Content = &c
	}
	p, err := h.svc.UpdatePlan(r.Context(), rcOf(r), r.PathValue("id"), e, *b.ExpectedVersion)
	reply(w, r, http.StatusOK, planJSON(p, true), err)
}

func (h *Handlers) deletePlan(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeletePlan(r.Context(), rcOf(r), r.PathValue("id")); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
