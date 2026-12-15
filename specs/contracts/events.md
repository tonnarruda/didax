# Contratos de eventos

Eventos trocados entre serviços pelo EventBus (`backend/shared/events`). Fonte: PRD §5, com as mudanças da SPEC-003.
Os tipos Go ficam no `api` do serviço que publica (SPEC-003 AR-10); um teste confere que este documento cita todo
evento e todo campo do código.

Todo evento chega no envelope:

```json
{ "eventId": "…", "type": "SchoolCreated", "occurredAt": "2026-12-15T12:00:00Z", "payload": { … } }
```

Regras gerais:

- **Assinante idempotente.** A mesma mensagem pode chegar mais de uma vez (SPEC-001 BR-07, SPEC-003 BR-36). O
  assinante usa o banco (índice único) para não repetir efeito.
- **Sem serviço de terceiros.** O bus é em memória; durabilidade, quando o evento cria estado em outro serviço, vem do
  outbox no Mongo (decisão de 2026-12-15).
- **Campos novos são opcionais.** Assinante ignora campo que não conhece; campo que some é mudança de contrato e pede
  nova versão do evento.

---

## SchoolCreated

| | |
|---|---|
| **Publica** | `school` (`services/school/api.TopicSchoolCreated`) |
| **Assinam** | `billing` (cria a assinatura, SPEC-003 FR-48); `pedagogical-ai` (cria a carteira, SPEC-004) |
| **Entrega** | Outbox no documento da escola: pelo menos uma vez, com nova tentativa (SPEC-003 BR-36) |

| Campo | Tipo | Descrição |
|---|---|---|
| `schoolId` | string (ObjectID) | Escola criada |
| `schoolName` | string | Nome no momento da criação |
| `createdByUserId` | string (ObjectID) | Platform admin que cadastrou |
| `initialAcademicYear` | int | Ano letivo criado `ACTIVE` junto com a escola |
| `teacherSeats` | int | Vagas de professor contratadas (além do PRD §5, SPEC-003 D-27) |
| `planCode` | string | Plano contratado (além do PRD §5, SPEC-003 D-27) |
| `aiMonthlyCredits` | int | Cota mensal de créditos de IA negociada (além do PRD §5, SPEC-004 FR-62, D-30) |

## SubscriptionUpdated

| | |
|---|---|
| **Publica** | `billing` (`services/billing/api.TopicSubscriptionUpdated`) |
| **Assinam** | `school` (espelha o status da escola, SPEC-003 FR-56); `pedagogical-ai` (SPEC-004) |
| **Entrega** | Direto no bus (SPEC-003 BR-38): o efeito se refaz na próxima alteração |

| Campo | Tipo | Descrição |
|---|---|---|
| `schoolId` | string (ObjectID) | Escola da assinatura |
| `planCode` | string | Plano |
| `status` | string | `ACTIVE`, `PAST_DUE`, `SUSPENDED` ou `CANCELED` |
| `teacherSeats` | int | Vagas de professor (no lugar dos `limits` do PRD §5) |
| `aiMonthlyCredits` | int | Cota mensal de créditos de IA negociada (SPEC-004 FR-62, D-30) |

## ClassGroupSubjectsUpdated

| | |
|---|---|
| **Publica** | `school` (`services/school/api.TopicClassGroupSubjectsUpdated`) |
| **Assinam** | Ninguém ainda (auditoria e notificações futuras, PRD §5) |
| **Entrega** | Direto no bus (SPEC-003 BR-38) |

| Campo | Tipo | Descrição |
|---|---|---|
| `schoolId` | string (ObjectID) | Escola |
| `classGroupId` | string (ObjectID) | Turma |
| `activeSubjectIds` | string[] (ObjectID) | Disciplinas ativas da turma depois da alteração |
