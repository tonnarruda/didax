# TASKS — Letramento · Fase 1: Fundação e Produção Textual

Cada tarefa cita o requisito da [spec.md](spec.md). Caminhos de backend são relativos a `backend/internal/`;
de front, a `frontend/src/`. Estimativas em dias de desenvolvimento.

**Total estimado:** 41 a 58 dias, sem contar as dependências externas (F0).

**Ordem sugerida:** F0 → A → B → C → D → E → G → H → I → J → F → K → Verificação.

- **Digital antes de manuscrito.** O caminho digital (E → G → H → I) fecha o aceite da fase de ponta a ponta sem
  OCR. O manuscrito (F) entra depois, sobre uma fila e uma correção já testadas. Assim, se o OCR atrasar, a fase
  entrega o fluxo digital completo.
- **G antes de H.** A correção nasce assíncrona. Fazer síncrona primeiro e migrar depois é retrabalho.
- **B começa com rubrica provisória.** Sem o texto pedagógico (D1), B usa uma rubrica de teste para destravar
  H e I, mas a fase não é liberada sem a rubrica real.

---

## F0 · Decisões e insumos (antes e durante o desenvolvimento)

- [x] Perguntas abertas da spec §17, resolvidas em 10/12/2026 (D-06)
- [ ] D1 · Pedagogia: critérios e descritores das rubricas DIDAX por etapa e gênero (RB-04). **Bloqueia a liberação**; não bloqueia o início de B
- [ ] D2 · Pedagogia + produto: conjunto de referência com 60 ou mais redações anonimizadas e autorizadas, corrigidas por dois professores (T-Q1, T-MS3). **Bloqueia** a escolha do modelo (AV-03) e a calibração do limiar (MS-13)
- [ ] D3 · Jurídico: retenção das imagens de manuscrito e base legal para processar por IA a escrita de menores (OB-04). Bloqueia a liberação comercial
- [ ] D4 · Produto: pesos de crédito de `letramento_proposta`, `letramento_transcricao` e `letramento_correcao` a partir do custo medido com o D2 (PP-13, AV-09, AV-10). Até lá, peso provisório com a escola em modo `sombra` (SPEC-018)
- [ ] Termo de autorização para uso das redações do conjunto de referência (D2), assinado pelos responsáveis

---

## A · Fundação (3–4 dias)

### Backend

- [ ] LF-06 · Criar os pacotes `domain/writing`, `domain/rubric`, `domain/literacyassessment`, `app/writing`, `app/literacyjobs` e `adapters/mongo/writing.go`; ligar em `cmd/api/main.go` com `WithX(...)`, como o letramento (`main.go:348-352`)
- [ ] LF-03 · Recurso `Literacy` em `domain/access/access.go` com `contentRules`; teste da matriz por papel
- [ ] LF-01 · Registrar as rotas com `ownFluencia` em `httpapi/server.go`; incluir todas na tabela de `httpapi/modules_test.go:80-91`
- [ ] LF-02 · Prefixo `/v1/literacy/...` em todas as rotas novas
- [ ] LF-04 · Vigia de licença por professor usando `app/letramento` (`AccessFor`/`Allowed`); erro `letramento_not_allowed` (403) em `httpapi/errors.go`
- [ ] LF-05 · Flag `LITERACY_WRITING_ENABLED` → 503 `feature_disabled`, checado depois do módulo
- [ ] Coleções novas com `tenant_id` e índices; `assessment_rubrics` com `tenant_id = null` na lista de isenção de `adapters/mongo/tenantguard.go:38-62`
- [ ] T-SEC3 · Rotas novas em `TestModuleRoutesBlockedPerModule` e teste do `letramento_not_allowed`

### Front

