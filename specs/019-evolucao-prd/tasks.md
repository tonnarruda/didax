# TASKS: Evolução do DIDAX conforme o PRD

Este arquivo deriva de [new_prd.md](../../new_prd.md) e do [mapa de lacunas](gap-analysis.md), ambos de 2026-12-03.
Ele **evolui o sistema atual**. Não é uma reescrita: o backend já segue uma arquitetura em camadas (domínio, portas e adaptadores), e o PRD manda preservar o que existe.

`[x]` concluído · `[~]` concluído, verificação pendente · `[ ]` não feito

**Tamanho:** P (até 2 dias) · M (3 a 5 dias) · G (1 a 2 semanas). São estimativas para 1 dev e servem para ordenar o trabalho, não como prazo.

**Prioridade para competir:** o diferencial do PRD (§17) é o ciclo avaliação → diagnóstico → recuperação → reavaliação. Os dados de base já estão no banco (nota por questão + habilidade por questão). Por isso **o resultado por habilidade (F1-14) foi antecipado** para a Fase 1. É a entrega mais barata que já mostra o diferencial numa demonstração para a escola.

---

## Decisões a tomar antes de codar

Cada decisão bloqueia as tarefas indicadas.

- [x] **D1. Banco de dados para a parte analítica: Mongo** (2026-12-03).
  - **Consequência:** F1-08 e F2-01 usam coleções de fatos pré-calculadas, atualizadas quando uma correção muda, em vez de calcular tudo a cada consulta.
  - **Revisto na F1-08 (2026-12-03):** a F1-08 calcula na hora, sem coleção de fatos. Medido no Mongo com 1.500 alunos e 60 mil envios: p95 de 0,2 s no período e no ano (meta: 3 s). A leitura é uma projeção só com nota, aluno, turma e avaliação, pelo índice `tenant_id + assessment_id`. A coleção de fatos volta à mesa se a medição passar de 1 s ou na F2-01 (diagnóstico por habilidade, que lê nota por questão).
  - **F2-01 (2026-12-04):** o desempenho por habilidade também é calculado na hora, sem coleção de fatos. Medido: a coleção ocuparia cerca de 190 MB numa escola de 1.000 alunos e não lia mais rápido (ver F2-01).
- [x] **D2. Critérios pedagógicos padrão: aprovados pelo produto** (2026-12-03). Todos podem ser ajustados por escola. Bloqueia F1-07 e F2-02.
  - **Aluno em atenção:** média abaixo de **6,0** no período.
  - **Evidência suficiente:** **3 ou mais questões em 2 ou mais avaliações** da habilidade. Abaixo disso, o resultado é "evidência insuficiente".
  - **Dificuldade identificada:** acerto abaixo de **50%**, com evidência suficiente.
  - **Hipótese de dificuldade:** acerto abaixo de 50% sem evidência suficiente, ou acerto entre **50% e 70%**.
  - **Ajuste (2026-12-04), decidido pelo produto:** abaixo da evidência suficiente o resultado é **sempre** "evidência insuficiente", qualquer que seja o acerto.
    - **Por quê:** a redação original dizia que acerto abaixo de 50% sem evidência suficiente era "hipótese", e ao mesmo tempo que sem evidência suficiente o resultado era "evidência insuficiente". Pela primeira leitura, uma única questão errada sinalizaria o aluno, o que o PRD §7.1 proíbe.
    - "Hipótese" fica só para acerto entre 50% e 70% com evidência suficiente.
  - **Nível de confiança (2026-12-04), decidido pelo produto:** baixa sem evidência suficiente; **alta** a partir de **6 questões em 3 avaliações**; média no meio. O 6/3 também entra na validação com a escola piloto.
  - **Outras definições (2026-12-04):**
    - acima de 70% é "adequado";
    - o recorte padrão é o ano letivo inteiro;
    - simulados e avaliações que não contam para a nota entram;
    - na turma e na escola, a evidência conta questões e avaliações distintas do recorte, não respostas.
  - **Pendente:** validação pedagógica com a coordenação da escola piloto antes de o diagnóstico (F2-02) ir para produção (PRD §15).
  - Todos os valores podem ser ajustados por escola.
- [x] **D3. Diretor vê a escola inteira; o coordenador vê só as turmas sob sua responsabilidade** (2026-12-03).
  - **Consequência:** hoje o coordenador vê a escola toda (`CanViewTenant`), e não existe vínculo entre coordenador e turma. Esse vínculo é criado na nova tarefa F1-01b.
  - **Granularidade: por turma** (2026-12-03).
- [~] **D4. Plano do Atlas.** A migração para um plano pago já está no roadmap, ainda sem data (2026-12-03).
  - **Por quê:** o M0, gratuito, não tem backup automático e tem limite de armazenamento.
  - **Prazo proposto:** em vez de uma data, um gatilho: **migrar antes de a escola piloto lançar a primeira nota.**
  - Bloqueia F0-02 e F3-04.
- [~] **D5. Escola piloto: uma escola com cerca de 1.000 alunos** (2026-12-03), dentro do público do PRD.
  - **Pendente:** quem na coordenação dessa escola valida D2 e F1-06.
  - **Risco:** com uma escola só, a validação reflete o jeito dessa escola. Considerar uma segunda escola piloto antes de fechar a Fase 2.
  - **Meta de desempenho:** usar 1.000 alunos como volume de referência nos testes de carga de F1-08.

---

## Fase 0: Fundação

São riscos que já existem em produção, ou que bloqueiam as fases seguintes. Não estão no PRD.

- [ ] **F0-01 · Guardar digitalizações e áudios em object storage** · M · **urgente**
  - **Problema:** o disco do Render é efêmero, e as digitalizações de correção e os áudios de fluência somem a cada deploy (`render.yaml:21-22`).
  - **Solução:** usar S3 ou R2 por trás de uma porta `BlobStore`, mantendo a criptografia que já existe (`BLOB_ENCRYPTION_KEY`).
  - **Aceite:** um arquivo enviado antes de um deploy continua legível depois dele.
- [ ] **F0-02 · Backup e teste de restauração do Mongo** · P · depende de D4
  - **Aceite:** existe backup diário automático, e uma restauração foi testada e documentada.
- [x] **F0-03 · Modo dev bloqueado por padrão** · P
  - [x] `AUTH_MODE=dev` só é aceito com `ENV` igual a `development`, `dev`, `local` ou `test`, sem diferenciar maiúsculas (`internal/config/config.go`, `denyDevAuthReason`).
    - Com `ENV` ausente ou com outro valor (`staging`, `homolog`, `production`…), o boot falha com uma mensagem que diz como liberar.
    - A trava do túnel (`NGROK*`) continua valendo.
  - [x] Testes: os que usam o modo dev passaram a declarar `ENV=test`. Entraram casos de recusa (`ENV` ausente, `staging`, `homolog`) e de aceite (os quatro valores e `DEVELOPMENT`).
    - Falsificação: com a regra antiga (só `production` recusa), os 3 casos novos de recusa falham.
    - No binário real: sem `ENV` o boot é recusado com a mensagem; com `ENV=development` a configuração passa.
  - [x] README do backend atualizado.
  - Não afeta o CI, o e2e nem o `make run`: todos usam `AUTH_MODE=jwt`. Produção roda com `jwt` e `ENV=production` (`render.yaml`).

- [x] **F0-04 · Isolamento entre escolas garantido pela infraestrutura** · G
  - [x] **Mudança de abordagem (2026-12-03):** no lugar de embrulhar cada coleção e migrar os repositórios aos poucos, que deixaria buracos até a migração terminar, entrou **um vigia no driver do Mongo** (`adapters/mongo/tenantguard.go`).
    - O vigia confere todo `find`, `update`, `delete`, `findAndModify`, `count`, `aggregate` e `insert` feito numa coleção de dados de escola, e exige `tenant_id` no filtro ou no documento.
    - Cobre os 37 acessos de coleção de uma vez.
    - **Testes de integração:** violação reprova o teste (`setup` dos testes Mongo).
    - **Produção:** violação vira log de erro (`cmd/api`).
  - [x] **Exceções declaradas, cada uma com o motivo no código:**
    - Coleções globais: BNCC, escolas, operadores, recargas, denylist, pesos de crédito e auditoria do operador.
    - Autenticação: `users`, `invites` e `refresh_sessions`, buscados por e-mail ou token antes de saber a escola.
    - Chaves que já são ou embutem a escola: `idempotent_requests` e `ai_teacher_caps`.
    - Chave composta que começa pela escola (`escola|…` ou `escola/…`): períodos de crédito, uso por professor, uso de IA, handoffs e avisos lidos. O vigia confere o formato do `_id`.
    - Operações que atravessam escolas por desenho se declaram com `CrossTenant(ctx, motivo)`: purga da lixeira, saneamento da BNCC, migração de nomes, painéis do backoffice e conciliação de custo de IA.
  - [x] **Furos corrigidos:** concessões de crédito (debitar, devolver, ajustar) e a busca de lançamento do extrato iam só pelo `_id`. Agora recebem a escola e filtram por ela (porta `CreditStore`, Mongo e memrepo).
  - [x] **Teste genérico:** `TestRepositoriesIsolateTenants` grava turma, questão, avaliação, material, correção e evento na escola A e confere que a escola B não lê, não lista, não altera e não apaga nada.
  - [x] **Falsificação:**
    - Consulta sem `tenant_id`: o vigia reprova (`find em classes`, `update em materials`).
    - Filtro de escola que não restringe (`$ne: ""`, `$exists`): o teste genérico reprova.
    - Unidade do vigia: `TestCheckCommand` (12 casos).
  - [x] **Erro meu, corrigido no caminho:** pus `tenant_id` no filtro de upserts com chave composta, e o Mongo deixou de repetir sozinho upserts simultâneos. Um contador de uso de IA perdeu incremento (19 em vez de 20), e o débito por professor diria "sem saldo" na corrida do primeiro uso do mês. Voltei esses filtros e ensinei o vigia a aceitar a chave composta.
  - [ ] **Pendente:** ligar o vigia no `didax-admin`, que precisa marcar as operações de operador com `CrossTenant`.
  - [ ] **Limite:** o vigia só confere o que os testes de integração exercitam. Um método de repositório sem teste escapa no CI, mas ainda gera log de erro em produção.

- [x] **F0-05 · Matriz de permissões única** · M
  - [x] **Parte 1 (2026-12-03): `domain/access`**, uma matriz papel × recurso × ação → alcance (nenhum, os próprios, a escola).
    - Uma combinação que não está na matriz é recusada (fail-closed).
    - Um papel novo, como o diretor (F1-01), é uma coluna a mais.
    - O aluno fica fora da matriz: cada serviço tem um caminho próprio para ele, por turma e por status.
  - [x] **Migrados, com o mesmo comportamento:** avaliações, materiais, correções (incluindo a importação por digitalização) e o handoff de materiais na camada HTTP.
    - `CanCreate` virou `access.Allows(…, Manage)`, "dono ou vê a escola" virou `access.AllowsOn(…, View, dono)` e `ReadOwnerFilter` virou `access.ListOwner`.
  - [x] **Corrigido:** o banco de questões passa a seguir a regra dos outros conteúdos. Coordenação e administração veem as questões da escola, e a administração também gerencia.
    - Os repositórios (Mongo e memrepo) filtravam sempre pelo dono. Com dono vazio, passam a listar a escola inteira, e só ela.
    - A coordenação não tem tela de banco de questões; o efeito, por enquanto, é só na API.
  - [x] Testes: tabela da matriz, `TestQuestionAccessFollowsContentRules` e `TestListQuestionsWholeTenant` (Mongo real).
    - Falsificação: mudar uma célula da matriz derruba também os testes antigos dos serviços (11 com "coordenação gerencia", 5 com "professor vê a escola"). Isso prova que os serviços leem da matriz.
  - [x] **Parte 2 (2026-12-03):** a matriz passa a cobrir também plano (só quem cria; compartilhamento e aprovação continuam em `Plan.Can`), turma (ver, gerenciar, matricular), fluência, calendário (agenda pessoal), boletim (fechar e reabrir), ano letivo, visão da escola, créditos de IA e geração com IA.
    - Migrados: classes (serviço, matrícula, `classroom.CanView/CanManage`), fluency, calendar, gradebook, terms, home, reports, notifications, a trava de IA (`limitAIWith`) e os tetos de crédito.
    - `lessonplan.CanCreate`, `CanViewTenant` e `ReadOwnerFilter` foram removidos. Quem pode o quê fica só em `domain/access`.
    - Checagens de papel sobre o dado (por exemplo, "só professor tem teto de IA", o papel do usuário importado) continuam onde estão: não são permissão de quem age.
  - [x] **Mudanças de comportamento na parte 2**, todas da administração e alinhadas à decisão 1 de 2026-12-03 ("administração gerencia qualquer turma"):
    - Agenda aulas de um plano em qualquer turma (`classroom.CanManage`, antes só o dono).
    - Publica a tarefa de fluência de outro professor (antes só o dono).
    - Fecha o período do boletim de qualquer turma (antes só o professor da turma).
    - **Correção do levantamento:** editar, apagar, frequência e alunos da turma já eram permitidos à administração antes. A regra "só o dono" valia apenas para agendar aulas.
  - [x] Testes: tabela das regras não-conteúdo (`TestMatrixOtherResources`), `TestCanManage`, `TestFluencyPublishFollowsMatrix` e `TestGradebookCloseByAdmin`.
    - Falsificação: voltar cada uma das três regras para "só o dono" faz os testes correspondentes falharem.

