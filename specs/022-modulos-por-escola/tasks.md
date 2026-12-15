# TASKS — MVP comercial: módulos por escola, piloto e rede

Cada tarefa cita o requisito da `spec.md`. Caminhos de backend são relativos a
`backend/internal/`; de front, a `frontend/src/`. Estimativas em dias de desenvolvimento
(seção 2 da spec).

**Ordem sugerida da Entrega A:** F0 → A1 → A6 → A2 → A3 → A4 → A5 → Verificação A. A6 vem
antes de A3/A4 porque o piloto não pode começar com os módulos pagos abertos; A3 vem antes
de A4 porque a importação já nasce com a coluna de visibilidade.

---

## F0 · Decisões e insumos (antes de codar)

- [ ] Responder as perguntas abertas da spec, seção 16:
  - [ ] Módulo desligado só some ou mostra "disponível no plano X"? (MD-33)
  - [ ] Tuco liberado no piloto, com o alerta do UJ-02?
  - [ ] Pacote "Prefeitura" inclui `fluencia` quando houver transcrição real?
  - [ ] Front na Vercel Pro ou site estático no Render? (IN-06)
  - [ ] Existe um item B4 que ficou fora da proposta?
- [ ] D1 · Igor confirma se a prefeitura aplica prova única para a rede (bloqueia B5)
- [ ] D2 · Combinar que a Entrega B só começa com uma rede real em vista
- [ ] C1 · Modelo de preço por pacote e por módulo, com limite de professores por faixa (Ton + Igor; bloqueia os valores do MD-03 e do LP-01)
- [ ] C2 · Jurídico: termo de uso e cessão das questões públicas, com versão (bloqueia QV-02), e contrato LGPD
- [ ] C3 · Igor: licença por escrito do conteúdo do parceiro e das editoras (bloqueia IQ-07 com dado real e CC)
- [ ] C4 · Jefferson/Igor: teto de dispensa de licitação em 2027
- [ ] C5 · Jefferson + Igor: escolas-piloto, data de início e métrica de sucesso
- [ ] Atualizar `proposta-tecnica-mvp-2026-12.md`: A1 sem a migração (15–25 dias à parte), A2 revisada para 1–2 dias, A6 com o catálogo novo e 6–8 dias
- [ ] Escrever a SPEC da migração de MongoDB para Postgres (fora desta spec; IN-07 depende dela)

---

# Entrega A · Piloto em escola

## A1 · Infraestrutura de produção (1–2 dias, sem a migração)

- [ ] IN-01 · Subir a API para um plano pago do Render, sem hibernação (`render.yaml`)
- [ ] IN-01 · Medir: primeira requisição depois de 1 h parada < 2 s
- [ ] IN-02 · Ligar backup com recuperação para um ponto no tempo no Atlas atual (sair do M0) até a migração
- [ ] IN-02 · Na migração: Postgres pago do Render com PITR de pelo menos 3 dias
- [ ] IN-03 · Restaurar para um ponto no tempo num banco separado e conferir contagens (escolas, usuários, planos, provas)
- [ ] IN-03 · Registrar o procedimento (data, duração, responsável) e agendar a repetição trimestral
- [ ] IN-04 · Verificar o comportamento atual sem `R2_*` (hoje não verificado)
- [ ] IN-04 · `config`: em `APP_ENV=production`, a API recusa subir sem `R2_*`, com mensagem clara
- [ ] IN-04 · Teste de configuração: produção sem R2 falha; desenvolvimento sem R2 sobe
- [ ] IN-05 · Monitor externo em `GET /v1/healthz` a cada 1 min, alerta depois de 2 falhas
- [ ] IN-06 · Aplicar a decisão de hospedagem do front:
  - [ ] Vercel Pro: assinar e conferir a licença de uso comercial; **ou**
  - [ ] Render estático: substituir o rewrite de `frontend/vercel.json` por proxy ou `VITE_API_URL` com CORS, e validar o SSE do quiz ao vivo (SPEC-020)
- [ ] IN-07 · Listar para a SPEC da migração os campos novos: `modules` (ausente × vazio), `teacher_limit`, `visibility`, `source_public_id`, `saeb_codes`, `network_id`, `rescheduled_to`

## A6 · Módulos, limite de professores e uso justo (6–8 dias)