- [ ] LF-10 · Grupo "Letramento" no menu do professor com "Produção Textual" e "Correções pendentes" (`data/mock.js`), com `module: 'fluencia'`
- [ ] LF-11 · "Minhas produções" e "Meus feedbacks" no menu do aluno
- [ ] LF-13, LF-14 · Rotas em `main.jsx` atrás de `RequireModule`; mesma cadeia de `Sidebar.jsx:28-66` (flag `VITE_LITERACY_WRITING_ENABLED`, turma de Português, licença de Letramento)
- [ ] `api/literacy.js` com o cliente das rotas novas
- [ ] LF-12 · Coordenação e direção: acesso de leitura às propostas e aos resultados publicados

---

## B · Rubricas versionadas (3–5 dias)

- [ ] RB-01, RB-02 · Domínio `Rubric` e `RubricVersion` com critérios, níveis e pesos; validação (critério sem nível, peso ≤ 0, código de nível repetido)
- [ ] RB-03 · Editar uma versão ativa cria a versão n+1 e aposenta a anterior; versão aposentada continua legível
- [ ] RB-05 · Duplicar uma rubrica DIDAX para a escola; permissão de edição pela matriz (LF-03)
- [ ] RB-07 · Funções puras de cálculo da nota (0–10, uma casa) e do nível geral (mediano)
- [ ] RB-04 · Carga das rubricas DIDAX: começar com uma **rubrica provisória** de teste; trocar pela de D1 antes da liberação
- [ ] Rotas `GET/POST /rubrics`, `GET /rubrics/{id}`, `POST /rubrics/{id}/versions`, `POST /rubrics/{id}/duplicate`
- [ ] Front: lista de rubricas e visualização de uma versão (critérios × níveis). O editor de rubrica é simples: tabela editável
- [ ] T-RB1 · Tabela do cálculo da nota e do nível
- [ ] T-RB2 · Versão n+1 não altera avaliação da versão n

---

## C · Propostas (5–7 dias)

### C1 · Criação manual (2 dias)

- [ ] PP-01 · Domínio `WritingPrompt` e repositório `writing_prompts`; estados draft/approved/archived
- [ ] PP-02 · Lista fechada de gêneros por etapa, com validação
- [ ] PP-03 · `expected_version` e 409 `version_conflict`
- [ ] PP-04 · Imagens de referência no store `"literacy-prompt-images"` (2 MB, 4 por proposta, JPEG/PNG por magic bytes, alt obrigatório)
- [ ] Front: formulário da proposta (etapa, ano, gênero, objetivo, instruções, extensão, rubrica, textos motivadores, imagens)

### C2 · Geração com IA (2–3 dias)

- [ ] PP-11 · Porta `ports.TextGenerationProvider` com `GenerateWritingPrompt`; implementação em `adapters/ai/claude.go`; prompt `adapters/ai/prompts/letramento-proposta.md` com tool use estrito
- [ ] PP-12 · Validação depois da IA: gênero da etapa, `FixSkillCodes` (`ports/bncc.go:84`), marca de texto motivador gerado por IA
- [ ] PP-13 · `FeatureLiteracyPrompt = "letramento_proposta"` em `domain/usage/call.go`; peso em `domain/credits/credits.go` (provisório até D4); rota com `limitAI`
- [ ] PP-10 · `POST /writing/prompts/generate` e `POST /writing/prompts/{id}/approve`
- [ ] PP-14 · Registro de aprovação e edição em `domain/aiquality`
- [ ] Implementação em `adapters/ai/fake.go` para os testes
- [ ] Front: "Gerar com IA" no formulário, com custo em créditos (`AICost`) e revisão antes de aprovar

### C3 · Biblioteca e BNCC (1–2 dias)

- [ ] PP-20 · Lista com busca e filtros (etapa, ano, gênero, habilidade, origem, autor); visibilidade própria ou `shared`
- [ ] PP-21 · Reutilizar = copiar como rascunho com `copied_from`
- [ ] PP-22 · Seletor de habilidades com `GET /v1/bncc/skills` filtrado em Língua Portuguesa; `SkillChip`
- [ ] PP-23 · `suggested_skill_codes` com aceitar e recusar

---

## D · Atividades (3–4 dias)