- [x] **F0-06 · Auditoria para usuários da escola** · G (era M; cresceu com a leitura em três lugares)
  - **Solução:** registra quem fez, a escola, a operação, a data, o antes e o depois de cada campo, e a origem (PRD §10.5).
    - Grava em `school_audit` (`domain/audit`, `app/audit`), só inclusão e sem prazo de retenção.
    - A coleção tem `tenant_id`, e o vigia da F0-04 confere cada leitura.
  - **Operações cobertas:**
    - Nota pelos três caminhos que a mudam: nota total, questão a questão e correção automática. A ação distingue lançamento, alteração e sugestão da IA.
    - A origem distingue tela, gabarito e IA.
    - Publicação de avaliação, fechamento e reabertura de período (com o motivo) e calendário (cada período, média e frequência mínimas).
    - A importação por foto não entra: ela cria o envio pendente, sem nota.
  - **"Configuração da escola"** é o calendário. A distribuição de créditos de IA já tem extrato próprio.
  - **Decisão (2026-12-03): quem lê.** A direção lê a escola toda no app, a coordenação as suas turmas (D3), e o suporte lê no backoffice (aba "Histórico da escola").
    - **Limite:** o vínculo entre coordenador e turmas não existe (F1-01b). Até lá, a coordenação vê a escola toda, como em todos os módulos. O filtro por `class_ids` já está pronto (`coordinatorClasses` em `app/audit`).
  - **Falha ao gravar:** vira log de erro e não devolve erro ao professor. Quando o histórico é gravado, a nota já foi salva; dizer "não salvou" levaria a salvar de novo.
    - Não há transação entre a alteração e o histórico; uma queda no meio deixa a alteração sem linha.
  - **Salvar sem mudança** (a mesma nota) não gera linha.
  - **Testes:** HTTP com as 6 operações, filtros, papéis e outra escola; origem gabarito × IA; serviço (contexto cancelado, salvar igual, acesso); Mongo real com o vigia.
    - Falsificação: sem o registro em `GradeItems`, o teste HTTP falha.
  - **Verificação no navegador (MCP):** 6 casos, todos aprovados (direção, filtro, 768 px, coordenação, professor sem acesso e backoffice).
    - **Corrigido no teste:** o título do dia saía com maiúscula em cada palavra, a turma se repetia no rótulo do fechamento, e a linha juntava o papel com a ação.
- [x] **F0-07 · Observabilidade** · M (era P; cresceu com a tela no backoffice)
  - [x] **Decisão (2026-12-03): sem Sentry por enquanto**, por falta de recurso. A observabilidade fica no próprio backoffice.
  - [x] **ID por requisição** (`pkg/reqid`):
    - Vai no cabeçalho `X-Request-ID`, no corpo dos erros 5xx e em toda linha de log da requisição.
    - Um ID de proxy só é aceito se for simples.
  - [x] **Falhas 5xx e pânicos gravados** em `ops_error_events` (retenção de 30 dias), em segundo plano.
    - Se o banco estiver lento ou fora, os eventos são descartados e contados, sem atrasar a requisição.
    - Não guarda corpo nem parâmetros: só a rota, o código, a mensagem fixa do código, o tipo da causa, a escola, o papel e, nos pânicos, a pilha.
  - [x] **`healthz` verifica o banco:** 503 quando ele não responde. O Render usa essa rota.
  - [x] **Backoffice → "Saúde do sistema"** (`/backoffice/saude`):
    - Estado agora: tempo da API no ar, resposta do banco, versão (commit) e registros perdidos.
    - Falhas agrupadas por causa, em janelas de 1 h, 24 h ou 7 dias.
    - Ocorrências de cada causa, com o código que o professor recebeu.
  - [x] **Defeito antigo que a tela expôs, corrigido:**
    - Com o banco fora do ar, a verificação de sessão respondia **401**. Isso deslogava o operador do backoffice e, no app, **todos os professores** numa instabilidade do banco.
    - Agora essa falha devolve **503** (`service_unavailable`, que pode ser repetida) e a sessão continua.
    - A verificação ganhou um prazo de 5 s; antes ficava presa por cerca de 45 s.
  - [x] **Testes:** `reqid`, gravador (não bloqueia, conta descartes, grava a fila ao fechar), Mongo real (agrupamento), HTTP (ID, 5xx no backoffice, `healthz`) e sessão com banco fora (app e operador, 503 contra 401).
    - Falsificação: voltar ao 401 faz os testes de sessão falharem.
  - [x] **Verificação no navegador (MCP):** 5 casos, todos aprovados.
    - A tela mostra as 2 falhas reais de IA provocadas, e cada uma traz o código que o professor recebeu.
    - Testados a janela de tempo e a tela em 768 px.
    - Com o banco pausado, a tela avisa em 5 s, sem deslogar o operador e sem mostrar dados velhos; ao voltar o banco, a tela se recupera.
    - **Corrigido no teste:** o título estava desalinhado no cabeçalho, e a rota quebrava no meio da palavra em 768 px.
  - [x] **Ocorrências mais legíveis (pedido do usuário, 2026-12-03):**
    - A tabela ganhou título e colunas nomeadas, e mostra o nome real da escola, buscado na leitura.
    - A causa técnica aparece completa (`cause_detail`), com o tipo Go como texto secundário.
    - Antes de gravar, a causa passa por `ops.ScrubDetail`: e-mail e sequência longa de dígitos (CPF, telefone) são mascarados, e o texto é cortado em 600 caracteres.
  - [x] **Pedidos recusados (4xx), pedido do usuário (2026-12-03):**
    - Os 4xx são só contados, sem virar ocorrência: um a um são uso normal (sessão vencida, validação), e listar cada um enterraria os 5xx.
    - A contagem é feita em memória por minuto, rota, status e código, e gravada a cada 2 s em `ops_client_errors` (soma com `$inc`, retenção de 30 dias).
    - A tela tem o painel "Pedidos recusados (4xx)", com motivo, quantidade, escolas e último pedido.
    - Uma rota inexistente é agrupada como "(fora das rotas da API)", sem o caminho, que traria IDs e não tem limite de variedade.
    - Corrigido junto: um pânico gravava o caminho cru da URL, porque o roteador é aninhado. Agora grava o padrão da rota.
    - Testes: gravador (soma por minuto), Mongo real (soma entre gravações, total com limite) e HTTP (401, 404 com escola, 4xx fora dos 5xx). Falsificação: sem a contagem, o teste HTTP falha.
  - [ ] **Parte 2:** volume e latência por rota, e captura dos erros do frontend.
  - [ ] **Rodando local**, a versão aparece como "desconhecida", porque o `go run` não grava o commit. No Render, que usa `go build`, deve aparecer; isso não foi verificado.

- [x] **F0-08 · Congelar o dado de avaliação** · M · **pré-requisito de toda a Fase 2** (PRD §14: "não iniciar diagnóstico sem qualidade dos dados")
  - [x] Cada `ItemScore` passou a guardar uma cópia de `QuestionID` e `SkillCodes` da questão, feita no momento da correção (`domain/correction/item_score.go`, `app/corrections/score.go`).
    - A cópia vale nos quatro caminhos de correção: pelo gabarito, questão a questão, por digitalização e por nota total.
    - No Mongo, os campos ficam em `item_scores.question_id` e `item_scores.skill_codes` (`adapters/mongo/s3.go`).
  - [x] **Decisão de implementação:** a avaliação ganhou uma cópia das habilidades, em vez de bloqueio ou versionamento.
    - Editar as habilidades da prova continua permitido, como já era (`ItemsChangeGrading`), e não altera mais o histórico.
    - Corrigir a submissão de novo grava as habilidades vigentes naquele momento.
  - [x] `Submission.HasItemDetail()` indica que a correção está concluída, tem a nota de cada questão e tem a cópia das habilidades (`DetailVersion >= DetailWithSnapshot`, gravado no Mongo como `detail_version`). O diagnóstico (F2-01) deve usar só essas submissões.
  - [x] Testes: `app/corrections/snapshot_test.go` (cópia, edição posterior, slice independente, nota total sem detalhe) e um teste de ida e volta no Mongo em `adapters/mongo/mongo_modules_test.go`.
    - Falsificação executada: sem a cópia, `TestGradingSnapshotsQuestionAndSkills` e `TestEditingSkillsAfterGradingKeepsHistory` falham. Com o slice compartilhado, `TestSnapshotDoesNotShareSliceWithAssessment` falha.
  - [x] **Decisão (2026-12-03): as correções antigas não serão preenchidas.** Elas ficam com `detail_version` zerado e não entram no diagnóstico.
  - [x] **Decisão (2026-12-03): a nota total passa a ser recusada em prova com questões**, com erro 409.
    - Prova sem questões, ou que não existe mais, continua aceitando a nota total.
    - Nota fora de 0 a 10 continua dando 422, verificado antes do 409.
    - Implementado em `ensureTotalGradeAllowed` (`app/corrections/service.go`).
    - Na tela, isso só acontece quando a prova falha ao carregar (`frontend/src/pages/CorrectionsPage.jsx:114-117`). O professor passa a ver o erro em vez de perder o detalhe.
    - Oito testes que davam nota total em prova com questões passaram a dar os pontos questão a questão, com a mesma nota final. O teste de correção antiga grava o dado direto no repositório, como os dados reais.
    - Falsificação: sem a recusa, `TestTotalGradeRefusedWhenAssessmentHasItems` falha. Sem a checagem de versão, `TestDetailWithoutSnapshotVersionIsExcluded` falha.
- [ ] **F0-09 · Contrato da API e tipos gerados no frontend** · M · contínuo
  - Completar o `openapi.yaml` (hoje cobre 37 de cerca de 135 caminhos) **módulo a módulo, à medida que cada um for tocado**.
  - Gerar o cliente TypeScript a partir dele (openapi-typescript ou orval).
  - Adotar TanStack Query nas telas novas.
  - **Aceite:** no CI, um teste falha se houver rota registrada sem entrada no OpenAPI.
- [ ] **F0-10 · Redução de duplicação (oportunista)** · contínuo
  - Ao tocar um módulo, trocar o teste com `memrepo` por teste com Mongo real (o CI já sobe Mongo) e apagar o adaptador em memória correspondente.
  - Dividir `httpapi/server.go` (1.299 linhas) em um arquivo de rotas por módulo.
  - Unificar `formatCredits` e `initials` no frontend.
  - **Regra:** não abrir tarefa só de refatoração. Refatorar dentro de uma tarefa de produto.

---

## Fase 1: Gestão e visibilidade (P0)

### Estrutura acadêmica

- [x] **F1-01 · Papel Diretor** · M · depende de F0-05 e D3
  - Hoje a interface manda cadastrar diretor como coordenador (`frontend/src/backoffice/AddUserForm.jsx:72`).
  - **Aceite:** o diretor tem login, menu próprio e só leitura dos indicadores da escola.
  - **Papel novo `diretor`, separado do administrador** (PRD §3.1 × §3.2): o administrador gerencia, o diretor só consulta.
    - Na matriz de acesso, ele lê a escola inteira (D3): conteúdos, turmas, visão da escola e histórico de alterações.
    - Não escreve nada da escola. A agenda pessoal no calendário é a exceção, como para a administração.
    - Planos: vê e exporta; não aprova nem compartilha.
    - Também passou a valer na visibilidade de planos no Mongo, na foto de perfil e na ordem de usuários do backoffice.
  - **Corrigido junto:** a F0-06 chamava o papel `administrador` de "Direção". Agora é "Administração", e o diretor é "Direção".
  - **Área `/diretor`** com menu próprio: Início, Turmas, Avaliações, Planos de Aula, Relatórios, Calendário, Histórico e Configurações. Tudo só leitura; o login leva para lá.
  - **Tela inicial própria (decisão de 2026-12-03: mínima agora, completa na F1-11):**
    - Turmas em andamento (e encerradas), alunos nas turmas ativas, média geral, alunos em risco e as turmas ativas da que mais precisa de atenção.
    - Com a data de atualização.
    - Os números saem do mesmo resumo da tela de Relatórios, para a direção e os relatórios não divergirem. O teste confere que a média é a mesma.
    - Evolução, série e disciplina ficam para a F1-11, sobre a F1-08.
    - **Custo (ajustado a pedido, 2026-12-03):** uma leitura só de turmas, envios corrigidos e avaliações da escola, não importa quantas turmas (`reports.SchoolBreakdown`).
      - A primeira versão relia tudo uma vez por turma: com 40 turmas, eram 41 leituras de cada.
      - O cálculo por turma é a mesma função do resumo de Relatórios. O teste confere, com 40 turmas, 1 leitura de cada coleção e resultado idêntico ao de Relatórios em cada turma e na escola.
  - **Backoffice:** o papel Diretor aparece no cadastro e na importação. A aba "Coordenação" virou "Gestão" (administrador, diretor e coordenador).
  - **Testes:** matriz de acesso e HTTP (lê 10 rotas da escola; 10 escritas recusadas; tela inicial com números, ordem e mesma média de Relatórios; professor recebe 403). Testes de área e sessão no frontend.
  - **Verificação no navegador (MCP):** 3 casos aprovados (tela inicial, turma só leitura, backoffice).
    - **Corrigido no teste:** a saudação dizia "Olá, Dir.!", porque o título "Dir." não era reconhecido.
