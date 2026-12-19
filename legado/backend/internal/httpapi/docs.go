package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/api"
)

// Documentação da API: a especificação OpenAPI e o Swagger UI que a consome.
//
// As duas rotas ficam **fora** da autenticação: a especificação descreve o
// contrato e não contém dado de nenhuma escola. Exigir token para ler a
// documentação só atrapalharia quem está integrando — e o Swagger UI precisa
// buscar o arquivo antes de ter qualquer credencial para oferecer.

// spec devolve openapi.yaml.
func (s *Server) spec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", api.SpecContentType)
	// Sem cache: em desenvolvimento a especificação muda junto com o código, e um
	// contrato desatualizado no navegador é pior que uma requisição extra.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(api.Spec)
}

// docs serve o Swagger UI.
//
// Os assets vêm de CDN em vez de embutidos no binário: são ~1,5 MB de JS e CSS
// que só interessam a quem está integrando, e carregá-los da rede mantém o
// binário pequeno. Sem internet, a especificação continua acessível em
// /v1/openapi.yaml e pode ser aberta em qualquer editor OpenAPI.
func (s *Server) docs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://unpkg.com 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://unpkg.com; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerHTML))
}

const swaggerHTML = `<!doctype html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Didax — API do Plano de Aula</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
<style>
  :root { --navy:#101738; --violet:#7560dd; --primary:#5138cd; --muted:#59617d }
  body { margin:0; background:#fcfcfd;
    font-family:'Manrope',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif }
  .didax-bar { display:flex; align-items:center; gap:14px; flex-wrap:wrap;
    padding:18px 28px; background:#fff; border-bottom:1px solid #eceaf4 }
  .didax-bar h1 { margin:0; font-size:19px; font-weight:700; letter-spacing:-.02em;
    color:var(--navy) }
  .didax-bar h1 span { color:var(--violet) }
  .didax-bar p { margin:0; font-size:13px; color:var(--muted) }
  .didax-bar .sep { width:1px; height:26px; background:#eceaf4 }
  .didax-bar a { margin-left:auto; padding:8px 15px; border:1px solid #e6e4f0;
    border-radius:12px; color:var(--primary); font-size:12.5px; font-weight:600;
    text-decoration:none }
  .didax-bar a:hover { border-color:var(--violet); background:#f7f6fc }
  .didax-note { margin:0; padding:11px 28px; background:#f1effb; color:#3b2f9e;
    font-size:12.5px; line-height:1.5 }
  .didax-note code { padding:1px 5px; border-radius:4px; background:#fff;
    color:var(--primary); font-size:11.5px; font-weight:600 }
  .swagger-ui .topbar { display:none }
  .swagger-ui .info { margin:22px 0 }
  .swagger-ui .scheme-container { background:transparent; box-shadow:none;
    padding:0 0 12px }
</style>
</head>
<body>
  <header class="didax-bar">
    <h1>dida<span>x</span></h1>
    <div class="sep"></div>
    <p>Plano&nbsp;de&nbsp;Aula &middot; PRD-002</p>
    <a href="/v1/openapi.yaml" download>Baixar openapi.yaml</a>
  </header>

  <p class="didax-note">
    Para usar o <strong>Try it out</strong>, suba a API com <code>AUTH_MODE=dev</code>,
    clique em <strong>Authorize</strong> e preencha os cabeçalhos de desenvolvimento —
    no mínimo <code>X-Didax-User</code>, <code>X-Didax-Role</code> e
    <code>X-Didax-Tenant</code>.
  </p>

  <div id="swagger"></div>

  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.addEventListener('load', function () {
      if (!window.SwaggerUIBundle) {
        document.getElementById('swagger').innerHTML =
          '<p class="didax-note">Não foi possível carregar o Swagger UI da CDN. ' +
          'A especificação continua disponível em <code>/v1/openapi.yaml</code>.</p>'
        return
      }
      SwaggerUIBundle({
        url: '/v1/openapi.yaml',
        dom_id: '#swagger',
        deepLinking: true,
        docExpansion: 'list',
        defaultModelsExpandDepth: 1,
        tryItOutEnabled: true,
        persistAuthorization: true,
        displayRequestDuration: true,
        presets: [SwaggerUIBundle.presets.apis],
      })
    })
  </script>
</body>
</html>
`
