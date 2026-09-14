# Casos E2E — Ciclo pedagógico (DDX-16)

Só entram nesta lista jornadas que precisam da UI (ISTQB §18). Spec: `e2e/spec/ciclo_pedagogico.spec.ts`.

`- [x]` = automatizado e verde na suíte. `- [ ]` = caso E2E ainda sem spec.

## Resumo

| ID | Cenário | Automatizado |
| ---- | -------- | ------------ |
| TC01 | Coordenador devolve rascunho e professor vê a devolutiva | [x] |
| TC02 | Coordenador aprova na fila e aluno vê o plano hoje | [x] |
| TC03 | Professor marca notificação como lida e o badge some | [x] |
| TC04 | Coordenador vê a fila vazia quando não há rascunho | [x] |
| TC05 | Aluno vê o hoje vazio quando nada foi publicado | [x] |
| TC06 | Coordenador vê prazo e devolutiva já registrados na fila | [x] |
| TC07 | Professor cria avaliação a partir do handoff persistido, sem sessionStorage | [x] |
| TC08 | Professor vê habilidades BNCC cobertas no relatório do bimestre | [x] |
| TC09 | Professor cria material a partir do handoff persistido, sem sessionStorage | [x] |
| TC10 | Handoff de slides não preenche uma nova avaliação | [x] |
| TC11 | Aluno que abre área de coordenador ou plano é mantido na área do aluno | [x] |
| TC12 | Professor vê cobertura BNCC vazia no bimestre | [x] |
| TC13 | Professor troca o bimestre e a cobertura BNCC muda | [x] |
| TC14 | Coordenador aprova o rascunho pelo editor do plano | [x] |
| TC15 | Aluno vê material publicado em O que tenho para hoje | [x] |
| TC16 | Professor não vê Aprovar no próprio rascunho | [x] |
| TC17 | Coordenador aprova o rascunho pela lista de planos | [x] |
| TC18 | Rascunho do professor aparece na fila do coordenador | [x] |
| TC19 | Login com senha inválida mostra erro | [x] |
| TC20 | Professor que abre área de coordenador permanece na home | [x] |
| TC21 | Sessão expirada no reload volta para o login | [x] |
| TC22 | Rascunho WIP sem envio não aparece na fila | [x] |
| TC23 | Falha ao buscar handoff persistido mostra erro | [x] |

## Casos

### TC01 - Coordenador devolve rascunho e professor vê a devolutiva

**Automatizado:** [x] `coordenador devolve rascunho e professor vê a devolutiva`

**Pré-condição:** há um plano em rascunho na fila.

**Passos:**

1. Entrar como coordenador e abrir a fila de aprovação.
2. Revisar o rascunho sem preencher o comentário.
3. Preencher o comentário pedagógico, devolver e sair.
4. Entrar como professor e abrir o plano.

**Resultado esperado:**

- Devolver fica desabilitado enquanto o comentário está vazio.
- Após devolver, o plano sai da fila (volta ao professor).
- O professor vê o banner `Devolutiva do coordenador` com o comentário informado.

---

### TC02 - Coordenador aprova na fila e aluno vê o plano hoje

**Automatizado:** [x] `coordenador aprova rascunho e aluno vê o plano hoje`

**Pré-condição:** há um plano em rascunho com tarefa de casa.

**Passos:**

1. Entrar como coordenador e aprovar o rascunho na fila.
2. Conferir que o item saiu da fila.
3. Entrar como aluno e abrir O que tenho para hoje.

**Resultado esperado:**

- O rascunho some da fila.
- O aluno vê o título do plano e a tarefa de casa.
- O plano aparece sem link para `/planos`.

---

### TC03 - Professor marca notificação como lida e o badge some

**Automatizado:** [x] `professor marca notificação como lida e o badge some`

**Pré-condição:** existe uma notificação não lida.

**Passos:**

1. Entrar como professor.
2. Abrir as notificações e marcar o evento como lido.

**Resultado esperado:**

- O badge de não lidas desaparece.

---

### TC04 - Coordenador vê a fila vazia quando não há rascunho

**Automatizado:** [x] `coordenador vê a fila vazia quando não há rascunho`

**Pré-condição:** não há rascunho aguardando revisão.

**Passos:**

1. Entrar como coordenador e abrir a visão da escola.

**Resultado esperado:**

- A fila mostra `Nenhum rascunho aguardando revisão.`

---

### TC05 - Aluno vê o hoje vazio quando nada foi publicado

**Automatizado:** [x] `aluno vê o hoje vazio quando nada foi publicado`

