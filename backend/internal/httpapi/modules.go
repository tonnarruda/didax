package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SchoolGateTTL é quanto uma mudança de módulos ou de status feita em outra
// instância da API demora, no máximo, para valer aqui (SPEC-022 MD-10).
const SchoolGateTTL = 60 * time.Second

// SchoolGate lê a escola do ator a cada requisição, com cache curto, para que
// módulos e suspensão valham sem novo login (SPEC-022 MD-10, MD-16).
type SchoolGate struct {
	schools ports.SchoolRepository
	clock   sys.Clock
	ttl     time.Duration

	mu    sync.Mutex
	cache map[string]gateEntry
}

type gateEntry struct {
	school *school.School
	at     time.Time
}

// NewSchoolGate monta o gate. clock nil usa o relógio do sistema.
func NewSchoolGate(schools ports.SchoolRepository, clock sys.Clock) *SchoolGate {
	if clock == nil {
		clock = sys.NewClock()
	}
	return &SchoolGate{schools: schools, clock: clock, ttl: SchoolGateTTL, cache: map[string]gateEntry{}}
}

// Invalidate descarta a escola do cache. O backoffice chama depois de mudar
// módulos ou status: nesta instância vale na próxima requisição.
func (g *SchoolGate) Invalidate(schoolID string) {
	if g == nil {
		return
	}
	g.mu.Lock()
	delete(g.cache, schoolID)
	g.mu.Unlock()
}

// School devolve a escola, do cache se ainda valer. A cópia é do chamador.
func (g *SchoolGate) School(ctx context.Context, id string) (*school.School, error) {
	now := g.clock.Now()
	g.mu.Lock()
	e, ok := g.cache[id]
	g.mu.Unlock()
	if ok && now.Sub(e.at) < g.ttl {
		return cloneSchool(e.school), nil
	}
	sc, err := g.schools.FindSchool(ctx, id)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	g.cache[id] = gateEntry{school: cloneSchool(sc), at: now}
	g.mu.Unlock()
	return sc, nil
}

func cloneSchool(s *school.School) *school.School {
	cp := *s
	if s.Modules != nil {
		cp.Modules = append([]school.Module{}, s.Modules...)
	}
	return &cp
}

type schoolCtxKey struct{}

// schoolFrom devolve a escola que o gate pôs no contexto. ok falso: gate
// desligado (testes) ou rota sem escola.
func schoolFrom(ctx context.Context) (*school.School, bool) {
	s, ok := ctx.Value(schoolCtxKey{}).(*school.School)
	return s, ok && s != nil
}

// schoolCheck confere a escola do ator em toda rota autenticada: suspensa
// devolve 403 school_suspended (MD-16); senão a escola vai para o contexto,
// para requireModules. Sem gate configurado, não faz nada.
func (s *Server) schoolCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenant := actorFrom(r.Context()).TenantID
		if s.schoolGate == nil || tenant == "" {
			next.ServeHTTP(w, r)
			return
		}
		sc, err := s.schoolGate.School(r.Context(), tenant)
		switch {
		case lessonplan.CodeOf(err) == lessonplan.CodeNotFound:
			// Token de escola que não existe mais: trata como suspensa.
			s.writeError(w, r, appidentity.ErrSchoolSuspended())
			return
		case err != nil:
			s.writeError(w, r, errUnavailable("não foi possível conferir a escola; tente de novo"))
			return
		case !sc.Active():
			s.writeError(w, r, appidentity.ErrSchoolSuspended())
			return
		}
		ctx := context.WithValue(r.Context(), schoolCtxKey{}, sc)
		next.ServeHTTP(w, r.WithContext(school.WithModules(ctx, *sc)))
	})
}

// ------------------------------------------------------------- módulos ----

const codeModuleDisabled = "module_disabled"

// codeTeacherLimitReached: a escola chegou ao limite de professores (LP-04).
const codeTeacherLimitReached = "teacher_limit_reached"

// msgModuleDisabled é o texto do MD-11, sem oferta de venda (MD-33).
const msgModuleDisabled = "Este recurso não faz parte do plano da sua escola."

func errModuleDisabled(m school.Module) error { return school.ErrModuleDisabled(m) }

// Owner é o dono de uma rota (SPEC-022 MD-12, DIDAX-COM-004): a base, que
// vale para qualquer escola, ou os recursos que a liberam. Com mais de um,
// basta qualquer um (tela que serve a dois recursos).
type Owner struct{ modules []school.Module }

func owner(mods ...school.Module) Owner { return Owner{modules: mods} }

