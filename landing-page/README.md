# Landing page do Didax

Site estático (HTML, CSS e JS puro, sem build). A conversão é só da escola (direção e
coordenação): formulário "Agendar demonstração". O professor não pede acesso: ele chega por
convite da escola, e a página mostra o valor para ele sem oferecer cadastro.

## Rodar localmente

```sh
cd landing-page && python3 -m http.server 4599
# abra http://localhost:4599
```

## Antes de publicar

1. **Destino dos leads:** preencha `LEADS_ENDPOINT` em `config.js`. Vazio, o formulário avisa que
   o envio não está ativo e não grava nada. O contrato do POST está descrito no próprio arquivo.
2. **Política de Privacidade e Termos:** os links (`data-todo`) não levam a lugar nenhum. A LGPD
   exige a política publicada antes de coletar nome, e-mail e WhatsApp.
3. **Promessas da copy que dependem do time:** "contato em até 1 dia útil" (`main.js`),
   "demonstração de 30 minutos" e "piloto com as primeiras escolas" (`index.html`).
4. **Prova social:** não há números nem depoimentos de propósito. Entram quando o piloto gerar dados reais.

Assets em `assets/` são cópias de `frontend/public/` e `imagens/`. As cores espelham
`frontend/src/styles/tokens.css`.