**Pré-condição:** nada publicado nas turmas do aluno.

**Passos:**

1. Entrar como aluno.

**Resultado esperado:**

- O painel mostra `Nada para hoje nas suas turmas.`

---

### TC06 - Coordenador vê prazo e devolutiva já registrados na fila

**Automatizado:** [x] `coordenador vê prazo e devolutiva já registrados na fila`

**Pré-condição:** o rascunho já tem comentário de devolutiva e prazo.

**Passos:**

1. Entrar como coordenador e abrir a fila.

**Resultado esperado:**

- O item mostra o prazo (`Prazo:`) junto do rascunho.
- O item mostra a devolutiva (`Devolutiva: inclua a BNCC`).

---

### TC07 - Professor cria avaliação a partir do handoff persistido, sem sessionStorage

**Automatizado:** [x] `professor cria avaliação a partir do handoff persistido sem sessionStorage`

**Pré-condição:** existe semente persistida de avaliação no servidor; sessionStorage está vazio.

**Passos:**

1. Entrar como professor.
2. Abrir nova avaliação com handoff.

**Resultado esperado:**

- A avaliação é criada com o título da semente persistida, sem depender de sessionStorage.

---

### TC08 - Professor vê habilidades BNCC cobertas no relatório do bimestre

**Automatizado:** [x] `professor vê habilidades BNCC cobertas no relatório do bimestre` (inclui TC13)

**Pré-condição:** há habilidade coberta no bimestre atual.

**Passos:**

1. Entrar como professor e abrir Relatórios.

**Resultado esperado:**

- A cobertura BNCC do bimestre lista a habilidade (ex.: `EF09HI04`).

---

### TC09 - Professor cria material a partir do handoff persistido, sem sessionStorage

**Automatizado:** [x] `professor cria material a partir do handoff persistido sem sessionStorage`

**Pré-condição:** existe semente persistida de slides/material no servidor; sessionStorage está vazio.

**Passos:**

1. Entrar como professor.
2. Abrir novo material com handoff.

**Resultado esperado:**

- O material é criado com o título da semente persistida, sem depender de sessionStorage.

---

### TC10 - Handoff de slides não preenche uma nova avaliação

**Automatizado:** [x] `handoff de slides não preenche uma nova avaliação`

**Pré-condição:** só existe semente persistida de slides.

**Passos:**

1. Entrar como professor.
2. Abrir nova avaliação com handoff.

**Resultado esperado:**

- A tela permanece em `Nova avaliação`.
- Nenhuma avaliação é criada a partir da semente de slides.

---

### TC11 - Aluno que abre área de coordenador ou plano é mantido na área do aluno

**Automatizado:** [x] `aluno que abre área de coordenador ou plano permanece na área do aluno`

**Pré-condição:** sessão do aluno autenticada.

**Passos:**

1. Entrar como aluno.
2. Abrir a rota da área do coordenador.
3. Abrir a rota de um plano.

**Resultado esperado:**

- O aluno permanece em `Minha área`.
- Não vê a fila de aprovação nem o botão Aprovar do editor.

---

### TC12 - Professor vê cobertura BNCC vazia no bimestre

**Automatizado:** [x] `professor vê cobertura BNCC vazia no bimestre`

**Pré-condição:** nenhum plano publicado cobre habilidade no bimestre.

**Passos:**

1. Entrar como professor e abrir Relatórios.

**Resultado esperado:**

- A cobertura mostra `Nenhuma habilidade coberta em planos publicados neste bimestre.`

---

### TC13 - Professor troca o bimestre e a cobertura BNCC muda

**Automatizado:** [x] mesmo spec do TC08 (`switchesBimesterAndSeesEmpty`)

**Pré-condição:** o bimestre atual tem habilidade coberta; outro bimestre não tem.

**Passos:**

1. Entrar como professor e abrir Relatórios.
2. Confirmar a habilidade do bimestre atual.
3. Trocar para o bimestre sem cobertura.

**Resultado esperado:**

- A lista deixa de mostrar a habilidade do bimestre anterior.
- Aparece o estado vazio da cobertura.

---

### TC14 - Coordenador aprova o rascunho pelo editor do plano

**Automatizado:** [x] `coordenador aprova o rascunho pelo editor do plano`

**Pré-condição:** há um plano em rascunho.

**Passos:**

1. Entrar como coordenador e abrir o plano no editor.
2. Acionar Aprovar.
3. Confirmar a revisão pedagógica.

**Resultado esperado:**

- O modal de revisão pedagógica aparece.
- Depois da aprovação, o plano fica somente leitura com `Visão da escola — somente leitura.`

