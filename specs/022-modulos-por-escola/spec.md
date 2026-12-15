# SPEC-022 — MVP comercial: módulos por escola, piloto e rede

- **Contexto:** a estratégia comercial de dez/2026 vende o Didax como um núcleo (**Didax
  Essencial**) mais módulos pagos, primeiro para 1 a 3 escolas-piloto e depois para
  prefeituras. A maior parte do MVP já existe; esta SPEC transforma em requisitos o que falta,
  segundo a proposta técnica (`proposta-tecnica-mvp-2026-12.md`, nesta pasta) e o documento de
  módulos para a diretoria (`prd/modulos-produto.md`), ambos de 08/12/2026.
- **Escopo:** Entrega A (piloto em escola): infraestrutura de produção, aula dada na
  cobertura, importação de questões, questão pública, aviso de reuso, módulos por escola e
  limite de professores. Entrega B (prefeitura): rede municipal, matriz SAEB, conteúdo curado
  e avaliação da rede (condicional).
- **Fora do escopo:** a migração de MongoDB para Postgres (SPEC própria, ainda não escrita;
  aqui só se exige que os campos novos entrem no esquema); preço e cobrança; aviso automático
  para a família (e-mail, push, WhatsApp, SMS); catraca, biometria e alerta ao Conselho
  Tutelar; transcrição real da fluência; importação de DOCX/PDF por IA e questões com imagem
  (ver IQ, extensões).
- **Status:** Proposta (08/12/2026). Nada implementado.

## 1. Princípios

1. **Desligar não apaga.** Módulo desligado, questão despublicada, professor acima do limite:
   nada é apagado. Religar devolve tudo como estava.
2. **O backend é a garantia, o front só esconde.** Toda regra de acesso (módulo, rede, questão
   pública) vale no servidor, inclusive por link direto, API e rota pública.
3. **Cliente existente não perde nada.** Escola que existe no dia de cada entrega continua
   vendo e fazendo tudo o que fazia. Mudança de regra (cobertura, módulos) vale do corte em
   diante.
4. **O isolamento entre escolas continua.** Só dois caminhos leem além da escola: a questão
   pública (só o que foi publicado, sem dado do autor) e a rede (só leitura, só as escolas da
   própria rede). Cada um tem consulta própria e teste de vazamento.
5. **Toda rota tem dono.** Cada rota registrada pertence ao núcleo ou a um módulo, de forma
   explícita; um teste derruba o build se faltar (padrão do `mustWeight`, SPEC-018).
6. **LGPD acima de módulo e de rede.** `/v1/privacy/*` exporta e apaga os dados de todos os
   módulos; gestor de rede não exporta nem apaga dado de aluno.

## 2. Mapa da proposta

| Proposta | Seção | IDs | Estimativa da proposta | Estimativa revista (08/12) |
|---|---|---|---|---|
| A1 · Infraestrutura | 3 | IN | 1–2 dias | 1–2 dias **sem** a migração para Postgres, que é estimada à parte em 15–25 dias |
| A2 · Aula dada | 4 | AD | 3–5 dias | **1–2 dias**: o registro já existe (`PlanLessons.jsx:209`, `domain/calevent/record.go:19-21`); falta a cobertura usá-lo |
| A3 · Importação de questões | 5 | IQ | 5–8 dias | igual |
| A4 · Questão privada ou pública | 6 | QV | 5–8 dias | igual |
| A5 · Aviso de reuso | 7 | QR | 1–2 dias | igual; a prova já guarda a origem da questão (`domain/assessment/assessment.go:45`) |
| A6 · Módulos e faixas | 8 | MD, LP | 3–5 dias | **6–8 dias** com o catálogo revisto (seção 8) e o limite de professores |
| B1 · Rede municipal | 9 | RD | 12–20 dias | igual |
| B2 · Matriz SAEB | 10 | SA | 4–6 dias | igual (nada de SAEB no código hoje) |
| B3 · Conteúdo curado | 11 | CC | 1–2 dias (+2–3 com licença por rede) | igual |
| B5 · Avaliação da rede | 12 | AR | 0–8 dias | igual, só se D1 = sim |

