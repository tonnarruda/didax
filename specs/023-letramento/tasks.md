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

## A · Fundação (3–4 dias) · concluída em 10/12/2026, branch `feat/letramento-fundacao`

- [x] LF-03 · Recurso `Literacy` em `domain/access/access.go` com `contentRules`; incluído em `TestMatrix`
- [x] LF-04 · Código `letramento_not_allowed` (403); vigia `Require` em `app/letramento/service.go` (`require_test.go`)
- [x] LF-05 · Feature flag por escola (D-07): `School.LiteracyWriting` + `LiteracyWritingOn`, persistida no Mongo; `RequireWriting` em `app/letramento`; `literacyReady` em `httpapi/literacy.go`; endpoint do backoffice com auditoria; `features` na sessão; testes de domínio, de porta, de sessão e do backoffice
- [x] LF-10, LF-11 · "Produção Textual" (professor) e "Minhas produções" (aluno) no menu, com `module: 'fluencia'`
- [x] LF-13, LF-14 · Rotas atrás de `RequireModule` + `RequireFeature`; `filterLetramentoItems` e `hasFeature` com teste
- [x] Tela `pages/WritingHomePage.jsx`; interruptor "Produção Textual liberada" no `backoffice/LetramentoCard.jsx`
- Movidos para a entrega onde nascem: rotas `/v1/literacy` + tabela de donos + T-SEC3 + pacotes + coleções + `api/literacy.js` → B; telas de leitura da coordenação e direção (LF-12) → C e I

## B · Rubricas versionadas (3–5 dias) · concluída em 10/12/2026

- [x] LF-01, LF-02, T-SEC3 · Primeiras rotas `/v1/literacy/rubrics*` com `ownFluencia`, entrando por `literacyHandler` → `literacyReady`; na tabela de `modules_test.go`
- [x] LF-06 · Pacotes `domain/literacy` (um só, D-09) e `app/literacy`; `api/literacy.js` no front
- [x] Coleção `assessment_rubrics` com índices (único em tenant + rubric_id + version); rubricas DIDAX gravadas com `tenant_id = "didax"` (o domínio as vê com TenantID vazio), sem isenção no vigia de tenant
- [x] RB-01, RB-02 · `Rubric`, `Criterion`, `Level`; quatro níveis do PRD §8.2; validação
- [x] RB-03 · Edição = versão n+1, a anterior fica `retired` e legível; editar versão substituída dá 409
- [x] RB-05 · Duplicar (DIDAX ou da escola) para a escola; DIDAX não se edita; professor edita as próprias, administração todas
- [x] RB-07 · `Rubric.Score`: nota 0–10 (uma casa) com pesos e nível geral pela mediana
- [x] RB-04 · Seis rubricas DIDAX **provisórias** (`Provisional`), semeadas na subida, cobrindo toda série × gênero (teste garante). Trocar pelo texto de D1 antes da liberação
- [x] Front: aba "Rubricas" na Produção Textual (lista, detalhe com a tabela critério × nível, duplicar, editor que salva nova versão)
- [x] T-RB1, T-RB2 e testes de serviço, HTTP e integração Mongo (rodado contra Mongo efêmero)

## C · Propostas (5–7 dias) · concluída em 10/12/2026

