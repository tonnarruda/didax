# DIDAX-GES-001 · Virada do ano letivo

| Campo | Valor |
|---|---|
| Domínio | DIDAX Gestão (organização acadêmica) |
| Versão | 0.1 — proposta para decisão |
| Data | 2026-12-23 |
| Status | PROPOSTA |
| Base | `main` em `f67e20b4` |

Legenda: **CONFIRMADO** = lido no código da `main`; **PROPOSTA** = recomendação ainda não aprovada; **PENDENTE** = decisão necessária; **NÃO VERIFICADO** = hipótese que precisa ser conferida antes de virar requisito.

---

## 1. Identificação

Preparar o DIDAX para que a escola passe de um ano letivo para o seguinte sem perder histórico, sem cobrar aluno que saiu, sem distorcer notas e sem depender do operador.

## 2. Contexto e problema

### 2.1 A virada de turmas já existe

A premissa "o DIDAX não tem virada" não confere com o código. A SPEC-025 (commit `8fb22a25`) entregou a **virada de turmas**:

- CONFIRMADO: a administração abre a tela da virada e vê as turmas do ano de origem com sugestão de nome e série para o ano seguinte ("7º A" → "8º A"; "9º ano" → "1º ano EM"). O 9º ano e a 3ª série do médio vêm desmarcados. `backend/internal/domain/classroom/year.go:120-165`, `backend/internal/app/classes/year.go:92-125`.
- CONFIRMADO: a confirmação cria as turmas do ano novo, copia grade de horário e, se a escola quiser, professores, coordenadores e alunos. Os alunos vão como matrícula nova, menos os desmarcados (repetência, saída). `backend/internal/app/classes/year.go:200-260`, `backend/internal/app/classes/year.go:300-336`.
- CONFIRMADO: a virada é idempotente. Se for interrompida, rodar de novo completa sem duplicar. `backend/internal/app/classes/year.go:188-192`.
- CONFIRMADO: "Encerrar turmas do ano" muda a turma antiga para encerrada e fecha as matrículas com o motivo `year_closed`. `backend/internal/app/classes/year.go:263-287`, `backend/internal/app/classes/year.go:338-360`.
- CONFIRMADO: só a administração faz a virada. `backend/internal/app/classes/year.go:71-79`.
- CONFIRMADO: as turmas do ano novo podem ser criadas no ano atual ou no próximo; um ano passado não recebe turma nova. `backend/internal/domain/classroom/year.go:38-46`.
- CONFIRMADO: a tela existe no frontend (`frontend/src/pages/RolloverPage.jsx`).

### 2.2 O que não acompanha a virada

O problema real é outro: **só a turma e a matrícula viram**. O resto do produto continua amarrado à data do relógio ou ignora o ano, e isso gera cinco falhas concretas.

| # | Falha | Evidência | Consequência |
|---|---|---|---|
| F1 | O calendário do ano novo nasce no padrão (4 bimestres de fevereiro a dezembro, média 6, frequência 75%) e **não herda** a configuração que a coordenação fez no ano anterior. | CONFIRMADO: `backend/internal/app/terms/service.go:50-57` devolve `term.Default` quando o ano não tem registro. | Uma escola com média 7 ou trimestres passa a calcular boletim e diagnóstico de 2027 com média 6 e bimestres, sem aviso, até alguém perceber. |
| F2 | O período da avaliação vem da **data de hoje**, não do ano da turma. | CONFIRMADO: `backend/internal/app/assessments/period.go:27-41` usa `PeriodAt(clock.Now())`. | Recuperação final aplicada em janeiro de 2027 para uma turma de 2026 cai no 1º bimestre de 2027. A nota some do boletim de 2026 e aparece num ano em que a turma não existe. |
| F3 | Aluno formando ou desmarcado continua **ativo no cadastro**. Encerrar a matrícula não inativa o aluno. | CONFIRMADO: `closeYearEnrollments` só encerra a matrícula (`backend/internal/app/classes/year.go:338-360`). A cobrança conta alunos com cadastro ativo (`backend/internal/app/backoffice/commercial2.go:274-278`). | A escola paga, em 2027, pelos alunos que se formaram em 2026. O contrato por aluno passa a mostrar divergência falsa (`backend/internal/app/backoffice/contracts.go:405-408`). |
| F4 | O limite semanal de IA do professor conta **todas as turmas em que ele já esteve**, de qualquer ano e situação. | CONFIRMADO: `TeacherClassIDs` não filtra ano nem status (`backend/internal/app/classes/service.go:910-921`); o limite é 35 × turmas (`backend/internal/httpapi/aiweekly.go:60-72`). | Após a virada, quem dá aula para as mesmas 4 turmas passa a ter limite de 8 turmas (280 ações por semana). Em três anos, 12. O controle de custo da DIDAX-COM-003 erode a cada ano. |
| F5 | O ano "corrente" muda sozinho em 1º de janeiro, pelo relógio no fuso de São Paulo. Nenhuma tela avisa a escola de que a virada não foi feita. | CONFIRMADO: `CurrentYear` usa o relógio (`backend/internal/app/classes/year.go:18-19`); a lista de alunos usa esse ano como padrão (`backend/internal/app/classes/students.go:341-344`). | Escola que não fez a virada abre a tela de alunos em janeiro e não vê ninguém. O primeiro contato com o problema é um chamado de suporte. |