## 3. Infraestrutura de produção (A1)

| ID | Requisito |
|---|---|
| **IN-01** | API num plano pago do Render, sem hibernação. Critério: primeira requisição depois de 1 h parada responde em menos de 2 s. |
| **IN-02** | Banco com **recuperação para um ponto no tempo** (PITR) de pelo menos 3 dias. Enquanto a migração para Postgres não sai, o Atlas atual precisa de backup equivalente: escola pagante não entra no M0 sem backup. |
| **IN-03** | **Teste de restauração documentado** em `docs/` ou no cofre: restaurar para um ponto no tempo num banco separado, conferir contagens de escolas, usuários, planos e provas, e registrar data, duração e quem fez. Repetir a cada trimestre. |
| **IN-04** | Em produção (`APP_ENV=production`), a API **não sobe** sem as variáveis `R2_*`: sem elas, scans e áudios gravam no disco efêmero e somem no deploy. Hoje esse comportamento não foi verificado. |
| **IN-05** | Monitor externo em `GET /v1/healthz` a cada 1 min, com alerta para o Ton depois de 2 falhas seguidas. |
| **IN-06** | Hospedagem do front com uso comercial permitido: Vercel Pro **ou** site estático no Render. A segunda opção exige substituir o rewrite de `frontend/vercel.json` (o quiz ao vivo usa SSE por esse caminho, SPEC-020). Decisão em aberto (pergunta 4). |
| **IN-07** | Os campos novos desta SPEC (módulos, limite de professores, visibilidade, rede, SAEB) entram no esquema Postgres da migração, com a distinção entre ausente e vazio onde ela importa (MD-02). |

## 4. Aula dada na cobertura (A2)

O professor já registra como foi cada aula agendada (`PUT /v1/lesson-plans/{id}/lessons/{lessonId}/record`;
`completa`, `parcial` ou `nao_dada`, com o que ficou para depois e observação). A cobertura do
planejamento ignora esse registro: conta como dada toda aula cuja data passou
(`app/reports/coverage.go:229-242`).

| ID | Requisito |
|---|---|
| **AD-01** | **Data de corte** (`COVERAGE_RECORD_SINCE`, por padrão a data do deploy): aulas antes dela seguem a regra atual, para o histórico não mudar. |
| **AD-02** | Depois do corte, conta como **dada** a aula com registro `completa` ou `parcial`. `nao_dada` não conta. |
| **AD-03** | Aula depois do corte, com data vencida e sem registro, fica **pendente**: não conta como dada e aparece separada nos painéis ("12 dadas · 3 pendentes · 1 não dada"). |
| **AD-04** | **Remarcar:** no registro `nao_dada`, o professor pode escolher uma nova data. Isso agenda uma aula nova do mesmo plano e liga as duas (`rescheduled_to`). A aula original continua `nao_dada`. |
| **AD-05** | **Lembrete** na home do professor: aulas pendentes dos últimos 14 dias, com ação de registrar direto. A coordenação vê o número de pendentes por professor no painel de gestão. |

## 5. Importação de questões por planilha (A3)

| ID | Requisito |
|---|---|
| **IQ-01** | **Modelo** XLSX e CSV para baixar, com uma aba de instruções. Colunas: enunciado, tipo (`objetiva`, `verdadeiro_falso`, `discursiva`), alternativas A–E, gabarito, dificuldade, disciplina, ano/série, códigos BNCC (separados por `;`), descritor SAEB (opcional, depois do B2), tags, visibilidade (`privada`/`publica`, depois do A4). |
| **IQ-02** | **Pré-visualização** sem gravar nada: cada linha mostra válida ou o erro, com linha e coluna ("linha 14: gabarito E, mas só há 4 alternativas"). Código BNCC que não existe no catálogo é erro. Até 1.000 linhas por arquivo, 5 MB. |
| **IQ-03** | **Gravar** só as linhas válidas, numa operação idempotente por arquivo (reenviar o mesmo arquivo não duplica). Relatório final: gravadas, com erro e duplicadas. |
| **IQ-04** | **Duplicada** = mesmo enunciado normalizado (sem caixa, acento e espaços repetidos) e mesmas alternativas, no banco do mesmo professor. Ela é pulada e listada no relatório. |
| **IQ-05** | Dono da questão importada = quem importou. O backoffice também importa para o conteúdo curado (CC-01). |
| **IQ-06** | Sem IA: importar não consome créditos. |
| **IQ-07** | **Insumo:** a validação do modelo usa um lote real de 50 a 100 questões do parceiro antes de fechar as colunas. |

