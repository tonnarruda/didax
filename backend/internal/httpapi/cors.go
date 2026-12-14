package httpapi

import (
	"net/http"
	"slices"
	"strings"
)

// DefaultAppOrigins são as origens do app do professor (Capacitor): iOS
// carrega as telas de capacitor://localhost e Android de https://localhost.
// O navegador não precisa de CORS: na Vercel, o app web e a API estão no
// mesmo domínio.
var DefaultAppOrigins = []string{"capacitor://localhost", "https://localhost"}

// AppClientHeader identifica o app nativo. Com ele, login e refresh devolvem
// o refresh token no corpo, porque o app não usa o cookie (outra origem); o
// navegador nunca recebe o token no corpo.
const AppClientHeader = "X-Didax-Client"

// appClientValue é o valor de AppClientHeader que o app manda.
const appClientValue = "app"

func isAppClient(r *http.Request) bool {
	return r.Header.Get(AppClientHeader) == appClientValue
}

// WithAppOrigins troca as origens que podem chamar a API pelo app. Lista vazia
// desliga o CORS.
func (s *Server) WithAppOrigins(origins []string) *Server {
	s.appOrigins = nil
	for _, o := range origins {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			s.appOrigins = append(s.appOrigins, o)
		}
	}
	return s
}

// corsHeadersAllowed são os cabeçalhos que o app manda: o token, o JSON, a
// chave de idempotência das ações de IA e a identificação do app.
const corsHeadersAllowed = "Authorization, Content-Type, Idempotency-Key, " + AppClientHeader

// cors responde ao preflight e libera a resposta só para as origens do app.
// Sem credenciais (cookie): o app manda o Bearer e guarda o refresh no
// aparelho. Origem fora da lista não recebe cabeçalho nenhum e o navegador
// bloqueia, como antes.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" || !slices.Contains(s.appOrigins, origin) {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Add("Vary", "Origin")
		h.Set("Access-Control-Expose-Headers", "Content-Disposition, Retry-After")
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			h.Set("Access-Control-Allow-Headers", corsHeadersAllowed)
			h.Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