- [x] **F1-01b · Vínculo coordenador × turmas (ou segmento)** · M (saiu G) · depende de F0-05 e D3
  - Hoje o coordenador vê a escola inteira (`CanViewTenant`, `domain/lessonplan/permissions.go:52-53`).
  - **Solução:** o administrador atribui turmas, ou um segmento, a cada coordenador. Dashboards, relatórios e diagnósticos do coordenador passam a ser filtrados por esse vínculo.
  - **Migração:** coordenadores sem vínculo continuam vendo tudo até o administrador configurar. Assim ninguém perde acesso no dia do deploy.
  - **Atribuição em lote:** o administrador seleciona várias turmas (por exemplo, todas do 6º ano) e as atribui a um coordenador de uma vez.
  - **Virada do ano letivo:** ao criar as turmas do ano novo, o sistema oferece copiar as atribuições do ano anterior. Isso evita refazer o trabalho turma por turma todo ano.
  - **Aceite:** um coordenador com a turma A atribuída recebe 404 ao abrir a turma B.
  - **Decisões (2026-12-03):**
    - O coordenador vê o conteúdo (planos, avaliações, materiais, questões e fluência) **dos professores das turmas dele**, com ou sem turma marcada. A fila de aprovação de planos vira a dos professores dele.
    - **A virada do ano letivo saiu desta tarefa** e virou a F1-18 (Onda 8): a turma não tem ano letivo no modelo.
    - O "segmento" é a série: a atribuição em lote marca a série inteira.
  - **Como ficou:**
    - A turma guarda os coordenadores dela (`coordinator_ids`).
    - Na autenticação, o coordenador com turma atribuída ganha um recorte (`Actor.Scope`: as turmas dele e os professores delas). Sem nenhuma turma atribuída, não há recorte e ele vê a escola toda (a migração pedida).
    - O recorte vale em um ponto central e nas listas:
      - `access.AllowsOn` (ver com alcance da escola) e `access.InScope` (filtro das listas);
      - a visão da turma (`Class.CanView` e `CanEnroll`) e os planos (`Plan.Can` e a consulta do Mongo);
      - as correções (pela turma), o resumo de relatórios, a tela inicial da coordenação e o histórico de alterações (o gancho `coordinatorClasses` da F0-06).
    - A direção e a administração não têm recorte.
    - **Atribuição:** só a administração (`GET /v1/school/coordinators`, `PUT /v1/school/coordinators/{id}/classes`). Ela define de uma vez as turmas do coordenador, que precisa ser coordenador ativo da escola. A mudança entra no histórico de alterações.
    - **Tela:** "Coordenação das turmas" na lista de turmas da administração, com as turmas agrupadas por série e "marcar a série inteira". Sem turma marcada, o coordenador vê a escola inteira; a tela diz isso.
  - **Testes:**
    - HTTP: sem atribuição vê tudo; atribuição só pela administração, só para coordenador e só turma que existe; turma fora dá 404 (aceite); avaliações e correções de fora somem e dão 404; relatórios e tela inicial recortados; matrícula fora dá 404; direção sem recorte; tirar todas volta a ver tudo.
    - Planos no Mongo e na memória com e sem recorte; funções de agrupar e marcar a série.
    - Falsificação: sem o recorte na visão da turma, a turma fora deixa de dar 404.
  - **Verificação no navegador (MCP):** 2 casos aprovados (a administração atribui o 8º ano inteiro; a coordenação vê só a 8º A, e a 7º A dá "não encontrado").
    - **Corrigido no teste:** o aviso "agora vê 1 turma" sumia logo depois de salvar (o efeito que sincroniza a seleção também limpava o aviso).
  - **Pendente pequeno:** com recorte, o subtítulo de Avaliações continua dizendo "avaliações da escola".
- [x] **F1-02 · Turma com vários professores e várias disciplinas** · G
  - Novo vínculo `turma × disciplina × professor`, substituindo `OwnerID` e `Subject` únicos (`domain/classroom/class.go:30,33`).
  - Migração: os dados atuais viram um vínculo cada.
  - O sistema impede vínculos duplicados.
  - O professor vê as turmas em que tem algum vínculo.
  - **Impacto:** toda verificação "dono da turma" passa a ser "tem vínculo".
  - **Decisões (2026-12-03), as recomendações aceitas:**
    1. A chamada e o fechamento de período são **por disciplina**.
    2. **Só a administração** edita a turma (nome, alunos, vínculos). O professor fica com a chamada e as notas da disciplina dele.
    3. **Um professor por disciplina** na mesma turma. O mesmo professor pode dar mais de uma disciplina.
  - **Divisão:** parte 1 (modelo e acesso), parte 2 (chamada, fechamento e boletim por disciplina) e parte 3 (só a administração edita, com as telas). A `onda-3` não vai para a main antes da parte 3.
  - [x] **Parte 1 · Modelo e acesso:**
    - `classroom.Class` trocou `OwnerID` e `Subject` por `Teachers []Assignment`.
      - Disciplina repetida é conflito, sem diferenciar maiúscula nem espaço.
      - Métodos novos: `Assign`, `SetTeacher`, `Unassign`, `RenameSubject`, `HasTeacher`, `SubjectsOf` e `SubjectLabel`.
    - O acesso usa `access.AllowsFor(…, HasTeacher)`. Um professor sem vínculo recebe 404 na turma.
    - A listagem do professor filtra pelas turmas em que ele tem algum vínculo, com índice `tenant_id+teachers.teacher_id+name`.
    - **Migração na subida da API** (idempotente, `CrossTenant`): `owner_id` e `subject` viram o primeiro vínculo; turma sem dono ganha `teachers` vazio.
    - **Proteção para deploy e rollback:**
      - O documento continua gravando `owner_id` e `subject` como espelho do primeiro vínculo.
      - Uma turma regravada sem `teachers` por uma versão anterior volta a ser lida pelo dono antigo.
      - **Limite:** num rollback, o binário antigo regrava só o primeiro vínculo. Os demais se perdem na primeira edição da turma.
    - **Importação do backoffice:** a linha do CSV cria ou troca o professor *daquela* disciplina, sem apagar as outras.
    - **A API da turma** devolve `teachers` e `subjects`. O `subject` continua existindo, com as disciplinas juntas, para as telas antigas.
    - "Editar disciplina" na tela antiga troca a disciplina de quem edita. Com mais de uma possível, é recusado (409), e a troca passa a ser pelos vínculos.
    - Os créditos por disciplina e as telas de usuários e de turmas do backoffice passaram a ler os vínculos.
    - **Trava achada no teste do navegador:** um professor excluía sozinho uma turma compartilhada, e com ela a chamada e as notas do colega. Agora só a administração exclui uma turma que tem outro professor (403).
      - A lixeira ainda aparece para o professor, e o app mostra a mensagem padrão de 403. A parte 3 esconde a lixeira.
    - **Ainda pendente da parte 2:**
      - O boletim mostra as disciplinas juntas, e o fechamento continua sendo um só para a turma.
      - A chamada é uma só por turma e dia: a do segundo professor no mesmo dia substitui a do primeiro.
    - **Verificação no navegador (MCP):** 5 casos aprovados. A migração foi feita em turmas reais criadas antes da parte 1; o segundo professor faz a chamada; quem não tem vínculo recebe 404; o professor não exclui turma compartilhada; e o backoffice mostra os dois professores.
  - [x] **Parte 2 · Chamada, fechamento e boletim por disciplina:**
    - A chamada, o fechamento e a foto do boletim passaram a ter `subject`.
      - Os índices únicos viraram turma + disciplina + data e turma + disciplina + período. Os antigos saem na subida.
      - A migração dá a disciplina da turma aos registros antigos.
    - **De qual disciplina é a avaliação** (`gradebook.SubjectOf`):
      - Vale a do autor na turma (a que bate com o texto, ou a única dele).
      - Se o autor não tem vínculo, vale o texto contra as disciplinas da turma.
      - Se nada bater, a avaliação fica fora e o boletim mostra um aviso (`unassigned`).
    - **Cada professor faz a chamada e fecha a sua disciplina.** As travas de nota, avaliação e chamada olham o fechamento daquela disciplina. A coordenação reabre uma disciplina.
    - O boletim do aluno tem uma linha por disciplina.
    - Renomear uma disciplina leva junto a chamada, o fechamento e a foto (`RenameClassSubject`).
    - **Telas:**
      - Seletor de disciplina na chamada e no boletim da turma: o professor vê as suas disciplinas; coordenação e direção, todas.
      - O boletim mostra a disciplina no título.
    - **Limite da migração:** chamada feita antes da parte 2 numa turma que já tinha dois professores vai para a primeira disciplina. Em produção isso não acontece, porque as três partes sobem juntas.
  - [x] **Parte 3 · Quem edita** (decisão de 2026-12-03, **meio-termo**, no lugar de "só a administração"):
    - O professor cria a turma e edita (nome, série, horário, alunos, excluir) só a turma em que é o único professor (`Class.CanEdit`).
    - Turma compartilhada: só a administração edita. A coordenação continua matriculando (`CanEnroll`).
    - Vincular, trocar e tirar professor, e renomear disciplina de turma compartilhada, é sempre da administração (`POST/PUT/DELETE /v1/classes/{id}/teachers`).
      - O professor tem que ser ativo e da escola.
    - A administração cria turma já indicando o professor (`teacher_id`), sem virar professora dela. **Isso cumpre a F1-04.**
    - A API da turma devolve `permissions` (edit, enroll, teachers) e o nome de cada professor. `GET /v1/school/teachers` serve a lista para a tela.
    - **Telas:** bloco "Professores e disciplinas" na Visão Geral da turma; "Editar turma", lixeira e "remover aluno" seguem `permissions`; o campo de professor aparece na criação de turma pela administração.
  - **Testes:** domínio, Mongo real (migrações, índices, renomeação) e HTTP (dois professores, chamada e fechamento por disciplina, travas, boletim do aluno, avaliação sem disciplina, regras de edição e de vínculo).
    - Falsificações: trava de nota sem a disciplina; matrícula em turma compartilhada sem a checagem.
  - **Verificação no navegador (MCP):** 11 casos aprovados.
    - **Corrigidos no teste:**
      - a página da turma quebrava (as permissões liam a turma antes de carregá-la);
      - o formulário de vincular saía empilhado;
      - o boletim não dizia qual disciplina estava aberto.
    - **Testes:** domínio (vínculos e acesso), Mongo real (migração, idempotência, fallback do dono antigo, espelho) e HTTP (segundo professor lista, abre e faz chamada; sem vínculo recebe 404).
      - Falsificação: sem o fallback do dono antigo, o teste do Mongo falha.
- [x] **F1-03 · Situação da turma** · P
  - Estados ativa, encerrada e arquivada. Turma encerrada fica fora dos indicadores do período corrente.
  - **Regras (decididas na implementação, 2026-12-03):**
    - Quem muda a situação é quem edita a turma: a administração, ou o professor da turma que é só dele (`PUT /v1/classes/{id}/status`).
    - **Encerrada:** chamada, alunos, professores e dados ficam só para leitura (409). Notas e fechamento de período continuam, para correção atrasada e o último bimestre.
    - **Arquivada:** as mesmas travas, e a turma some de `GET /v1/classes` (aparece com `?archived=1`, no filtro "Mostrar arquivadas"). Turma sem situação gravada vale ativa.
  - **Indicadores que existem hoje:**
    - O resumo de relatórios (alunos em risco, conteúdos difíceis, média e evolução) e a contagem de turmas da tela inicial da coordenação contam só turmas ativas.
    - O relatório pedido para uma turma encerrada continua, como consulta histórica.
    - O serviço único de indicadores (F1-08) herda a regra.
  - **A mudança de situação entra no histórico de alterações (F0-06),** no grupo "Situação da turma".
  - **Telas:**
    - Selo e filtro na lista de turmas.
    - "Encerrar turma" no cabeçalho da turma; aviso com "Reabrir", "Arquivar" e "Desarquivar".
    - Chamada travada (a data continua escolhível, para consulta).
  - **Testes:** HTTP (travas, nota liberada, indicadores com e sem a turma, lista, reabrir, situação inválida, histórico) e Mongo (ida e volta; turma antiga é ativa).
    - Falsificação: sem o filtro, o aluno da turma encerrada volta para os alunos em risco.
  - **Verificação no navegador (MCP):** 5 casos aprovados. Nos indicadores, com a 7º B ativa: 1 aluno em risco e média 7,1; encerrada: 0 alunos em risco e média 7,6 (a conta sem a 7º B).
- [x] **F1-04 · Cadastro de turmas pelo administrador** · P · feito na F1-02 parte 3
  - Hoje o administrador que cria uma turma vira o dono dela (`app/classes/service.go:77-80`). Depois de F1-02, o admin cria a turma e atribui os professores.
- [x] **F1-05 · Histórico de avaliações da turma** · P
  - **A premissa estava errada (2026-12-03).** A tela já filtrava pela turma desde o início, só que no navegador (`ClassDetailPage.jsx`, `linkedAssessments`). A afirmação "lista sem filtrar" veio da análise de lacunas.
  - **O que foi corrigido de fato:**
    - **Pedido filtrado na API.** Antes, a tela baixava as avaliações da escola toda, com questões e gabaritos, e descartava as das outras turmas no navegador. Isso pesava sobretudo para a coordenação e a direção. Agora a rota `GET /v1/assessments` aceita `class_id` (porta, Mongo com índice `tenant_id+class_ids+updated_at`, e memrepo). A tela também passa `class_id` para materiais, que já aceitavam.
    - **Virou histórico** (`lib/classHistory.js`). Ordem do calendário (período mais recente primeiro), com tipo, período, situação em português e "não conta para a média". Para quem não é aluno, mostra também entregas, corrigidas, pendentes e média da turma nas corrigidas.
    - O aluno não vê os números da turma: a lista de envios dele só tem os próprios, e a "média" seria a nota dele.
  - **Testes:** HTTP (professor, coordenação, turma vazia e sem filtro), Mongo real, e a função do histórico (ordem, média sem a pendente, avaliação sem envio).
  - **Verificação no navegador (MCP):** 3 casos aprovados (professora, coordenação com o pedido filtrado, e 768 px).
    - **Corrigido no teste:** as duas linhas de informação saíam grudadas, e a situação aparecia no masculino ("Publicado").

### Indicadores e dashboards

- [x] **F1-06 · Catálogo de indicadores** · P · **aprovado pelo produto (2026-12-03); a escola piloto valida o resultado**
  - Um documento `specs/019-evolucao-prd/indicadores.md` com nome, definição, fórmula, ponderação e o que conta como "válido" para cada indicador (PRD §6.2).
  - **Aprovado pela coordenação piloto antes de codar F1-08.**
  - **Aprovação (2026-12-03):** o produto definiu os indicadores com o olhar de direção escolar, no lugar da coordenação piloto, e pode alterá-los depois. Saíram da revisão: amostra mínima de 5 notas em conteúdos difíceis (I-09) e alunos sem nota no período (I-11, no cartão de alunos e no resumo dos relatórios).
  - **Mudança de ordem (2026-12-03):** a F1-08 foi implementada antes da aprovação, por decisão de seguir a Onda 4 inteira. O catálogo e `app/analytics` mudam juntos se a escola piloto pedir ajuste.
  - **Decisões de produto (2026-12-03):**
    - Média do grupo = média das médias dos alunos.
    - Corte de "aluno em atenção" = média mínima do ano letivo.
    - "Avaliações" = prova e simulado; "Atividades" = trabalho e atividade avaliativa.
    - Os dashboards abrem no período atual.