Extensões fora desta estimativa: DOCX/PDF de editora com extração por IA (+5–8 dias, com
custo de IA por página) e questões com imagem (+2–3 dias).

## 6. Questão privada ou pública (A4)

Hoje toda questão pertence ao professor que a criou e só ele e a gestão da escola a veem
(`app/questions/service.go:88-97`); as consultas filtram sempre pela escola.

| ID | Requisito |
|---|---|
| **QV-01** | Campo `visibility` ∈ {`private`, `public`} na questão, padrão `private`, na criação, na edição e na importação. Questão existente = `private`. |
| **QV-02** | **Publicar** exige aceitar o termo de uso e de cessão (texto do jurídico, C2), com versão do termo, data e usuário gravados. Sem termo publicado no sistema, o botão não aparece. |
| **QV-03** | **Crédito do autor:** ao publicar, o professor escolhe o crédito exibido (padrão: "Prof." + primeiro nome). A questão pública nunca expõe nome completo, e-mail, escola ou IDs do autor. |
| **QV-04** | **Consulta própria** `ListPublicQuestions` no repositório, a única que lê entre escolas. Devolve só questões `public` não despublicadas, sem `TenantID` nem `OwnerID`. Filtros: disciplina, ano/série, BNCC, SAEB, dificuldade e texto. |
| **QV-05** | Aba **"Questões públicas"** no banco de questões e no montador de prova, com os mesmos filtros. |
| **QV-06** | **Usar = copiar:** a cópia vai para o banco do professor como `private`, com `source_public_id`. Só o autor edita o original, e a edição não muda cópias nem provas. |
| **QV-07** | **Reportar erro** na questão pública (motivo + texto). No backoffice, uma fila de reportes com despublicar e descartar. Despublicar tira da consulta pública e não apaga nada, nem as cópias. Auditoria. |
| **QV-08** | **Opção da escola:** o administrador pode proibir os professores da escola de publicar. Questões já publicadas seguem publicadas até o autor ou o backoffice despublicar. |
| **QV-09** | Despublicar pelo autor: volta a `private`; as cópias continuam. |
| **QV-10** | **Teste de vazamento:** uma questão `private` de uma escola nunca aparece para outra escola por nenhuma rota; uma questão `public` nunca traz dado do autor além do crédito. |

## 7. Aviso de reuso de questão (A5)

| ID | Requisito |
|---|---|
| **QR-01** | No montador de prova, cada questão mostra onde já foi usada pelo professor (turma e data da prova), a partir de `assessment.Item.QuestionID`. Cópias de questão pública contam pelo `source_public_id`. |
| **QR-02** | Filtro "não usadas nos últimos N dias" (N = 30, 60, 90 ou 180). |
| **QR-03** | É aviso, não trava. A trava por regra da escola fica para depois do piloto. |

## 8. Módulos por escola e limite de professores (A6)

### 8.1 Catálogo

O catálogo da proposta (portal, notificações, frequência, quiz ao vivo, fluência) foi revisto
em 08/12/2026 e ficou assim. Notificações internas (o sino) são do núcleo: nenhum tipo atual
(`domain/notification`) é de módulo pago.