### 2.3 Por que agora

- CONFIRMADO (memória de 2026-12-19): a produção tem a escola demo `sch_didax_demo`. Em 1º de janeiro de 2027 a lista de alunos dela fica vazia se ninguém fizer a virada.
- PENDENTE: se algum piloto começa em fevereiro de 2027, ele vai configurar o ano já com F1 e F4 em vigor. Precisa ser confirmado quem entra e quando.
- A janela útil é dezembro a fevereiro. Fora dela, a virada fica para 2028.

## 3. Objetivo

A escola faz a passagem de ano **num fluxo único e guiado**, conduzido pela administração, e sai dele com:

1. calendário do ano novo configurado (herdado do anterior e revisado);
2. turmas, professores e alunos do ano novo montados (o que já existe);
3. alunos que saíram fora da cobrança;
4. ano anterior encerrado, com notas e diagnóstico preservados e consultáveis;
5. limites de IA calculados só sobre o ano em curso.

## 4. Justificativa de negócio

- **Cobrança correta** (F3): no modelo por aluno, cobrar formando é erro de faturamento visível ao cliente. É o item com maior risco comercial.
- **Custo de IA** (F4): o limite semanal é a principal trava de custo para o professor. Ele não pode crescer sozinho.
- **Confiança pedagógica** (F1, F2): boletim com média errada ou nota no ano errado é o tipo de erro que faz a coordenação abandonar a ferramenta e voltar à planilha.
- **Suporte** (F5): a virada acontece uma vez por ano, para todas as escolas ao mesmo tempo. Sem aviso, o pico de chamados cai em janeiro, com equipe reduzida.

## 5. Personas envolvidas

| Persona | Papel na virada |
|---|---|
| Administração da escola (`SCHOOL_ADMIN`) | Conduz o fluxo inteiro. Única que confirma a virada e o encerramento (já é assim). |
| Direção | Acompanha. PENDENTE: se pode conduzir a virada junto com a administração. Hoje não pode. |
| Coordenação | Revisa o calendário do ano novo (já é quem configura o ano letivo: `backend/internal/app/terms/service.go:83-85`). Lança as notas finais antes do encerramento. |
| Professor | Não participa. Passa a ver as turmas do ano novo e mantém leitura das antigas. |
| Aluno e responsável | Não participam. Veem a turma do ano novo a partir do início do ano. NÃO VERIFICADO: o que o aluno vê em dezembro com duas matrículas ativas (2026 e 2027). |
| Operador do backoffice | Acompanha quais escolas não viraram. Não executa a virada pela escola. |

## 6. Escopo

PROPOSTA, em ordem de prioridade:

- **E1. Calendário herdado.** Ao abrir o ano novo, o calendário nasce como cópia do anterior: mesmos mínimos, critérios de diagnóstico e quantidade de períodos, com datas deslocadas um ano. A coordenação revisa antes de começar.
- **E2. Período pelo ano da turma.** O período padrão da avaliação vem do calendário do ano da turma. Se a data cair fora desse ano, vale o último período do ano da turma.
- **E3. Saída do aluno na virada.** Aluno de turma que fecha etapa (9º ano ou 3ª série) ou desmarcado na virada sai da cobrança quando o ano antigo é encerrado. O histórico dele continua legível.
- **E4. Limite de IA pelo ano em curso.** O limite semanal conta só as turmas ativas do professor no ano corrente. Em dezembro, depois da virada, conta o maior número entre as turmas do ano atual e as do próximo, nunca a soma.
- **E5. Assistente da virada.** Uma página com etapas e o estado de cada uma: (1) calendário do ano novo, (2) turmas e alunos (a tela atual), (3) alunos que não seguem, (4) encerrar o ano anterior. Mostra o que falta e não deixa encerrar com etapas anteriores abertas.
- **E6. Avisos.** Aviso na home da administração a partir de 1º de novembro, enquanto a virada não for feita. Em janeiro, se a escola não tiver turma no ano corrente, a lista de alunos e de turmas explica o motivo e leva ao assistente, em vez de aparecer vazia.
- **E7. Visão no backoffice.** Na lista de escolas, a situação da virada de cada uma: não iniciada, em andamento ou concluída.