- [x] LF-12 · Coordenação e direção leem as propostas da escola (rotas `/coordenador` e `/diretor`, item no menu); a gestão vê a Produção Textual sem precisar de turma de Português
- [x] PP-01, PP-02, PP-03 · `WritingPrompt` com lista fechada de gêneros por etapa, `expected_version` e 409; coleção `writing_prompts` com índices
- [ ] PP-04 · Imagens de referência: adiado para junto do upload da Entrega F (mesmo armazenamento)
- [x] PP-10, PP-11 · `TextGenerationProvider` + prompt `letramento-proposta.md` (Sonnet, tool use estrito); rascunho `ai` nunca publicado sem aprovação
- [x] PP-12 · Gênero e série são os pedidos; código BNCC inventado pela IA é descartado; o digitado pelo professor e inexistente dá 422 (regra F1-15); texto de apoio da IA sempre com a fonte "Texto gerado por IA para fins didáticos"
- [x] PP-13 · `letramento_proposta` (3 créditos, provisório) com `limitAI`, idempotência no front e rótulos no backoffice e no app
- [ ] PP-14 · Acompanhamento de qualidade da proposta gerada: não há padrão reaproveitável na geração de materiais; fica para a Fase 4 (indicadores)
- [x] PP-20, PP-21 · Biblioteca com busca e filtros; o professor vê as próprias e as compartilhadas aprovadas; copiar como rascunho
- [x] PP-22, PP-23 · BNCC pelo catálogo existente; sugestões da IA pendentes com aceitar e recusar
- [x] Front: aba "Propostas", modal "Gerar com IA" com custo, editor `pages/WritingPromptPage.jsx` (aprovar, copiar, arquivar, rubrica filtrada pela série e gênero)
- [x] Testes de domínio, serviço (ciclo, visibilidade, IA) e HTTP

## D · Atividades (3–4 dias) · concluída em 10/12/2026

- [x] AT-01, AT-02 · `Activity` com cópia congelada da proposta, versão da rubrica fixada, modos, prazo, entrega atrasada e reescritas (0–3); coleção `literacy_activities`
- [x] AT-03 · Só proposta aprovada e rubrica ativa e compatível; turma de outro professor dá 403 (administração publica em qualquer turma); aluno fora das turmas dá 422; série diferente vira aviso
- [x] AT-04 · Aluno só vê atividade publicada, aberta e direcionada a ele; prazo e atraso em `AcceptsSubmission`
- [x] AT-05 · Avisos `literacy_activity`, `literacy_feedback` e `literacy_pending`, ligados ao módulo; aviso para cada aluno na publicação
- [x] Rotas `/v1/literacy/activities*` (com atalho `publish: true`); front: modal "Publicar para turmas", aba "Atividades" (encerrar envios) e lista do aluno
- [ ] Recorte da coordenação por turmas atribuídas (`Actor.Scope`): hoje a coordenação vê a escola toda no Letramento. Ajustar junto com a Fase 4
- [x] Testes de domínio, serviço e HTTP

## E · Produção digital · concluída em 10/12/2026

- [x] ED-01, ED-02 · `Submission` (máquina de estados) e `Version` imutável com `tenant_id`; coleções `writing_submissions` (única por aluno e atividade) e `writing_versions`
- [x] ED-03, ED-05 · Rascunho em `draft_content` com `expected_version`; front com salvamento automático de 1500 ms, cópia no `localStorage` com "Recuperar" e aviso no `beforeunload`
- [x] ED-04, ED-08 · `textarea` com contagem de palavras e limite orientativo; fonte maior nos Anos Iniciais e confirmação no envio
- [x] ED-06, ED-07 · Envio com mínimo de 20 palavras, prazo e atraso; texto bloqueado depois do envio
- [x] Tela do aluno `pages/WritingActivityPage.jsx` (proposta, editor, situação, feedback, reescrita, comparação) e lista "Minhas produções"

## G · Processamento assíncrono · concluída em 10/12/2026

- [x] JB-01..03 · `processing_jobs` com posse por lease (`CrossTenant`), chave de idempotência única (`kind:versão`)
- [x] JB-04, JB-05 · Espera de 30 s, 2 min, 10 min; `dead` depois de 3; resposta inválida da IA morre na 2ª; produção em `failed`; "Tentar de novo" para o professor
- [x] AV-09 · `waiting_credits` sem saldo, tentando de novo a cada 10 min; cobrança da franquia da escola no nome do professor dono da atividade; devolução quando morre
- [x] JB-06, JB-07 · `go literacySvc.Run` no `main.go` com `Wake()`; uma linha de log por tarefa com `trace_id`, sem texto do aluno
- [x] JB-08 · Situação da tarefa na tela do professor (`job_status`); o aluno recarrega a página (sem polling ativo nesta versão)
- [x] T-JB1..3 (o T-JB3, dois workers, coberto no teste de integração do Mongo)

## H · Correção por IA · concluída em 10/12/2026

