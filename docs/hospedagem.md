# Hospedagem: landing, app e backoffice no Vercel

Um frontend só atende todas as escolas, em `https://{slug}.didaxedu.app`. O slug é o ID da escola sem
`sch_` (`sch_colegio-azul` → `colegio-azul`), ou o campo `slug` da escola no banco, quando preenchido.
**Escola nova não exige passo nenhum aqui:** o endereço abre assim que ela é cadastrada. Subdomínio
que não é de escola mostra "Escola não encontrada".

| Endereço | Projeto no Vercel | Root Directory |
|---|---|---|
| `didaxedu.app`, `www` | `didax-landing` | `landing-page` |
| `*.didaxedu.app` | `didax-app` | `frontend` |
| `admin.didaxedu.app` | `didax-app`, o mesmo das escolas (ver abaixo) | `frontend` |
| `backoffice.didaxedu.app` | `didax-backoffice` (endereço exato ganha do curinga) | `backoffice` |

O app e o backoffice repassam `/v1/*` para a API no Render (`vercel.json` de cada um), então o navegador
fala com um domínio só. `www`, `app`, `api`, `admin` e `backoffice` são reservados: o cadastro recusa escola
com esses endereços.

O DNS fica no próprio Vercel (`ns1` e `ns2.vercel-dns.com`). O certificado curinga depende disso: não
troque os nameservers.

## Admin

`admin.didaxedu.app` é o app das escolas para a equipe Didax: entra com a conta do backoffice, escolhe a
escola, a visão e a pessoa, e usa o app como ela. Qualquer operador ativo pode, e pode alterar tudo.

- A alteração fica no nome da pessoa dentro da escola. Quem fez de verdade está na auditoria do backoffice:
  "Entrou no app como usuário" e "Alterou algo no app como usuário", gravada antes de alterar.
- Desativar o operador corta o acesso na hora. No desenvolvimento: `http://admin.localhost:5173`.

## Publicar

O merge na `main` publica a API (Render) e os três projetos. PR não gera preview. Build com erro mantém a
versão anterior no ar. Para voltar uma versão: `npx vercel rollback`, na pasta do projeto.

## Variáveis no Render

`SCHOOL_URL_TEMPLATE=https://{slug}.didaxedu.app` define os links de convite, o login e o "Link de
acesso" do backoffice. `APP_BASE_URL` é o endereço geral, usado quando não há endereço por escola.
