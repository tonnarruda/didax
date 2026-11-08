# API — Plano de Aula

Deriva de [spec.md](spec.md). Prefixo: `/v1`. Corpo e resposta em JSON UTF-8.

---

## Autenticação

`POST /v1/auth/login` emite um access token JWT **EdDSA** (15 minutos) e um
refresh rotativo (cookie HttpOnly `didax_refresh`). O papel, o tenant e as
turmas vêm do diretório da escola, não do cliente.

Nas demais rotas: `Authorization: Bearer <JWT>`. Claims exigidas:

| Claim | Tipo | Significado |
|---|---|---|
| `sub` | string | ID do usuário → `actor.user_id` |
| `name` | string | Nome exibido (vai para o autor da versão) |
| `role` | string | `professor` \| `coordenador` \| `administrador` \| `aluno` — emitido pelo IdP |
| `tenant` | string | ID da escola → isolamento (BR-08) |
| `classes` | []string | Turmas do ator — resolve compartilhamento por turma (PM-02) |
| `iss` | string | Emissor (`JWT_ISSUER`, padrão `didax`) |
| `aud` | string | Audiência (`JWT_AUDIENCE`, padrão `didax-api`) |
| `jti` | string | ID do access token (revogação no logout) |
| `iat` | number | Emissão (unix) |
| `exp` | number | Expiração (unix) — **obrigatório**; token sem `exp` ou com `exp=0` é recusado |

Rotas públicas de sessão: `POST /v1/auth/login`, `POST /v1/auth/refresh`,
`POST /v1/auth/logout`. `GET /v1/auth/me` exige Bearer.

Em `AUTH_MODE=dev` a API ainda aceita, no lugar do Bearer, os cabeçalhos
`X-Didax-User`, `X-Didax-Name`, `X-Didax-Role`, `X-Didax-Tenant`,
`X-Didax-Classes`. Serve para testes de contrato; em `AUTH_MODE=jwt` (padrão)
esses cabeçalhos são ignorados.

---

## Endpoints

| Método | Rota | Requisito |
|---|---|---|
| `GET` | `/v1/healthz` | — |
| `GET` | `/v1/bncc/skills` | FR-04 |
| `GET` | `/v1/lesson-plans/onboarding` | FR-26 |
| `POST` | `/v1/lesson-plans` | FR-01 |
| `POST` | `/v1/lesson-plans/generate` | FR-02 |
| `GET` | `/v1/lesson-plans` | FR-19..FR-21 |
| `GET` | `/v1/lesson-plans/{id}` | PM-02 |
| `PATCH` | `/v1/lesson-plans/{id}` | FR-13, FR-14, FR-18 |
| `POST` | `/v1/lesson-plans/{id}/publish` | ST-02 (só administrador) |
| `POST` | `/v1/lesson-plans/{id}/submit` | ST-02a (professor envia para aprovação) |
| `POST` | `/v1/lesson-plans/{id}/approve` | ST-02b (coordenação aprova e publica; exige envio) |
| `POST` | `/v1/lesson-plans/{id}/return` | ST-02b (coordenação devolve com comentário; tira da fila) |
| `POST` | `/v1/lesson-plans/{id}/duplicate` | FR-03 |
| `POST` | `/v1/lesson-plans/{id}/archive` | FR-23 |
| `POST` | `/v1/lesson-plans/{id}/unarchive` | FR-23 |
| `DELETE` | `/v1/lesson-plans/{id}` | FR-24 |
| `DELETE` | `/v1/lesson-plans/{id}/purge` | FR-37 |
| `POST` | `/v1/lesson-plans/trash/empty` | FR-37 |
| `POST` | `/v1/lesson-plans/{id}/restore` | FR-24 |
| `PUT` | `/v1/lesson-plans/{id}/favorite` | FR-22 |
| `DELETE` | `/v1/lesson-plans/{id}/favorite` | FR-22 |
| `GET` | `/v1/lesson-plans/{id}/versions` | FR-15 |
| `GET` | `/v1/lesson-plans/{id}/versions/{number}` | FR-15 |
| `POST` | `/v1/lesson-plans/{id}/versions/{number}/restore` | FR-16 |
| `GET` | `/v1/lesson-plans/{id}/versions/diff?from=&to=` | FR-17 |
| `POST` | `/v1/lesson-plans/{id}/shares` | FR-27 |
| `DELETE` | `/v1/lesson-plans/{id}/shares/{shareId}` | FR-28 |
| `GET` | `/v1/lesson-plans/{id}/export?format=` | FR-30 |
| `POST` | `/v1/lesson-plans/{id}/ai/{action}` | FR-31..FR-34 |

---

## Criar manualmente — `POST /v1/lesson-plans`