- [x] **F1-07 · Critério configurável de "aluno em atenção"** · P · depende de D2
  - Substituir o `riskThreshold = 6.0` fixo (`app/reports/service.go:16`) por uma configuração da escola com histórico de alteração (via F0-06).
  - **Feito (2026-12-03):** o corte é a média mínima do ano letivo (decisão de produto), que a coordenação já ajusta em Configurações → Ano letivo, com histórico (F0-06). O `riskThreshold` saiu; o corte vem de `term.MinGrade` no serviço de indicadores.
    - A tela de Ano letivo avisa que a média mínima também é o corte de "aluno em atenção".
    - As telas trocaram "em risco" por "em atenção" e mostram o corte da escola, e não "6,0" fixo.
- [x] **F1-08 · Serviço de indicadores único** · G · depende de D1 e F1-06
  - Um só módulo `app/analytics` calcula todos os indicadores, para que cada dashboard e relatório não refaça a própria conta.
  - Média ponderada pelos pontos, reaproveitando `app/gradebook/compute.go`. O relatório atual tira média simples (`app/reports/service.go:146`).
  - Filtros por período (bimestres de `domain/term`), turma, disciplina e série.
  - Cada resultado traz `atualizado_em` e a quantidade de avaliações e de alunos válidos, e devolve um estado vazio explícito.
  - Cada número permite chegar aos registros de origem.
  - **Meta (PRD §10.3):** p95 abaixo de 3 s no volume de uma escola de 1.500 alunos.
  - **Feito (2026-12-03):** `app/analytics` implementa o catálogo (I-01 a I-10) e responde em `GET /v1/analytics`.
    - **Recorte:** `period` (vazio = atual; `2026-2`; `2026` = ano todo), `class_id`, `subject`, `grade`, `teacher_id`, `student_id`, `assessment_id`. Os filtros de turma, avaliação e aluno são o caminho até os registros de origem.
    - **Quem vê:** professor, as turmas e disciplinas dele; coordenação, as turmas atribuídas; direção e administração, a escola; aluno, nada (403).
    - **Leitura:** uma projeção dos envios (`ports.ScoreReader`), sem respostas nem anexos; uma leitura de turmas, avaliações e notas por consulta.
    - **Migração:** o resumo antigo (`reports.Summary`: Relatórios, aba Desempenho, telas iniciais) virou um recorte do ano letivo deste serviço, e a tela da direção lê dele direto. Não há mais duas contas.
    - **Mudanças de número que a escola vai ver:**
      - média ponderada pelos pontos e "média das médias dos alunos", no lugar da média simples das notas;
      - nota de avaliação em rascunho, sem turma ou de turma que não existe deixa de contar;
      - `GET /v1/reports/summary?class_id=` de turma que o ator não vê responde 404, e não um resumo vazio.
    - **Desempenho:** p95 de 0,2 s com 1.500 alunos e 60 mil envios no Mongo (`adapters/mongo/analytics_perf_test.go`).
- [x] **F1-09 · Dashboard do professor** · M · depende de F1-08
  - Total de alunos, atividades, avaliações e avaliações corrigidas.
  - Média por turma.
  - Alunos em atenção.
  - **Feito (2026-12-03):** painel "Minhas turmas" na tela inicial do professor, só com as turmas e disciplinas dele: alunos, avaliações, atividades, corrigidas (pendentes e taxa), média, alunos em atenção; tabela por turma (a que mais precisa de atenção primeiro) e lista de alunos em atenção, com link para a turma.
    - **Como:** um componente só (`components/IndicatorsDashboard.jsx`) lê `GET /v1/analytics`, abre no período atual e tem seletor para outro período ou o ano todo; `lib/indicators.js` escolhe o que cada papel vê (com testes). Sem nota no recorte, a tela diz "sem dados suficientes" em vez de zero.
    - **Verificação no navegador pendente:** a troca de usuário no navegador precisa da senha de teste, cuja leitura foi bloqueada pela permissão do ambiente nesta sessão.
- [x] **F1-10 · Dashboard do coordenador** · M · depende de F1-08
  - Contagens reais de turmas, professores e alunos. Hoje "professores" conta quem criou conteúdo (`app/home/coordinator.go:132`).
  - Desempenho por turma e por disciplina.
  - Distribuição de notas.
  - Alunos abaixo do critério.
  - **Feito (2026-12-03):** painel "Desempenho da escola" na tela inicial da coordenação, no recorte dela (F1-01b): turmas, professores vinculados e alunos matriculados (I-10), média e atenção; por turma, por disciplina, distribuição das médias e alunos em atenção. Os cartões "Turmas" e "Professores ativos" (quem criou conteúdo) saíram da resposta de `/v1/coordenador/home`, que fica com planos, avaliações e materiais.
    - **Como:** um componente só (`components/IndicatorsDashboard.jsx`) lê `GET /v1/analytics`, abre no período atual e tem seletor para outro período ou o ano todo; `lib/indicators.js` escolhe o que cada papel vê (com testes). Sem nota no recorte, a tela diz "sem dados suficientes" em vez de zero.
    - **Verificação no navegador pendente:** a troca de usuário no navegador precisa da senha de teste, cuja leitura foi bloqueada pela permissão do ambiente nesta sessão.
- [x] **F1-11 · Dashboard do diretor** · M · depende de F1-01 e F1-08
  - Visão geral da escola.
  - Evolução por bimestre.
  - Desempenho por série e por disciplina.
  - Comparação entre turmas.
  - **Feito (2026-12-03):** a tela inicial da direção virou o painel "Visão da escola": turmas (e encerradas), alunos, professores, média, atenção e correção; evolução da média no ano por bimestre; por série; por disciplina; comparação entre turmas; conteúdos difíceis. O endpoint mínimo `/v1/diretor/home` da F1-01 saiu: a tela lê `/v1/analytics`.
    - **Como:** um componente só (`components/IndicatorsDashboard.jsx`) lê `GET /v1/analytics`, abre no período atual e tem seletor para outro período ou o ano todo; `lib/indicators.js` escolhe o que cada papel vê (com testes). Sem nota no recorte, a tela diz "sem dados suficientes" em vez de zero.
    - **Verificação no navegador pendente:** a troca de usuário no navegador precisa da senha de teste, cuja leitura foi bloqueada pela permissão do ambiente nesta sessão.

### Relatórios

- [x] **F1-12 · Seis relatórios do PRD §6.3** · G · depende de F1-08
  - Os relatórios são por turma, por disciplina, por aluno (visão do professor), por avaliação, por professor e de evolução por período.
  - Todos usam o serviço de indicadores (sem consulta própria).
  - **Feito (2026-12-03):** `analytics.BuildReport` monta cada relatório como tabela (células já formatadas) a partir do `Result`; `GET /v1/analytics/reports/{kind}` (`turma`, `disciplina`, `aluno`, `avaliacao`, `professor`, `evolucao`), com os filtros de período, turma, disciplina, professor e aluno.
    - **Tela:** Relatórios ganhou as seis abas, os filtros na URL e a tabela da API. A linha da turma abre a turma; a da avaliação abre a avaliação; a do aluno mostra as notas dele por avaliação. O relatório por avaliação lista o ID. A cobertura BNCC continua abaixo, com os filtros dela.
    - O resumo antigo (`/v1/reports/summary`) fica só para a aba Desempenho da turma.
- [x] **F1-13 · Exportação de relatório em PDF** · M
  - Reaproveitar `pkg/pdfdoc`.
  - O PDF é gerado a partir da mesma resposta da API que alimenta a tela.
  - **Aceite:** um teste compara os números da tela com os do PDF para os mesmos filtros.
  - **Feito (2026-12-03):** `GET /v1/analytics/reports/{kind}/pdf` desenha o mesmo `Report` com o item novo `pdfdoc.Table` (cabeçalho repetido a cada página, linhas abaixo do corte em vermelho). Botão "Baixar PDF" em Relatórios, com os filtros da tela.
    - **Aceite:** `TestReportPDFMatchesScreen` confere, para os seis relatórios, que cada célula da resposta da API aparece no PDF, na ordem; a falsificação (trocar uma média) faz o teste falhar.
  - **Fechamento da Onda 4 (2026-12-03):**
    - Rotas de indicadores documentadas no OpenAPI (`/analytics`, `/analytics/reports/{kind}` e `/pdf`).
    - Turma ganhou a aba **Desempenho** (só equipe), com o mesmo painel filtrado pela turma. A página da turma não pede mais o resumo antigo: o aluno recebia 403 nele a cada visita desde a F1-08. O componente `ClassAnalytics` saiu; `/v1/reports/summary` fica só por compatibilidade.
    - A recusa (403) mostra o motivo enviado pelo servidor, e não a mensagem genérica.
    - A coordenação com turmas atribuídas vê "das suas turmas" nos subtítulos das listas, e não "da escola" (a sessão traz `scoped`).
    - Os links não saem mais sublinhados por padrão (menu, títulos, botões); link solto no texto continua sublinhado.
  - **Verificação no navegador das F1-09 a F1-13 pendente:** precisa entrar com usuários de teste, e a leitura da senha de teste foi bloqueada pela permissão do ambiente nesta sessão.

### BNCC

- [x] **F1-14 · Resultado da avaliação por habilidade** · M · **antecipado da Fase 2**
  - [x] **Domínio:** `correction.SummarizeSkills` (`domain/correction/skill_result.go`).
    - Soma pontos e máximo por habilidade, só das correções com detalhe (`HasItemDetail`), usando a cópia das habilidades feita na correção (F0-08), nunca as habilidades atuais da prova.
    - Questão ligada a 2 habilidades conta inteira em cada uma.
    - Ordem: do pior para o melhor resultado.
    - Também informa as correções pendentes, as correções sem detalhe e as questões sem habilidade.
  - [x] **Serviço:** `reports.AssessmentSkills`, com a descrição oficial do catálogo.
    - Aluno recebe 403. Professor vê as próprias avaliações; coordenação e administração veem as da escola.
    - Filtro opcional por turma.
  - [x] **API:** `GET /v1/assessments/{id}/skill-results?class_id=`.
  - [x] **Tela:** painel "Resultado por habilidade" no editor da avaliação, quando há envios (`SkillResultsPanel.jsx`).
    - Cada linha mostra código, descrição, questões, alunos, porcentagem e barra.
    - Filtro de turma quando a avaliação é de mais de uma turma.
    - Notas explicam o que ficou de fora (`lib/skillResults.js`).
  - [x] Testes: domínio, serviço (cálculo, filtro de turma, histórico depois de editar a prova, acesso por papel e por escola), HTTP e `skillResults.test.js`.
    - Falsificação: contar correção sem detalhe, deixar o aluno ver e deixar outro professor ver fazem os testes falharem.
  - [x] **Verificação visual (2026-12-03)**, pelo navegador (Playwright MCP), com 2 turmas, 6 alunos, 5 correções concluídas e 1 pendente. Os esperados foram calculados no script, a partir das respostas.
    - TC-01: o geral bate (EF05MA04 40%, EF05MA07 40%, EF05MA03 50%, EF05MA02 60%), com as notas corretas.
    - TC-02: o filtro 5º B bate (0%, 25%, 37,5%, 50%) e envia `class_id`.
    - TC-03: em 768 px, a descrição longa ocupa 70% da linha, sem sobrepor a porcentagem.
    - TC-04: a coordenação vê o mesmo resultado, em modo leitura.
    - **Corrigido durante o teste:** o seletor de turma ocupava toda a largura e quebrava o título em 2 linhas.
  - [ ] O OpenAPI não documenta a rota (fica para a F0-09, junto com o módulo de avaliações).

- [x] **F1-15 · Conferir os códigos da BNCC contra o catálogo** · P
  - [x] **Contrato único:** `ports.SkillCatalog` (`internal/ports/bncc.go`). `plans` e `aichat` deixaram de repetir a interface e usam um alias para ela.
  - [x] **Código digitado pelo professor:** código inexistente é recusado com 422, no campo `skill_codes` ou `items.N.skill_codes`, e a mensagem lista os códigos não encontrados.
    - Vale para criar e editar questões, criar e editar avaliações, e para os códigos do pedido de geração.
    - Os códigos aceitos voltam na grafia oficial e sem repetição.
    - Implementado em `ports.ValidateSkillCodes`.
  - [x] **Código que o registro já tinha:** é tolerado. Editar outra coisa numa questão ou avaliação antiga não fica bloqueado por um código que já estava gravado antes da checagem. Um código novo inválido continua sendo recusado.
  - [x] **Código devolvido pela IA:** código inexistente é removido, como já acontecia nos planos (P2.5), via `ports.CheckSkillCodes`.
  - [x] Ligado em `cmd/api/main.go`. Sem catálogo carregado, nada é conferido, como nos planos.
  - [x] Testes: `internal/ports/bncc_test.go`, `internal/app/questions/bncc_test.go` e `internal/app/assessments/bncc_test.go`.
    - Falsificação: sem a recusa, 7 testes falham. Sem a tolerância, 3 falham. Sem o filtro da IA, 2 falham.
  - [x] **Saneamento dos dados existentes (opção 2, decidida em 2026-12-03):** comandos `didax-admin bncc audit` e `didax-admin bncc fix`.
    - **audit:** lista, em todas as escolas, as questões do banco e as questões das avaliações com grafia fora do padrão ou com código fora do catálogo. Não altera nada.
    - **fix:** corrige só a grafia (`ef05ma03` vira `EF05MA03`, sem repetição), sem mexer em `updated_at`.
    - Código fora do catálogo **nunca é removido**: só aparece no relatório, para alguém decidir.
    - Regra em `ports.FixSkillCodes`, varredura em `adapters/mongo/bncc_sanitize.go`. O carregamento do catálogo passou a ser um só, `bncc.LoadFirst`, usado pela API e pela CLI.
    - Testes: `TestFixSkillCodesOnlyFixesSpelling`, `TestSanitizeSkillCodes` (Mongo real) e `TestBNCCAuditAndFix` (CLI).
    - Falsificação: se o fix remover código fora do catálogo, ou se o audit gravar no banco, os testes falham.
  - [x] **Rodado em produção em 2026-12-03:** `bncc audit` no banco `didax`, a pedido do produto.
    - Foram lidos 40 questões e 10 avaliações com código de habilidade, de 1 escola, somando 170 códigos (40 em questões e 130 em questões de avaliações).
    - Resultado: **0 com grafia a corrigir e 0 fora do catálogo.** Por isso o `bncc fix` não foi executado: não havia nada para ele alterar.
    - Relatório salvo em `tmp/claude/F1-15/prod-audit-antes.txt`, fora do repositório.

