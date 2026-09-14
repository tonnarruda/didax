# QA Review — main (`3ab5921...5f39ffd`)

## Veredito

| | |
| --- | --- |
| **Recomendação** | **Bloquear PR** |
| **Risco Geral** | Crítico |
| **Bugs Funcionais** | 2 (1 Crítico, 1 Médio) |
| **Regressões Confirmadas** | 0 |
| **Riscos Potenciais** | 3 |
| **Bloqueia release?** | Sim — BUG-1 |
| **Escopo analisado** | `3ab5921...5f39ffd` (main inteira) — 25 commits, 373 arquivos; profundidade máxima no tip `5f39ffd` (ciclo pedagógico) |

## Resumo Executivo

- **BUG-1 (Crítico):** `PlanEditorPage.jsx` na tip da `main` tem um `}` extra; o arquivo é importado no bootstrap e a SPA não sobe para professor/coordenador.
- **BUG-2 (Médio):** a home do aluno rotula “O que tenho para hoje”, mas planos, materiais, tarefas e provas não são filtrados pelo dia — só eventos usam o dia corrente.
- Nenhum regressão confirmada em consumidores existentes fora do fluxo novo do tip.
- Antes do release: corrigir BUG-1 e validar P0 (editor de plano + home aluno + fila coordenador).

## Índice de Achados

| ID | Tipo | Severidade | Título | Local |
| --- | --- | --- | --- | --- |
| BUG-1 | Bug Funcional | Crítico | `}` extra quebra o bootstrap do frontend | `PlanEditorPage.jsx:1213` |
| BUG-2 | Bug Funcional | Médio | “Hoje” do aluno não filtra por dia | `student.go:181-210` |
| RISK-1 | Risco Potencial | — | Fila trata todo rascunho como pendente de aprovação | `coordinator.go:107-117` |
| RISK-2 | Risco Potencial | — | Devolutiva sem notificação ao professor | `plans/service.go:ReturnForRevision` |
| RISK-3 | Risco Potencial | — | Falha silenciosa ao buscar handoff persistido | `AssessmentEditorPage.jsx` / `MaterialEditorPage.jsx` |
| CHARTER-1 | Exploratório | — | Fila de aprovação com muitos rascunhos WIP | 25 min |
| CHARTER-2 | Exploratório | — | Handoff em nova aba / sessionStorage vazio | 20 min |

## Bugs Funcionais

### BUG-1 — `}` extra impede carregar a aplicação

**Severidade:** Crítico

**Evidência:** Em `5f39ffd`, após `ShareDialog`, há um fechamento órfão:

```1211:1215:frontend/src/pages/PlanEditorPage.jsx
}
}

function ReviewDialog({ busy, onClose, onApprove, onReturn }) {
```

(`git show 5f39ffd:...` confirma o `}` na linha 1213.)

`frontend/src/main.jsx` importa o módulo de forma eager:

```13:13:frontend/src/main.jsx
import PlanEditorPage from './pages/PlanEditorPage.jsx'
```

**Passos para Reproduzir**

1. Checkout limpo em `5f39ffd` (sem o patch local do working tree).
2. Subir o frontend (`npm run dev` / build de produção).
3. Abrir qualquer rota autenticada (home do professor ou coordenador).

**Resultado Esperado:** SPA carrega; rotas de planos funcionam.  
**Resultado Obtido:** Erro de sintaxe no bundle; app não inicializa.

**Correção sugerida:** Remover o `}` extra na linha 1213 (já presente como alteração local não commitada em `PlanEditorPage.jsx`).

---

### BUG-2 — Bloco “hoje” do aluno lista conteúdo publicado sem filtro de data

**Severidade:** Médio

**Evidência:** Em `GetStudentHome`, `Today.Events` usa `eventsToday` / `sameUTCDay`, mas planos, homework, materiais e avaliações entram sem checagem de dia — avaliações reutilizam `recentAssessments` (até 5 publicadas da turma).

UI em `HomeStudentPage.jsx` rotula a seção como “O que tenho para hoje”.

**Passos para Reproduzir**

1. Publicar plano/material/prova na turma do aluno em data passada (ex.: semana anterior).
2. Logar como aluno no dia atual, sem novos eventos de calendário “hoje”.
3. Abrir “Minha área”.

**Resultado Esperado:** Em “hoje”, só itens relevantes ao dia corrente (ou empty state se não houver).  
**Resultado Obtido:** Planos, tarefas, materiais e provas antigos aparecem como se fossem de hoje.

**Correção sugerida:** Filtrar por data de publicação/aula (ou renomear a seção e o empty state para “publicado nas suas turmas”, alinhado ao texto já usado no empty).

## Riscos Potenciais

### RISK-1 — Fila de aprovação = todos os rascunhos

`GetCoordinatorHome` inclui todo `StatusDraft` em `pending_approvals`, sem estado “enviado para revisão”. WIP do professor aparece como pendência. Não há AC no diff para confirmar se é regra de negócio.

### RISK-2 — Devolutiva sem canal de aviso

`ReturnForRevision` persiste comentário e mantém rascunho, mas não cria notificação ao dono. O professor só vê o banner se abrir o plano. Indício no diff; impacto depende do processo pedagógico esperado.