| ID | Nome na tela | O que entra | Rotas do backend (`httpapi/server.go`) |
|---|---|---|---|
| — | **Essencial** (sempre ligado) | Plano anual, sequências, planos de aula, adaptações, calendário, biblioteca, banco de questões, avaliações, correção (folha/QR e aberta), diagnóstico BNCC, recuperação, intervenções, observações, painéis, relatórios, turmas e alunos, histórico, Tuco, créditos, configurações, notificações internas | todas as demais |
| `engajamento` | Engajamento | Materiais (slides e atividades), quiz, quiz ao vivo | `/v1/materials*` (:398-406), `/v1/quizzes*` e `/v1/quiz-images*` (:365-377), sessões ao vivo (:380-385), públicas `/v1/live/*` (:252-256) |
| `familia` | Família | Portal dos responsáveis e vínculos | `/v1/school/guardians*` (:461-464), `/v1/guardian/*` (:465-468) |
| `vida_escolar` | Vida escolar | Frequência e boletim | `/v1/classes/{id}/attendance` (:336-337), `/v1/classes/{id}/gradebook*` (:346-348), `/v1/aluno/boletim` (:349), `/v1/guardian/students/{id}/report-card` (:466, exige também `familia`) |
| `fluencia` | Fluência leitora | Tarefas e envios de leitura em voz alta | `/v1/fluency-*` (:430-437) |

Linhas de `server.go` no commit `c4d8739`.

### 8.2 Domínio e persistência

| ID | Requisito |
|---|---|
| **MD-01** | `domain/school/modules.go`: `type Module string`, constantes `engajamento`, `familia`, `vida_escolar`, `fluencia`; `AllModules()` em ordem fixa; `Valid()`. O Essencial não é constante. |
| **MD-02** | `School.Modules []Module` e `HasModule(m)`. Campo **ausente** = escola anterior a esta SPEC = **todos ligados** (padrão de `School.Credits()`, `domain/school/school.go:132`). Lista **vazia** = só o Essencial. |
| **MD-03** | Níveis vendidos, em escada (cada um inclui os anteriores; decisão de 09/12/2026): `essencial` = [] · `engajamento` = [`engajamento`, `familia`] (o portal das famílias, o diagnóstico e as intervenções vêm com Engajamento) · `vida_escolar` = + [`vida_escolar`]. O **Letramento** (id interno `fluencia`) fica fora da escada: é vendido à parte e se soma a qualquer nível, inclusive ao Essencial (decisão de 09/12/2026). Inclui a avaliação de fluência leitora, que existe hoje, e, ainda a implementar ("Em breve" na página Módulos): compreensão e interpretação textual, produção textual e redação com IA, correção inteligente de redações e acompanhamento da evolução em leitura e escrita. A correção de discursivas com IA continua no Essencial. A escola guarda a lista de módulos, nunca o nome do nível. O cadastro da escola escolhe um nível e marca ou não o Letramento; a página Módulos do backoffice mostra a escada e o Letramento à parte, sem preço. |
| **MD-04** | Migração única e idempotente: escola sem o campo recebe `AllModules()` gravado explicitamente, com registro na auditoria. "Ausente" continua valendo "todos" como defesa. |
| **MD-05** | Escola nova nasce com `[]`; o formulário de criação aceita um pacote. |
| **MD-06** | `schoolDoc` (`adapters/mongo/identity.go`) e `memrepo` distinguem `nil` de `[]`. |
| **MD-07** | **Rede (depois do B1):** escola ligada a uma rede usa os módulos da rede; a aba da escola mostra a lista em modo só leitura, com link para a rede. |

### 8.3 Bloqueio no backend