- [x] AV-01..04 · `TextEvaluationProvider` + `letramento-correcao.md` (Sonnet, provisório até D2), isolamento do texto do aluno, proibições no prompt
- [x] AV-05 · Validação: critérios completos e sem repetição, nível existente, confiança 0–1 e **citação literal no texto** (aspas e espaços normalizados)
- [x] AV-06, AV-07 · Nota só pela rubrica; `assessment_results` com `ai_output` imutável, `final` e `model_metadata`
- [x] AV-08 · `needs_attention` por informação insuficiente, confiança < 0,6, fuga de tema ou gênero e transcrição muito editada
- [ ] Escolha do modelo com o conjunto D2 (depende do insumo)

## I · Revisão docente e feedback · concluída em 10/12/2026

- [x] LF-12 · Coordenação e direção leem as correções publicadas
- [x] RV-01..05 · Fila "Correções pendentes" (atenção primeiro), revisão com nota recalculada, publicação, revisão pós-publicação com motivo, lote que pula quem pede atenção
- [x] RV-04 · Histórico da escola (`letramento.publicar`, `letramento.revisar`) com os critérios mudados em relação à IA
- [x] RV-06, RV-07 · O aluno vê só o publicado, sem `ai_output`, confiança ou motivos de atenção; sem nota do 1º ao 5º ano; aviso fixo de IA revisada
- [x] RV-08 · Aviso ao aluno na publicação; aviso ao professor agrupado por atividade, com contagem
- [x] Telas `pages/LiteracyReviewPage.jsx` e aba "Correções pendentes"

## J · Reescrita e histórico · concluída em 10/12/2026

- [x] RE-01..03 · Reescrita só depois da publicação e até o limite; versão nova `rewrite`; mesma versão de rubrica da atividade
- [x] RE-04, RE-05 · Comparação palavra a palavra e evolução por critério (`VersionCompare`); histórico de versões

## F · Produção manuscrita · concluída em 10/12/2026

- [x] MS-01..03 · Upload de até 4 fotos JPEG/PNG (15 MB) ou 1 PDF (20 MB, 4 páginas, convertido com `pkg/pdfimages`); tipo por conteúdo; resolução mínima de 1000 px e foto não toda escura ou branca; HEIC recusado (o PRD pede JPEG, PNG ou PDF)
- [x] MS-02 · Store `literacy-handwriting` cifrado; troca de fotos apaga as antigas; falha no meio apaga o que já subiu
- [x] MS-04 · API para o professor abrir a produção e enviar a foto por um aluno (`POST /activities/{id}/students/{student}/submission`)
- [ ] MS-04 · Botão "Enviar por um aluno" na tela da atividade: a API existe, falta a tela
- [x] MS-10..14 · `OCRProvider` + `letramento-transcricao.md` (literal, `[ilegível]`), confiança mínima com teto 0,5 se ilegível, limiar 0,85 provisório
- [x] MS-20..22 · Validação pelo aluno do 6º ano em diante e pelo professor do 1º ao 5º; edição acima de 15% sinaliza; fotos e diferença na revisão
- [ ] T-MS3 · Literalidade com 20 manuscritos reais (depende de D2)

## K · Observabilidade, LGPD e retenção · concluída em 10/12/2026

- [x] OB-01 · Toda chamada de IA do módulo com a funcionalidade certa no contexto (`usage.WithOrigin`)
- [x] OB-02 · Log estruturado por tarefa
- [ ] OB-03 · Indicador de concordância professor × IA no backoffice: os dados existem (`ai_output` × `final`, `ChangedFromAI`); a tela vai na Fase 4
- [x] OB-04 · Fotos apagadas no fim do ano letivo seguinte (`runHandwritingPurgeJob`); produções e feedbacks publicados na exportação LGPD
- [ ] OB-04 · Anonimização e exclusão do titular ainda não apagam as produções do Letramento (só a exportação foi ligada)
- [x] OB-05, OB-06 · Arquivo órfão apagado; logs só com ids e números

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


---

# Fase 2 · Redação ENEM · concluída em 10/12/2026 (spec: [spec-fase2-enem.md](spec-fase2-enem.md))