### RISK-3 — Handoff persistido falha em silêncio

Em avaliação/material novos com `?handoff=1`, se `sessionStorage` estiver vazio e `getHandoff` falhar, o `catch` retorna sem feedback. Usuário fica em tela vazia de criação.

## Charters Exploratórios

### CHARTER-1 — Fila com volume real de rascunhos (→ RISK-1)

**Área:** Home do coordenador → pendentes → aprovar/devolver.  
**Oráculo:** Só entram planos que o professor pretende revisar; WIP não deve inundar a fila (ou o produto documenta o contrário).  
**Timebox:** 25 min.

### CHARTER-2 — Handoff cross-tab / refresh (→ RISK-3)

**Área:** Plano → gerar prova/slides → abrir destino em outra aba ou após reload.  
**Oráculo:** Semente persistida recria a entidade ou exibe erro claro; nunca tela muda sem explicação.  
**Timebox:** 20 min.

## Regressões Confirmadas

Nenhuma regressão confirmada. As dependências analisadas estão listadas no Mapa de Impacto.

## Mapa de Impacto

| Elemento Alterado | Dependência Compartilhada | Consumidor Existente | Fluxo Existente | Situação |
| ----------------- | ------------------------- | -------------------- | --------------- | -------- |
| `Plan.Can` (aluno + CapView) | `lessonplan.permissions` | `memrepo.List` / `Get` | Listagem/leitura de planos | Sem impacto verificado (antes aluno não via; agora só publicado ∩ turma) |
| `Approve` → `ApproveWithReview` | `plans.Service.Approve` | `PlansListPage` `approvePlan(id)` | Aprovar pela lista | Sem impacto verificado (body vazio ainda publica) |
| `approvePlan` API client | `lessonPlans.js` | `PlanEditorPage`, `HomeCoordinatorPage`, `PlansListPage` | Aprovação UI | Sem impacto verificado |
| Notificações `MarkRead` | `NotificationRepository` via type assert no repo de correções | `Topbar` | Marcar lida | Sem impacto verificado (mongo/memrepo implementam a interface) |
| Handoff persistido | `HandoffRepository` | `AssessmentEditorPage`, `MaterialEditorPage` | Criar a partir do plano | Sem impacto verificado (fallback sessionStorage mantido) |
| Coverage BNCC | `reports.Coverage` | `ReportsPage` | Relatórios | Sem impacto verificado (seção nova) |

## Áreas Verificadas sem Impacto

- Aprovação pela lista de planos ainda chama `approve` sem body e publica.
- Permissão de aluno para ver plano exige publicado + interseção de turma.
- Módulos de handoff (`avaliacoes` / `slides`) alinhados entre domínio e editores.
- Intervalos de bimestre no backend batem com o default de mês da UI de relatórios.
- Persistência de “lido” em notificações não remove itens; só altera flag `read`.
- Rotas de aluno não montam `PlanEditorPage` (quebra do BUG-1 afeta professor/coordenador via bootstrap compartilhado).

## Suite de Regressão Recomendada

### P0 — Obrigatório

1. Build/start do frontend em tip limpa da `main` → BUG-1.
2. Abrir editor de plano (professor e coordenador) após correção do `}` → BUG-1 / Mapa: `PlanEditorPage`.
3. Aluno: home “hoje” com conteúdo antigo vs evento do dia → BUG-2.
4. Coordenador: devolver com comentário obrigatório e aprovar com comentário opcional → Mapa: `ApproveWithReview` / `return`.

### P1 — Recomendado

1. Aprovar plano pela lista (`PlansListPage`) sem modal de revisão → Mapa: `approvePlan(id)`.
2. Handoff prova/material com e sem `sessionStorage` → RISK-3 / CHARTER-2.
3. Relatório BNCC por bimestre com plano publicado dentro/fora do intervalo → Mapa: `reports.Coverage`.
4. Marcar notificação como lida e recarregar Topbar → Mapa: `MarkRead`.

## Resumo de Risco

| Categoria | Quantidade |
| --------- | ---------- |
| Bugs Funcionais Confirmados | 2 |
| — Crítico | 1 |
| — Alto | 0 |
| — Médio | 1 |
| — Baixo | 0 |
| Riscos Potenciais (não contados como bug) | 3 |
| Regressões Confirmadas | 0 |
| — Crítico | 0 |
| — Alto | 0 |
| — Médio | 0 |
| — Baixo | 0 |

### Impacto Potencial

- Usuários Afetados: todos os usuários web (bootstrap); coordenadores/professores no ciclo de aprovação; alunos na home.
- Fluxos Impactados: login → qualquer rota; revisão pedagógica; “hoje” do aluno.
- Dependências Compartilhadas: `PlanEditorPage` no router; `Plan.Can`; serviço de planos/aprovação.
- Integridade de Dados: sem evidência de corrupção; risco principal é indisponibilidade da UI e semântica incorreta de “hoje”.

### Avaliação Geral de Risco

Crítico

### Recomendação Final

**Bloquear PR**

A tip da `main` não é release-ready: o frontend não parseia. Corrigir BUG-1, revalidar P0 e só então considerar `Aprovar com Validação` para BUG-2 / riscos da fila e handoff.
