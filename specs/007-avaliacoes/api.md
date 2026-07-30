# API de avaliações

- `POST /v1/assessments`
- `GET /v1/assessments?q={texto}&subject={disciplina}&grade={serie}&status={estado}`
- `GET /v1/assessments/{id}`
- `PATCH /v1/assessments/{id}`
- `DELETE /v1/assessments/{id}`
- `POST /v1/assessments/generate`
- `POST /v1/assessments/from-handoff`
- `POST /v1/assessments/{id}/publish`

A exclusão responde `204`; criação e geração respondem `201`.
