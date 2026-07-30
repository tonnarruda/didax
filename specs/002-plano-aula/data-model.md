# DATA MODEL — Plano de Aula (MongoDB)

Deriva de [spec.md](spec.md). Banco: `didax`.

---

## Coleções

| Coleção | Papel | Mutabilidade |
|---|---|---|
| `lesson_plans` | Agregado raiz. Um documento por plano. | Mutável |
| `lesson_plan_versions` | Snapshot completo por alteração (FR-14). | Append-only, com uma exceção: a exclusão definitiva apaga o histórico do plano (BR-04a, FR-37). Não há edição de versão (BR-09). |

Duas coleções em vez de versões embutidas porque o histórico cresce sem limite
e nunca é apagado (BR-04): embutir faria o documento do plano crescer até o
teto de 16 MB do BSON e encareceria toda leitura do plano atual.

---

## `lesson_plans`

`_id` é um UUID v4 (RFC 4122). O mesmo formato vale para `source_plan_id` e
para `plan_id` em `lesson_plan_versions`.

```jsonc
{
  "_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "sch_001",              // escola — chave de isolamento (BR-08)
  "owner_id": "usr_ana",               // professor dono
  "status": "draft",                   // draft | published | archived | trashed
  "origin": "ai",                      // manual | ai | duplicate
  "source_plan_id": null,              // preenchido quando origin=duplicate (FR-03)
  "version": 3,                        // nº da versão atual; usado no lock otimista
  "favorite": false,
  "year": 2026,                         // ano letivo — filtro (FR-19)

  "info": {                             // FR-05
    "title": "Revolução Francesa",
    "subject": "História",
    "grade": "9º ano",
    "class_ids": ["cls_9a"],
    "duration_minutes": 100
  },

  "content": {
    "objectives":   ["Identificar as causas..."],                    // FR-06
    "competencies": [{"code": "EF09HI03", "description": "..."}],    // FR-07
    "skills":       [{"code": "EF09HI04", "description": "..."}],    // FR-08
    "syllabus":     "Antigo Regime, crise...",                       // FR-09
    "methodology":  "Aula expositiva dialogada...",                  // FR-09
    "stages": [                                                      // FR-10
      {"name": "Introdução", "duration_minutes": 10, "description": "..."}
    ],
    "resources":  ["Projetor", "Mapa impresso"],                     // FR-11
    "assessment": ["Participação na discussão"],                     // FR-11
    "activities": [                                                  // FR-11
      {"title": "Linha do tempo", "description": "...", "duration_minutes": 20}
    ],
    "homework": "Ler páginas 40-48.",                                // FR-12
    "notes": ""                                                      // FR-09
  },

  "wizard_input": {                     // preservado quando origin=ai (FR-04)
    "subject": "História",
    "grade": "9º ano",
    "theme": "Revolução Francesa",
    "knowledge_objects": "Figuras geométricas espaciais; faces, arestas e vértices",
    "learning_objectives": "Identificar sólidos geométricos do cotidiano",
    "duration_minutes": 100,
    "methodology": "aula_expositiva",
    "language": "pt-BR",
    "skills": [{"code": "EF09HI03", "description": "..."}],
    "attachments": [{"name": "mapa.pdf"}],
    "web_search": false
  },

  "shares": [                           // FR-27
    {
      "id": "shr_a1b2",
      "target": "user",                 // user | class | school
      "target_id": "usr_bruno",
      "access": "edit",                 // view | edit
      "shared_by": "usr_ana",
      "created_at": "2026-05-20T14:00:00Z"
    }
  ],

  "search_terms": ["revolução", "francesa", "EF09HI03", "EF09HI04"],

  "created_at":   "2026-05-18T09:00:00Z",
  "updated_at":   "2026-05-20T14:31:00Z",
  "published_at": null,
  "archived_at":  null,
  "trashed_at":   null,
  "purge_after":  null                  // trashed_at + 30 dias (BR-07)
}
```

### Campos derivados

| Campo | Como é mantido | Serve a |
|---|---|---|
| `search_terms` | Recalculado a cada escrita: tokens de título, tema, objetivos e conteúdo programático + códigos BNCC em maiúsculas. | FR-20 |
| `purge_after` | `trashed_at + 30d` ao enviar para a lixeira; `null` ao restaurar. | FR-25, BR-07 |
| `year` | Extraído de `created_at` na criação; editável. | FR-19 |
| `version` | Incrementado por escrita bem-sucedida; é o `expected_version` do lock. | FR-14, FR-18 |

`search_terms` é um campo materializado em vez de um índice de texto direto
sobre `info`/`content` porque a busca precisa cobrir **código BNCC** junto com
prosa (FR-20), e um índice `text` não casa `EF09HI03` como token isolado dentro
de descrições longas de forma confiável.

---

## `lesson_plan_versions`

```jsonc
{
  "_id": "lpv_2c8e...",
  "plan_id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "sch_001",
  "number": 3,                          // sequencial a partir de 1
  "status": "draft",                    // status no momento do snapshot
  "info": { /* cópia integral */ },
  "content": { /* cópia integral */ },
  "reason": "ai:simplify",              // created | updated | published | restored:2 | ai:<ação> | duplicated
  "author": {"user_id": "usr_ana", "name": "Prof. Ana Silva", "role": "professor"},
  "created_at": "2026-05-20T14:31:00Z"
}
```

