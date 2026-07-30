# API de turmas

- `POST /v1/classes`
- `GET /v1/classes`
- `GET|PATCH|DELETE /v1/classes/{id}`
- `POST /v1/classes/{id}/students`
- `DELETE /v1/classes/{id}/students/{studentId}`
- `PUT /v1/classes/{id}/attendance`
- `GET /v1/classes/{id}/attendance`

O `PUT` de frequência recebe `date` e `marks`, com `student_id` e `present`.