- [x] **F1-16 · Filtro "questões sem habilidade"** · P
  - [x] **API:** `GET /v1/questions?missing_skills=1` (ou `true`) devolve só as questões sem habilidade BNCC.
    - Campo `ports.QuestionFilter.MissingSkills`, no Mongo como `skill_codes.0` sem `$exists`, e também no memrepo.
  - [x] **Banco de questões:** seletor "Habilidade BNCC" ("Com e sem" / "Sem habilidade BNCC"), que entra em "Limpar filtros" e na paginação.
  - [x] **Editor de avaliação:** aviso "A questão N não tem habilidade BNCC e fica fora do resultado por habilidade" (`frontend/src/lib/skillCoverage.js`).
  - [x] **Cartão da questão:** marca "Sem habilidade BNCC", opcional (`flagMissingSkills`). Fica ligada no banco e no editor; na correção e na prova do aluno, fica desligada.
  - [x] Testes: serviço, Mongo real, HTTP e `skillCoverage.test.js`.
    - Falsificação: com o filtro ignorado no Mongo, no memrepo e na API, os três testes falham.
    - Frontend: 209 testes, lint sem aviso novo e build ok.
  - [x] **Verificação visual (2026-12-03)**, pelo navegador (Playwright MCP), em ambiente local com dados de teste: 4 casos, todos aprovados.
    - TC-01: o filtro deixa 3 de 7 questões, todas com a marca, e a API recebe `missing_skills=1`.
    - TC-02: a barra quebra em 2 linhas em 1024 px e em 768 px, sem sobreposição e sem rolagem horizontal; o enunciado longo quebra dentro do cartão.
    - TC-03: o editor mostra o aviso "2, 4, 6", com a mesma fonte e margem de "Soma dos pesos".
    - TC-04: associar a habilidade à questão 2 atualiza o aviso para "4, 6".
    - Casos e evidências ficam fora do repositório, em `tmp/claude/F1-16/`.
    - **Não verificado na tela:** a marca desligada na correção e na prova do aluno. Isso exige uma submissão de aluno; está coberto pelo valor padrão de `flagMissingSkills`.
  - [ ] O OpenAPI não documenta as rotas de questões. Isso fica para a F0-09 (módulo inteiro), não para uma rota isolada.

- [x] **F1-17 · Sugestão de habilidade pela IA com revisão humana** · M
  - [x] **Campo novo** `SuggestedSkillCodes` / `suggested_skill_codes`, na questão do banco e na questão da avaliação (domínio, Mongo, memrepo e API).
    - Só `skill_codes` conta: na cópia feita na correção (F0-08), no resultado por habilidade (F1-14) e no filtro "sem habilidade" (F1-16).
    - Uma questão só com sugestão conta como sem habilidade.
  - [x] **Geração por IA** (questões e avaliação): o código devolvido pela IA vira sugestão (`question.SplitAISkills`).
    - Exceção: o código que o professor pediu no briefing nasce confirmado, porque a escolha foi dele.
    - O código inventado continua sendo descartado (F1-15).
  - [x] **Aceitar e descartar:** aceitar move o código para `skill_codes`; descartar só o tira da lista de sugestões.
    - Uma sugestão que já foi confirmada sai da lista mesmo que o cliente não a tire (`question.PendingSuggestions`).
    - As sugestões passam pelo catálogo (código inexistente sai).
    - O aluno não vê as sugestões.
  - [x] **Tela:** o cartão mostra "Sugestão da IA" (chip tracejado) com Aceitar e Descartar.
    - No banco, a ação salva na hora.
    - No editor, a ação vale ao salvar a avaliação.
    - O seletor de questões do banco copia as sugestões para a prova.
  - [x] Testes: serviço (pedida × sugerida, aceitar, aceitar só com `skill_codes`, descartar), Mongo real, HTTP e `questionEdit.test.js`.
    - Falsificação: se aceitar não tirar a sugestão, ou se a IA gravar o código como confirmado, os testes falham.
    - Três testes antigos foram ajustados de propósito: eles conferiam que o código da IA era gravado como confirmado.
  - [x] **Verificação visual (2026-12-03):** 4 casos, todos aprovados.
    - Sugestão separada da habilidade, com a mesma altura do chip confirmado, e a questão conta como sem habilidade.
    - Aceitar no banco persiste depois de recarregar a página.
    - Descartar remove a sugestão sem confirmar.
    - No editor, aceitar a sugestão do item 2 atualiza o aviso para "questão 3", e o servidor grava o item 2 com `[EF05MA04]` e sem sugestões.
  - [ ] **Dados existentes:** o que a IA gravou antes desta mudança continua como confirmado.
    - Em produção, as 40 questões e 10 avaliações com código vieram, provavelmente, de geração por IA. Isso não foi verificado.
    - Rebaixar esses códigos para sugestão é uma decisão de produto.
  - [ ] O OpenAPI não documenta os campos (F0-09).

**Fim da Fase 1:** as perguntas da §15 respondidas com a coordenação e a direção piloto, e o checklist da §16 completo.

---

- [x] **F1-18 · Ano letivo da turma e virada do ano** · G · depende de F1-02 e F1-01b · **Onda 8**
  - **Origem (2026-12-03):** separada da F1-01b. A "virada do ano letivo" exige que a turma tenha ano letivo, o que hoje não existe: a turma de 2026 e a de 2027 seriam a mesma.
  - **Solução:**
    - A turma ganha ano letivo. As turmas atuais migram para o ano em que foram criadas.
    - A lista de turmas, os relatórios e os indicadores filtram pelo ano, com o ano atual como padrão.
    - **Virada do ano:** a administração cria as turmas do ano novo a partir das do ano anterior (nome, série e disciplinas). O sistema oferece copiar os professores (F1-02) e os coordenadores (F1-01b) de cada turma.
    - As turmas do ano anterior ficam encerradas (F1-03), sem perder boletim, chamada e histórico.
  - **Impacto:** boletim e fechamento de período já são por ano letivo (`terms`); a turma passa a apontar para o ano dela. O boletim do aluno precisa considerar a turma do ano pedido.
  - **Aceite:**
    - Copiar as atribuições do ano anterior cria as turmas novas com os mesmos professores e coordenadores, em uma ação.
    - As turmas do ano anterior continuam consultáveis.
    - A turma de 2026 não aparece nos indicadores de 2027.
  - **Decisões (2026-12-04):**
    - A virada **promove a turma**: cria a do ano seguinte e copia professores, coordenadores e alunos. O aluno anonimizado (F4-03) não vai.
    - **Turmas antigas:** a migração grava em toda turma sem `school_year` o ano de criação, no fuso de São Paulo. Ela roda a cada subida da API (`migrateClassYear`), então também conserta a turma regravada sem o campo por uma versão anterior, num deploy ou rollback. **Pressuposto confirmado:** as turmas de produção foram todas criadas para 2026. A leitura cai no ano de criação se o campo faltar (`Class.Year`).
    - **Sugestão de série:** segue a lista de séries do app.
      - Infantil 5 vira 1º ano.
      - O 9º ano vira "1º ano EM" e a turma "9º A" vira "1º EM A".
      - O 9º ano e a 3ª série / 3º ano EM fecham etapa: começam desmarcados, com aviso.
  - **Como ficou:**
    - **Turma:**
      - campos `school_year`, `promoted_from` e `promoted_to`;
      - criar aceita o ano atual ou o próximo.
    - **Lista de turmas:** filtra pelo ano atual por padrão; `?year=all` traz todos, e a resposta traz os anos que existem. As telas que acham turma pelo nome pedem todos os anos: planos, calendário, LGPD e o cache de nomes.
    - **Virada (só a administração):**
      - `GET`/`POST /v1/school/rollover`, na tela "Virada do ano" em Turmas;
      - antes de gravar, confere o lote inteiro;
      - não passa a mesma turma duas vezes;
      - retoma a virada interrompida pelo elo `promoted_from`, sem duplicar;
      - registra `turma.virada` no histórico.
    - **Encerrar as turmas antigas** é um passo à parte (`end_old`), para não travar chamada e notas em dezembro.
    - **Indicadores:** só as turmas do ano pedido. Em ano que já passou, a encerrada conta (o 9º ano que se forma e não é passado adiante não some do histórico).
    - **Boletim do aluno:** a turma do ano pedido, com seletor de ano na tela.
    - **Importação do backoffice:**
      - o ID da turma passa a levar o ano (`ClassIDForYear`), então o mesmo código em 2027 é outra turma;
      - 2026 mantém o ID antigo, para a reimportação cair nas mesmas turmas.
  - **Testes:**
    - domínio (ano, sugestões, etapas, ordem, promoção);
    - migração e fuso no Mongo;
    - serviço (retomada sem duplicar);
    - HTTP (permissão, prévia, virada, segunda virada, lote misto, lista por ano, encerrar, boletim, histórico);
    - indicadores (2026 fora de 2027 e 2026 consultável depois da virada);
    - importação por ano.
  - **Falsificação:** 13 mutações, todas pegas pelos testes no fim. A da conferência do lote inteiro sobreviveu na primeira rodada; o teste ganhou o caso do lote misto e passou a pegá-la.
  - **Verificação no navegador (MCP):** 9 casos aprovados.
    - **Corrigido durante o teste:**
      - o cabeçalho de Turmas quebrava com o botão novo, e os filtros desceram para uma barra própria;
      - a ordem da prévia era alfabética pela série;
      - o link da turma nova estava no azul do navegador;
      - o boletim não tinha como escolher o ano.
  - **Limites conhecidos:**
    - Encerrar as turmas antes de 31/12 as tira dos indicadores do ano corrente (regra da F1-03); por isso a tela orienta encerrar quando o ano terminar.
    - A turma passada leva as disciplinas da antiga. Do Infantil para o 1º ano, a administração ajusta.
    - A importação usa o ano atual; não dá para importar o ano seguinte em dezembro.

## Fase 2: Diagnóstico e recuperação (P0, o diferencial)

- [x] **F2-01 · Fato de desempenho por habilidade** · G · depende de D1, F0-08 e F1-17
  - [x] **Domínio:** `correction.SkillFacts` (`domain/correction/skill_fact.go`), um fato por aluno × avaliação × questão × habilidade.
    - Cada fato traz pontos, máximo (o peso da questão) e o momento da correção (`graded_at`).
    - Só entra correção concluída com detalhe e cópia das habilidades (`HasItemDetail`, F0-08), e só `skill_codes` confirmados (a sugestão da IA fica fora, F1-17).
    - Questão sem habilidade não gera fato; código repetido ou vazio na mesma questão gera um fato só.
  - [x] **Decisão (2026-12-04): os fatos não são gravados.** Saem sempre das correções, na leitura (`ports.SkillFactReader.ListSkillFacts`, em `adapters/mongo/skill_facts.go`).
    - **Medição que decidiu** (escola de 1.020 alunos, 12 disciplinas, 4 bimestres, prova de 8 questões e trabalho de 1; 97.920 correções, 538.560 fatos; Mongo local):

      | | Coleção de fatos gravada | Leitura direta |
      |---|---|---|
      | Espaço novo | 159 MB de dados (14,5 MB em disco) + 33 MB de índices | 3 a 5 MB de índices |
      | Turma, p95 | 56 ms | 25 a 31 ms |
      | Aluno, p95 | 2 ms | 2 ms |
      | Habilidade na escola, p95 | 9 ms | 27 ms |

    - **Por quê:** a coleção era uma segunda cópia das notas por questão, que já estão na correção desde a F0-08. Ela exigiria sincronia a cada gravação e uma reconstrução para quando as duas divergissem. Lida da correção, a nota nunca fica desatualizada.
    - **Período, disciplina e tipo não entram no fato.** São lidos da avaliação, como a F1-08 já faz: o período depende do calendário do ano letivo, que pode mudar depois da correção.
    - **Consequência para a F2-02:** o motor lê as avaliações do recorte e junta com os fatos pelo `assessment_id`. As correções de avaliação apagada continuam no banco e saem nessa junção.
    - **Não medido:** o M0 (compartilhado, mais lento que o local) e o diagnóstico da escola inteira de uma vez, que leria todas as correções. Se a F2-03 precisar desse recorte, a soma vai para o banco (agregação).
  - [x] **Leitura:** uma consulta só, que traz das correções apenas a nota por questão, sem respostas, devolutiva nem comentários. Filtros por avaliação, turma, aluno e habilidade, que se combinam com E.
    - Três índices novos nas correções: `tenant_id + class_id`, `tenant_id + student_id` e `tenant_id + item_scores.skill_codes` (multichave). O recorte por avaliação usa o índice da F1-08.
    - O memrepo monta os fatos do mesmo jeito, a partir das correções guardadas.
  - [x] Testes:
    - domínio (`skill_fact_test.go`): o que entra, o que fica fora, e a soma dos fatos igual à da F1-14 para a mesma avaliação;
    - Mongo e memrepo com o mesmo roteiro (`skill_facts_test.go`): pendente → sugestão da IA → corrigida → corrigida de novo → outra escola → aluno revinculado → reaberta;
    - o fato lido do banco igual ao da correção inteira;
    - carga (`skill_facts_perf_test.go`): contagem exata de fatos, p95 abaixo de 1 s e a existência dos três índices.
    - **Falsificação executada:** sem a questão na projeção, "fato igual ao da correção" falha. Sem recortar a habilidade pedida, "filtro por habilidade" falha. Sem o índice multichave, o teste de carga falha.

