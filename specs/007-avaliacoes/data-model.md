# Modelo de dados de avaliações

## `assessments`

Documento com `_id`, `tenant_id`, `owner_id`, `title`, `subject`, `grade`, `class_ids`, `status`, `origin`, `source_plan_id`, `rubric`, `items`, `created_at` e `updated_at`.

Cada item contém `question_id` opcional, `prompt`, `type`, `choices`, `answer` e `points`.

Há índices em `(tenant_id, owner_id, status, updated_at)` e `(tenant_id, subject, grade)`.
