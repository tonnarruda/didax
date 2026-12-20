// Package notice é o aviso gravado para uma pessoa da escola.
package notice

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Kind é o tipo do aviso.
type Kind string

const (
	// KindInfo é um aviso informativo.
	KindInfo Kind = "info"
)

const (
	minTitleLen = 2
	maxTitleLen = 120
	maxBodyLen  = 400
)

// Notice é um aviso de uma pessoa numa escola.
type Notice struct {
	ID        string
	TenantID  string
	UserID    string
	Key       string
	Kind      Kind
	Title     string
	Body      string
	Reason    string
	Link      string
	Read      bool
	CreatedAt time.Time
	ReadAt    time.Time
}

// New cria o aviso ainda não lido.
func New(id, tenantID, userID, key string, kind Kind, title, body, reason, link string, now time.Time) (*Notice, error) {
	item := &Notice{
		ID: id, TenantID: tenantID, UserID: userID, Key: Key(userID, key),
		Kind: kind, CreatedAt: now,
	}
	title = strings.Join(strings.Fields(title), " ")
	body = strings.TrimSpace(body)
	reason = strings.TrimSpace(reason)
	link = strings.TrimSpace(link)
	switch n := utf8.RuneCountInString(title); {
	case n == 0:
		return nil, errors.New("título do aviso é obrigatório")
	case n < minTitleLen:
		return nil, errors.New("título do aviso muito curto")
	case n > maxTitleLen:
		return nil, errors.New("título do aviso muito longo")
	}
	if utf8.RuneCountInString(body) > maxBodyLen {
		return nil, errors.New("texto do aviso muito longo")
	}
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(userID) == "" || strings.TrimSpace(key) == "" {
		return nil, errors.New("aviso incompleto")
	}
	if kind == "" {
		kind = KindInfo
	}
	item.Kind, item.Title, item.Body, item.Reason, item.Link = kind, title, body, reason, link
	return item, nil
}

// MarkRead marca o aviso como lido.
func (n *Notice) MarkRead(now time.Time) {
	n.Read = true
	n.ReadAt = now
}

// Key monta a chave estável do aviso para a pessoa.
func Key(userID, key string) string {
	return strings.TrimSpace(userID) + ":" + strings.TrimSpace(key)
}