- [~] **F2-02 · Motor de diagnóstico** · G · depende de D2 · **pronto; falta a validação pedagógica para ir a produção**
  - [x] **Domínio:** pacote `domain/diagnosis`, com funções puras.
    - `Criteria.Classify` aplica as regras da D2 com o ajuste de 2026-12-04.
    - `Summarize` junta os fatos da F2-01 por habilidade. O acerto é ponderado pelo peso de cada questão, e a evidência conta questões e avaliações distintas do recorte.
    - A ordem é de gravidade: dificuldade, hipótese, evidência insuficiente, adequado; depois o menor acerto.
    - Cada resultado traz as evidências usadas: avaliação, questão, pontos, máximo e alunos.
  - [x] **Critérios ajustáveis por escola, no ano letivo** (`term.Term.Diagnosis`).
    - Ano letivo gravado antes da F2-02 lê o padrão.
    - `PUT /v1/terms/{year}` aceita `diagnosis` opcional. Sem o campo, os critérios atuais ficam, porque a tela do ano letivo ainda não os envia.
    - A validação recusa critério que deixaria uma resposta isolada sinalizar (mínimo de 2 questões).
    - A alteração entra no histórico da escola (F0-06).
    - **Sem tela para editar ainda:** a escola usa o padrão até a F2-03 ou uma tarefa própria.
  - [x] **Serviço:** `analytics.Diagnose`, sobre o mesmo recorte de acesso dos indicadores.
    - O recorte (`resolve`) foi extraído de `Compute`, que continua igual: os testes dos indicadores passam sem mudança.
    - Professor vê as disciplinas dele nas turmas dele; coordenação, as turmas atribuídas; direção, a escola; aluno recebe 403.
    - Avaliação aplicada em duas turmas: quem vê uma só não recebe os fatos da outra.
  - [x] **API:** `GET /v1/diagnosis?period=&class_id=&subject=&student_id=&skill=`, documentada no OpenAPI.
    - Devolve o recorte inteiro (`skills`), cada turma (`classes`) e, com turma ou aluno pedidos, cada aluno (`students`).
    - **As evidências só vêm com `skill=`**, que é o detalhamento de uma habilidade. Com todas as habilidades, a resposta da escola passava de 5,5 MB.
  - [x] **Medição** (escola de 1.020 alunos, 538.560 fatos, 240 habilidades; Mongo local):

    | Recorte | Tempo (pior de 5) | Resposta | Com gzip |
    |---|---|---|---|
    | Escola, ano todo | 1,3 s | 1,7 MB | 48 KB |
    | Escola, um bimestre | 0,3 s | 0,7 MB | 11 KB |
    | Turma, ano todo, com alunos | 0,1 s | 1,2 MB | 30 KB |

    - [x] **A API não comprimia as respostas.** Ligado na F2-03: gzip para JSON (`httpapi/compress.go`). Não verifiquei se o Render ou a Vercel também comprimem no caminho.
    - **Não medido no M0**, que é mais lento que o Mongo local. A escola inteira no ano é o caso a vigiar.
  - [x] Testes:
    - domínio: tabela de classificação com as fronteiras (50% e 70% exatos), ponderação, contagem de questões no grupo, ordem, peso zero e validação dos critérios;
    - serviço: escola, turma com alunos, período, aluno, filtro de habilidade, critérios da escola, acesso (aluno, coordenação com uma turma, outra escola) e avaliação compartilhada entre turmas;
    - critérios no ano letivo (Mongo e HTTP), rota HTTP e carga.
    - **Aceite:** `TestSingleWrongAnswerNeverFlags` mostra que uma resposta errada isolada nunca sinaliza, com qualquer peso e com os critérios mais frouxos que a validação aceita.
    - **Falsificação executada, cinco mutações, todas pegas:**
      - sem exigir evidência, o aceite falha;
      - sem o mínimo de avaliações, a tabela falha;
      - sem o recorte avaliação × turma, o teste da avaliação compartilhada falha (esse teste foi criado porque a mutação passou na primeira rodada);
      - ignorando os critérios da escola, o teste de critérios falha;
      - salvar o ano sem critérios e perder os ajustados faz o teste HTTP falhar.
- [x] **F2-03 · Telas de diagnóstico** · G
  - [x] **Página "Diagnóstico"** (`pages/DiagnosisPage.jsx`), no menu do professor, da coordenação e da direção, abaixo de Relatórios. Tem três visões, com filtros de período (padrão: ano todo) e disciplina.
    - **Escola** ("Minhas turmas" para o professor): contagem por situação e a tabela **Turmas com a mesma dificuldade**.
      - Cada habilidade sinalizada em alguma turma traz as turmas em dificuldade e em hipótese, com o acerto de cada uma.
      - A ordem é: mais turmas em dificuldade, depois mais em hipótese, depois o menor acerto.
      - Clicar na turma abre a visão Turma.
    - **Turma:** **Habilidades abaixo do critério**, com a situação da turma e os alunos em dificuldade e em hipótese em cada habilidade. Entra também a habilidade em que a turma vai bem e algum aluno não. Clicar no aluno abre a visão Aluno.
    - **Aluno:** **Histórico de cada habilidade**: o ano e cada bimestre. Um bimestre sozinho costuma ficar em "evidência insuficiente", e a tela diz isso.
    - **Evidências:** em todas as visões, o código da habilidade abre um modal com as avaliações e questões que deram o resultado (pontos, acerto e alunos), com link para a avaliação.
  - [x] Na aba **Desempenho** da turma, um atalho para o diagnóstico dela.
  - [x] **API:** o diagnóstico passou a trazer as opções de filtro, o nome do aluno e, com `student_id`, o histórico período a período (`history`).
  - [x] **Compressão:** gzip para respostas JSON de quem aceita (`httpapi/compress.go`). SSE, PDF e respostas vazias passam sem compressão.
  - [x] Testes:
    - `lib/diagnosis.test.js`: rótulos, turmas com a mesma dificuldade, alunos por habilidade, histórico e evidências;
    - serviço: histórico, nome do aluno e opções;
    - `compress_test.go`: JSON comprimido, `gzip;q=0` recusa, SSE com flush, PDF e 204 intactos.
  - [x] **Verificação no navegador (04/12/2026, banco local com 3 turmas, 18 alunos e 120 correções), 11 casos:** os números da tela batem com um oráculo Python independente, que lê as correções cruas.
    - **Corrigido no teste:** durante a carga de um recorte novo, a tela mostrava os números do anterior com o rótulo novo (a turma 7º A com os números da escola). Agora ela só desenha a resposta do recorte pedido.
    - **Corrigido no teste:** o plural de "As outras 1 habilidades" e o "·" que começava linha em células estreitas.
  - [ ] **Tela para a escola editar os critérios do diagnóstico.** A API já aceita (`PUT /v1/terms/{year}` com `diagnosis`); falta a seção em Configurações → Ano letivo.
- [x] **F2-04 · Lista de alunos em atenção por habilidade** · M
  - [x] **Serviço:** `analytics.Attention`, com o mesmo recorte de acesso do diagnóstico.
    - O carregador do diagnóstico foi extraído (`loadDiagnosis`) e é usado pelos dois.
    - Cada aluno é diagnosticado sozinho, com as regras da F2-02: uma resposta errada isolada nunca o coloca na lista.
    - Os grupos são por habilidade, atravessando as turmas, da habilidade com mais alunos em dificuldade para a com menos.
    - **Recorrência** (PRD §7.2, "dificuldades recorrentes"): quantas habilidades do aluno estão em dificuldade e em hipótese no recorte. O filtro de habilidade escolhe o grupo, mas não reduz a recorrência.
  - [x] **API:** `GET /v1/diagnosis/attention?period=&class_id=&subject=&skill=&status=difficulty`, documentada no OpenAPI. As evidências de um aluno vêm de `/v1/diagnosis?student_id=&skill=`.
  - [x] **Tela:** aba **Alunos em atenção** no Diagnóstico, com filtros de período, turma, disciplina e "Mostrar" (dificuldade e hipótese, ou só dificuldade).
    - **Resumo** ("12 de 30 alunos com correção estão em atenção").
    - **Dificuldades recorrentes:** os 10 primeiros, com "mostrar todos".
    - **Por habilidade:** grupos fechados que montam a tabela só ao abrir.
    - Cada aluno tem "Ver questões", com as respostas dele, e o nome abre o histórico.
  - [x] **Medição** (escola de 1.020 alunos, pior caso sintético com todos sinalizados):
    - escola inteira em 1,2 s;
    - 10,4 MB de JSON, ou 180 KB com gzip;
    - turma em 0,08 s.
    - A tela não monta todas as tabelas de uma vez.
  - [x] Testes:
    - serviço: grupos, ordem, recorrência, "só dificuldade", filtro de habilidade sem reduzir a recorrência, período, acesso;
    - HTTP: status inválido dá 422, aluno dá 403;
    - `diagnosis.test.js` e carga.
  - [x] **Verificação no navegador (04/12/2026), 8 casos:** a API e a tela batem com o oráculo Python independente.
    - **Corrigido no teste:** a 768 px, a tabela do grupo se espremia (a recorrência virava uma palavra por linha).
    - **Corrigido no teste:** a página rolava na horizontal porque o `.sr-only` do cabeçalho se ancorava no documento.
    - **Corrigido no teste:** faltava a seta indicando que o grupo abre.
  - [ ] **Não verificado:** os outros usos de `.sr-only` dentro de tabela com rolagem (por exemplo, o boletim da turma) podem ter o mesmo vazamento em tela estreita.
  - A observação pedagógica sobre o aluno (PRD §7.2) é a F2-05.
- [x] **F2-05 · Observação pedagógica sobre o aluno** · M
  - [x] **Entidade** `domain/observation`: texto de 1 a 2.000 caracteres, habilidade BNCC opcional, autor, turma e aluno.
    - Coleção `student_observations`.
  - [x] **Acesso** (`access.Observation`):
    - os professores da turma (qualquer disciplina) e a coordenação, com o recorte das turmas atribuídas, leem e escrevem;
    - só o autor edita ou apaga;
    - direção, administração e aluno recebem 403;
    - quem não tem vínculo com a turma recebe 404, para não saber que o aluno existe.
  - [x] **Todo acesso é auditado:**
    - ler, registrar, alterar e apagar entram no histórico da escola, mesmo sem campo alterado;
    - o alvo é o aluno, e a anonimização troca o nome pelo código;
    - **o texto nunca vai para o histórico.**
  - [x] **LGPD (F4-03):** as observações entram na exportação e são **apagadas** na anonimização e na exclusão, porque não fazem parte do registro escolar obrigatório. Ganharam categoria própria no registro de finalidade e base legal.
    - **Exceção deliberada:** a administração, que não vê o painel, recebe as observações na exportação, porque é ela quem atende o pedido do titular.
  - [x] **API:**
    - `GET` e `POST /v1/classes/{id}/students/{studentId}/observations` (com `Cache-Control: no-store`);
    - `PATCH` e `DELETE /v1/observations/{id}`;
    - documentadas no OpenAPI.
  - [x] **Tela:** painel **Observações pedagógicas** na visão Aluno do Diagnóstico, só para professor e coordenação.
    - Um aviso de privacidade orienta a não registrar dados de saúde, família ou religião sem necessidade pedagógica.
    - Tem contador de caracteres, habilidade opcional e editar e apagar só nas observações próprias.
  - [x] Testes:
    - domínio;
    - serviço com o gravador de histórico real (não um falso): professores da turma compartilham, outro professor não acessa, coordenação com recorte, papéis recusados, cada acesso no histórico sem o texto;
    - Mongo: ida e volta, e a parte LGPD na anonimização;
    - HTTP: ciclo completo e histórico.
    - **Falsificação executada, cinco mutações, todas pegas:** qualquer professor acessa; edição sem conferir o autor; leitura fora do histórico; texto no histórico; anonimização que não apaga as observações.
  - [x] **Verificação no navegador (04/12/2026), 7 casos.**
    - **Corrigido no teste:** depois de gravar, o painel recarregava a lista, e cada gravação virava também uma linha "leu" no histórico.
  - [ ] **Não verificado:** o volume do histórico em produção, porque cada abertura do painel grava uma linha. Se ficar barulhento, agrupar as leituras por pessoa, aluno e dia, sem perder o "quem leu".