| ID | Requisito |
|---|---|
| **MD-10** | `SchoolGate`: carrega a escola do ator por requisição, com cache em memória de 60 s por escola. Mudança no backoffice invalida a entrada na mesma instância; nas outras, vale em até 60 s. Hoje a escola só é lida no login e no refresh (`app/identity/service.go:239`). |
| **MD-11** | `requireModule(m, h)`: módulo desligado → **403 `module_disabled`**, com `module` no corpo e a mensagem "Este recurso não faz parte do plano da sua escola.". Não usa o 503 de `feature_disabled`. |
| **MD-12** | Rotas registradas por um helper com dono (`core` ou `Module`); um teste falha se alguma rota não tiver dono ou se divergir da tabela 8.1. |
| **MD-13** | Fluência = módulo **e** `FLUENCY_ENABLED` (`httpapi/fluency.go:190`): sem módulo → 403 `module_disabled`; com módulo e sem ambiente → 503 `feature_disabled`, como hoje. |
| **MD-14** | Rotas públicas do quiz conferem pela escola da partida (`domain/live/live.go:75`); desligar encerra as partidas abertas. |
| **MD-15** | `/v1/guardian/*` exige `familia`; `report-card` exige também `vida_escolar`; `GET /v1/guardian/portal` devolve `modules`. Login de responsável em escola sem `familia` é recusado. |
| **MD-16** | Escola suspensa passa a ser bloqueada por requisição, não só no login e no refresh: 403 `school_suspended`, e o front encerra a sessão. |
| **MD-17** | `/v1/privacy/*` é do núcleo e cobre os dados de todos os módulos (princípio 6). |

### 8.4 Leituras cruzadas

| ID | Requisito |
|---|---|
| **MD-20** | Home do professor (`app/home/service.go:83`) sem materiais quando `engajamento` está desligado. |
| **MD-21** | Biblioteca (`app/library/service.go:74`) sem materiais; `type=material` → 403. |
| **MD-22** | Resumo da coordenação sem `materials`; sem o card "Materiais" (`HomeCoordinatorPage.jsx:72`). |
| **MD-23** | Handoff de slides (`/v1/handoffs/slides`, `/v1/materials/from-handoff`) → 403. "Gerar lista de materiais" do plano (`PlanEditorPage.jsx:77`) é lista de insumos e continua. |
| **MD-24** | Painéis seguem usando os pesos do boletim no cálculo (`app/analytics/service.go:588`) sem `vida_escolar`; frequência não aparece em painel algum sem o módulo. |
| **MD-25** | Aviso novo de módulo pago declara o módulo e não é gerado sem ele. |

### 8.5 Sessão e front

| ID | Requisito |
|---|---|
| **MD-30** | `modules` em `sessionUserResponse` (`httpapi/session.go:26`) e `GET /v1/auth/me`. |
| **MD-31** | O front relê `/me` ao abrir, ao voltar o foco depois de 5 min e ao receber 403 `module_disabled`. |
| **MD-32** | Itens de menu com `module` (`frontend/src/data/mock.js`), filtrados no `Sidebar.jsx`: `materiais` → `engajamento`; `fluencia` → `fluencia`; `boletim` do aluno → `vida_escolar`. |
| **MD-33** | `RequireModule` nas rotas de `main.jsx` (`materiais*`, `quizzes*`, `/telao` · `fluencia*` · `boletim`); link direto mostra "Recurso fora do plano da escola", sem texto de venda. `/jogar` e `/responsavel/*` tratam `module_disabled`. |
| **MD-34** | Somem sem o módulo: atalho "Criar slides inteligentes" (`HomePage.jsx:24`); materiais e slides no editor de plano (`PlanEditorPage.jsx:870-875`, `:1264`); aba de materiais da turma (`ClassDetailPage.jsx:697-719`); abas Frequência e Boletim (`ClassDetailPage.jsx:50-53`, `:764`); "Minha frequência" do aluno (`:536`); configuração do portal dos responsáveis. |
| **MD-35** | A escola não vê os módulos contratados: nenhum perfil (administração, direção, coordenação, professor) tem aba ou tela de módulos (decisão de 09/12/2026). O que está fora do plano só some (MD-32, MD-33). |

### 8.6 Backoffice

| ID | Requisito |
|---|---|
| **MD-40** | `GET`/`PATCH /v1/backoffice/schools/{id}/modules` (lista completa + `version`, 409 em conflito), `operatorOnly`, no padrão de `backoffice_credits.go:28-29`. |
| **MD-41** | Aba "Módulos" em `SchoolPage.jsx`: interruptores, botões de pacote, `Confirm.jsx`. |
| **MD-42** | A confirmação de desligar mostra o que fica oculto ("38 materiais e 12 quizzes; nada é apagado") e as partidas ao vivo que serão encerradas. |
| **MD-43** | Auditoria: operador, escola, lista anterior e nova. |
| **MD-44** | Lista de escolas com os módulos ligados e filtro por módulo. |

