# Landing page do Didax

Site estático (HTML, CSS e JS puro, sem build) com uma função serverless. A conversão é só da
escola (direção e coordenação): formulário "Fale com a gente", que pede contato. O professor não
pede acesso: ele chega por convite da escola.

- Produção: https://didax-edu.vercel.app (projeto Vercel `didax-landing`, Root Directory
  `landing-page`). Cada push na `main` publica sozinho.

## Rodar localmente

```sh
cd landing-page && python3 -m http.server 4599   # só a página; /api/lead não roda aqui
npx vercel dev                                    # página + função
node --test test/lead.test.js test/apps-script.test.js
```

`test/` fica fora de `api/` de propósito: o Vercel publicaria qualquer arquivo de lá como função.

## Como o lead chega

`main.js` → `POST /api/lead` (`api/lead.js`, valida os campos) → planilha do Google
(`leads-apps-script.gs`), que grava uma linha e avisa o time por e-mail. A URL da planilha fica na
variável `LEADS_SHEET_URL` do Vercel; o e-mail do aviso, na propriedade `NOTIFY_EMAIL` do script.
Sem `LEADS_SHEET_URL`, a função responde 503 e o formulário avisa que o envio não está ativo.
Instalação do Apps Script: instruções no topo de `leads-apps-script.gs`.

Obrigatórios: nome, escola, e-mail e WhatsApp. Cargo, cidade, nº de professores e mensagem são
opcionais. O preço é por professor, por isso a faixa é de professores (`faixa_professores`); a
coluna antiga `faixa_alunos` continua na planilha para os leads anteriores.

**Ao mudar o `leads-apps-script.gs`, publique uma nova versão** (Gerenciar implantações → lápis →
Nova versão). Sem isso o script antigo continua rodando e descarta os campos novos.

## Planos na página

A seção Planos mostra Core, Gestão e Letramento sem preço. O texto é o mesmo de
`backend/internal/domain/proposal/catalog.go` (PDF da proposta) e de
`frontend/src/backoffice/format.js` (página Módulos): ao mudar um, mude os outros. Recurso do
Gestão ou do Letramento não entra nas seções gerais da página.

A função só aceita envio vindo da própria landing (cabeçalho `Origin`) e limita 5 envios por IP a
cada 10 minutos. O padrão é `https://didax-edu.vercel.app`; para domínio próprio ou URL de preview
do Vercel, liste as origens em `LEADS_ALLOWED_ORIGINS` (separadas por vírgula).

Pedido de exclusão (LGPD): apagar a linha na planilha e o e-mail de aviso.

## Pendências antes de divulgar

1. **Política de Privacidade:** `politica-de-privacidade.html` tem os dados da empresa marcados em
   amarelo (razão social, CNPJ, endereço, encarregado/DPO, prazo de retenção). Fica fora do deploy
   via `.vercelignore`; ao preencher, tirar a linha de lá. Até então o link do consentimento dá 404.
   Ela também precisa dizer que o lead fica numa planilha do Google e no e-mail do time.
2. **Promessas da copy que dependem do time:** "piloto com as primeiras escolas" (`index.html`).
3. **Domínio próprio:** ao ligar, trocar as URLs absolutas de `og:*` e `canonical` no `index.html`.
4. **Prova social:** sem números nem depoimentos de propósito. Entram quando o piloto gerar dados reais.

Assets em `assets/` são cópias de `frontend/public/` e `imagens/`. As cores espelham
`frontend/src/styles/tokens.css`.