- [x] **F2-06 · Atividade direcionada a alunos ou grupos** · M
  - [x] **Domínio:** avaliação e material ganham `StudentIDs`.
    - Lista vazia é a turma inteira, o comportamento de antes, sem migração.
    - `VisibleTo(aluno)` é a regra única.
    - Aluno escolhido sem turma é recusado (`requires_class`).
  - [x] **Quem fica de fora não vê nem age:**
    - lista e detalhe do aluno (404 pelo link direto);
    - início do aluno (o que tenho para hoje, avaliações recentes, materiais);
    - envio do aluno (404);
    - lançamento de nota pelo professor (422 `not_targeted`);
    - importação de digitalização;
    - boletim: a atividade some da linha de quem não recebeu, e a média dele não muda, porque o boletim já ignorava a falta de envio (BL-04).
  - [x] **Validação:** todo aluno escolhido precisa estar matriculado numa das turmas da atividade (422 `not_enrolled`). Trocar a turma sem trocar os alunos também é recusado.
  - [x] **Privacidade:** a resposta ao aluno não traz a lista de alunos.
  - [x] **Nota:** mudar a lista de alunos conta como mudança de nota para a trava de bimestre fechado (`touchesGrade`).
  - [x] **Tela:** campo **Quem recebe** ("Toda a turma" ou "Só alguns alunos", com checklist e contador) nos editores de avaliação e de material.
    - As listas da professora mostram "para N alunos".
    - Desmarcar a turma tira os alunos dela.
    - A importação de digitalização só oferece quem recebeu.
  - [x] Testes:
    - domínio;
    - serviço ponta a ponta em memória (`app/targeting`): avaliação, material, matrícula, boletim;
    - Mongo: ida e volta;
    - frontend: `lib/targeting`.
    - **Falsificação executada, oito mutações, todas pegas:** lista do aluno, envio do aluno, lançamento do professor, material, boletim, início do aluno, conferência de matrícula, lista vazando na resposta ao aluno.
  - [x] **Verificação no navegador (04/12/2026), 6 casos, todos PASS:** professora, dois alunos (um na lista, outro fora) e 768 px.
  - [ ] **Fora do escopo, registrado:**
    - As rotas de avaliação e material não estão no OpenAPI (pendência da F0-09). O campo `student_ids` também não está.
    - O indicador "sem nota" de analytics (`WithoutGrade`) não foi alterado. Conferir se conta como pendente quem não recebeu a atividade.
  - [ ] **Achado no teste, que já existia antes da F2-06:**
    - **Aluno anonimizado (F4-03) no seletor:** resolvido em 04/12/2026 (decisão: "esconde"). Ver a nota da F4-03.
  - [x] **Disciplina juntada nas telas de criação (corrigido logo depois da F2-06).** A API de turmas devolvia `subject` como o rótulo juntado ("Ciências, Matemática"), e a professora de Ciências via essa string como disciplina única no editor de material.
    - **Afetava:** toda turma com mais de um professor (desde a F1-02), nestas telas:
      - editor de material;
      - assistente de plano;
      - editor de plano (turmas do plano, aulas, sequência);
      - gerar prova ou questões com IA.
    - **Correção:**
      - a turma ganha `my_subjects`: as disciplinas do professor nela; para coordenação e direção, todas;
      - as telas usam `bySubject`, uma linha por disciplina;
      - o rótulo juntado continua na tela de Turmas.
    - **Testes:** HTTP (Beto, Ana e administração) e `lib/classSubjects`, com falsificação nos dois.
    - **Navegador:** a Ana vê só Ciências, e o Beto só Matemática, no material e no gerar prova.
    - [ ] **Não verificado:** materiais e planos já gravados com a disciplina juntada. Contar em produção antes de decidir se corrige os dados.
- [x] **F2-07 · Recuperação gerada a partir do diagnóstico** · M · depende de F2-02 e F2-06
  - [x] **Origem: a foto do diagnóstico, em vez de `DiagnosisID`.** O diagnóstico não é gravado: é recalculado a cada leitura (F2-02), então não havia ID para guardar.
    - A atividade guarda `assessment.Recovery`: turma, disciplina, período, habilidades, a situação de cada aluno (situação, confiança, acerto, questões e avaliações), os critérios da escola e a data.
    - É o "resultado original" que a F2-09 vai comparar, e não muda se notas forem corrigidas ou os critérios mudarem depois.
  - [x] **Serviço** `app/recovery`:
    - recalcula a lista de atenção no servidor, com o acesso de quem pede;
    - aceita só alunos em dificuldade ou hipótese nas habilidades pedidas (de 1 a 3);
    - gera por `Assessments.Generate` (de 1 a 20 questões, começando em fácil e média).
  - [x] **A atividade nasce:**
    - como rascunho;
    - do tipo `atividade`;
    - direcionada aos alunos (F2-06);
    - **fora da média**: a escolha de contar nota fica com o professor.
  - [x] **Privacidade:** o aluno não recebe `recovery`, que traz a situação dos colegas.
  - [x] **Custo:** funcionalidade de IA própria, `recuperacao` (3 créditos, como a prova), para a F2-10 medir à parte. Recusa por dado inválido não chama a IA e estorna o crédito.
  - [x] **API:** `POST /v1/diagnosis/recovery`, com a mesma porta das rotas de IA (papel, cota, idempotência), documentada no OpenAPI.
  - [x] **Tela:**
    - na aba **Alunos em atenção**, com uma turma escolhida, cada habilidade aberta mostra **Gerar recuperação para N alunos**; sem turma, pede a turma;
    - no diálogo, o professor escolhe os alunos (vêm todos marcados), a quantidade, o nível e, se der mais de uma disciplina na turma, a disciplina;
    - o editor da atividade mostra um card de origem com o diagnóstico que a gerou.
  - [x] **Corrigido junto (já existia):** o texto de ajuda de **Nota** seguia o tipo, não a caixa. Com "Conta para a média" desmarcado, ele dizia "A nota entra na média do aluno.".
  - [x] Testes:
    - serviço com memrepo, diagnóstico real e IA falsa: geração, escolha de alunos, foto, privacidade, 10 recusas sem chamar a IA;
    - Mongo: a foto ida e volta, inclusive depois de editar;
    - HTTP: papéis e 422;
    - frontend: `lib/recovery`, `gradeHint` e idempotência da rota.
    - **Falsificação executada, sete mutações, todas pegas:**
      - aluno fora da lista aceito;
      - habilidade sem sinalizado aceita;
      - conta para a média;
      - tipo prova;
      - sem direcionamento;
      - foto vazando para o aluno;
      - foto não gravada.
  - [x] **Verificação no navegador (04/12/2026), 6 casos, todos PASS no fim.** A IA estava mockada localmente, com uma chamada registrada e conferida.
    - **Corrigido no teste:**
      - o seletor de nível cortava o texto a 1440 px;
      - o aviso do card de origem não seguia o estado da atividade.
  - [x] **Aluno anonimizado:** resolvido em 04/12/2026; ele sai da lista de atenção e, com ela, da recuperação. Ver a nota da F4-03.
  - [ ] **Não verificado:** a qualidade das questões da IA real para recuperação (o prompt pede retomar o conceito desde a base). Precisa de uma rodada com a IA real, autorizada.
- [x] **F2-08 · Entidade Intervenção** · M
  - [x] **Domínio** `domain/intervention`: turma, disciplina, habilidades (1 a 3), alunos, foto do diagnóstico de origem, atividades, anotações, responsável, quem registrou e a situação.
    - As situações são em andamento, concluída e cancelada. Concluir e cancelar só a partir de "em andamento"; reabrir volta.
    - A foto nunca muda. Concluir e cancelar não apagam nada.
  - [x] **A foto do diagnóstico** passou a ser `diagnosis.Snapshot`; a `assessment.Recovery` da F2-07 virou apelido dela, sem mudar o JSON nem o banco.
    - O servidor recalcula o diagnóstico com o acesso de quem pede (`interventions.Baseline`).
    - Só entram alunos em dificuldade ou hipótese.
  - [x] **Acesso:**
    - o professor registra nas turmas dele e conduz as de que é responsável ou que registrou; os outros professores da turma acompanham;
    - a coordenação acompanha e conduz no recorte, e escolhe o professor responsável;
    - a direção acompanha;
    - administração e aluno não entram;
    - quem não vê a turma recebe 404.
  - [x] **Atividades:**
    - **pela recuperação (F2-07):** a recuperação gerada pelo diagnóstico abre uma intervenção nova com a atividade, ou entra numa intervenção em andamento, só com os alunos e as habilidades dela;
    - **ligando uma avaliação:** a avaliação precisa ser da turma, do próprio professor e ter questão de alguma habilidade da intervenção, e não pode estar em outra intervenção;
    - **o que a avaliação guarda:** o `intervention_id`, e o aluno não o recebe;
    - **depois de concluída ou cancelada,** a lista de atividades não muda.
  - [x] **Histórico da escola:** registrar, alterar, mudar a situação e mudar as atividades, sem o texto das anotações.
  - [x] **LGPD (F4-03):**
    - a intervenção entra na pegada do aluno e no catálogo ("Intervenções pedagógicas", mantida sob o código);
    - a exportação leva só a parte do aluno, sem as anotações do grupo;
    - participar de uma intervenção conta como registro escolar: o aluno é anonimizado, não excluído.
  - [x] **API:**
    - `GET` e `POST /v1/interventions`, `GET` e `PATCH /v1/interventions/{id}`;
    - `POST /v1/interventions/{id}/activities` e `DELETE /v1/interventions/{id}/activities/{assessmentId}`;
    - `intervention_id` em `/v1/diagnosis/recovery`;
    - tudo documentado no OpenAPI.
  - [x] **Telas:**
    - menu **Intervenções** (professor, coordenação, direção), com lista e filtros de situação e turma;
    - página da intervenção: diagnóstico de origem, atividades com o andamento ("2 de 3 enviaram"), gerar recuperação, ligar avaliação, anotações, concluir, cancelar e reabrir;
    - no Diagnóstico, cada habilidade ganha **Registrar intervenção**, o aviso "Em intervenção" e, na recuperação, a escolha de entrar numa intervenção em andamento;
    - o editor da avaliação mostra o link da intervenção.
  - [x] Testes:
    - domínio;
    - serviço com diagnóstico real em memória: registro, quem vê e quem conduz por papel e recorte, responsável, atividades, histórico sem as anotações;
    - recuperação dentro da intervenção;
    - Mongo: ida e volta, filtros, outra escola, pegada LGPD;
    - exportação LGPD;
    - HTTP;
    - frontend: `lib/interventions`.
    - **Falsificação executada, 16 mutações, todas pegas.** Uma sobreviveu na primeira rodada ("intervenção não conta como histórico") e ganhou teste próprio.
  - [x] **Verificação no navegador (04/12/2026), 6 casos mais a reexecução, todos PASS no fim.** A IA estava mockada, com 2 chamadas.
    - **Corrigido no teste:**
      - o pedido à IA dentro da intervenção ia sem a descrição da habilidade;
      - o histórico mostrava o ID da atividade gerada;
      - dava para desligar atividade de intervenção concluída;
      - a lista de atividades estava desalinhada e repetia o "Rascunho".
  - [ ] **Para a F2-09:** a reavaliação compara a foto (`baseline`) com o diagnóstico depois das atividades da intervenção.
  - [ ] **Para a F4-01:** o alerta "intervenção concluída" pode sair do histórico (`intervencao.situacao`).
  - [x] **Aluno anonimizado:** resolvido em 04/12/2026; some dos candidatos, dos alunos e da foto exibida. Ver a nota da F4-03.
- [x] **F2-09 · Reavaliação e comparação antes/depois** · G · depende de F2-08
  - [x] **Antes:** a foto de origem da intervenção (F2-08), que não muda.
  - [x] **Depois:** as notas por habilidade das **atividades da intervenção** (a reavaliação é a atividade ligada), dos alunos e das habilidades dela, **corrigidas depois da abertura**. A prova que já estava no diagnóstico de origem, se ligada, não conta duas vezes: a tela avisa "Corrigida antes da intervenção: fica fora do depois".
  - [x] **Régua:** os critérios da foto de origem, não os atuais da escola.
  - [x] **Resultado por aluno e habilidade** (`diagnosis.Compare`):

    | Resultado | Quando |
    |---|---|
    | Atingiu o critério | evidência suficiente e situação adequada |
    | Melhorou, ainda em atenção | evidência suficiente e situação melhor |
    | Sem mudança | evidência suficiente e a mesma situação |
    | Piorou | evidência suficiente e situação pior |
    | **Melhora isolada (ainda não conta)** | acerto adequado sem a evidência mínima (regra do PRD) |
    | Pouca evidência depois | sem a evidência mínima e sem acerto adequado |
    | Sem resultado depois | nenhuma nota depois |

    Cada linha diz o que falta para contar ("Falta 1 avaliação para contar"). A regra vale nos dois sentidos: uma queda com uma atividade só também não vira "Piorou".
  - [x] **Turma por habilidade:** "N de M atingiram o critério" e as médias antes e depois **dos mesmos alunos** (os com evidência depois), com o acerto exato (a foto guarda `points` e `max`).
  - [x] **Preservado:** concluir congela o "depois" na intervenção (`final`); notas corrigidas mais tarde não mudam o registro. Reabrir descongela. A lista mostra "Resultado: N de M atingiram o critério".
  - [x] **Aluno anonimizado** (decisão de 04/12/2026) não aparece na comparação.
  - [x] **API e telas:**
    - o detalhe da intervenção traz `comparison`, `frozen` e `compared_at`, e cada atividade traz `evidence_after` e `evidence_before`;
    - tudo documentado no OpenAPI;
    - a página da intervenção ganha o card **Antes e depois**.
  - [x] Testes:
    - domínio: todos os resultados, a régua da foto e a média exata;
    - serviço de ponta a ponta com relógio: prova de origem fora, melhora isolada, atingiu, congelar, nota mudada depois, reabrir;
    - Mongo (foto congelada) e HTTP;
    - frontend: `lib/interventions`.
    - **Falsificação, 11 mutações:** 10 pegas. Uma é equivalente: o filtro de habilidade em `after` é uma terceira defesa, depois do filtro da leitura das notas e do da comparação.
  - [x] **Verificação no navegador (04/12/2026), 6 casos, todos PASS no fim**, com respostas dos alunos pela tela e notas pela API de correção.
    - **Corrigido no teste:**
      - a média arredondada duas vezes (83,4% em vez de 83,3%);
      - o Resultado escondido a 768 px.
  - [ ] **Limite conhecido:** a janela usa o momento da correção. Uma prova antiga recorrigida depois da abertura entra no "depois". Corrigir exigiria a data do envio no fato de habilidade.
  - [ ] **Para a F4-01:** os alertas "intervenção concluída" e "evolução após recuperação" podem sair da conclusão (`intervencao.situacao`) e do resultado congelado.