### Domínio e persistência
- [ ] MD-01 · `domain/school/modules.go`: `Module`, constantes, `AllModules()`, `Valid()`
- [ ] MD-02 · `School.Modules` e `HasModule(m)`: ausente = todos, vazio = nenhum
- [ ] MD-03 · Pacotes `essencial`, `escola_privada`, `prefeitura` e `completo` como atalhos
- [ ] MD-06 · `adapters/mongo/identity.go` (`schoolDoc`): `modules` com `omitempty` desligado para distinguir `nil` de `[]`
- [ ] MD-06 · `adapters/memrepo`: mesmo comportamento
- [ ] MD-04 · Migração idempotente na subida: escola sem o campo recebe `AllModules()`, com auditoria da contagem
- [ ] MD-05 · Criação de escola no backoffice: nasce com `[]` e aceita um pacote no formulário
- [ ] T-MD1 · Testes de `HasModule` (ausente, vazio, parcial) e de pacotes
- [ ] T-MD7 · Teste da migração: idempotente, e `[]` continua `[]`

### Bloqueio no backend
- [ ] MD-10 · `SchoolGate`: escola por requisição com cache de 60 s por escola e invalidação local
- [ ] MD-11 · Erro `module_disabled` (403) em `httpapi/errors.go`, com `module` no corpo
- [ ] MD-11 · `requireModule(m, h)` em `httpapi`
- [ ] MD-12 · Helper de registro com dono (`core` ou `Module`) em `server.go`
- [ ] MD-12 · Migrar todas as rotas autenticadas de `server.go` para o helper
- [ ] MD-12 · Teste: toda rota tem dono e a tabela 8.1 confere
- [ ] Envolver as rotas de `engajamento`: `/v1/materials*`, `/v1/quizzes*`, `/v1/quiz-images*`, sessões ao vivo
- [ ] Envolver as rotas de `familia`: `/v1/school/guardians*`, `/v1/guardian/*`
- [ ] Envolver as rotas de `vida_escolar`: `attendance`, `gradebook*`, `/v1/aluno/boletim`
- [ ] Envolver as rotas de `fluencia`: `/v1/fluency-*`
- [ ] MD-13 · `httpapi/fluency.go`: módulo antes do `FLUENCY_ENABLED`, sem mudar o 503 atual
- [ ] MD-14 · `httpapi/live.go`: rotas públicas conferem `Session.TenantID`
- [ ] MD-14 · Encerrar as partidas abertas da escola ao desligar `engajamento`
- [ ] MD-15 · `report-card` exige `familia` e `vida_escolar`; `GET /v1/guardian/portal` devolve `modules`
- [ ] MD-15 · Login de responsável recusado em escola sem `familia` (`app/identity`)
- [ ] MD-16 · Escola suspensa → 403 `school_suspended` em toda requisição
- [ ] MD-17 · Conferir que `/v1/privacy/*` é `core` e exporta/apaga dados de todos os módulos
- [ ] `openapi.yaml`: `module_disabled`, `school_suspended` e as rotas novas
- [ ] T-MD2 · Cobertura de rotas
- [ ] T-MD3 · Por módulo: desligado → 403; ligado → normal; núcleo nunca 403 por módulo
- [ ] T-MD4 · Cache: na hora na mesma instância; em até 60 s em outra (relógio falso)
- [ ] T-MD5 · Quiz público em escola sem `engajamento` → 403; partida aberta encerrada
- [ ] T-MD6 · Família sem Vida escolar: portal abre, boletim → 403
- [ ] T-MD8 · Exportação LGPD com tudo desligado traz todos os dados
- [ ] T-MD9 · Token válido de escola suspensa → 403

### Leituras cruzadas
- [ ] MD-20 · `app/home/service.go`: sem materiais quando `engajamento` está desligado
- [ ] MD-21 · `app/library/service.go`: sem materiais; `type=material` → 403
- [ ] MD-22 · Resumo da coordenação sem `materials`
- [ ] MD-23 · `GET /v1/handoffs/slides` e `POST /v1/materials/from-handoff` → 403 sem `engajamento`
- [ ] MD-24 · Conferir que os painéis não mostram frequência sem `vida_escolar` e continuam calculando médias
- [ ] MD-25 · Campo de módulo no tipo de aviso (`domain/notification`) para avisos futuros de módulo pago
- [ ] Testes de cada leitura cruzada com o módulo ligado e desligado