### 8.7 Limite de professores por faixa

| ID | Requisito |
|---|---|
| **LP-01** | `School.TeacherLimit int` (0 = sem limite; padrão para escola existente). Editado na aba "Módulos" do backoffice, com auditoria. |
| **LP-02** | Professor ativo = usuário `professor` com status ativo. Coordenação, direção, administração, alunos e responsáveis não contam. |
| **LP-03** | Ao chegar a 90% do limite, aviso no sino do administrador e da direção (tipo `teacher_limit`, do núcleo), uma vez por faixa atingida. |
| **LP-04** | No limite, convidar, criar, importar ou reativar professor → 422 `teacher_limit_reached`, com a mensagem para falar com o Didax. Nenhum professor já ativo é desativado. |
| **LP-05** | Backoffice mostra "ativos / limite" na lista de escolas. |

### 8.8 Uso justo de IA

O piloto vende IA sem limite por professor, com cláusula de uso justo (proposta, 7.5).

| ID | Requisito |
|---|---|
| **UJ-01** | Escolas do piloto em modo `sombra` de créditos (SPEC-018 CR-03): registram e nunca bloqueiam. |
| **UJ-02** | Alerta no backoffice quando um professor passa de **US$ 15 de custo real no mês** (`ai_calls`), com lista dos professores acima e o custo por funcionalidade. Limite configurável no backoffice. |
| **UJ-03** | Relatório mensal de custo real por professor e por escola, exportável em CSV, para a calibração do preço no fim do piloto. |

## 9. Rede municipal (B1)

Hoje cada usuário pertence a uma escola só (`domain/identity/user.go:44-57`), os papéis param no
administrador da escola (`domain/lessonplan/enums.go:39-54`) e os repositórios filtram por escola.

| ID | Requisito |
|---|---|
| **RD-01** | Entidade **rede** (`domain/network`): `ID` (`net_…`), nome, CNPJ da prefeitura ou secretaria, escolas vinculadas, módulos (MD-07), status. Uma escola pertence a no máximo uma rede. |
| **RD-02** | Backoffice: CRUD de rede, vincular e desvincular escolas, com auditoria. |
| **RD-03** | Papel novo **`gestor_rede`**, só leitura. O usuário guarda `NetworkID` e não tem `TenantID`; o JWT ganha o claim `network`. |
| **RD-04** | O gestor lê por **agregação**: o serviço da rede chama os serviços de cada escola com um ator de leitura daquela escola e soma os resultados. Nenhum repositório de escola muda de filtro. |
| **RD-05** | **Painel da rede:** comparativo entre escolas; desempenho por habilidade BNCC e por descritor SAEB (depois do B2); cumprimento do planejamento (com AD); desdobramento rede → escola → turma. |
| **RD-06** | Exportação do painel em PDF e XLSX. |
| **RD-07** | O gestor de rede não vê dado individual de aluno além do nome, nas tabelas de turma; não exporta nem apaga dados de aluno (princípio 6). |
| **RD-08** | **Teste de isolamento:** o gestor de uma rede recebe 404 em qualquer escola, turma ou relatório de outra rede ou de escola sem rede, por todas as rotas. |

## 10. Matriz SAEB (B2)

| ID | Requisito |
|---|---|
| **SA-01** | Catálogo de descritores SAEB de Língua Portuguesa e Matemática (5º e 9º ano do EF, 3ª série do EM), ao lado do BNCC (`adapters/bncc/catalog.go`), carregado de arquivo versionado. A versão da matriz vem do insumo do Igor. |
| **SA-02** | Questão com `saeb_codes`, na tela, na importação (IQ-01) e na questão pública (QV-04). |
| **SA-03** | Diagnóstico e relatórios por descritor SAEB, na escola e na rede (RD-05). |
| **SA-04** | Sugestão de descritor por IA, como já existe para BNCC (sugerido até o professor aceitar). |

