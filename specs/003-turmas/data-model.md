# Modelo de dados de turmas

## `classes`

Documento com `_id`, `tenant_id`, `owner_id`, `name`, `grade`, `subject`, `students`, `created_at` e `updated_at`.

## `attendance_sessions`

Documento com `_id`, `tenant_id`, `class_id`, `owner_id`, `date`, `marks`, `created_at` e `updated_at`.

Há índice único em `(tenant_id, class_id, date)`.
