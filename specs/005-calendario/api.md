# API de calendário

- `POST /v1/calendar/events`
- `GET /v1/calendar/events?from={RFC3339}&to={RFC3339}`
- `GET /v1/calendar/events/{id}`
- `PATCH /v1/calendar/events/{id}`
- `DELETE /v1/calendar/events/{id}`

Datas e horas usam RFC3339. A exclusão responde `204`.