- [ ] AT-01, AT-02 · Domínio `LiteracyActivity` com `prompt_snapshot` congelado, rubrica fixada, modos, prazos e `max_rewrites`
- [ ] AT-03 · Validação de publicação: proposta aprovada, rubrica ativa e compatível; aviso de ano diferente
- [ ] AT-04 · O aluno só vê o que foi publicado para ele (RN-003); envio atrasado só com `allow_late`, marcado `late`
- [ ] AT-05 · Novo `Kind` de notificação "atividade de produção publicada", em `kindModules` com `fluencia`
- [ ] Rotas `/activities` (CRUD, `publish`, `close`) e `GET /activities/{id}/submissions`
- [ ] Front do professor: publicar para turmas ou alunos, prazos; lista de atividades com contagem de envios
- [ ] Front do aluno: "Minhas produções" com atividades abertas, enviadas e com feedback

---

## E · Produção digital (4–6 dias)

- [ ] ED-01 · Domínio `WritingSubmission` com a máquina de estados; transições inválidas dão 409; teste de tabela das transições
- [ ] ED-02 · `WritingVersion` imutável com `tenant_id`
- [ ] ED-03 · `draft_content` na submissão; `PUT /writing/submissions/{id}/draft` com `expected_version`
- [ ] ED-06 · `POST /writing/submissions/{id}/submit` com `Idempotency-Key`; mínimo de 20 palavras; cria a versão 1 e enfileira (depende de G; até lá, enfileira num stub)
- [ ] ED-07 · Texto bloqueado depois do envio
- [ ] ED-04 · Editor `textarea` com contagem de palavras e o limite orientativo
- [ ] ED-05 · Salvamento automático no padrão de `pages/PlanEditorPage.jsx:167,320-390` + cópia no `localStorage` com recuperação
- [ ] ED-08 · Variação por idade: fonte e instruções dos Anos Iniciais, confirmação ilustrada no envio
- [ ] Teste: salvamento concorrente em duas abas gera `version_conflict` sem perder texto

---

## G · Processamento assíncrono (3–4 dias)

- [ ] JB-01, JB-02 · Coleção `processing_jobs`, `ClaimLiteracyJob` com `FindOneAndUpdate` e lease, no desenho de `adapters/mongo/scan.go:376-396`, com `CrossTenant`
- [ ] JB-03 · Índice único em `idempotency_key` (`kind:version_id`)
- [ ] JB-04 · Retentativas com espera de 30 s, 2 min e 10 min; `dead` depois de 3; submissão `failed`
- [ ] JB-05 · `AIInvalidOutput` conta como tentativa, com no máximo uma nova chamada
- [ ] AV-09 · Estado `waiting_credits`: a tarefa não roda sem saldo e volta à fila quando houver liberação
- [ ] JB-06 · `go literacyJobs.Run(ctx)` em `main.go` ao lado de `scansSvc.Run`; `Wake()` no enfileiramento
- [ ] JB-07 · `trace_id` nos logs e no `ai_call_log`
- [ ] `POST /writing/submissions/{id}/retry` para o professor
- [ ] JB-08 · Polling de 5 s na tela da submissão
- [ ] T-JB1 · Idempotência: uma tarefa e uma cobrança
- [ ] T-JB2 · Três falhas → `dead`, `failed` e crédito devolvido
- [ ] T-JB3 · Dois workers, uma tarefa (integração com Mongo)

---

## H · Correção por IA (5–7 dias)