---

### TC15 - Aluno vê material publicado em O que tenho para hoje

**Automatizado:** [x] `aluno vê material publicado no que tem para hoje`

**Pré-condição:** há material publicado na turma do aluno.

**Passos:**

1. Entrar como aluno.

**Resultado esperado:**

- O material aparece em O que tenho para hoje, identificado como Material.
- Não há link para `/materiais`.

---

### TC16 - Professor não vê Aprovar no próprio rascunho

**Automatizado:** [x] `professor não vê Aprovar no próprio rascunho`

**Pré-condição:** o professor é dono de um plano em rascunho.

**Passos:**

1. Entrar como professor e abrir o plano.

**Resultado esperado:**

- O botão Aprovar não aparece no editor.

---

### TC17 - Coordenador aprova o rascunho pela lista de planos

**Automatizado:** [x] `coordenador aprova o rascunho pela lista de planos`

**Pré-condição:** há um plano em rascunho visível na lista.

**Passos:**

1. Entrar como coordenador e abrir a lista de planos.
2. Abrir o menu de ações do rascunho.
3. Acionar Aprovar (sem modal de revisão).

**Resultado esperado:**

- O banner confirma `Plano aprovado e publicado` com o título do plano.

---

### TC18 - Rascunho do professor aparece na fila do coordenador

**Automatizado:** [x] `rascunho do professor aparece na fila do coordenador`

**Pré-condição:** há um plano em rascunho do professor.

**Passos:**

1. Entrar como professor e abrir a lista de planos.
2. Confirmar o rascunho na lista.
3. Sair e entrar como coordenador.
4. Abrir a fila de aprovação.

**Resultado esperado:**

- O professor vê o rascunho na lista.
- O coordenador vê o mesmo título na fila.

---

### TC19 - Login com senha inválida mostra erro

**Automatizado:** [x] `login com senha inválida mostra erro`

**Pré-condição:** nenhuma.

**Passos:**

1. Abrir a tela de login.
2. Informar e-mail válido e senha inválida.
3. Submeter.

**Resultado esperado:**

- Aparece o alerta de erro de autenticação (`role="alert"`).
- O usuário permanece na tela de login, sem sessão autenticada.

---

### TC20 - Professor que abre área de coordenador permanece na home

**Automatizado:** [x] `professor que abre área de coordenador permanece na home`

**Pré-condição:** sessão do professor autenticada.

**Passos:**

1. Entrar como professor.
2. Abrir a rota `/coordenador`.

**Resultado esperado:**

- O professor permanece na home (`O que você deseja fazer hoje?`).
- Não vê a fila de aprovação.

---

### TC21 - Sessão expirada no reload volta para o login

**Automatizado:** [x] `sessão expirada no reload volta para o login`

**Pré-condição:** sessão autenticada; o mock invalida a sessão antes do reload.

**Passos:**

1. Entrar como professor (sessão semeada).
2. Expirar a sessão no mock.
3. Recarregar a página.

**Resultado esperado:**

- A tela de login aparece.
- O usuário não permanece autenticado (sem badge de notificações).

---

### TC22 - Rascunho WIP sem envio não aparece na fila

**Automatizado:** [x] `rascunho WIP sem envio não aparece na fila do coordenador`

**Pré-condição:** há um rascunho com `awaiting_review=false`.

**Passos:**

1. Entrar como coordenador.
2. Abrir a home com a fila de aprovação.

**Resultado esperado:**

- A fila aparece vazia (WIP não inunda pendências).

---

### TC23 - Falha ao buscar handoff persistido mostra erro

**Automatizado:** [x] `falha ao buscar handoff persistido mostra erro claro`

**Pré-condição:** não há handoff em sessionStorage nem no servidor.

**Passos:**

1. Entrar como professor.
2. Abrir nova avaliação com `?handoff=1`.

**Resultado esperado:**

- Banner de erro explica que não foi possível recuperar o conteúdo do plano.
- Não fica tela vazia sem feedback.

---

## Fora desta camada

Não viram caso E2E (API/unidade cobrem):

- HTTP 422 ao devolver sem comentário — a UI já desabilita Devolver (TC01).
- Janela de bimestre no domínio.
- Clone da semente de handoff no repositório.
- Criação HTTP do plano → `pending_approvals` — `TestCoordinatorPendingApprovalsHTTP` em `backend/internal/httpapi/cycle_http_test.go` (TC18 cobre a visibilidade UI professor↔fila).
- `areaAllowedForRole` puro — `frontend/src/lib/session.test.js` (TC11/TC20 cobrem o wiring de redirect).