- [x] **F2-10 · Indicadores de qualidade da IA** · M
  - [x] **Medição** (`domain/aiquality`):
    - todo conteúdo criado com origem IA (avaliação, recuperação, material) nasce com um acompanhamento: a impressão de cada questão (ou slide; o texto, se não houver slides);
    - na **primeira** publicação, conta as unidades mudadas, acrescentadas ou tiradas;
    - mudar a ordem não conta;
    - republicar não reescreve o registro;
    - o texto não é guardado, só as impressões.
  - [x] **Indicadores, por funcionalidade e no total**, do conteúdo gerado no período (7, 30 ou 90 dias):

    | Indicador | O que mede |
    |---|---|
    | Aprovação | publicadas / geradas, com as pendentes e as da lixeira |
    | Edição antes de publicar | publicadas com mudança / publicadas com registro, e a parte do conteúdo mudada sobre o maior entre o gerado e o publicado |
    | Uso efetivo | avaliações publicadas com envio de aluno / avaliações geradas |
    | Falha e custo médio por chamada | do registro de chamadas (BO-15) |

  - [x] **Onde:** **Backoffice → Qualidade da IA** (`GET /v1/backoffice/ai-quality?days=`, só operador). São indicadores de produto, de todas as escolas.
  - [x] Testes:
    - domínio (diferença sem ordem, publicar uma vez só);
    - avaliação de ponta a ponta: salvar sem mudar, com ida e volta em JSON, não conta como edição;
    - cálculo com todos os casos (lixeira, rascunho com envio, sem registro, material de slides, recuperação);
    - Mongo (ida e volta e leitura de todas as escolas);
    - HTTP (operador, escola, sem token, período inválido);
    - frontend (rótulos).
    - **Falsificação, 13 mutações, todas pegas na rodada final.** Duas sobreviveram à primeira rodada e mostraram falhas: o rascunho com envio não estava testado, e a parte mudada passava de 100%.
  - [x] **Verificação no navegador (04/12/2026), 5 casos, todos PASS no fim**, com o painel conferido contra um oráculo calculado do Mongo bruto.
    - O caso crítico foi pela tela do editor: salvar sem mudar não virou "editada", e reescrever 1 de 3 questões contou 1.
    - **Corrigido no teste:** a tabela quebrava os valores a 768 px, e a linha vazia mostrava ruído.
  - [ ] **Fora do escopo, registrado:**
    - planos de aula e banco de questões não têm "publicar";
    - a taxa de erro apontada pelos professores precisa de um botão "reportar problema";
    - o tempo médio de geração precisa medir a duração da chamada no adaptador de IA.

    São os três indicadores do PRD §11 que faltam.
  - [ ] **Limite conhecido:** o conteúdo gerado antes da F2-10 não tem registro de edição; o painel mostra quantas são ("sem registro").

**Fim da Fase 2:** professores e coordenação piloto validam que o diagnóstico faz sentido pedagogicamente (§15).

---

## Fase 3: Personalização institucional (P1)

- [ ] **F3-01 · Fila de jobs assíncronos** · M
  - **Problema:** hoje toda chamada de IA roda dentro da requisição HTTP.
  - **Solução:** uma fila persistida no Mongo, com worker, nova tentativa e status consultável.
  - **Pré-requisito** de F3-03 e útil para a geração pesada.
- [ ] **F3-02 · Biblioteca de documentos da escola** · G · depende de F0-01
  - Upload, categorias, vínculo com disciplina e etapa, controle de acesso, versão ao substituir e busca por nome e categoria.
  - Não confundir com a "biblioteca" atual, que é busca de conteúdos: **renomear uma das duas**.
- [ ] **F3-03 · Processamento de documentos** · G · depende de F3-01
  - Extração de texto, divisão em trechos e embeddings, com status processado ou falhou.
- [ ] **F3-04 · IA com documentos da escola (RAG)** · G · depende de D4 e F3-03
  - **Busca vetorial:** restrita à escola e ao que o usuário pode ver.
  - **Citações:** a resposta mostra as referências usadas e separa o que veio dos documentos do que foi gerado.
  - **Sem informação:** quando os documentos não bastam, a resposta diz isso.
  - **Aceite:** um teste de falsificação confirma que um documento da escola A nunca aparece numa resposta para a escola B.
- [ ] **F3-05 · Compartilhamento e modelos para todo conteúdo** · G
  - Extrair o compartilhamento e a duplicação dos planos (`domain/lessonplan/plan.go:426-500`) para um módulo genérico.
  - Aplicar a materiais, avaliações e questões, com conteúdo público para a escola ou privado, e "salvar como modelo".
- [ ] **F3-06 · Configurações institucionais da IA** · M
  - Etapas, disciplinas, diretrizes, critérios de dificuldade, padrão de linguagem e regras de uso.
  - Injetadas nos prompts, com histórico de alteração (F0-06).

---

## Fase 4: Comunicação e integrações (P2)

- [ ] **F4-01 · Notificações persistidas e por e-mail** · G
  - Notificações gravadas, com motivo e data e sem repetição.
  - Novos alertas: dificuldade recorrente, intervenção concluída e turma abaixo do critério.
  - Envio por e-mail e preferências por tipo de notificação.
- [ ] **F4-02 · Portal dos responsáveis** · G · depende de F0-05 e F4-03
  - Papel `responsável` com vínculo ao aluno, que a escola pode revogar.
  - A escola escolhe o que fica visível.
  - **Exige** uma revisão da LGPD sobre dados de menores antes de começar.
- [x] **F4-03 · Direitos do titular (LGPD)** · M · **antecipada para a Onda 5**
  - **Decisões (2026-12-04), tomadas pelo produto:**
    - **Quem executa:** a administração da escola, pela tela. A escola é a controladora dos dados, e a Didax, a operadora.
    - **Aluno com histórico** (correção, chamada, fluência ou boletim) é **anonimizado**, não excluído. A escola provavelmente precisa guardar o registro da vida escolar (LGPD art. 16, I), e apagar notas mudaria médias e boletins fechados.
    - **Aluno sem histórico** (cadastro por engano) pode ser **excluído** por inteiro.
    - **Não verificado:** se a cópia das notas no Didax tem a obrigação de guarda. O Didax provavelmente não é o sistema oficial de escrituração da escola. Se a revisão jurídica concluir que não tem, basta liberar a exclusão total para quem tem histórico.
  - [x] **Registro de finalidade e base legal** (`domain/privacy.Catalog`), com 8 categorias. Cada uma tem dados, finalidade, base legal, retenção e o destino na anonimização (apagado ou mantido sob o código).
    - [ ] **Rascunho técnico:** as bases legais precisam da revisão do jurídico ou do encarregado (DPO) da escola. A tela e a API marcam `legal_review_pending`.
  - [x] **Exportação** (art. 18, II e V): arquivo JSON com identificação, conta (sem senha), correções com respostas e notas por questão, frequência, leituras, boletins e o catálogo. Digitalizações e áudios são só listados.
  - [x] **Anonimização:** o nome vira um código estável ("Aluno removido 7F3A") em turmas, correções, fluência, boletins e histórico.
    - Apaga e-mail, conta, sessões, convites, foto, preferências, respostas, devolutivas, comentários por questão, transcrições, digitalizações e áudios.
    - Mantém notas, pontos e habilidades por questão, frequência e boletins, então o diagnóstico e as médias não mudam.
    - É idempotente.
  - [x] **Exclusão:** tira o aluno das turmas e apaga a conta. Com histórico, devolve 409 e sugere a anonimização.
  - [x] **Segurança:**
    - só a administração (`access.Privacy`);
    - a confirmação exige digitar o nome do aluno, sem diferenciar maiúsculas nem acentos;
    - as três operações entram no histórico da escola, e o rótulo da anonimização e da exclusão é o código, nunca o nome.
  - [x] **API:**
    - `GET /v1/privacy/catalog`;
    - `GET /v1/privacy/students/{id}/export`;
    - `POST /v1/privacy/students/{id}/anonymize`;
    - `POST /v1/privacy/students/{id}/delete`;
    - documentadas no OpenAPI.
  - [x] **Tela:** **Configurações → Dados de alunos**, só para a administração. Escolhe-se a turma e o aluno, e há exportar, anonimizar (com o plano do que apaga e do que fica) e excluir cadastro, além do catálogo.
  - [x] Testes:
    - domínio: código, confirmação, catálogo completo;
    - Mongo: a pegada do aluno, a anonimização sem deixar o nome em nenhuma das 6 coleções varridas, a outra aluna intacta, a idempotência, a exclusão sem histórico, e o serviço de ponta a ponta exportando depois de anonimizar;
    - serviço: só a administração, confirmação, 409 com histórico, arquivos, rótulo do histórico;
    - histórico: a exportação é registrada;
    - HTTP: os outros papéis recebem 403.
    - **Falsificação executada:** cinco mutações, todas pegas (rótulo do histórico, devolutiva, trava do histórico na exclusão, nome no rótulo da anonimização, exportação fora do histórico).
  - [x] **Verificação no navegador (04/12/2026), 8 casos.**
    - **Corrigido no teste:** a exportação não entrava no histórico, embora a tela dissesse que sim, porque o gravador descarta entradas sem campo alterado.
    - **Corrigido no teste:** a base legal do catálogo não quebrava linha (tabela com mais de 2.000 px).
    - **Corrigido no teste:** o `position: relative` do `.sr-only` foi para a regra comum das tabelas de relatório.
  - [ ] **Fora do escopo:**
    - a exclusão da escola inteira no fim do contrato (operador devolve ou elimina);
    - a entrega dos arquivos de digitalização e áudio no pedido de acesso;
    - o pedido feito pelo próprio aluno ou responsável. Hoje a família pede à escola, e a administração executa. O portal dos responsáveis é a F4-02.
  - [x] **Anonimizado fora das listas de ação (decisão de 04/12/2026, "esconde").** O aluno anonimizado continua na turma e no registro escolar: notas, médias da turma, diagnóstico da turma, histórico e a foto gravada das intervenções. Ele sai do que pede ação:
    - lista de alunos em atenção (e, por ela, recuperação e intervenção);
    - seletor "Quem recebe" e o contador;
    - alunos e foto exibidos na intervenção;
    - comparação antes/depois (F2-09).
    - **Como:** `classroom.Student.Anonymized()` (pelo código "Aluno removido"); a turma devolve `anonymized`.
    - **Por que o servidor não recusa** direcionar atividade a ele: uma atividade antiga já direcionada a quem depois foi anonimizado ficaria impossível de editar.
    - **Testes:** atenção, intervenção e HTTP, com falsificação nos três; `lib/targeting`; 2 casos no navegador.
- [x] **F4-04 · Comparativos temporais** · M · depende de F1-08
  - Comparar bimestres, semestres e anos.
  - Sinalizar quando os períodos comparados têm quantidades diferentes de avaliações.
  - **Decisões (2026-12-05):**
    - **Sem semestre.** O ano letivo tem de 1 a 6 períodos configuráveis, e com trimestres não há semestre que faça sentido. Compara-se período com período, ou ano com ano.
    - **Entre anos, a comparação é por escola, série e disciplina.** Depois da virada (F1-18) as turmas são outras. Linha e filtro de turma valem só no mesmo ano; entre anos, o filtro de turma é ignorado, com aviso na nota.
  - **Como ficou:**
    - **Relatório "Comparativo"** em Relatórios (`GET /v1/analytics/reports/comparativo?period=A&compare=B`). São dois recortes do serviço único de indicadores, com os mesmos filtros.
    - **Período B padrão:** o período anterior (o 1º do ano compara com o último do ano anterior), ou o ano anterior.
    - **Validação:** a API recusa misturar período com ano e A igual a B.
    - **Linhas:** escola, série, disciplina e, no mesmo ano, turma. Cada uma traz a média, os alunos em atenção e as avaliações dos dois lados, mais a diferença (o mais novo menos o mais antigo). Linha sem avaliação nos dois lados sai.
    - **Aviso:** a linha com quantidades diferentes de avaliações fica em destaque nas colunas de avaliações, e a nota abre com o aviso. A nota também avisa quando o corte de "em atenção" mudou entre os anos.
    - **PDF:** sai da mesma tabela. A tabela do PDF passou a quebrar o cabeçalho em até 3 linhas (`pdfdoc`), para o período não sumir do rótulo.
    - **Tela:** filtro "Comparar com"; turma desabilitada entre anos; cabeçalhos que quebram linha; cartões até 900 px.
  - **Testes:**
    - comparativo por período, por ano e com recusas;
    - turma entre anos ignorada;
    - linhas vazias;
    - cabeçalhos do PDF inteiros;
    - HTTP (`?compare=`, 422 e PDF);
    - `TestReportPDFMatchesScreen`, que agora inclui o comparativo;
    - funções da tela.
  - **Falsificação:** 11 mutações, todas pegas pelos testes.
  - **Verificação no navegador (MCP):** 5 casos aprovados. Corrigido durante o teste:
    - a tabela estourava a 1440 px;
    - aparecia uma linha vazia;
    - a turma ficava habilitada entre anos, porque `same_year` falso é omitido no JSON;
    - o PDF cortava o cabeçalho;
    - a 768 px, as avaliações ficavam escondidas.
- [ ] **F4-05 · Inteligência de gestão** · G · depende de F2-02 e F4-04
  - Tendências, habilidades críticas da escola, alertas de risco e relatório executivo.
  - Toda recomendação mostra a evidência que a sustenta.
- [ ] **F4-06 · API pública e integrações** · G
  - **Só depois** de levantar a demanda das escolas clientes (PRD §9.4).
  - Chaves de API, webhooks e importação idempotente.

---

## Ordem de implementação

A sequência completa, com as dependências, está em [ordem-implementacao.md](ordem-implementacao.md).

**Alerta de prazo:** a Fase 0 não está no PRD e consome parte dos 60 dias da Fase 1. Com 1 dev, a Fase 1 completa fica mais perto de 90 dias. Esta estimativa é um palpite e precisa ser revista quando a equipe e as escolas piloto estiverem definidas.
