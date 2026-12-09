# API da biblioteca

- `GET /v1/library?q=&type=&subject=&grade=&limit=`

Cada item contém `id`, `type`, `title`, `subject`, `grade`, `updated_at`, `path` e `status` (situação no módulo de origem). Plano em rascunho enviado à coordenação traz também `awaiting_review: true`.

Avaliações e materiais seguem o mesmo recorte de `GET /v1/assessments` e `GET /v1/materials` para o perfil.
