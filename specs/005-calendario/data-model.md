# Modelo de dados do calendário

## `calendar_events`

Documento com `_id`, `tenant_id`, `owner_id`, `title`, `kind`, `starts_at`, `ends_at`, `class_id`, `ref_type`, `ref_id`, `created_at` e `updated_at`.

Há índice em `(tenant_id, owner_id, starts_at)`.
