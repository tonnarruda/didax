# App da escola e backoffice na Cloudflare

Um frontend só atende todas as escolas, em `https://{slug}.didaxedu.app`. O slug é o ID da escola sem
`sch_` (`sch_colegio-azul` → `colegio-azul`), ou o campo `slug` da escola no banco, quando preenchido.
**Escola nova não exige passo nenhum na Cloudflare:** o endereço abre assim que ela é cadastrada.
Subdomínio que não é de escola mostra "Escola não encontrada".

## Peças

| Endereço | Quem atende | Onde |
|---|---|---|
| `*.didaxedu.app` | Worker `didax-app` | `frontend/worker.mjs`, `frontend/wrangler.jsonc` |
| `backoffice.didaxedu.app` | Worker `backoffice-didax` (rota mais específica, ganha da curinga) | `backoffice/worker.mjs`, `backoffice/wrangler.jsonc` |
| `didaxedu.app`, `www` | Landing, no Vercel | `landing-page/` |

Os Workers servem o build e repassam `/v1/*` para a API no Render. `www`, `app`, `api` e `backoffice`
são reservados: o cadastro recusa escola com esses endereços.

## DNS (zona `didaxedu.app` na Cloudflare)

| Tipo | Nome | Valor | Proxy |
|---|---|---|---|
| A | `@` | `76.76.21.21` | **Desligado** (cinza) |
| CNAME | `www` | `cname.vercel-dns.com` | **Desligado** (cinza) |
| AAAA | `*` | `100::` | **Ligado** (laranja) |

O `100::` é um endereço vazio: com o proxy ligado, a rota do Worker responde antes. Com o proxy
desligado, nenhuma escola abre. Com o proxy ligado em `www`, a rota curinga tomaria o lugar da landing.

## Publicar

O merge na `main` publica a API (Render), o app e o backoffice (builds da Cloudflare). À mão, em
`frontend/` ou `backoffice/`:

```sh
npm ci && npm run build && npx wrangler@4 deploy
```

## Variáveis no Render

`SCHOOL_URL_TEMPLATE=https://{slug}.didaxedu.app` define os links de convite, o login e o "Link de
acesso" do backoffice. `APP_BASE_URL` é o endereço geral, usado quando não há endereço por escola.

Os endereços `app-edu.workers.dev` são os antigos, mantidos na transição.
