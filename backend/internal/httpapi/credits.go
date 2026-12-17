package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// SPEC-018: a rota de IA reserva os créditos da ação antes de chamar a IA e
// guarda a reserva no contexto; qualquer resposta de erro na mesma requisição
// devolve o crédito (princípio 3: sem conteúdo, sem cobrança).

type chargeKey struct{}

// aiCharge é a reserva de créditos de uma requisição.
type aiCharge struct {
	mu       sync.Mutex
	res      appcredits.Reservation
	refunded int // créditos já devolvidos
	released int // usos por bloco já devolvidos ao contador do professor
}

// mustWeight garante, ao montar o roteador, que a funcionalidade da rota tem
// peso de créditos (CR-01): rota de IA sem peso derruba o servidor e qualquer
// teste que monte o Handler, em vez de virar IA de graça.
func mustWeight(f usage.Feature) {
	if _, ok := credits.Weight(f); !ok {
		panic(fmt.Sprintf("httpapi: funcionalidade de IA %q sem peso de créditos (SPEC-018 CR-01)", f))
	}
}

func newChargeKey() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "crd_" + hex.EncodeToString(b[:])
}

// creditsChangedHeader avisa o app de que a resposta mexeu no saldo de
// créditos: o selo e o cartão de créditos recarregam na hora, em vez de
// esperar a próxima consulta periódica.
const creditsChangedHeader = "X-Didax-Credits-Changed"

func markCreditsChanged(w http.ResponseWriter) { w.Header().Set(creditsChangedHeader, "1") }

// changesCredits marca a resposta de uma rota que cobra crédito fora do
// chargeAI (a fila do Letramento cobra ao enfileirar).
func changesCredits(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		markCreditsChanged(w)
		h(w, r)
	}
}

// chargeAI reserva os créditos da ação (CR-06). Sem serviço de créditos ligado
// (testes antigos, desenvolvimento), segue sem cobrar. Sem saldo no modo ativo,
// responde 402 e devolve ok=false.
func (s *Server) chargeAI(w http.ResponseWriter, r *http.Request, actor lessonplan.Actor, feature usage.Feature, units int) (*http.Request, bool) {
	if s.credits == nil {
		return r, true
	}
	res, err := s.credits.Reserve(r.Context(), appcredits.ReserveInput{
		TenantID: actor.TenantID, UserID: actor.UserID, Feature: feature, Units: units, Key: newChargeKey(),
	})
	if err != nil {
		s.writeError(w, r, err)
		return r, false
	}
	markCreditsChanged(w)
	return r.WithContext(context.WithValue(r.Context(), chargeKey{}, &aiCharge{res: res})), true
}

// refundCharge devolve o que falta devolver da reserva da requisição. É
// chamado por writeError: toda resposta de erro numa rota cobrada devolve.
func (s *Server) refundCharge(r *http.Request) {
	c, ok := r.Context().Value(chargeKey{}).(*aiCharge)
	if !ok || s.credits == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	left := c.res.Credits - c.refunded
	// Cobrança por bloco: os usos voltam ao contador e só se devolve o bloco
	// que deixou de existir (o bloco pode seguir pago por outra ação).
	if c.res.BlockSize > 1 {
		if units := c.res.BlockUses - c.released; units > 0 {
			amount, err := s.credits.ReleaseBlockUses(context.WithoutCancel(r.Context()), c.res, units)
			if err != nil {
				s.log.ErrorContext(r.Context(), "créditos: devolução de usos por bloco falhou",
					slog.String("tenant", c.res.TenantID), slog.String("key", c.res.Key), slog.String("error", err.Error()))
				return
			}
			c.released += units
			left = min(left, amount)
		} else {
			left = 0
		}
	}
	if left <= 0 {
		return
	}
	// Tag "rest" separa este estorno dos parciais por arquivo (refundUnits).
	tag := ""
	if c.refunded > 0 {
		tag = "rest"
	}
	// WithoutCancel: o erro pode ser justamente o cliente ter desistido.
	if err := s.credits.Refund(context.WithoutCancel(r.Context()), c.res, left, tag); err != nil {
		s.log.ErrorContext(r.Context(), "créditos: devolução falhou",
			slog.String("tenant", c.res.TenantID), slog.String("key", c.res.Key), slog.String("error", err.Error()))
		return
	}
	c.refunded = c.res.Credits
}

