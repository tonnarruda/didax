# Modelo de dados do banco de questões

## `questions`

Documento com `_id`, `tenant_id`, `owner_id`, `prompt`, `type`, `choices`, `answer`, `difficulty`, `subject`, `grade`, `skill_codes`, `tags`, `created_at` e `updated_at`.

Há índices em `(tenant_id, owner_id, updated_at)` e `(tenant_id, subject, grade)`.
