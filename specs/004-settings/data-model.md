# Modelo de dados de configurações

## `settings`

Documento com `tenant_id`, `user_id`, `display_name`, `locale`, `quick_actions`, `notify_events`, `notify_grades` e `updated_at`.

Há índice único em `(tenant_id, user_id)`.
