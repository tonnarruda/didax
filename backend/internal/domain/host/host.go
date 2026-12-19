// Package host lê o endereço e decide se é escola, admin de suporte ou desconhecido.
package host

import (
	"net"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Kind é o tipo de acesso pelo host.
type Kind string

const (
	// KindSchool é o app da escola em {slug}.localhost.
	KindSchool Kind = "school"
	// KindAdmin é o admin de suporte em admin.localhost.
	KindAdmin Kind = "admin"
	// KindUnknown não abre login.
	KindUnknown Kind = "unknown"
)

// Result é o host já classificado.
type Result struct {
	Kind Kind
	Slug string
}

// Parse classifica o Host da requisição. A porta é ignorada.
func Parse(raw string) Result {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return Result{Kind: KindUnknown}
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	if value == "admin.localhost" {
		return Result{Kind: KindAdmin}
	}
	slug, ok := strings.CutSuffix(value, ".localhost")
	if !ok || slug == "" || strings.Contains(slug, ".") || !school.ValidSlug(slug) {
		return Result{Kind: KindUnknown}
	}
	return Result{Kind: KindSchool, Slug: slug}
}