Só `info.title` é obrigatório (FR-01).

```jsonc
// request
{
  "info": {
    "title": "Revolução Francesa",
    "subject": "História",
    "grade": "9º ano",
    "class_ids": ["cls_9a"],
    "duration_minutes": 100
  },
  "content": { "objectives": ["Identificar as causas"] }   // opcional
}
```

`201 Created` com o plano completo. Emite `lesson.created`.

---

## Gerar com IA — `POST /v1/lesson-plans/generate`

```jsonc
// request — wizard (FR-04); subject, grade e theme obrigatórios
{
  "subject": "Matemática",
  "grade": "9º ano",
  "theme": "Frações",
  "knowledge_objects": "Operar com frações heterogêneas",
  "learning_objectives": "Resolver problemas com frações em contextos cotidianos",
  "duration_minutes": 50,
  "methodology": "sala_invertida",
  "language": "pt-BR",
  "skills": [{"code": "EF09MA05", "description": "Utilizar frações"}],
  "attachments": [{"name": "slides.pdf"}],
  "web_search": false
}
```

`methodology` ∈ `aula_expositiva` · `sala_invertida` · `abp` · `gamificacao` · `ensino_hibrido` (opcional; vazio ⇒ a IA escolhe)
`language` ∈ `pt-BR` · `en` · `es` (default `pt-BR`)
`attachments` — metadados apenas (sem upload nesta iteração)
`web_search` — flag no prompt (sem tool de busca real nesta iteração)

`201 Created` com o plano em `draft`, `origin: "ai"`. Emite `lesson.created` e
`lesson.generated_ai`.

Falhas: `503 ai_unavailable` (retentável, FR-34) · `502 ai_invalid_output`
(resposta fora do contrato ou sem BNCC, BR-03). Em ambas nenhum plano é criado.

---

## Buscar BNCC — `GET /v1/bncc/skills?q=&subject=&grade=&limit=`

Busca habilidades por código ou palavra-chave. Com `subject` e `grade`, restringe
ao componente/série da aula; sem `q`, pré-carrega esse recorte.

O catálogo é carregado de `backend/data/bncc.json` e, com MongoDB, seedado na
coleção `bncc_skills` na subida da API.

`200` → `{ "items": [{ "code", "description" }] }`

---

## Listar — `GET /v1/lesson-plans`

| Parâmetro | Valores | Requisito |
|---|---|---|
| `subject`, `grade`, `class_id` | string | FR-19 |
| `year` | inteiro | FR-19 |
| `status` | `draft` `published` `archived` `trashed` (repetível) | FR-19 |
| `origin` | `manual` `ai` `duplicate` | FR-19 |
| `favorite` | `true` | FR-19 |
| `shared` | `true` — apenas compartilhados comigo | FR-19 |
| `q` | texto livre ou código BNCC | FR-20 |
| `limit` | 1..100, padrão 20 | FR-21 |
| `cursor` | opaco, da resposta anterior | FR-21 |

Sem `status`, a listagem exclui `trashed` e `archived`. Ordenação fixa:
`updated_at` decrescente.

```jsonc
// 200
{
  "items": [ { /* plano */ } ],
  "total": 42,
  "next_cursor": "eyJ1IjoiMjAyNi0wNS0yMFQxNDozMTowMFoiLCJpIjoibHBfLi4uIn0"
}
```

---

## Editar — `PATCH /v1/lesson-plans/{id}`

Atualização parcial (FR-13): chave ausente = inalterada. Para **limpar** um campo
de texto, envie `""`; para esvaziar uma lista, envie `[]`.

> `null` é tratado como ausente, não como "limpar". Em Go, uma chave ausente e uma
> chave com `null` desserializam para o mesmo ponteiro nil, e distingui-las
> exigiria um tipo envelope em cada campo — complexidade que não se paga quando
> `""` e `[]` já expressam a intenção sem ambiguidade.

```jsonc
{
  "expected_version": 3,                    // obrigatório (FR-18)
  "info": { "duration_minutes": 150 },
  "content": {
    "stages": [ {"name": "Aquecimento", "duration_minutes": 5, "description": "..."} ]
  }
}
```

`200 OK` com o plano na versão 4. Emite `lesson.updated` e `lesson.saved`.

Falhas: `409 version_conflict` se `expected_version` ≠ versão atual ·
`409 conflict` se o plano está arquivado ou na lixeira (ST-05, ST-06) ·
`403 forbidden` sem permissão de edição.

---

## Versões