- [ ] AV-01, AV-02 · Porta `ports.TextEvaluationProvider` e tipos do contrato por critério e do bloco geral
- [ ] AV-03 · Prompt `adapters/ai/prompts/letramento-correcao.md` com o `isolamento.md`; tool use estrito; modelo no cabeçalho YAML
- [ ] AV-04 · Proibições no prompt: nota numérica, texto pronto, diagnóstico clínico
- [ ] AV-05 · Validação: critérios completos, nível existente, **citação literal no texto** (normalizando espaços e aspas), confiança entre 0 e 1
- [ ] AV-06 · Nota e nível só pelas funções de RB-07; qualquer campo de nota vindo da IA é ignorado
- [ ] AV-07 · `assessment_results` com `ai_output` imutável, `final` e `model_metadata` completo (provedor, modelo, prompt e hash, rubrica e versão, tokens, custo, trace)
- [ ] AV-08 · `needs_attention` por informação insuficiente, confiança abaixo de 0,6, fora do tema ou fora do gênero
- [ ] AV-09 · Cobrança no serviço, na hora de enfileirar, da franquia da escola no nome do professor dono da atividade; devolução em `dead`
- [ ] Implementação no `adapters/ai/fake.go` com respostas válidas e inválidas, para os testes
- [ ] T-AV1 · Tabela de validação da resposta
- [ ] T-AV2 · Nota da IA ignorada
- [ ] T-AV3 · Injeção de instrução no texto do aluno vai como dado citado
- [ ] Escolha do modelo com o conjunto D2 (Haiku contra Sonnet), registrando custo e concordância

---

## I · Revisão docente e feedback (5–7 dias)

- [ ] RV-01 · `GET /assessments/pending` com `needs_attention` primeiro
- [ ] RV-03 · `POST /assessments/{id}/review`: troca de nível, edição de texto, remoção de evidência, comentário; nota recalculada no backend; `published` final; correção depois de publicar cria uma revisão com motivo
- [ ] RV-04 · Auditoria (`app/audit/service.go:50`) com origem `ia` e os critérios alterados
- [ ] RV-05 · `POST /assessments/publish` em lote, recusando itens `needs_attention`
- [ ] RV-06 · `GET /assessments/{id}` do aluno devolve só `final` e só `published`
- [ ] RV-08 · Notificações: aluno no resultado publicado; professor agrupado por atividade
- [ ] Front RV-02 · Tela de revisão: texto com evidências destacadas por critério, painel de critérios editável, aba de imagens e da diferença da transcrição (a aba entra com F)
- [ ] Front RV-06, RV-07 · Tela de feedback do aluno por idade (nível com ícones do 1º ao 5º ano; nota e nível do 6º em diante) e o aviso fixo de IA revisada pelo professor
- [ ] T-RV1 · Troca de nível recalcula a nota, audita e preserva `ai_output`
- [ ] T-SEC2 · Aluno não lê `pending_review` nem `ai_output`

---

## J · Reescrita e histórico (3–4 dias)

- [ ] RE-01 · `POST /writing/submissions/{id}/versions` até `max_rewrites`, só depois da publicação
- [ ] RE-02 · Nova versão `rewrite` com avaliação nova; original intocada
- [ ] RE-03 · A avaliação da reescrita usa a `rubric_version` da original
- [ ] RE-04 · `GET /assessments/compare`: diferença palavra a palavra e a tabela de critérios com evolução e "dificuldade persistente"
- [ ] RE-05 · Histórico de versões e resultados para professor e aluno; coordenação só os publicados
- [ ] Front: editor de reescrita a partir da última versão; tela de comparação lado a lado
- [ ] T-RE1 · Rubrica da original mesmo depois de a rubrica mudar
- [ ] T-RE2 · Original idêntica depois de duas reescritas

---

## F · Produção manuscrita (5–7 dias)

### F1 · Upload (1–2 dias)

- [ ] MS-01 · `POST /writing/submissions/{id}/upload`: até 4 imagens de 15 MB ou 1 PDF de 20 MB e 4 páginas; magic bytes; PDF → imagem com `pkg/pdfimages`; reordenar páginas
- [ ] MS-02 · Store `"literacy-handwriting"` cifrado; `original_file_ids[]`
- [ ] MS-03 · Validação técnica (resolução mínima, imagem não escura nem branca) antes de gastar IA
- [ ] MS-04 · Envio pelo professor em nome do aluno, com `uploaded_by` e auditoria
- [ ] T-MS1 · Arquivo disfarçado de imagem → 422

### F2 · Transcrição (2–3 dias)

