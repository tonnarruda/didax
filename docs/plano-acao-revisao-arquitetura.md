# Plano de ação — revisão de arquitetura

O plano cobre os 19 achados da revisão, na ordem em que um bloqueia o outro. Começa pelo que impede publicar com segurança e fecha com o que só vira risco quando a operação crescer.

## Premissas

- Cada item abaixo vira trabalho de código, configuração ou decisão explícita. Nada fica só como observação.
- Produção continua publicando pela `main`. Por isso o CI volta antes de qualquer correção grande.
- Os esforços são estimativas.
- Os itens **QUESTION** entram na primeira onda: sem eles, P0 de storage e Fluência fica incompleto.

## Onda 0 — Confirmar o chão de produção (mesmo dia)

Antes de rotacionar chave ou exigir R2, conferir o que o painel realmente tem.

| # | Achado | Ação | Pronto quando |
|---|---|---|---|
| Q1 | Topologia real | Confirmar no Render: plano, `R2_*`, `BLOB_ENCRYPTION_KEY`, `TRUSTED_PROXIES`, `READING_ENGINE_URL`/`KEY`, `FLUENCY_UPLOAD_SECRET`. Confirmar backup/restore do Atlas. Confirmar onde o `reading-engine` está no ar. | Checklist preenchido, com evidência do painel |
| Q2 | Pasta `specs/` | Recolocar `specs/` no repositório **ou** atualizar o README para a fonte viva (`backend/api/openapi.yaml`, `docs/`) | README e tree batem |

Se Q1 mostrar produção **sem R2**, o BLOCKER da chave e o MAJOR do disco efêmero viram incidente ativo: rotacionar, migrar blobs e só então seguir.

## Onda 1 — P0: parar o sangramento (1–2 dias)

Três frentes em paralelo depois do checklist.

### 1. BLOCKER — chave de áudio no git + disco efêmero

Arquivos: `backend/data/fluency-audio/.key`, `.gitignore`, `backend/internal/config/config.go`, `backend/cmd/api/main.go`, `render.yaml`.

1. Tirar `.key` do índice e do histórico; ignorar `backend/data/fluency-audio/`.
2. Rotacionar a chave. Se algum blob local tiver sido cifrado com a chave vazada, recriptografar ou invalidar.
3. Em `ENV=production`, recusar boot sem R2 completo e `BLOB_ENCRYPTION_KEY`.
4. Produção deixa de gerar `.key` em disco.

**Pronto:** `git ls-files` sem `.key`; `config.Load` falha em produção sem R2; CI falha se aparecer `.key` no tree.

Cobre também o **MAJOR** “produção aceita disco efêmero”.

### 2. CRITICAL — CI pausado

Arquivos: `.github/workflows/backend.yml`, `frontend.yml`, `e2e.yml`. Criar workflows de backoffice e `reading-engine`.

1. Religar `push`/`pull_request`.
2. Manter o probe que falha se o Mongo foi pulado.
3. Backoffice: `tsc`, `vitest`, build.
4. `reading-engine`: `pytest`.

**Pronto:** um PR com falha proposital não entra na `main`.

### 3. CRITICAL — LGPD sem Fluência e Letramento

Arquivos: `backend/internal/adapters/mongo/privacy.go`, `backend/internal/app/privacy/service.go`, `export.go`, `backend/internal/domain/privacy/privacy.go`.

1. Incluir sessões de fluência, áudio, produções e manuscritos no footprint, no catálogo e na exportação.
2. Anonimizar/apagar esses dados e blobs no mesmo fluxo de scans.
3. Recusar exclusão total se houver fluência ou redação, no mesmo critério do histórico escolar.

**Pronto:** teste de integração com aluno que só tem leitura/redação; depois de anonimizar, zero `student_ref`/`student_id` residual e blobs apagados.

## Onda 2 — P1: falhas de produção já mapeadas (3–5 dias)

Fazer depois do CI verde. Cada item é um PR pequeno.

