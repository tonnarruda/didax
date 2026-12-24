# App da escola na Cloudflare, com um endereço por escola

Endereço: `https://{slug}-didax.app-edu.workers.dev`. O slug é o ID da escola sem `sch_`
(`sch_colegio-azul` → `colegio-azul`), ou o campo `slug` da escola no banco, quando preenchido.
Trocar o slug exige criar o Worker novo antes e apagar o antigo depois.

## Peças

| Peça | Onde | Papel |
|---|---|---|
| Worker `didax-app` | `frontend/worker.mjs`, `frontend/wrangler.jsonc` | Serve o build e repassa `/v1/*` para a API no Render |
| Worker `{slug}-didax` | `frontend/enderecos/` | Endereço da escola; só repassa para o `didax-app` |
| Worker `backoffice-didax` | `backoffice/worker.mjs`, `backoffice/wrangler.jsonc` | Backoffice, em `https://backoffice-didax.app-edu.workers.dev` |
| `SCHOOL_URL_TEMPLATE` | API no Render | Liga o endereço nos convites, no login e no backoffice |

O `workers.dev` não aceita endereço curinga, por isso cada escola precisa do seu Worker. Publicar o
`didax-app` atualiza todas de uma vez.

## Publicar uma versão do app

```sh
cd frontend
npm ci && npm run build && npx wrangler@4 deploy
```

O backoffice publica do mesmo jeito, dentro de `backoffice/`. O deploy é manual: o push na `main` publica a API, mas não o app na Cloudflare. Publique a API antes.

## Escola nova

Depois de cadastrar no backoffice e **antes de enviar convites**:

```sh
cd frontend
node enderecos/criar.mjs sch_colegio-azul
```

Sem esse passo, o link do convite não abre.

## Variáveis no Render

`SCHOOL_URL_TEMPLATE=https://{slug}-didax.app-edu.workers.dev` e
`APP_BASE_URL=https://didax-app.app-edu.workers.dev`. Para conferir: a ficha da escola no backoffice mostra
o "Link de acesso".

O app e o backoffice saíram do Vercel em 2026-12-24.
