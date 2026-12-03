package ops

import (
	"strconv"
	"strings"
	"time"
)

// Respostas 4xx: o pedido foi recusado (sessão vencida, sem permissão,
// validação, sem crédito). Não são falha nossa uma a uma, então não viram
// ocorrência com código: viram contagem por minuto, rota, status e código.
// Um pico mostra o problema (ex.: 403 em massa depois de uma mudança de
// permissão) sem enterrar os 5xx.

// ClientError é uma resposta 4xx.
type ClientError struct {
	At     time.Time
	Method string
	// Route é o padrão da rota; fora das rotas da API, UnknownRoute.
	Route    string
	Status   int
	Code     string
	TenantID string
}

// UnknownRoute agrupa os pedidos fora das rotas da API (robôs, links velhos)
// sem guardar o caminho, que pode trazer IDs e não tem limite de variedade.
const UnknownRoute = "(fora das rotas da API)"

// ClientErrorBucket é a contagem de um minuto para uma rota, status e código.
type ClientErrorBucket struct {
	Minute  time.Time
	Method  string
	Route   string
	Status  int
	Code    string
	Count   int
	Schools []string
	LastAt  time.Time
}

// Key identifica o balde.
func (b ClientErrorBucket) Key() string {
	return strings.Join([]string{b.Minute.UTC().Format(time.RFC3339), b.Method, b.Route, strconv.Itoa(b.Status), b.Code}, "|")
}

// ClientErrorGroup soma os baldes de uma rota, status e código na janela.
type ClientErrorGroup struct {
	Method  string
	Route   string
	Status  int
	Code    string
	Count   int
	Schools int
	LastAt  time.Time
}