| Ordem | Achado | Correção mínima | Teste de pronto |
|---|---|---|---|
| 4 | CRITICAL — Fluência sem lease | Claim atômico `audio_validated` → `processing_ai` com `lease_until`; retomar lease vencido; update condicionado ao estado; teto na listagem | Crash após `StartProcessing`; dois workers na mesma sessão |
| 5 | MAJOR — tenant guard só loga | Em produção, falhar o comando na violação; `hasTenant` exige igualdade com tenant não vazio | `find` sem `tenant_id` não devolve documento |
| 6 | MAJOR — rascunho do Letramento | `ReplaceOne` com `draft_version` esperada; conflito se não casar | Dois `SaveDraft` simultâneos: um grava, o outro recebe conflito |
| 7 | MAJOR — transferência de matrícula | Transação Mongo nas duas escritas, ou inserir a nova antes de encerrar a antiga com regra de unicidade | Interrupção no meio não deixa aluno sem turma ativa |
| 8 | MAJOR — upload de áudio e ReadTimeout | `SetReadDeadline` de alguns minutos no PUT de áudio; inventariar outros uploads grandes | Upload lento acima de 30 s completa |
| 9 | MAJOR — `TRUSTED_PROXIES` | Declarar CIDRs do Vercel/Render no blueprint; validar o IP visto pela API | Teste de `clientIP` com proxy confiável e cabeçalho forjado |
| 10 | MAJOR — franquia de IA | Fail-closed (503) se a leitura do budget falhar; reserva do custo antes da chamada | Store em erro → 503; duas chamadas no limite não passam as duas |
| 11 | MAJOR — `by-slug` varre escolas | Índice único de slug; busca direta; rate limit; 404 uniforme | Slug customizado sem `ListSchools`; excesso de tentativas → 429 |

## Onda 3 — P2: endurecimento (1–2 dias)

| # | Achado | Ação | Pronto quando |
|---|---|---|---|
| 12 | MINOR — secret padrão do upload | Exigir `FLUENCY_UPLOAD_SECRET` fora de desenvolvimento; recusar `fluency-upload` em produção | Boot de produção falha sem o secret |
| 13 | MINOR — blob sem magic em claro | Inventariar legado; depois recusar blob sem `DXB1` | `Open` falha sem magic no modo estrito |
| 14 | MINOR — idempotência fail-open | Se veio `Idempotency-Key` e o store falhou, 503 | Teste com store em erro |

## Onda 4 — P3: decisão e evolução

| # | Achado | Ação | Pronto quando |
|---|---|---|---|
| 15 | INFO — view-as para qualquer operador | Confirmar se a decisão de 24/12/2026 permanece. Se restringir, exigir permissão de suporte/ops na rota | Decisão registrada; se mudar, teste de perfil sem permissão → 403 |
| 16 | INFO — limites em memória e processo único | Manter uma instância até haver store compartilhado. Plano Render que não durma se a escola usa o produto em aula. `/ready` separado quando o deploy exigir | ADR curto; checklist de scale-out |
| 17 | QUESTION — reading-engine | Versionar o deploy do motor (URL, chave, rede privada, health) | Blueprint ou doc de hospedagem com o motor |

## Sequência de PRs sugerida

1. **PR ops/docs:** checklist Q1 + decisão de `specs/`.
2. **PR segurança de blob:** ignore, remoção da chave, boot de produção com R2.
3. **PR CI:** religar workflows e incluir backoffice/motor.
4. **PR LGPD:** Fluência e Letramento no apagamento.
5. **PR Fluência worker:** lease e recuperação de `processing_ai`.
6. **PR tenant guard** fail-closed.
7. **PR Letramento** lock de rascunho.
8. **PR matrícula** transferência atômica.
9. **PR borda HTTP:** timeout de upload, `TRUSTED_PROXIES`, `by-slug`.
10. **PR IA:** budget fail-closed + idempotência 503.
11. **PR P2 restante:** secret de upload, blobcrypt estrito.
12. **PR/ADR P3:** view-as, scale-out, deploy do motor.

PRs 2 e 3 podem sair juntos no mesmo dia. PRs 5–10 não devem começar com CI ainda pausado.

## Critério de encerramento

O plano acaba quando:

- nenhum `.key` de blob está no git;
- produção não sobe sem R2 e chave;
- CI barra merge;
- pedido LGPD cobre voz, redação e manuscrito;
- sessão de fluência não fica presa em `processing_ai`;
- os MAJOR da onda 2 têm teste de regressão verde no CI;
- Q1 e a decisão de view-as estão registradas.