## 7. Fora de escopo

- Ano letivo que não segue o ano civil (por exemplo, agosto a junho). Todo o modelo atual assume ano civil no fuso de São Paulo (`backend/internal/domain/classroom/year.go:28-36`). Mudar isso é outra especificação.
- Botão manual de "ano vigente" por escola. Ver §18, decisão D1.
- Cópia do plano anual, das avaliações ou dos materiais para a turma nova. NÃO VERIFICADO: como o plano anual se liga à turma. Fica para depois da primeira virada real.
- Importação de alunos novos por planilha (decisão de 2026-12-15: cadastro pela tela).
- Recontagem mensal automática de alunos para a cobrança (P-01 da cobrança por aluno). E3 corrige a base; a recontagem é outro item.
- Virada feita pelo operador em nome da escola.

## 8. Regras de negócio

| ID | Regra | Situação |
|---|---|---|
| RN-01 | A turma pertence a um único ano letivo. A turma de 2027 é outra turma, mesmo com o mesmo nome. | CONFIRMADO |
| RN-02 | Só a administração da escola faz a virada e encerra o ano. | CONFIRMADO |
| RN-03 | As turmas do ano novo podem ser criadas no ano atual ou no próximo. | CONFIRMADO |
| RN-04 | A matrícula do ano antigo continua ativa depois da virada e só fecha no encerramento do ano. | CONFIRMADO (desvio da VA-01 registrado na SPEC-025) |
| RN-05 | Aluno anonimizado não segue para o ano novo. | CONFIRMADO (`backend/internal/domain/classroom/year.go:203-210`) |
| RN-06 | O calendário do ano novo nasce como cópia do calendário do ano anterior da escola, com as datas deslocadas um ano. Sem ano anterior configurado, vale o padrão atual. | PROPOSTA |
| RN-07 | O calendário de um ano que já tem avaliação ou nota lançada só muda se nenhum lançamento ficar sem período. | CONFIRMADO para a regra de órfãos (`ensureNoOrphans`, `backend/internal/app/terms/service.go:101`) |
| RN-08 | O período padrão de uma avaliação é o do ano da turma. Avaliação de várias turmas de anos diferentes é recusada. | PROPOSTA. NÃO VERIFICADO: se hoje é possível criar uma avaliação para turmas de anos diferentes. |
| RN-09 | No encerramento do ano, o aluno sem matrícula ativa em nenhum ano posterior passa para "saiu da escola", com o motivo "concluiu a etapa" ou "não rematriculado". Ele deixa de contar na cobrança. | PROPOSTA |
| RN-10 | Um aluno que voltar depois de sair é reativado pela matrícula, sem criar um cadastro novo. | PROPOSTA. NÃO VERIFICADO: se a matrícula hoje reativa um cadastro inativo. |
| RN-11 | O limite semanal de IA do professor é 35 × o número de turmas ativas dele no ano de referência, com piso de 1. O ano de referência é o atual. Em dezembro, se ele já tiver turmas no ano seguinte, vale o maior número entre os dois anos. | PROPOSTA |
| RN-12 | Turma encerrada fica só para leitura: chamada, notas e alunos. | CONFIRMADO para turma encerrada (`backend/internal/domain/classroom/class.go:64-67`) |
| RN-13 | O ano só pode ser encerrado depois da virada das turmas que seguem e da revisão do calendário do ano novo. | PROPOSTA |
| RN-14 | O encerramento do ano não apaga nada. Notas, chamadas, diagnóstico e correções continuam consultáveis no filtro de ano. | PROPOSTA (comportamento esperado; NÃO VERIFICADO em relatórios e diagnóstico) |

## 9. Fluxos principais

### 9.1 Virada completa (administração, dezembro a fevereiro)

