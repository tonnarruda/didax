# Landing page do Didax

Site estático (HTML, CSS e JS puro, sem build) com uma função serverless. A conversão é só da
escola (direção e coordenação): formulário "Agendar demonstração". O professor não pede acesso:
ele chega por convite da escola.

- Produção: https://didax-edu.vercel.app (projeto Vercel `didax-landing`, Root Directory
  `landing-page`). Cada push na `main` publica sozinho.

## Rodar localmente

```sh
cd landing-page && python3 -m http.server 4599   # só a página; /api/lead não roda aqui
npx vercel dev                                    # página + função
```

## Como o lead chega

`main.js` → `POST /api/lead` (`api/lead.js`, valida os campos) → planilha do Google
(`leads-apps-script.gs`), cuja URL fica na variável `LEADS_SHEET_URL` do Vercel.
Sem a variável, a função responde 503 e o formulário avisa que o envio não está ativo.

A função só aceita envio vindo da própria landing (cabeçalho `Origin`) e limita 5 envios por IP a
cada 10 minutos. O padrão é `https://didax-edu.vercel.app`; para domínio próprio ou URL de preview
do Vercel, liste as origens em `LEADS_ALLOWED_ORIGINS` (separadas por vírgula).

## Pendências antes de divulgar

1. **Planilha de leads:** instalar `leads-apps-script.gs` (instruções no arquivo) e cadastrar a URL
   `/exec` em `LEADS_SHEET_URL` no Vercel.
2. **Política de Privacidade:** `politica-de-privacidade.html` tem os dados da empresa marcados em
   amarelo (razão social, CNPJ, endereço, encarregado/DPO, prazo de retenção). Fica fora do deploy
   via `.vercelignore`; ao preencher, tirar a linha de lá. Até então o link do consentimento dá 404.
3. **Promessas da copy que dependem do time:** "contato em até 1 dia útil" (`main.js`),
   "demonstração de 30 minutos" e "piloto com as primeiras escolas" (`index.html`).
4. **Domínio próprio:** ao ligar, trocar as URLs absolutas de `og:*` e `canonical` no `index.html`.
5. **Prova social:** sem números nem depoimentos de propósito. Entram quando o piloto gerar dados reais.

Assets em `assets/` são cópias de `frontend/public/` e `imagens/`. As cores espelham
`frontend/src/styles/tokens.css`.
