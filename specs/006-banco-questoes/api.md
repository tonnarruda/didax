# API do banco de questões

- `POST /v1/questions`
- `GET /v1/questions?q={texto}&subject={disciplina}&grade={serie}`
- `GET /v1/questions/{id}`
- `PATCH /v1/questions/{id}`
- `DELETE /v1/questions/{id}`
- `POST /v1/questions/generate`

A exclusão responde `204`. A geração responde `201` com `items`.