### Sessão e front
- [ ] MD-30 · `modules` em `sessionUserResponse` e `GET /v1/auth/me` (`httpapi/session.go`)
- [ ] MD-31 · `hooks/useAuth.jsx`: guardar `modules`; reler `/me` ao abrir, no foco depois de 5 min e em 403 `module_disabled` (interceptor da API)
- [ ] MD-32 · `data/mock.js`: campo `module` em `materiais`, `fluencia` e `boletim`
- [ ] MD-32 · `components/Sidebar.jsx`: filtro por `module`, junto com `roles` e a turma de Português
- [ ] MD-33 · `components/RequireModule.jsx` e a página "Recurso fora do plano da escola"
- [ ] MD-33 · `main.jsx`: envolver `materiais*`, `quizzes*`, `/telao`, `fluencia*` e `boletim`
- [ ] MD-33 · `/jogar` (`PlayPage`) trata `module_disabled`
- [ ] MD-33 · `/responsavel/*` volta ao login com a mensagem do MD-15
- [ ] MD-34 · `pages/HomePage.jsx`: esconder "Criar slides inteligentes"
- [ ] MD-34 · `pages/PlanEditorPage.jsx`: esconder o bloco de materiais (:870-875) e o handoff de slides (:1264)
- [ ] MD-34 · `pages/ClassDetailPage.jsx`: esconder a aba de materiais, as abas Frequência e Boletim e "Minha frequência"
- [ ] MD-34 · `pages/HomeCoordinatorPage.jsx`: esconder o card "Materiais"
- [ ] MD-34 · Configurações: esconder a configuração do portal dos responsáveis sem `familia`
- [ ] MD-15 · `GuardianPortalPage`: esconder o boletim sem `vida_escolar`
- [ ] MD-35 · Configurações da escola: lista só de leitura dos módulos
- [ ] Testes de unidade do filtro de menu e do `RequireModule`

### Backoffice
- [ ] MD-40 · `GET`/`PATCH /v1/backoffice/schools/{id}/modules` com `version` e 409 (`httpapi/backoffice*.go`, `app/backoffice`)
- [ ] MD-40 · PATCH com módulo desconhecido → 422
- [ ] MD-42 · Contagem do que fica oculto por módulo e das partidas abertas, para a confirmação
- [ ] MD-43 · Auditoria: operador, escola, lista anterior e nova
- [ ] MD-41 · `backoffice/SchoolPage.jsx`: aba "Módulos" com interruptores, pacotes e `Confirm.jsx`
- [ ] MD-41 · `backoffice/api.js`: chamadas novas
- [ ] MD-44 · Lista de escolas: módulos ligados e filtro por módulo

### Limite de professores
- [ ] LP-01 · `School.TeacherLimit` (0 = sem limite) no domínio, no Mongo e no memrepo
- [ ] LP-01 · Campo na aba "Módulos" do backoffice, com auditoria
- [ ] LP-02 · Contagem de professores ativos
- [ ] LP-03 · Aviso `teacher_limit` a 90%, uma vez por faixa, para administração e direção
- [ ] LP-04 · 422 `teacher_limit_reached` em convite, criação, importação e reativação de professor
- [ ] LP-05 · "ativos / limite" na lista de escolas do backoffice
- [ ] T-LP · Testes do aviso e do bloqueio, sem desativar ninguém

### Uso justo de IA
- [ ] UJ-01 · Conferir que as escolas do piloto estão em modo `sombra`
- [ ] UJ-02 · Alerta no backoffice para professor acima de US$ 15 no mês (custo real de `ai_calls`), com detalhe por funcionalidade
- [ ] UJ-02 · Limite configurável no backoffice
- [ ] UJ-03 · Relatório mensal de custo por professor e escola, com exportação CSV
- [ ] T-UJ · Professor acima do limite aparece; abaixo, não

## A2 · Aula dada na cobertura (1–2 dias)

- [ ] AD-01 · `COVERAGE_RECORD_SINCE` em `config` (padrão: data do deploy)
- [ ] AD-02 · `app/reports/coverage.go` (`taughtIn`): depois do corte, só `completa`/`parcial` contam; ler o registro da aula
- [ ] AD-03 · Estado "pendente" no cálculo e nos painéis da coordenação e da direção ("dadas · pendentes · não dadas")
- [ ] AD-04 · `rescheduled_to` no evento da aula (`domain/calevent`) e no Mongo
- [ ] AD-04 · `components/PlanLessons.jsx`: "Remarcar para…" no registro `nao_dada`, agendando a aula nova
- [ ] AD-05 · Home do professor: aulas pendentes dos últimos 14 dias, com ação de registrar
- [ ] AD-05 · Painel de gestão: pendentes por professor
- [ ] T-AD · Antes do corte = regra antiga; depois, por registro; pendente; remarcar