- [x] EN-01, EN-02 · Matriz ENEM como rubrica DIDAX do tipo `enem` (5 competências × 6 níveis, 0–200), provisória; total 0–1.000 calculado no backend; pontos por competência guardados
- [x] EN-03, EN-09 · Modo por série (formativo 9º, desenvolvimento 1º–2º EM, simulado 3º EM); o aluno do 9º ano não recebe pontos nem total (rótulos "Nível 0–5"); aviso de estimativa
- [x] EN-04 · Prompt `letramento-enem.md`, escolhido quando a rubrica é a matriz
- [x] EN-05 · Simulado com tempo de prova: relógio começa ao abrir; rascunho recusado depois do prazo + 30 s; cronômetro e envio automático no front
- [x] EN-06 · Banco de temas `enem_topics` (8 temas DIDAX provisórios, sem dados inventados) + temas da escola; "Usar tema" cria a proposta com a matriz
- [x] EN-07, EN-08 · Evolução do aluno (total e competências) e duas recomendações determinísticas para as competências mais fracas
- [x] EN-10 · Menu "Redação ENEM" (banco de temas, trilha), aba "Minha preparação ENEM" do aluno, tabela de competências no feedback, link da revisão para a evolução do aluno
- [x] T-EN1..6 (domínio, serviço e HTTP, inclusive o corte do 9º ano)
- [ ] Revisão pedagógica da matriz e dos temas contra a cartilha vigente (insumo D1)
- [ ] Envio automático do simulado no servidor quando o aluno fecha a aba antes do fim do tempo (hoje o envio automático é do front; o rascunho salvo fica, e o professor vê a produção em rascunho)


---

# Fase 3 · Fluência Leitora · concluída em 10/12/2026 (spec: [spec-fase3-fluencia.md](spec-fase3-fluencia.md))

- [x] FL-01 · Biblioteca `reading_texts` (5 textos DIDAX provisórios, 1º ao 5º ano) + textos da escola
- [x] FL-02 · Avaliação `reading_activities`: leitura simples ou teste de fluência (listas de palavras e pseudopalavras), questões de compreensão
- [x] FL-03 · Gravação por parte (até 90 s; 60 s no teste), áudio cifrado no store `literacy-reading-audio`, apagado em 90 dias; tarefa `recognize` na fila (sem crédito: não é IA da Anthropic)
- [x] FL-04 · `SpeechRecognitionProvider`: adaptador compatível com OpenAI (`STT_API_KEY`, `STT_BASE_URL`, `STT_MODEL`) testado contra servidor falso; sem chave, o professor conta ouvindo
- [x] FL-05, FL-06 · Alinhamento por distância de edição de palavras (trocas entre palavras parecidas custam menos; omissões do fim não contam), PCPM pela fórmula do PRD, precisão, expressividade estimada pelos tempos (D-12)
- [x] FL-07 · Perfil de leitor só no teste do 2º ano, pela tabela `caed-2023` (provisória); Pré-leitor exige confirmação do professor
- [x] FL-08 · Múltipla escolha corrigida na hora (resposta certa nunca vai ao aluno)
- [x] FL-09 · Revisão: ouvir, ajustar contagem com motivo (RN-020), confirmar perfil, publicar
- [x] FL-10 · Relatório da avaliação e histórico do aluno
- [x] FL-11 · Aba "Fluência leitora" (professor) e "Leituras" (aluno), gravador com microfone, texto marcado por palavra; o item antigo "Fluência" sai do menu com a flag ligada (D-11)
- [ ] Resposta curta de compreensão corrigida pelo professor (a múltipla escolha está pronta; a resposta curta é gravada mas não tem tela de correção)
- [ ] Escolha do provedor de fala com 20–30 gravações reais de crianças (D-03) e confirmação dos cortes com o CAEd (D-04)
- [ ] Desligar a Fluência antiga (`/v1/fluency-*`) depois da liberação da nova em todas as escolas


---

# Fase 4 · Inteligência Pedagógica · concluída em 10/12/2026 (decisão: D-13)