**Implementação (14/12/2026, branch `feat/saeb-bncc`).** Matriz escolhida: Saeb alinhado à BNCC
(decisão do CEO). Fontes do Inep: *Documentos de Referência do Saeb, versão 1.0* (MT 2º/5º/9º, CN e CH
5º/9º) e *Matrizes de Referência de Língua Portuguesa/Linguagens* (2022: LP 2º; LP, Arte, Educação
Física 5º/9º e Língua Inglesa 9º). 316 descritores em `backend/data/saeb.json`, gerado por
`scripts/saeb/build.py`.

- **Código oficial só em Matemática** (`5N1.1`). Nas demais áreas o Inep não codifica: o código é do
  Didax, derivado da posição na matriz (`5LP-L.R1` = 5º, LP, Leitura, Reconhecer, nº 1; `9CH-B3` =
  célula B3). O campo `official_code` diz qual é qual. Se o Inep publicar códigos, trocar exige
  migração dos `saeb_codes` gravados.
- **CN e CH na granularidade da célula** (eixo cognitivo × eixo do conhecimento), que é a unidade da
  matriz. Os exemplos de CN ("possibilidades", não exaustivos para o Inep) vão em `examples` e
  orientam a IA; não são descritores.
- **Série → ano da matriz:** 1º–2º → 2; 3º–5º → 5; 6º–9º → 9. Ensino Médio não tem matriz alinhada à
  BNCC: o seletor não oferece descritor.
- **Independente da BNCC:** `saeb_codes` próprio na questão e no item da prova, copiado na correção
  (`item_scores.saeb_codes`), como as habilidades (F0-08). Nada se deriva da BNCC.
- **IA:** a lista do recorte vai junto da geração de questões (`AllowedSaeb`), sem chamada nem crédito
  a mais; o que a IA escolhe volta sempre como sugestão.
- **Fora desta entrega:** coluna Saeb na importação (IQ-01 ainda não existe), filtro por Saeb no banco
  público (QV-04 ainda não existe), relatório da rede (depende do B1) e painel de escola por descritor
  (hoje o resultado é por avaliação, `GET /v1/assessments/{id}/saeb-results`).

## 11. Conteúdo curado (B3)

| ID | Requisito |
|---|---|
| **CC-01** | O backoffice importa questões (IQ) direto como públicas, com autor "Didax" ou o nome do parceiro e o selo "Conteúdo curado". |
| **CC-02** | O filtro da aba de questões públicas separa conteúdo curado das questões de professores. |
| **CC-03** | (+2–3 dias, depois do B1, só se a licença C3 exigir) conteúdo curado restrito a redes ou escolas específicas. |

## 12. Avaliação da rede (B5, condicional a D1)

| ID | Requisito |
|---|---|
| **AR-01** | O gestor de rede monta uma prova da rede com questões do banco público ou curado. |
| **AR-02** | Distribuição para as escolas e turmas escolhidas: cada escola recebe uma cópia vinculada, com folhas de resposta com QR (SPEC-021). |
| **AR-03** | Resultado consolidado na rede por escola, turma, BNCC e SAEB. |

## 13. Testes