```jsonc
// GET /versions → 200
{"items": [{"number": 3, "reason": "ai:simplify", "status": "draft",
            "author": {"user_id": "usr_ana", "name": "Prof. Ana Silva", "role": "professor"},
            "created_at": "2026-05-20T14:31:00Z"}]}

// GET /versions/2 → 200 — snapshot completo
{"number": 2, "status": "draft", "info": {...}, "content": {...}, "reason": "updated", ...}

// POST /versions/2/restore → 200
// conteúdo da v2 volta a ser o atual E gera a v4 com reason "restored:2" (FR-16)

// GET /versions/diff?from=2&to=3 → 200
{
  "from": 2, "to": 3,
  "changes": [
    {"field": "content.methodology", "before": "Aula expositiva", "after": "Sala invertida"},
    {"field": "content.stages[1].description", "before": "...", "after": "..."}
  ]
}
```

Emite `lesson.version_restored` na restauração de versão e `lesson.restored` na
restauração da lixeira — eventos distintos, conforme PRD §20.

---

## Compartilhar — `POST /v1/lesson-plans/{id}/shares`

```jsonc
{"target": "user", "target_id": "usr_bruno", "access": "edit"}
```

`target` ∈ `user` (outro professor) · `class` (turma) · `school` (escola).
Para `school`, `target_id` é opcional e assume o tenant do ator.
`201 Created` com o compartilhamento. Emite `lesson.shared`.

---

## Exportar — `GET /v1/lesson-plans/{id}/export?format=markdown`

| `format` | `Content-Type` |
|---|---|
| `json` | `application/json` |
| `markdown` | `text/markdown; charset=utf-8` |
| `html` | `text/html; charset=utf-8` |

Emite `lesson.exported`. `422 unsupported_export_format` para qualquer outro
valor — incluindo `pdf` e `docx`, declarados fora de escopo em
[spec.md §9](spec.md#9-fora-de-escopo-declarado).

---

## Ações de IA — `POST /v1/lesson-plans/{id}/ai/{action}`

```jsonc
// request
{
  "expected_version": 3,
  "section": "stages",              // opcional; padrão "all"
  "instruction": "foque em exemplos do cotidiano"   // opcional
}
```

`section` ∈ `all` `objectives` `syllabus` `methodology` `stages` `resources`
`assessment` `activities` `homework` `notes`.

### Ações que alteram o plano (FR-31, FR-32) → `200 OK`

Reescrevem: `rewrite` · `simplify` · `harden` · `adapt_adhd` · `adapt_asd` ·
`adapt_low_literacy` · `shorten` · `lengthen`

Inserem: `insert_dynamic` · `insert_practical_activity` ·
`insert_group_activity` · `generate_exercises` · `generate_rubric` ·
`generate_materials_list` · `generate_homework`

```jsonc
{"plan": { /* plano na nova versão */ }, "summary": "Linguagem simplificada nas 5 etapas."}
```

### Ações delegadas a outros módulos (FR-33) → `202 Accepted`

`generate_slides` · `generate_assessment` — o plano **não** é alterado.

```jsonc
{
  "handoff": {
    "module": "slides",
    "seed": {
      "source_plan_id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Revolução Francesa",
      "subject": "História", "grade": "9º ano",
      "outline": ["Introdução", "Desenvolvimento", "Encerramento"],
      "objectives": ["..."],
      "competencies": [{"code": "EF09HI03", "description": "..."}]
    }
  }
}
```

---

## Exclusão definitiva — FR-37

```
DELETE /v1/lesson-plans/{id}/purge   → 204
POST   /v1/lesson-plans/trash/empty  → 200 {"purged": 3}
```

**Irreversível**: apaga o documento do plano e todo o histórico de versões
(BR-04a, [spec.md §10](spec.md#10-mudança-de-regra-br-04-e-a-exclusão-definitiva)).

Só sobre plano que já está na lixeira — plano ativo devolve `409 conflict`.
Exigir os dois passos é deliberado.

Exclusivo do dono e do administrador (PM-05): destinatário de compartilhamento
em `edit` e coordenador recebem `403`. Esvaziar a lixeira purga apenas o que o
ator poderia purgar individualmente.

Emite `lesson.deleted` com `soft: false` por plano removido.

---

## Onboarding — `GET /v1/lesson-plans/onboarding`

```jsonc
{"first_access": true, "owned_plan_count": 0}
```

`first_access` é `true` quando o professor não tem nenhum plano próprio,
contando os que estão na lixeira (FR-26) — assim quem excluiu tudo não recebe
onboarding de novo.

---

## Erros

```jsonc
{
  "error": {
    "code": "validation_failed",
    "message": "info.title é obrigatório",
    "retryable": false,
    "details": [{"field": "info.title", "reason": "required"}]
  }
}
```

Códigos e status: ver [spec.md §6](spec.md#6-erros). `retryable=true` em
`ai_unavailable`, `internal` e `rate_limited`.