- [ ] MS-10 · Porta `ports.OCRProvider` e tipo `Transcription` com confiança por linha e trechos ilegíveis
- [ ] MS-11 · Implementação com imagem no Claude, no prompt `letramento-transcricao.md`, separado da correção
- [ ] MS-12 · Regra de transcrição literal, preservando a ortografia do aluno e marcando `[ilegível]`
- [ ] MS-13 · Confiança da submissão (mínimo das linhas; teto de 0,5 com `[ilegível]`); limiar provisório de 0,85
- [ ] MS-14 · Abaixo do limiar → `awaiting_validation`; acima → avaliação
- [ ] AV-10 · `FeatureLiteracyTranscription = "letramento_transcricao"` com peso provisório
- [ ] Tarefa `transcribe` na fila (G), encadeando `evaluate` quando a validação não for necessária
- [ ] T-MS2 · Limiar e rebaixamento por `[ilegível]`
- [ ] T-MS3 · Conjunto de 20 manuscritos com erros conhecidos: a ortografia original é preservada em pelo menos 90% (fora do CI)

### F3 · Validação (2 dias)

- [ ] MS-20 · `POST /writing/submissions/{id}/validate-transcription`: o aluno valida do 6º ano em diante; o professor, do 1º ao 5º
- [ ] MS-21 · Edição gera a versão `transcription_edited`; diferença guardada; sinalização acima de 15% das palavras
- [ ] MS-22 · Imagens originais na tela de revisão (`GET /writing/submissions/{id}/files/{n}`)
- [ ] Front: tela de envio por foto (câmera no celular, orientação de como fotografar), tela de validação com a imagem ao lado do texto, aba de imagens e diferença na revisão (RV-02)
- [ ] T-MS4 · Edição acima de 15% sinaliza a submissão

---

## K · Observabilidade, LGPD e retenção (2–3 dias)

- [ ] OB-01 · Todas as chamadas de IA do módulo no `recordCall` com a funcionalidade certa; conferir no painel de custos do backoffice
- [ ] OB-02 · Métricas em log: tempo por etapa, taxa de `dead`, de `awaiting_validation` e de `AIInvalidOutput` por motivo
- [ ] OB-03 · Concordância professor × IA por critério, calculada de `ai_output` × `final`; leitura no backoffice
- [ ] OB-04 · Purga das imagens de manuscrito no job de `main.go:925-937`; produções e feedbacks publicados na exportação de `app/privacy/export.go` (política final depende de D3)
- [ ] OB-05 · Limpeza de arquivo órfão, como em `app/fluency/service.go:221-235`
- [ ] OB-06 · Revisar os logs do módulo: nenhum texto de aluno, só ids e tamanhos
- [ ] T-SEC1 · Isolamento entre escolas e entre turmas; teste de vazamento do vigia de tenant cobrindo as coleções novas

---

## Verificação da Fase 1

- [ ] Aceite do PRD §19: o professor cria uma proposta; o aluno envia digital e manuscrito; o sistema processa e avalia; o professor revisa e publica
- [ ] T-Q1 · Qualidade da IA com o conjunto D2: concordância ≥ 70% no nível exato e ≥ 95% com diferença de até um nível por critério
- [ ] T-E2E1 · Fluxo digital completo com reescrita e comparação (`e2e/spec/letramento_producao.spec.ts`, mock da API)
- [ ] T-E2E2 · Fluxo manuscrito com baixa confiança e validação
- [ ] T-UX1 · Layout do editor, da revisão e do feedback com texto longo, texto vazio e 4 páginas, comparado com `CorrectionsPage`
- [ ] Rubricas reais (D1) carregadas no lugar da provisória
- [ ] Pesos de crédito definitivos (D4), com a escola-piloto 30 dias em `sombra` antes do modo ativo
- [ ] Cobertura de testes ≥ 90% nos pacotes novos (`Makefile:43-46`)
- [ ] Plano de QA com casos detalhados e verificação de layout das telas novas
- [ ] Documentação técnica atualizada (PRD §24, item 13)