| ID | Teste |
|---|---|
| **T-IN** | Restauração PITR feita e registrada (IN-03); a API recusa subir em produção sem `R2_*` (IN-04). |
| **T-AD** | Aula antes do corte conta pela regra antiga; depois do corte, `completa`/`parcial` contam, `nao_dada` não, e vencida sem registro é pendente; remarcar cria a aula nova ligada. |
| **T-IQ** | Planilha com erros por linha não grava nada na pré-visualização; gravação idempotente; duplicada pulada. |
| **T-QV** | QV-10 (vazamento); cópia independente do original; despublicar não apaga cópias. |
| **T-QR** | Reuso mostra turma e data certas, inclusive para cópia de pública. |
| **T-MD1** | `HasModule` com ausente, vazio e parcial; PATCH com módulo desconhecido → 422. |
| **T-MD2** | Cobertura de rotas (MD-12). |
| **T-MD3** | Por módulo: rota desligada → 403 `module_disabled`; ligada → normal; núcleo nunca 403 por módulo. |
| **T-MD4** | Cache: na hora na mesma instância; em até 60 s fora dela. |
| **T-MD5** | Quiz público em escola sem `engajamento` → 403; partida aberta encerrada. |
| **T-MD6** | Família sem Vida escolar: portal abre, boletim → 403 e some. |
| **T-MD7** | Migração idempotente; `[]` continua `[]`. |
| **T-MD8** | Exportação LGPD com todos os módulos desligados traz todos os dados. |
| **T-MD9** | Token válido de escola suspensa → 403 `school_suspended`. |
| **T-LP** | 90% avisa uma vez; no limite, convite e reativação → 422; ninguém é desativado. |
| **T-UJ** | Professor acima de US$ 15 aparece no alerta; abaixo, não. |
| **T-RD** | RD-08 (isolamento entre redes). |
| **T-E2E1** | Operador desliga `engajamento`; o professor, sem novo login, perde Materiais no menu, na home e no plano; `/materiais` mostra a página do MD-33; religar devolve os mesmos materiais. |
| **T-E2E2** | Falsificação: escola criada antes da entrega não tem nenhuma tela ou rota diferente do `main` (menu, home, editor de plano, turma); a cobertura dos meses anteriores ao corte não muda nenhum número. |

## 14. Dependências externas

Decisões e insumos de fora do desenvolvimento (proposta, seções 5 e 6).

| # | Item | Responsável | Bloqueia |
|---|---|---|---|
| D1 | A prefeitura aplica prova única para a rede? | Igor | seção 12 e a estimativa da Entrega B |
| D2 | Entrega B só começa com uma rede real em vista (recomendado) | Todos | ordem |
| C1 | Modelo de preço por pacote e módulo | Ton + Igor | valores dos pacotes (MD-03) e limites (LP) |
| C2 | Termo de uso e cessão das questões; contrato LGPD | Jurídico | QV-02 e contrato |
| C3 | Licença do conteúdo do parceiro e das editoras | Igor | IQ-07 com dados reais, CC |
| C4 | Teto de dispensa de licitação em 2027 | Jefferson / Igor | proposta à prefeitura |
| C5 | Escolas-piloto, data de início e métrica de sucesso | Jefferson + Igor | Entrega A |

## 15. Decisões

- **08/12/2026:** questão pública = qualquer professor do Didax, de qualquer escola; privada
  = só o autor.
- **08/12/2026:** catálogo de módulos com quatro pagos (Engajamento, Família, Vida escolar,
  Fluência leitora). Materiais entra no Engajamento porque o quiz mora na tela de Materiais
  (SPEC-020 QZ-10). Calendário, biblioteca, Tuco e intervenções ficam no núcleo. Substitui a
  lista de módulos da proposta técnica (A6).
- **08/12/2026:** IA não é módulo; a alavanca é a franquia de créditos (SPEC-018), em modo
  `sombra` no piloto, com uso justo (UJ).
- **08/12/2026:** migração de MongoDB para Postgres no Render, antes do piloto; os módulos são
  entregues antes dela.

## 16. Perguntas abertas

1. Módulo desligado só some (assumido em MD-33) ou mostra "disponível no plano X"?
2. O Tuco fica no núcleo, mas é o maior risco de custo fora do MVP (proposta, 7.4: ~US$ 2 por
   professor com 200 mensagens no mês). Fica liberado no piloto, com o alerta do UJ-02?
3. ~~O pacote "Prefeitura" inclui `fluencia` quando a transcrição real existir?~~ Resolvida em 09/12/2026: os pacotes viraram a escada de módulos (MD-03); o Letramento (ex-Fluência Leitora) é vendido à parte e combina com qualquer nível.
4. Front: Vercel Pro ou site estático no Render (IN-06)?
5. A proposta técnica pula de B3 para B5. Existe um B4 que ficou de fora?
