# Landing page do Didax

Site estático (HTML, CSS e JS puro, sem build) com uma função serverless. A conversão é só da
escola (direção e coordenação): formulário "Fale com a gente", que pede contato. O professor não
pede acesso: ele chega por convite da escola.

- Produção: https://didax.app-edu.workers.dev (Cloudflare, Worker `didax`). **Não publica sozinho com
  push:** rode o deploy abaixo.

## Publicar

Os arquivos estáticos e o Worker (`worker.mjs`, que atende `/api/lead`) sobem juntos, pela
configuração do `wrangler.jsonc`.

```sh
npx wrangler@4 login                        # uma vez, abre o navegador
npx wrangler@4 deploy                       # publica
npx wrangler@4 secret put LEADS_SHEET_URL   # cola a URL da planilha; não vai para o git
```

- **Página nova só vai ao ar se entrar no `.assetsignore`**, que nega tudo por padrão.
- Os cabeçalhos dos arquivos ficam em `_headers`.

## Rodar localmente

```sh
cd landing-page && python3 -m http.server 4599   # só a página; /api/lead não roda aqui
npx wrangler@4 dev                               # página + função, em http://localhost:8787
node --test test/*.test.js
```

## Como o lead chega

`main.js` → `POST /api/lead` (`worker.mjs`, valida os campos) → KV da Cloudflare (`didax-leads`), que
guarda todo lead. Para ver: `node leads.mjs`.

Com o segredo `LEADS_SHEET_URL`, o lead também vai para a planilha do Google (`leads-apps-script.gs`), que
grava uma linha e avisa o time por e-mail (propriedade `NOTIFY_EMAIL` do script). **Sem ele, ninguém é
avisado:** é preciso olhar o KV. O campo `planilha` de cada lead diz `ok`, `falhou` ou `sem_planilha`.
Instalação do Apps Script: instruções no topo de `leads-apps-script.gs`.

Obrigatórios: nome, escola, e-mail, WhatsApp e consentimento. Cargo, cidade, nº de alunos e
mensagem são opcionais.

A função só aceita envio vindo da própria landing (cabeçalho `Origin`) e limita 5 envios por IP a cada 10 minutos.

Pedido de exclusão (LGPD): apagar no KV, a linha na planilha e o e-mail de aviso.

## Pendências antes de divulgar

1. **Política de Privacidade:** `politica-de-privacidade.html` tem os dados da empresa marcados em
   amarelo (razão social, CNPJ, endereço, encarregado/DPO, prazo de retenção). Fica fora do deploy
   porque não está liberada no `.assetsignore`; ao preencher, incluir lá. Até então o link do consentimento dá 404.
   Ela também precisa dizer que o lead fica numa planilha do Google e no e-mail do time.
2. **Promessas da copy que dependem do time:** implantação acompanhada
   (`index.html`, seção `#contato`).
3. **Domínio próprio:** ao ligar, trocar as URLs absolutas de `og:*` e `canonical` no `index.html`.
4. **Prova social:** sem números nem depoimentos de propósito. Entram quando o piloto gerar dados reais;
   o lugar do depoimento é a seção `#tuco`. As telas da seção `#como-funciona` são ilustrativas.

Assets em `assets/` são cópias de `frontend/public/` e `imagens/`. As cores espelham
`frontend/src/styles/tokens.css`.
