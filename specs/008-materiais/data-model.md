# Modelo de dados de materiais

## `materials`

Documento com `_id`, `tenant_id`, `owner_id`, `title`, `type`, `subject`, `grade`, `class_ids`, `status`, `origin`, `source_plan_id`, `outline`, `body`, `slides`, `created_at` e `updated_at`.

`slides` é uma lista de `{title, bullets, notes}`, omitida quando vazia. Materiais anteriores ao campo não têm `slides`.
