package mongo

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Vigia de isolamento entre escolas (F0-04). O driver avisa cada
// comando antes de mandá-lo ao banco; o vigia confere que toda leitura,
// escrita e remoção numa coleção com dados de escola filtra por tenant_id, e
// que todo documento inserido nela traz tenant_id. Nos testes de integração a
// violação reprova o teste; em produção vira log de erro.
//
// Isso cobre todos os repositórios de uma vez, sem depender de cada consulta
// lembrar do filtro. Operação que atravessa escolas por desenho (job de
// purga, CLI do operador, backoffice) se declara com CrossTenant(ctx, motivo).

// Violation é um comando numa coleção de escola sem o filtro de tenant.
type Violation struct {
	Collection string
	Command    string
	Detail     string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s em %s sem tenant_id (%s)", v.Command, v.Collection, v.Detail)
}

// globalCollections não guardam dados de uma escola só, ou são endereçadas
// por uma chave que já embute a escola. Ficam fora do vigia, cada uma com o
// porquê.
var globalCollections = map[string]string{
	CollBNCC:               "catálogo da BNCC, igual para todas as escolas",
	CollSchools:            "cadastro das escolas (o _id é o próprio tenant)",
	CollOperators:          "operadores da Didax, não pertencem a uma escola",
	CollAnthropicTopups:    "recargas da conta Didax na Anthropic",
	CollAccessDenylist:     "tokens revogados, chave é o jti",
	CollCreditWeights:      "pesos de crédito por funcionalidade, iguais para todas as escolas",
	CollBackofficeSettings: "configurações do backoffice iguais para todas as escolas (uso justo de IA, tabela de preços)",
	CollProposals:          "propostas comerciais do backoffice, inclusive para escolas que ainda não estão no Didax",
	CollContracts:          "contratos das escolas com o Didax: backoffice, lidos de todas as escolas no financeiro e no painel",
	CollCharges:            "mensalidades dos contratos: backoffice, lidas de todas as escolas no financeiro (SPEC-026)",
	CollLedger:             "livro de pagamentos e ajustes das mensalidades: backoffice, lido de todas as escolas (SPEC-026)",
	CollAuditLog:           "auditoria dos operadores da Didax, que atravessa escolas",
	CollFXRates:            "câmbio do backoffice, igual para todas as escolas",
	CollAIRoutes:           "provedor e modelo por funcionalidade de IA, iguais para todas as escolas",
	CollModelPrices:        "preços dos modelos de IA, iguais para todas as escolas",
	CollOpsErrorEvents:     "falhas da API para o backoffice (F0-07), de todas as escolas",
	CollOpsClientErrors:    "contagem dos 4xx para o backoffice (F0-07), de todas as escolas",
	CollAppSecrets:         "segredos da própria API (chave do QR das folhas), iguais para todas as escolas",
	// Autenticação: login, convite e renovação de sessão acham o usuário por
	// e-mail, token ou ID antes de saber de que escola ele é. Quem usa o
	// usuário depois confere a escola (ex.: credits, classes/accounts).
	CollUsers:           "autenticação: busca por e-mail, token ou ID antes de saber a escola",
	CollInvites:         "autenticação: o _id é o hash do token do convite",
	CollRefreshSessions: "autenticação: o _id é o hash do token de renovação",
	// Chave que já embute a escola.
	CollIdempotentRequests: "o _id é sha256(escola+usuário+rota)",
	CollTeacherCaps:        "o _id é a própria escola",
}

type crossTenantKey struct{}

// CrossTenant marca o contexto de uma operação que atravessa escolas por
// desenho. O motivo aparece no código e ajuda a revisar quem usa a exceção.
func CrossTenant(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, crossTenantKey{}, reason)
}

func isCrossTenant(ctx context.Context) bool {
	reason, _ := ctx.Value(crossTenantKey{}).(string)
	return strings.TrimSpace(reason) != ""
}

// tenantKeyed são coleções cuja chave (_id) começa pela escola, montada pelo
// próprio repositório (ex.: creditPeriodID). Nelas o filtro por _id composto
// já restringe a escola, e acrescentar tenant_id ao filtro de um upsert tira
// do Mongo a repetição automática em chave duplicada (contadores perdiam
// incrementos). O vigia aceita _id no formato "<escola><sep>…".
var tenantKeyed = map[string]string{
	CollCreditPeriods:     "|", // escola|período
	CollCreditUserPeriods: "|", // escola|período|usuário
	CollAIUsage:           "|", // escola|usuário|dia|funcionalidade|modelo
	CollHandoffs:          "/", // escola/dono/módulo
	CollNotificationReads: "/", // escola/dono/aviso
}

// keyedByTenant diz se o filtro endereça um _id composto que começa pela escola.
func keyedByTenant(coll string, filter bson.RawValue) bool {
	sep, ok := tenantKeyed[coll]
	if !ok {
		return false
	}
	doc, ok := filter.DocumentOK()
	if !ok {
		return false
	}
	id, ok := doc.Lookup("_id").StringValueOK()
	if !ok {
		return false
	}
	school, _, found := strings.Cut(id, sep)
	return found && strings.TrimSpace(school) != ""
}

// ConnectOption ajusta a conexão.
type ConnectOption func(*options.ClientOptions)