## A3 · Importação de questões (5–8 dias)

- [ ] IQ-01 · Modelo XLSX e CSV com aba de instruções, gerado pelo backend
- [ ] IQ-01 · Leitor de XLSX e CSV com as colunas fixas (incluindo SAEB e visibilidade, opcionais)
- [ ] IQ-02 · `POST /v1/questions/import/preview`: validação por linha e coluna, sem gravar; BNCC conferido no catálogo; limite de 1.000 linhas e 5 MB
- [ ] IQ-03 · `POST /v1/questions/import`: grava só as válidas, idempotente por hash do arquivo, com relatório
- [ ] IQ-04 · Duplicada = enunciado normalizado + alternativas iguais, no banco do mesmo professor
- [ ] IQ-05 · Dono = quem importou; rota equivalente no backoffice para o conteúdo curado (usada no CC-01)
- [ ] IQ-06 · Conferir que a importação não passa por `limitAI` nem debita créditos
- [ ] Front: botão "Importar planilha" no banco de questões, com modal de upload, pré-visualização com erros e relatório final
- [ ] IQ-07 · Rodar o lote real do parceiro (50–100 questões) e ajustar o modelo
- [ ] `openapi.yaml` das rotas de importação
- [ ] T-IQ · Pré-visualização não grava; idempotência; duplicadas; arquivo acima do limite

## A4 · Questão privada ou pública (5–8 dias)

- [ ] QV-01 · `visibility` em `domain/question` (padrão `private`) e no Mongo; questões existentes = `private`
- [ ] QV-01 · Campo na criação, na edição e na importação
- [ ] QV-02 · Termo versionado: entidade de aceite (usuário, versão, data); publicar exige aceite da versão vigente
- [ ] QV-02 · Sem termo cadastrado, o botão de publicar não aparece
- [ ] QV-03 · Crédito do autor escolhido ao publicar (padrão "Prof." + primeiro nome)
- [ ] QV-04 · `ListPublicQuestions` no repositório (a única consulta entre escolas), sem `TenantID` e `OwnerID` na resposta
- [ ] QV-04 · `GET /v1/public-questions` com filtros (disciplina, ano, BNCC, SAEB, dificuldade, texto)
- [ ] QV-05 · Aba "Questões públicas" no banco de questões
- [ ] QV-05 · Aba "Questões públicas" no montador de prova
- [ ] QV-06 · `POST /v1/public-questions/{id}/copy`: cópia `private` com `source_public_id`
- [ ] QV-07 · `POST /v1/public-questions/{id}/reports` (motivo + texto)
- [ ] QV-07 · Fila de reportes no backoffice, com despublicar e descartar, e auditoria
- [ ] QV-08 · Configuração da escola "professores podem publicar" (administrador), checada ao publicar
- [ ] QV-09 · Despublicar pelo autor
- [ ] Atualizar a matriz `domain/access/access.go` para publicar, copiar e reportar
- [ ] `openapi.yaml` das rotas novas
- [ ] T-QV · QV-10 vazamento (private nunca aparece para outra escola; public sem dado do autor); cópia independente; despublicar não apaga cópias

## A5 · Aviso de reuso (1–2 dias)

- [ ] QR-01 · Consulta de uso por `assessment.Item.QuestionID` (e `source_public_id`) com turma e data da prova
- [ ] QR-01 · Indicador "usada em 7º A, 12/11" no montador de prova
- [ ] QR-02 · Filtro "não usadas nos últimos N dias" (30, 60, 90, 180)
- [ ] T-QR · Turma e data certas, inclusive para cópia de questão pública

## Verificação da Entrega A

