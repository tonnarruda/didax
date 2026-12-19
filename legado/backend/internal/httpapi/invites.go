package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// inviteRateMax é o limite por IP das rotas de convite (SPEC-015 IV-10). Alto
// porque uma sala inteira ativa a conta ao mesmo tempo atrás do mesmo NAT; o
// token tem 256 bits, então o limite não é a defesa contra adivinhação.
const inviteRateMax = 120

type inviteTokenRequest struct {
	Token string `json:"token"`
}

type inviteAcceptRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type invitePreviewResponse struct {
	Name       string    `json:"name"`
	Login      string    `json:"login"`
	SchoolName string    `json:"school_name,omitempty"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// inspectInvite mostra a quem o convite pertence (IV-06). POST para o token não
// ir para a URL nem para log de acesso (IV-09).
func (s *Server) inspectInvite(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de identidade não configurado", nil))
		return
	}
	var req inviteTokenRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	p, err := s.identity.InspectInvite(r.Context(), req.Token)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, invitePreviewResponse{
		Name: p.Name, Login: p.Login, SchoolName: p.SchoolName, ExpiresAt: p.ExpiresAt.UTC(),
	})
}

// acceptInvite define a senha e ativa o usuário (IV-07).
func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	if s.identity == nil {
		s.writeError(w, r, lessonplan.Internal("serviço de identidade não configurado", nil))
		return
	}
	var req inviteAcceptRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.identity.AcceptInvite(r.Context(), req.Token, req.Password); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// limitByIP aplica IV-10.
func (s *Server) limitByIP(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.inviteLimiter.Allow("ip\x00" + s.clientIP(r)) {
			s.writeError(w, r, errRateLimited())
			return
		}
		h(w, r)
	}
}

// SetTrustedProxies define os proxies cujo X-Forwarded-For é confiável.
// Sem proxies configurados, vale só RemoteAddr (o cabeçalho é forjável).
func (s *Server) SetTrustedProxies(prefixes []netip.Prefix) *Server {
	s.trustedProxies = prefixes
	return s
}

// clientIP usa RemoteAddr; se ele for um proxy confiável, percorre o
// X-Forwarded-For da direita para a esquerda até o primeiro IP não confiável.
func (s *Server) clientIP(r *http.Request) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	if !s.trusted(remote) {
		return remote
	}
	hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop := strings.TrimSpace(hops[i])
		if hop == "" {
			continue
		}
		if !s.trusted(hop) {
			return hop
		}
	}
	return remote
}

func (s *Server) trusted(ip string) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, p := range s.trustedProxies {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// ParseTrustedProxies lê CIDRs (ou IPs) separados por vírgula.
func ParseTrustedProxies(raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			addr, err := netip.ParseAddr(part)
			if err != nil {
				return nil, err
			}
			out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		p, err := netip.ParsePrefix(part)
		if err != nil {
			return nil, err
		}
		out = append(out, p.Masked())
	}
	return out, nil
}