O snapshot é completo, não um delta. O diff (FR-17) é calculado na leitura
comparando dois snapshots — assim restaurar (FR-16) é uma cópia direta, sem
precisar reaplicar cadeia de deltas, e uma versão corrompida não invalida as
posteriores.

---

## Índices

### `lesson_plans`

| # | Chaves | Tipo | Serve a |
|---|---|---|---|
| 1 | `{tenant_id: 1, owner_id: 1, status: 1, updated_at: -1}` | composto | Listagem do professor ordenada por atualização (FR-19, FR-21) |
| 2 | `{tenant_id: 1, status: 1, updated_at: -1}` | composto | Listagem do coordenador/admin (PM-03, PM-04) |
| 3 | `{tenant_id: 1, "shares.target": 1, "shares.target_id": 1}` | multikey | "Compartilhados comigo" (FR-19, PM-02) |
| 4 | `{tenant_id: 1, search_terms: 1}` | multikey | Busca (FR-20) |
| 5 | `{tenant_id: 1, "info.subject": 1, "info.grade": 1, year: 1}` | composto | Filtros de disciplina/série/ano (FR-19) |
| 6 | `{tenant_id: 1, "info.class_ids": 1}` | multikey | Filtro por turma (FR-19) |
| 7 | `{purge_after: 1}` | esparso | Varredura de purga (FR-25) |

O índice 7 é esparso porque só planos na lixeira têm `purge_after`; a varredura
percorre apenas eles, não a coleção inteira.

> **Não usamos TTL index** para a purga. Um TTL do Mongo apagaria o documento
> automaticamente, sem oportunidade de emitir evento analítico nem de garantir
> que as versões sobrevivam (BR-04). A purga é um job da aplicação (FR-25).

### `lesson_plan_versions`

| # | Chaves | Tipo | Serve a |
|---|---|---|---|
| 1 | `{plan_id: 1, number: -1}` | composto, **único** | Listar/buscar versão; a unicidade impede dois snapshots com o mesmo número (FR-14) |
| 2 | `{tenant_id: 1, created_at: -1}` | composto | Auditoria por escola |

---

## Concorrência

Lock otimista sem transação (FR-18):

```
updateOne(
  filter: {_id: <id>, tenant_id: <tenant>, version: <expected>},
  update: {$set: {...campos..., version: <expected+1>}}
)
```

`matchedCount == 0` com o plano existindo ⇒ alguém escreveu no meio ⇒
`version_conflict`. Isso funciona em réplica única e não exige sessão
transacional.

A escrita de um plano e do seu snapshot de versão são **duas** operações, e sem
transação uma delas pode falhar sozinha. A ordem é: **plano primeiro, snapshot
depois**, com `_id` do snapshot derivado de `plan_id:number` (idempotente).

O motivo é qual falha parcial cada ordem produz:

| Ordem | Falha parcial possível | Consequência |
|---|---|---|
| **Plano → snapshot** *(escolhida)* | Plano na versão N+1 sem o snapshot N+1. | **Buraco** no histórico. O estado atual do plano continua correto e é a fonte de verdade; a próxima escrita grava N+2 normalmente. |
| Snapshot → plano | Snapshot N+1 gravado, `updateOne` do plano perde o lock otimista. | **Entrada falsa**: o histórico mostraria uma versão que nunca foi adotada. Pior: o escritor concorrente que ganhou o lock não conseguiria gravar o seu próprio N+1, porque o `_id` já estaria ocupado. |

Um buraco é detectável e reparável; uma entrada falsa corrompe o histórico e
travaria o escritor legítimo. Como as duas escritas são consecutivas no mesmo
processo, a janela de falha é pequena — e a inserção do snapshot é reexecutada
uma vez antes de registrar o erro.

> Uma versão anterior desta spec dizia o contrário (snapshot antes do plano),
> justificando o snapshot órfão como "inofensivo". Estava errado: com o índice
> único em `{plan_id, number}`, o órfão bloqueia o escritor concorrente.

Transação multi-documento resolveria os dois casos, mas exigiria replica set — e
o desenvolvedor roda um `mongod` avulso.

---

## Purga (FR-25)

```
1. buscar planos com status=trashed e purge_after <= agora
2. para cada um:
   a. apagar lesson_plan_versions do plano   ← BR-04a
   b. apagar o documento do plano
   c. emitir lesson.deleted com soft=false
```

A ordem é **histórico primeiro, plano depois** — o inverso da ordem de escrita.
Sem transação, se a segunda operação falhar, o plano continua na lixeira e uma
nova tentativa completa a exclusão. Na ordem contrária, sobrariam versões órfãs:
dados que o professor pediu para apagar e que ninguém mais alcança pela API para
tentar de novo.

A mesma rotina atende a purga manual (FR-37) e a automática (FR-25), para que
"purgar" tenha um único significado no módulo.

Executado por um job periódico no processo da API (intervalo configurável) e
exposto como método de serviço, para ser testável sem esperar o relógio.