// refundUnits devolve o peso de units unidades da reserva (um arquivo da
// correção por foto que falhou). tag identifica a unidade: repetir não devolve
// em dobro.
func (s *Server) refundUnits(r *http.Request, units int, tag string) {
	c, ok := r.Context().Value(chargeKey{}).(*aiCharge)
	if !ok || s.credits == nil || units < 1 {
		return
	}
	// Peso da tabela que cobrou a ação: se o backoffice mudou o peso depois
	// da reserva, a devolução continua igual ao que foi cobrado (CR-21).
	// Sem o peso na reserva, usa o vigente; o teto abaixo impede devolver
	// mais do que foi reservado.
	weight := c.res.UnitWeight
	if weight <= 0 {
		if t, err := s.credits.CurrentWeights(r.Context()); err == nil {
			weight, _ = t.Weight(c.res.Feature)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	amount := weight * units
	if c.res.BlockSize > 1 {
		units = min(units, c.res.BlockUses-c.released)
		if units < 1 {
			return
		}
		var err error
		amount, err = s.credits.ReleaseBlockUses(context.WithoutCancel(r.Context()), c.res, units)
		if err != nil {
			s.log.ErrorContext(r.Context(), "créditos: devolução de usos por bloco falhou",
				slog.String("tenant", c.res.TenantID), slog.String("key", c.res.Key), slog.String("error", err.Error()))
			return
		}
		c.released += units
	}
	if amount > c.res.Credits-c.refunded {
		amount = c.res.Credits - c.refunded
	}
	if amount <= 0 {
		return
	}
	if err := s.credits.Refund(context.WithoutCancel(r.Context()), c.res, amount, "unit:"+tag); err != nil {
		s.log.ErrorContext(r.Context(), "créditos: devolução parcial falhou",
			slog.String("tenant", c.res.TenantID), slog.String("key", c.res.Key), slog.String("error", err.Error()))
		return
	}
	c.refunded += amount
}

// ------------------------------------------------------------- GET /ai/credits --

type creditGrantResponse struct {
	ID        string `json:"id"`
	Credits   int    `json:"credits"`
	Remaining int    `json:"remaining"`
	ExpiresAt string `json:"expires_at"`
}

type creditUserResponse struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Credits int    `json:"credits"`
}

type creditFeatureResponse struct {
	Feature string `json:"feature"`
	Credits int    `json:"credits"`
}

type creditTeacherResponse struct {
	UserID      string                  `json:"user_id"`
	Name        string                  `json:"name"`
	Active      bool                    `json:"active"`
	Credits     int                     `json:"credits"`
	PrevCredits int                     `json:"prev_credits"`
	ByFeature   []creditFeatureResponse `json:"by_feature"`
	// Subjects são as disciplinas das turmas do professor, para a linha da tabela.
	Subjects []string `json:"subjects"`
	// Liberação mensal (CR-18): cap é o que a coordenação liberou por mês
	// (cap_source liberado) ou 0 (aguardando); extra é o crédito extra antigo
	// ainda valendo no mês.
	Cap       int    `json:"cap"`
	CapSource string `json:"cap_source"`
	// Moved é o saldo das transferências do mês: + recebeu, − enviou (CR-19).
	Moved      int  `json:"moved"`
	Extra      int  `json:"extra"`
	CapReached bool `json:"cap_reached"`
}

type creditStaffResponse struct {
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Credits int    `json:"credits"`
}

type creditsResponse struct {
	Period    string                  `json:"period"`
	Mode      string                  `json:"mode"`
	Allowance int                     `json:"allowance"`
	Used      int                     `json:"used"`
	Available int                     `json:"available"`
	Blocked   bool                    `json:"blocked"`
	Grants    []creditGrantResponse   `json:"grants"`
	ByUser    []creditUserResponse    `json:"by_user"`
	ByFeature []creditFeatureResponse `json:"by_feature"`
	// SPEC-018 CR-11: todos os professores (inclusive sem uso), com o mês
	// anterior e o detalhe por funcionalidade; coordenação à parte.
	PrevPeriod string                  `json:"prev_period"`
	ByTeacher  []creditTeacherResponse `json:"by_teacher"`
	Staff      []creditStaffResponse   `json:"staff"`
	// CreditsPerAction é quanto custa cada ação, em créditos, por funcionalidade.
	CreditsPerAction map[string]int `json:"credits_per_action"`
	// CreditsPerUnits: ação cobrada por quantidade, o peso vale a cada N
	// (questões por lote, folhas ou entregas por bloco).
	CreditsPerUnits map[string]int `json:"credits_per_units"`
	// Pool: o que a escola tem por mês para liberar (franquia + pacotes);
	// allocated: a soma liberada aos professores ativos (CR-18);
	// inactive_spent: o gasto do mês de professores já desativados, que não
	// volta para liberar até o mês virar.
	Pool              int `json:"pool"`
	Allocated         int `json:"allocated"`
	InactiveSpent     int `json:"inactive_spent"`
	ActiveTeachers    int `json:"active_teachers"`
	PackagesAvailable int `json:"packages_available"`
	// DefaultCap: liberação padrão do contrato por professor (SPEC-024 CP-05).
	DefaultCap int `json:"default_cap"`
}

// getAICredits é o saldo de créditos da escola (CR-11). Coordenação e
// administração veem tudo; professor vê só se está bloqueado e o disponível;
// aluno não tem acesso. Nenhum valor em dinheiro.
func (s *Server) getAICredits(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if lessonplan.IsStudent(actor) {
		s.writeError(w, r, lessonplan.Forbidden("créditos de IA disponíveis apenas para a escola"))
		return
	}
	if s.credits == nil {
		s.writeError(w, r, errFeatureDisabled("créditos de IA não configurados"))
		return
	}
	if actor.Role == lessonplan.RoleProfessor {
		b, err := s.credits.Balance(r.Context(), actor.TenantID)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		st, err := s.credits.TeacherStatus(r.Context(), actor.TenantID, actor.UserID)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		// blocked: a escola sem saldo; teacher_blocked: o próprio teto (CR-18).
		// my_base + my_extra é o que o professor tem no mês; my_remaining é o que
		// ainda pode gastar (no modo ativo, nunca mais que o saldo da escola).
		total := max(st.Base+st.Moved, 0) + st.Extra
		remaining := max(total-st.Used, 0)
		if b.Mode == school.CreditsActive {
			remaining = min(remaining, b.Available)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"blocked": b.Blocked, "available": b.Available, "mode": string(b.Mode), "period": b.Period,
			"teacher_blocked": st.Blocked, "my_cap": st.Cap, "my_used": st.Used,
			"my_base": st.Base, "my_moved": st.Moved, "my_extra": st.Extra, "my_source": st.Source, "my_remaining": remaining,
			"credits_per_action": s.creditsPerAction(r),
			"credits_per_units":  creditsPerUnits(),
		})
		return
	}
	u, err := s.credits.Usage(r.Context(), actor.TenantID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := creditsResponse{
		CreditsPerAction: s.creditsPerAction(r),
		CreditsPerUnits:  creditsPerUnits(),
		Period:           u.Period, Mode: string(u.Mode),
		Allowance: u.Allowance, Used: u.Used, Available: u.Available, Blocked: u.Blocked,
		Grants: make([]creditGrantResponse, 0, len(u.Grants)),
		ByUser: make([]creditUserResponse, 0, len(u.ByUser)), ByFeature: make([]creditFeatureResponse, 0, len(u.ByFeature)),
	}
	for _, g := range u.Grants {
		out.Grants = append(out.Grants, creditGrantResponse{ID: g.ID, Credits: g.Credits, Remaining: g.Remaining, ExpiresAt: g.ExpiresAt.Format("2006-01-02")})
	}
	for _, x := range u.ByUser {
		out.ByUser = append(out.ByUser, creditUserResponse{UserID: x.UserID, Name: x.Name, Credits: x.Credits})
	}
	for _, x := range u.ByFeature {
		out.ByFeature = append(out.ByFeature, creditFeatureResponse{Feature: string(x.Feature), Credits: x.Credits})
	}
	out.PrevPeriod = u.PrevPeriod
	subjects := s.teacherSubjects(r, actor)
	out.ByTeacher = make([]creditTeacherResponse, 0, len(u.ByTeacher))
	for _, t := range u.ByTeacher {
		feats := make([]creditFeatureResponse, 0, len(t.ByFeature))
		for _, f := range t.ByFeature {
			feats = append(feats, creditFeatureResponse{Feature: string(f.Feature), Credits: f.Credits})
		}
		out.ByTeacher = append(out.ByTeacher, creditTeacherResponse{
			UserID: t.UserID, Name: t.Name, Active: t.Active, Credits: t.Credits, PrevCredits: t.PrevCredits, ByFeature: feats,
			Subjects: append([]string{}, subjects[t.UserID]...),
			Cap:      t.Cap, CapSource: t.CapSource, Moved: t.Moved, Extra: t.Extra, CapReached: t.CapReached,
		})
	}
	out.Pool, out.Allocated, out.ActiveTeachers, out.PackagesAvailable = u.Pool, u.Allocated, u.ActiveTeachers, u.PackagesAvailable
	out.DefaultCap = u.DefaultCap
	out.InactiveSpent = u.InactiveSpent
	out.Staff = make([]creditStaffResponse, 0, len(u.Staff))
	for _, x := range u.Staff {
		out.Staff = append(out.Staff, creditStaffResponse{UserID: x.UserID, Name: x.Name, Role: string(x.Role), Credits: x.Credits})
	}
	writeJSON(w, http.StatusOK, out)
}

// teacherSubjects devolve as disciplinas das turmas de cada professor da
// escola, sem repetição e em ordem. É enfeite da tabela: sem módulo de turmas
// ou com erro, devolve vazio em vez de derrubar o saldo.
func (s *Server) teacherSubjects(r *http.Request, actor lessonplan.Actor) map[string][]string {
	out := map[string][]string{}
	if s.classes == nil {
		return out
	}
	list, err := s.classes.List(r.Context(), actor)
	if err != nil {
		s.log.WarnContext(r.Context(), "créditos: disciplinas dos professores indisponíveis", slog.String("error", err.Error()))
		return out
	}
	seen := map[string]map[string]bool{}
	for _, c := range list {
		for _, a := range c.Teachers {
			subj := strings.TrimSpace(a.Subject)
			if subj == "" || a.TeacherID == "" {
				continue
			}
			if seen[a.TeacherID] == nil {
				seen[a.TeacherID] = map[string]bool{}
			}
			if !seen[a.TeacherID][subj] {
				seen[a.TeacherID][subj] = true
				out[a.TeacherID] = append(out[a.TeacherID], subj)
			}
		}
	}
	for id := range out {
		sort.Strings(out[id])
	}
	return out
}

// --------------------------------------------- tetos por professor (CR-18) --

// canManageCaps: só coordenação e administração definem tetos.
func canManageCaps(actor lessonplan.Actor) bool {
	return access.Allows(actor, access.AICredits, access.Manage)
}

type allocationItem struct {
	UserID  string `json:"user_id"`
	Credits int    `json:"credits"`
}

type allocationsRequest struct {
	Items []allocationItem `json:"items"`
}

// putAllocations grava a liberação mensal de um ou mais professores (CR-18):
// um item é a liberação individual, vários são o lote. Tudo ou nada.
func (s *Server) putAllocations(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if !canManageCaps(actor) {
		s.writeError(w, r, lessonplan.Forbidden("só a coordenação libera os créditos dos professores"))
		return
	}
	if s.credits == nil {
		s.writeError(w, r, errFeatureDisabled("créditos de IA não configurados"))
		return
	}
	var req allocationsRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	alloc := make(map[string]int, len(req.Items))
	for _, it := range req.Items {
		if _, dup := alloc[it.UserID]; dup {
			s.writeError(w, r, lessonplan.Invalid("o mesmo professor aparece duas vezes",
				lessonplan.FieldError{Field: "items", Reason: "duplicate"}))
			return
		}
		alloc[it.UserID] = it.Credits
	}
	if err := s.credits.SetAllocations(r.Context(), actor.TenantID, actor.UserID, alloc); err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(req.Items))
	for _, it := range req.Items {
		st, err := s.credits.TeacherStatus(r.Context(), actor.TenantID, it.UserID)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		items = append(items, teacherStatusJSON(it.UserID, st))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func teacherStatusJSON(userID string, st appcredits.TeacherStatus) map[string]any {
	return map[string]any{"user_id": userID, "cap": st.Base, "cap_source": st.Source,
		"moved": st.Moved, "extra": st.Extra, "used": st.Used, "cap_reached": st.Blocked}
}

type teacherTransferRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Credits int    `json:"credits"`
}

// postTeacherTransfer passa créditos da cota de um professor para outro, só
// no mês corrente (CR-19). Devolve a situação dos dois depois da transferência.
func (s *Server) postTeacherTransfer(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if !canManageCaps(actor) {
		s.writeError(w, r, lessonplan.Forbidden("só a coordenação define os créditos dos professores"))
		return
	}
	if s.credits == nil {
		s.writeError(w, r, errFeatureDisabled("créditos de IA não configurados"))
		return
	}
	var req teacherTransferRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.credits.TransferTeacherCredits(r.Context(), actor.TenantID, actor.UserID, req.From, req.To, req.Credits); err != nil {
		s.writeError(w, r, err)
		return
	}
	out := map[string]any{}
	for key, id := range map[string]string{"from": req.From, "to": req.To} {
		st, err := s.credits.TeacherStatus(r.Context(), actor.TenantID, id)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		out[key] = teacherStatusJSON(id, st)
	}
	writeJSON(w, http.StatusOK, out)
}

type transferRecordResponse struct {
	Period   string    `json:"period"`
	From     string    `json:"from"`
	FromName string    `json:"from_name"`
	To       string    `json:"to"`
	ToName   string    `json:"to_name"`
	Credits  int       `json:"credits"`
	By       string    `json:"by"`
	ByName   string    `json:"by_name"`
	At       time.Time `json:"at"`
}

// getTeacherTransfers é o histórico de transferências da escola, a mais
// recente primeiro (CR-19). Só coordenação e administração.
func (s *Server) getTeacherTransfers(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	if !canManageCaps(actor) {
		s.writeError(w, r, lessonplan.Forbidden("só a coordenação vê o histórico de transferências"))
		return
	}
	if s.credits == nil {
		s.writeError(w, r, errFeatureDisabled("créditos de IA não configurados"))
		return
	}
	list, err := s.credits.TransferHistory(r.Context(), actor.TenantID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]transferRecordResponse, 0, len(list))
	for _, t := range list {
		items = append(items, transferRecordResponse{Period: t.Period, From: t.From, FromName: t.FromName, To: t.To, ToName: t.ToName,
			Credits: t.Credits, By: t.By, ByName: t.ByName, At: t.At.UTC()})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// creditsPerAction é a tabela de pesos por funcionalidade, para a tela mostrar o
// custo de cada ação sem duplicar os números no frontend.
// Lê a tabela em vigor (CR-21); se a leitura falhar, mostra a do código em vez
// de derrubar a tela de saldo.
func (s *Server) creditsPerAction(r *http.Request) map[string]int {
	table := credits.DefaultTable()
	if s.credits != nil {
		if t, err := s.credits.CurrentWeights(r.Context()); err == nil {
			table = t
		} else {
			s.log.WarnContext(r.Context(), "créditos: tabela de pesos indisponível, mostrando a do código", slog.String("error", err.Error()))
		}
	}
	out := map[string]int{}
	for f, w := range table.Weights {
		out[string(f)] = w
	}
	return out
}

// creditsPerUnits: a cada quantas unidades o peso da ação é cobrado.
func creditsPerUnits() map[string]int {
	out := map[string]int{}
	for _, f := range []usage.Feature{usage.FeatureQuestions, usage.FeatureAssessment, usage.FeatureRecovery} {
		out[string(f)] = credits.QuestionBatch
	}
	for f, n := range credits.BlockSizes() {
		out[string(f)] = n
	}
	// Correção por questão (P3): o peso vale a cada 10 respostas novas.
	out[string(usage.FeatureOpenGradeBatch)] = opengrade.BlockSize
	return out
}