1. Na home aparece o aviso "Prepare o ano letivo de 2027". A administração abre o assistente.
2. **Etapa 1, calendário.** O sistema mostra o calendário de 2027 já preenchido a partir do de 2026. A coordenação ou a administração revisa as datas e confirma.
3. **Etapa 2, turmas e alunos.** Esta é a tela de virada atual, sem mudança de regra. A administração escolhe as turmas, revisa nomes e desmarca alunos.
4. **Etapa 3, quem não segue.** O sistema lista os alunos com matrícula em 2026 e sem matrícula em 2027: formandos, desmarcados e os de turmas não viradas. A administração confere. Nada muda ainda.
5. Alunos novos entram pela tela de alunos já existente, direto nas turmas de 2027.
6. **Etapa 4, encerrar 2026.** Disponível depois das etapas 1 e 2. Mostra um resumo: N turmas encerradas, N matrículas fechadas e N alunos que saem da cobrança. Na confirmação, as turmas de 2026 ficam encerradas, as matrículas fecham e os alunos da etapa 3 saem da cobrança.

### 9.2 Recuperação em janeiro

A coordenação cria a avaliação de recuperação da turma "8º A 2026" em 10 de janeiro de 2027. O período sugerido é o último de 2026, e a nota entra no boletim de 2026. Isso só é possível enquanto a turma de 2026 não estiver encerrada.

### 9.3 Escola que não fez a virada

Em 5 de janeiro, a administração abre Alunos. Em vez da lista vazia, aparece: "Nenhuma turma em 2027. Suas turmas de 2026 continuam ativas. Prepare o ano letivo." A mensagem leva ao assistente.

## 10. Requisitos funcionais

| ID | Requisito | Escopo |
|---|---|---|
| RF-01 | Ao ler o calendário de um ano sem registro, usar o do ano anterior da escola com as datas deslocadas e marcar "não revisado". Sem ano anterior, usar o padrão. | E1 |
| RF-02 | A tela do ano letivo mostra o aviso "copiado de 2026, revise" enquanto o calendário não for salvo. | E1 |
| RF-03 | Na criação de uma avaliação sem período, usar `PeriodAt` no calendário do **ano da turma**. Se a data estiver fora desse ano, usar o último período dele. | E2 |
| RF-04 | Recusar avaliação que mistura turmas de anos diferentes, com mensagem clara. | E2 |
| RF-05 | Listar alunos com matrícula no ano de origem e sem matrícula ativa no ano seguinte, com o motivo sugerido. | E3 |
| RF-06 | No encerramento do ano, mudar o cadastro desses alunos para inativo com motivo e registrar no histórico de auditoria. | E3 |
| RF-07 | Na cobrança, contar só os alunos com cadastro ativo. Isso já é assim e passa a refletir o RF-06. | E3 |
| RF-08 | `TeacherClassIDs`, quando usado no limite de IA, considera só turmas ativas do ano de referência (RN-11). O acesso às turmas antigas, para leitura e compartilhamento, não muda. | E4 |
| RF-09 | Página do assistente com as quatro etapas, o estado de cada uma (pendente, feita, com aviso) e atalhos para as telas existentes. | E5 |
| RF-10 | O encerramento do ano fica bloqueado enquanto o calendário do ano novo não for revisado ou nenhuma turma tiver sido virada. A mensagem diz o que falta. | E5 |
| RF-11 | Aviso na home da administração de 1º de novembro até a conclusão da etapa 4. | E6 |
| RF-12 | Estado vazio explicativo em Turmas e Alunos quando a escola não tem turma no ano corrente e tem no anterior. | E6 |
| RF-13 | No backoffice, coluna ou filtro "Virada 2027" com os valores não iniciada, em andamento e concluída. | E7 |

## 11. Requisitos não funcionais

- Nenhuma etapa apaga dados. Encerrar é mudar a situação, nunca excluir.
- Toda mudança em lote (virada, encerramento, inativação) fica no histórico de auditoria com quem fez e quando. Virada e mudança de situação já são registradas (`backend/internal/app/classes/year.go:240-245`).
- O encerramento é idempotente, como a virada: se for interrompido, rodar de novo completa sem duplicar.
- O encerramento de uma escola com 2.000 alunos termina em menos de 30 segundos ou roda em segundo plano com aviso de conclusão. PENDENTE: medir; hoje o fluxo é síncrono e sem transação.
- Sem custo de IA. Nenhuma etapa chama modelo.
- O catálogo BNCC fica fora de qualquer limpeza.