// Donos usados no registro das rotas.
var (
	// ownBase: cadastro, sessão, calendário, avisos, configurações.
	ownBase = Owner{}

	ownPlanejamento = owner(school.ModulePlanejamento)
	ownAvaliacoes   = owner(school.ModuleAvaliacoes)
	ownCorrecao     = owner(school.ModuleCorrecao)
	ownPaineis      = owner(school.ModulePaineis)
	// ownAssistente: o chat de IA gera plano e prova.
	ownAssistente = owner(school.ModulePlanejamento, school.ModuleAvaliacoes)

	ownDiagnostico    = owner(school.ModuleDiagnostico)
	ownIntervencoes   = owner(school.ModuleIntervencoes)
	// ownProximoPasso: sem correção nem intervenções, nenhuma situação do
	// próximo passo existe (F03-4), e "em dia" seria falso.
	ownProximoPasso = owner(school.ModuleCorrecao, school.ModuleIntervencoes)
	ownMateriais      = owner(school.ModuleMateriais)
	ownQuizAoVivo     = owner(school.ModuleQuizAoVivo)
	ownFamiliaBoletim = owner(school.ModuleFamiliaBoletim)

	// Letramento: qualquer parte libera o comum (rubricas, atividades,
	// professores, intervenções e progresso); a redação aceita produção
	// textual ou ENEM e o handler confere a rubrica (literacyPartFor).
	ownLetramento  = owner(school.LetramentoModules()...)
	ownRedacao     = owner(school.ModuleProducaoTextual, school.ModuleRedacaoEnem)
	ownRedacaoEnem = owner(school.ModuleRedacaoEnem)

	ownFluencia = owner(school.ModuleFluenciaLeitora)
)

// String: "base" ou os recursos unidos por "|".
func (o Owner) String() string {
	if len(o.modules) == 0 {
		return "base"
	}
	parts := make([]string, len(o.modules))
	for i, m := range o.modules {
		parts[i] = string(m)
	}
	return strings.Join(parts, "|")
}

// route registra uma rota com dono. Rota de módulo só responde se a escola
// tiver todos os módulos do dono. Toda rota autenticada passa por aqui: o
// teste de donos derruba o build se alguma for registrada direto no mux.
func (s *Server) route(mux *http.ServeMux, pattern string, owner Owner, h http.HandlerFunc) {
	if _, dup := s.routeOwners[pattern]; dup {
		panic(fmt.Sprintf("httpapi: rota registrada duas vezes: %s", pattern))
	}
	s.routeOwners[pattern] = owner
	if len(owner.modules) > 0 {
		h = s.requireModules(owner.modules, h)
	}
	mux.HandleFunc(pattern, h)
}

// requireModules devolve 403 module_disabled quando a escola não tem
// nenhum dos recursos. Sem escola no contexto (gate desligado), libera.
func (s *Server) requireModules(mods []school.Module, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if sc, ok := schoolFrom(r.Context()); ok && !sc.HasAnyModule(mods...) {
			s.writeError(w, r, errModuleDisabled(mods[0]))
			return
		}
		h(w, r)
	}
}

// RouteOwners devolve "MÉTODO /caminho" → dono de cada rota autenticada,
// ordenável, para o teste de donos. Só depois de Handler().
func (s *Server) RouteOwners() map[string]string {
	out := make(map[string]string, len(s.routeOwners))
	for p, o := range s.routeOwners {
		out[p] = o.String()
	}
	return out
}

// liveSchoolCheck confere a escola da partida nas rotas do quiz ao vivo que
// não passam pelo schoolCheck: o jogador não tem sessão da escola (MD-14).
func (s *Server) liveSchoolCheck(ctx context.Context, tenantID string) error {
	if s.schoolGate == nil || tenantID == "" {
		return nil
	}
	sc, err := s.schoolGate.School(ctx, tenantID)
	switch {
	case lessonplan.CodeOf(err) == lessonplan.CodeNotFound:
		return appidentity.ErrSchoolSuspended()
	case err != nil:
		return errUnavailable("não foi possível conferir a escola; tente de novo")
	case !sc.Active():
		return appidentity.ErrSchoolSuspended()
	case !sc.HasModule(school.ModuleQuizAoVivo):
		return errModuleDisabled(school.ModuleQuizAoVivo)
	}
	return nil
}

// liveSessionModule envolve as rotas públicas da partida {id}. Partida que
// não existe segue para o handler, que responde 404 como antes.
func (s *Server) liveSessionModule(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.live != nil && s.schoolGate != nil {
			if tenant, err := s.live.SessionSchool(r.Context(), r.PathValue("id")); err == nil {
				if err := s.liveSchoolCheck(r.Context(), tenant); err != nil {
					s.writeError(w, r, err)
					return
				}
			}
		}
		h(w, r)
	}
}