- [x] IP-01 · Perfil de aprendizagem (`GET /v1/literacy/students/{id}/progress`, `me` para o aluno): escrita por critério com nível e tendência, produções, leitura (PCPM, precisão, expressividade, perfil), ENEM, dificuldades, recomendações e intervenções
- [x] IP-02 · Quatro níveis de domínio (PRD §8.2) pela posição média do critério na rubrica da versão usada
- [x] IP-03 · Recomendações determinísticas de escrita, leitura e ENEM, com habilidade, evidência, justificativa, atividade e objetivo (PRD §8.3)
- [x] IP-04 · Intervenções `pedagogical_interventions`: aceitar, editar e aceitar, ou criar nova; situação planejada → em andamento → concluída ou cancelada, com histórico; encerrada não reabre
- [x] IP-05 · Indicadores da turma (`GET /v1/literacy/classes/{id}/progress`): participação, distribuição de níveis, critérios do mais difícil ao mais fácil, leitura média, perfis CAEd, médias ENEM, evolução mensal, alunos que precisam de acompanhamento
- [x] IP-06 · Intervenções da turma (`GET /v1/literacy/classes/{id}/interventions`) com o nome do aluno
- [x] IP-07 · Visão da escola (`GET /v1/literacy/overview`): gestão vê todas as turmas ativas; o professor vê as dele
- [x] IP-08 · Telas: "Evolução dos estudantes" (professor), "Evolução por turma" (coordenação e direção, só leitura), perfil do aluno com recomendações e intervenções, "Minha evolução" (aluno)
- [x] OB-03 · Concordância professor × IA por escola no backoffice (`GET /v1/backoffice/schools/{id}/letramento/agreement`, card Letramento)
- [x] T-IP1..5 (domínio, serviço, HTTP, Mongo real do repositório de intervenções, front)
- [x] QA no navegador (10/12/2026, API e Mongo locais, IA desligada): 8 casos, dois defeitos achados e corrigidos na rodada (recomendação aceita com a habilidade editada continuava em aberto; barra do critério sumia em 375 px), além de três ajustes de tela (rótulo do menu cortado, chip com a chave técnica, lista de dificuldades duplicada) e do desempate determinístico do "critério mais fraco"
- [x] D-14 · Tudo dentro do item "Letramento": seções com endereço próprio para os quatro papéis e redirecionamento dos endereços antigos
- [x] D-15 · Fluência antiga removida (front, back, flag de ambiente); resto mínimo só para a LGPD
- [x] D-16 · Redação ENEM pelo §7/§12: desempenho por turma (`GET /v1/literacy/enem/classes/{id}/progress`), redações e simulados aplicados, banco de temas completo, "Para fazer" e comparação para o aluno
- [x] Visão do aluno: envio de foto/PDF (escolha de entrega, câmera e arquivos, miniaturas, fotos enviadas visíveis), listas pela situação do aluno, evolução em abas, leitura com a própria gravação
- [x] Armazenamento local devolvia "octet-stream" para imagens e a leitura do manuscrito recusava a página (já estava na main)
- [x] D-17 · Sair da página entrega a redação digitada; entrega por inatividade (10 min)
- [x] D-18 · Correção por IA é ação do professor ("Corrigir com IA", por aluno e em lote)
- [x] Fila de correção em "Correções pendentes" (etapas, filtro por atividade, número na aba, "Publicar e abrir a próxima")
- [x] Mock local da IA (`cmd/mock-anthropic`)
- [x] D-19 · Correção com IA ou manual, escolhida no "Corrigir"; IA falhou → professor corrige
- [ ] Conferir se `fluency_attempts` está vazia em produção; se estiver, remover `LegacyReading` e o store `fluency-audio` (D-15)
- [x] Visão geral da coordenação e da direção (D-21): atenção agora, indicadores por turma, dificuldades por série
- [ ] Recorte da coordenação por turmas (`Scope`) na visão da escola (hoje a Visão geral exige a escola inteira e devolve 403 a quem tem recorte)
- [ ] Medir a visão da escola numa escola grande (D-13) antes de liberar para a rede
- [ ] Recusa de recomendação gravada (hoje vale só na tela)