## 12. Permissões e acessos

| Ação | Administração | Direção | Coordenação | Professor | Operador |
|---|---|---|---|---|---|
| Ver o assistente | Sim | PENDENTE | Leitura | Não | Não (só o estado no backoffice) |
| Revisar o calendário do ano novo | Sim | Não | Sim | Não | Não |
| Virar turmas | Sim | Não (CONFIRMADO hoje) | Não | Não | Não |
| Ver quem não segue | Sim | PENDENTE | Leitura, só nas turmas dela | Não | Não |
| Encerrar o ano | Sim | Não | Não | Não | Não |

## 13. Estados e exceções

**Estado da virada por escola e ano:** não iniciada → em andamento (calendário revisado ou alguma turma virada) → concluída (ano anterior encerrado). PROPOSTA: calcular o estado a partir dos dados (calendário salvo, turmas com `PromotedTo`, turmas encerradas) em vez de guardar um campo novo.

| Exceção | Comportamento |
|---|---|
| A virada é interrompida no meio | Rodar de novo completa sem duplicar (CONFIRMADO). |
| Um aluno desmarcado já foi matriculado à mão no ano novo | Não entra na lista de quem não segue. |
| Aluno transferido de turma depois da virada | A matrícula do ano novo vale. A do ano antigo segue a regra de transferência existente. |
| Recuperação depois do encerramento | Bloqueada: a turma está encerrada. A coordenação reabre a turma, se a regra de reabertura permitir. NÃO VERIFICADO: se a transição de encerrada para ativa é permitida (`backend/internal/domain/classroom/class.go:378`). |
| Escola criada em dezembro, já para o ano seguinte | Não tem ano anterior. O calendário nasce no padrão e o assistente não aparece. |
| Turma do ano antigo não virada e não encerrada | Continua ativa e aparece na etapa 4 como pendência. Encerrar o ano inclui essa turma. PENDENTE: confirmar (ver D4). |

## 14. Integrações e dependências

- **SPEC-025** (turma, aluno, matrícula): base da virada. Nenhuma regra dela muda; o trabalho é complementar.
- **SPEC-017** (ano letivo, períodos): RF-01 a RF-04.
- **DIDAX-COM-001, COM-002 e COM-003** (cobrança por aluno e limites de IA): RF-06 a RF-08.
- **Backoffice 2.0**: RF-13.
- NÃO VERIFICADO, conferir antes da spec técnica: o diagnóstico e os relatórios filtram por ano (`backend/internal/app/analytics/service.go:477-555` usa o ano de hoje); o portal do responsável (`backend/internal/app/guardians/service.go:652-667`); a home do aluno com duas matrículas ativas (`backend/internal/app/home/student.go:127`); o Letramento, cujo pacote tem validade própria e provavelmente não é afetado.

## 15. Critérios de aceite

**Calendário (E1)**
- Uma escola com média 7 e 3 trimestres em 2026 abre o ano letivo de 2027 e vê média 7 e 3 trimestres com as datas de 2027, e o aviso "copiado de 2026, revise".
- Uma escola sem calendário salvo em 2026 abre o de 2027 e vê o padrão (4 bimestres, média 6, frequência 75%).
- Um professor não consegue alterar o calendário.

**Período (E2)**
- Avaliação criada em 10/01/2027 para uma turma de 2026 recebe o último período de 2026, e a nota aparece no boletim de 2026.
- Avaliação criada em 10/03/2027 para uma turma de 2027 recebe o período de março de 2027.
- Avaliação com uma turma de 2026 e uma de 2027 é recusada com mensagem que nomeia o problema.

**Saída e cobrança (E3)**
- Uma escola com 30 alunos no 9º ano não virado e 270 alunos virados: depois do encerramento, o backoffice mostra 270 alunos ativos, não 300.
- O aluno que saiu continua com notas e chamada de 2026 legíveis na ficha dele.
- Um aluno desmarcado e matriculado à mão em 2027 antes do encerramento continua ativo.
- Antes do encerramento, nenhum aluno muda de situação.

**Limite de IA (E4)**
- Um professor com 4 turmas em 2026 e as mesmas 4 viradas para 2027 tem limite de 140 ações por semana em dezembro e em março, não 280.
- Um professor com 2 turmas em 2026 e 5 em 2027 tem limite de 175 em dezembro.
- Um professor com turmas só encerradas tem o piso de 35.