// WithRemoteTuning ajusta o cliente para um banco longe da API (em produção,
// API em Oregon e Atlas em São Paulo, ~180 ms por ida):
//   - minPool conexões ficam abertas e aquecidas pelo driver. Abrir uma
//     conexão nova custa TCP + TLS + autenticação, umas 4 a 5 idas (~0,8 s),
//     e uma tela que dispara várias chamadas juntas pagava isso em cada uma.
//   - compressão zstd/snappy no fio: listas grandes (turmas com alunos,
//     avaliações, correções) atravessam o enlace lento menores. O servidor
//     escolhe a primeira que também suporta; sem nenhuma, segue sem.
//
// Só a API usa: os testes abrem um cliente por teste e não precisam disso.
func WithRemoteTuning(minPool uint64) ConnectOption {
	return func(o *options.ClientOptions) {
		o.SetMinPoolSize(minPool)
		o.SetCompressors([]string{"zstd", "snappy"})
	}
}

// WithTenantGuard liga o vigia; onViolation recebe cada violação.
func WithTenantGuard(onViolation func(Violation)) ConnectOption {
	return func(o *options.ClientOptions) {
		o.SetMonitor(&event.CommandMonitor{
			Started: func(ctx context.Context, e *event.CommandStartedEvent) {
				if isCrossTenant(ctx) {
					return
				}
				if v, bad := checkCommand(e.CommandName, e.Command); bad {
					onViolation(v)
				}
			},
		})
	}
}

// ViolationRecorder junta as violações (uso em teste).
type ViolationRecorder struct {
	mu   sync.Mutex
	list []Violation
}

// Record guarda uma violação.
func (r *ViolationRecorder) Record(v Violation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.list = append(r.list, v)
}

// List devolve as violações guardadas.
func (r *ViolationRecorder) List() []Violation {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Violation(nil), r.list...)
}

// checkCommand diz se o comando viola o isolamento. Comandos que não leem nem
// escrevem documentos (índices, getMore, ping…) passam.
func checkCommand(name string, cmd bson.Raw) (Violation, bool) {
	coll, ok := cmd.Lookup(name).StringValueOK()
	if !ok {
		return Violation{}, false
	}
	if _, global := globalCollections[coll]; global {
		return Violation{}, false
	}
	// Cadastros do backoffice 2.0 (bo_<tipo>, DIDAX-BACKOFFICE-003 D-23):
	// organizações, planos, chamados, configurações — atravessam escolas.
	if strings.HasPrefix(coll, backofficeRecordPrefix) {
		return Violation{}, false
	}
	bad := func(detail string) (Violation, bool) {
		return Violation{Collection: coll, Command: name, Detail: detail}, true
	}
	switch name {
	case "find":
		if f := cmd.Lookup("filter"); !hasTenant(f) && !keyedByTenant(coll, f) {
			return bad("filter")
		}
	case "count", "distinct", "findAndModify":
		if q := cmd.Lookup("query"); !hasTenant(q) && !keyedByTenant(coll, q) {
			return bad("query")
		}
	case "update", "delete":
		field := map[string]string{"update": "updates", "delete": "deletes"}[name]
		docs, _ := cmd.Lookup(field).ArrayOK()
		vals, _ := docs.Values()
		for i, v := range vals {
			d, _ := v.DocumentOK()
			if q := d.Lookup("q"); !hasTenant(q) && !keyedByTenant(coll, q) {
				return bad(fmt.Sprintf("%s.%d.q", field, i))
			}
		}
	case "aggregate":
		stages, _ := cmd.Lookup("pipeline").ArrayOK()
		vals, _ := stages.Values()
		if len(vals) == 0 {
			return bad("pipeline vazio")
		}
		first, _ := vals[0].DocumentOK()
		if !hasTenant(first.Lookup("$match")) {
			return bad("pipeline sem $match de tenant no primeiro estágio")
		}
	case "insert":
		docs, _ := cmd.Lookup("documents").ArrayOK()
		vals, _ := docs.Values()
		for i, v := range vals {
			d, _ := v.DocumentOK()
			if t, ok := d.Lookup("tenant_id").StringValueOK(); !ok || strings.TrimSpace(t) == "" {
				return bad(fmt.Sprintf("documents.%d sem tenant_id", i))
			}
		}
	}
	return Violation{}, false
}

// hasTenant diz se o filtro restringe tenant_id: no nível de cima, em algum
// ramo de $and, ou em todos os ramos de $or.
func hasTenant(v bson.RawValue) bool {
	doc, ok := v.DocumentOK()
	if !ok {
		return false
	}
	if t := doc.Lookup("tenant_id"); t.Type != 0 {
		if s, isStr := t.StringValueOK(); !isStr || strings.TrimSpace(s) != "" {
			return true
		}
	}
	if and, ok := doc.Lookup("$and").ArrayOK(); ok {
		vals, _ := and.Values()
		for _, x := range vals {
			if hasTenant(x) {
				return true
			}
		}
	}
	if or, ok := doc.Lookup("$or").ArrayOK(); ok {
		vals, _ := or.Values()
		if len(vals) == 0 {
			return false
		}
		for _, x := range vals {
			if !hasTenant(x) {
				return false
			}
		}
		return true
	}
	return false
}