- [ ] E2E T-E2E1 em `e2e/spec/`: desligar e religar `engajamento` sem novo login
- [ ] E2E T-E2E2 (falsificação): escola anterior igual ao `main`; cobertura anterior ao corte inalterada
- [ ] E2E da importação e da questão pública (publicar → outra escola encontra → copia → autor edita → cópia não muda)
- [ ] Rodar a migração de módulos numa cópia do banco de produção e conferir a contagem
- [ ] Plano de QA com casos detalhados, incluindo espaçamento e layout:
  - [ ] Aba "Módulos" do backoffice, comparada com "Créditos de IA"
  - [ ] Página "Recurso fora do plano da escola", comparada com `PlaceholderPage`
  - [ ] Modal de importação e a pré-visualização com muitas linhas e com nenhuma
  - [ ] Aba "Questões públicas", comparada com o banco de questões
  - [ ] Registro e remarcação de aula em `PlanLessons`
- [ ] Atualizar `prd/modulos-produto.md` e o PDF se algo da Entrega A mudar o que foi prometido ao CEO

---

# Entrega B · Prefeitura (só com rede real em vista, D2)

## B1 · Rede municipal (12–20 dias)

- [ ] RD-01 · `domain/network`: rede com escolas, módulos e status; uma escola em no máximo uma rede
- [ ] RD-01 · Persistência no Mongo/Postgres e no memrepo
- [ ] RD-02 · CRUD de rede no backoffice, vincular e desvincular escolas, com auditoria
- [ ] RD-02 · Telas de rede no backoffice
- [ ] RD-03 · Papel `gestor_rede` em `domain/lessonplan/enums.go`; usuário com `NetworkID` e sem `TenantID`
- [ ] RD-03 · Claim `network` no JWT (`httpapi/auth.go`) e no login, refresh e convite
- [ ] RD-03 · Convite e criação de gestor de rede pelo backoffice
- [ ] RD-04 · Serviço de agregação: ator de leitura por escola da rede, chamando os serviços existentes
- [ ] RD-05 · Painel da rede: comparativo entre escolas, BNCC, cumprimento do planejamento
- [ ] RD-05 · Desdobramento rede → escola → turma
- [ ] RD-05 · Área `/rede` no front, com menu e rotas próprias
- [ ] RD-06 · Exportação PDF e XLSX
- [ ] RD-07 · Bloquear exportação e exclusão de dado de aluno para `gestor_rede`; só nome nas tabelas de turma
- [ ] MD-07 · Escola da rede usa os módulos da rede; aba da escola só leitura com link
- [ ] RD-08 · Teste de isolamento: 404 em escola, turma e relatório de outra rede, por todas as rotas
- [ ] QA com layout do painel da rede comparado com o painel de gestão

## B2 · Matriz SAEB (4–6 dias, depois do insumo do Igor)

- [x] SA-01 · Matriz: Saeb alinhado à BNCC (decisão do CEO, 14/12/2026)
- [x] SA-01 · Catálogo SAEB versionado ao lado de `adapters/bncc/catalog.go` (`adapters/saeb`, `data/saeb.json`)
- [x] SA-01 · `GET /v1/saeb/descriptors` com busca
- [x] SA-02 · `saeb_codes` na questão e no item da prova (tela) · [ ] importação e pública: dependem de IQ e QV
- [x] SA-03 · Resultado por descritor na avaliação · [ ] painel da escola · [ ] rede (depende de B1)
- [x] SA-04 · Sugestão de descritor por IA, como `SuggestedSkillCodes` (na mesma chamada da geração: sem crédito a mais)
- [x] Testes do catálogo, da sugestão e dos relatórios por SAEB

## B3 · Conteúdo curado (1–2 dias)

- [ ] CC-01 · Importação do backoffice como pública curada, autor "Didax" ou parceiro, com selo
- [ ] CC-02 · Filtro "conteúdo curado" na aba de questões públicas
- [ ] CC-03 · (+2–3 dias, só se C3 exigir) restrição do conteúdo curado por rede ou escola

## B5 · Avaliação da rede (0–8 dias, só se D1 = sim)

- [ ] AR-01 · Gestor de rede monta a prova da rede com questões públicas ou curadas
- [ ] AR-02 · Distribuição para escolas e turmas, com cópia vinculada e folhas com QR (SPEC-021)
- [ ] AR-03 · Resultado consolidado por escola, turma, BNCC e SAEB
- [ ] Testes de distribuição e consolidação

## Verificação da Entrega B

- [ ] E2E: gestor de rede vê só a própria rede e desce até a turma
- [ ] Plano de QA com casos detalhados e layout das telas novas