**Assistente e avisos (E5, E6, E7)**
- A administração vê o aviso na home em 01/11 e não vê mais depois de encerrar o ano.
- O professor e a coordenação não veem o aviso.
- O botão de encerrar o ano fica desabilitado, com o motivo, enquanto o calendário do ano novo não for revisado.
- Em 05/01, uma escola sem turmas em 2027 vê o estado explicativo em Alunos, não a lista vazia.
- O backoffice mostra "não iniciada" para uma escola sem nada feito e "concluída" para uma escola que encerrou o ano.

**Falsificação**
- Num banco com uma escola que fez a virada completa, comparar a quantidade de notas, chamadas e correções do ano antigo antes e depois do encerramento. Qualquer diferença reprova a entrega.

## 16. Cenários de validação

Rodar com o relógio simulado (o serviço já recebe `clock`) em quatro datas: 15/11/2026, 20/12/2026, 10/01/2027 e 10/03/2027. Usar uma escola semeada com:

- turmas do Infantil 5 ao 3º ano EM;
- uma turma com média 7 e trimestres;
- um professor em 4 turmas;
- 10 alunos de 9º ano que não seguem;
- 2 alunos desmarcados por repetência.

Os testes de integração rodam contra Mongo real, como nos testes da SPEC-025. A IA não entra, porque nenhuma etapa chama modelo.

## 17. Métricas de sucesso

- 100% das escolas ativas com a virada concluída até 15 de fevereiro de 2027.
- Zero divergência de cobrança causada por aluno formando no primeiro faturamento de 2027.
- Limite semanal médio por professor estável entre novembro de 2026 e março de 2027, com variação de no máximo 10%.
- Chamados de suporte sobre "turma ou aluno sumiu" em janeiro: meta zero. PENDENTE: definir onde esse número é medido.

## 18. Riscos e pendências

### Riscos

- **R1. Inativar aluno errado.** RF-06 mexe na cobrança e no acesso do aluno. Mitigações: a etapa 3 mostra a lista antes da ação, a ação é idempotente e reversível pela matrícula (RN-10).
- **R2. O ano muda sozinho em 1º de janeiro.** A proposta mantém isso. A alternativa (D1) resolve melhor, mas mexe em todo módulo que usa o ano de hoje.
- **R3. Encerramento síncrono e sem transação.** Numa escola grande, uma falha no meio deixa parte encerrada. A idempotência cobre o caso, mas o usuário vê um erro. Medir antes de decidir pelo processamento em segundo plano.
- **R4. Escopo dos itens não verificados.** Diagnóstico, relatórios, portal do responsável e home do aluno podem ter outras falhas ligadas ao ano. Conferir antes da spec técnica, não durante.

### Decisões pendentes

| ID | Pergunta | Recomendação |
|---|---|---|
| D1 | O ano corrente continua vindo do relógio, ou cada escola ganha um "ano vigente" que a administração vira manualmente? | **Relógio**, com E2 e E6 cobrindo as bordas. O ano vigente manual é mais correto para recuperação em janeiro, mas obriga a revisar todo uso de `CurrentYear`, `today.Year()` e `PeriodAt` (pelo menos 8 serviços). Rever depois da primeira virada real. |
| D2 | A direção pode conduzir a virada? | Não nesta fase: mantém uma única responsável. Liberar se um piloto pedir. |
| D3 | O aluno que sai fica como "inativo" (o status atual) ou ganha um status próprio, como "concluiu" ou "transferido"? | Usar o inativo atual, com o motivo no histórico. Status novo só se algum relatório precisar diferenciar. |
| D4 | Encerrar o ano também encerra as turmas que **não** foram viradas (por exemplo, a 3ª série)? Hoje, `EndOld` encerra só as turmas já viradas (`backend/internal/app/classes/year.go:265`). | Sim: encerrar o ano encerra todas as turmas ativas dele. Do contrário, as turmas que fecham etapa ficam ativas para sempre e continuam contando aluno. |
| D5 | Quais escolas precisam disto antes de fevereiro de 2027? | Sem piloto confirmado, entregar E3, E4 e E2 primeiro (cobrança, custo e nota) e E5 a E7 depois. |

### Ordem de entrega sugerida

1. **E4** (limite de IA): mudança pequena e isolada, que protege o custo já.
2. **E3 + D4** (saída e encerramento completo): protege a cobrança.
3. **E2** (período pelo ano da turma): protege a nota.
4. **E1** (calendário herdado).
5. **E5, E6 e E7** (assistente, avisos e backoffice): experiência e operação.
