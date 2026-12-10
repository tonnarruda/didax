# PRD — DIDAX Letramento

Documento de requisitos do produto • DIDAX

- **Versão:** 2.0
- **Status:** Aprovado para planejamento de implementação
- **Produto:** DIDAX
- **Módulo comercial:** Letramento
- **Categoria:** Módulo adicional
- **Compatibilidade:** Todos os planos DIDAX
- **Público-alvo:** Educação Infantil ao Ensino Médio
- **Backend:** Go
- **Banco:** MongoDB
- **Arquitetura:** Modular, com processamento assíncrono
- **Plataforma:** Web responsiva

---

## 1. Visão geral do produto

### 1.1 Nome e posicionamento

**Nome comercial:** DIDAX Letramento

**Descrição comercial:** Para desenvolver e acompanhar a evolução da leitura e da escrita dos alunos.

O DIDAX Letramento é uma solução educacional para avaliação, desenvolvimento e acompanhamento contínuo das competências de leitura, compreensão, interpretação e produção textual. Combina inteligência artificial, avaliações pedagógicas e acompanhamento individualizado para ajudar escolas e professores a identificar dificuldades e promover a evolução dos estudantes.

### 1.2 Estrutura do módulo

O módulo será dividido em quatro áreas funcionais:

1. Fluência Leitora.
2. Produção Textual.
3. Redação ENEM.
4. Inteligência Pedagógica e Evolução.

As áreas terão funcionalidades próprias, mas compartilharão dados pedagógicos e o histórico de desenvolvimento do estudante.

### 1.3 Problema que o produto resolve

As escolas enfrentam dificuldades para avaliar individualmente a leitura, identificar dificuldades de compreensão, corrigir grandes volumes de redações, padronizar critérios, acompanhar a evolução da escrita, preparar estudantes para avaliações externas e transformar avaliações em ações pedagógicas.

### 1.4 Objetivo principal

Desenvolver uma plataforma que acompanhe a evolução das competências de leitura e escrita do estudante desde a Educação Infantil até o Ensino Médio.

### 1.5 Objetivos específicos

- Avaliar fluência leitora, compreensão e interpretação textual.
- Medir precisão e velocidade de leitura e analisar aspectos de expressividade.
- Criar e aplicar atividades de produção textual.
- Receber redações digitais e manuscritas.
- Transcrever textos manuscritos utilizando OCR.
- Corrigir produções textuais com IA e rubricas pedagógicas.
- Permitir revisão e reescrita.
- Implementar preparação progressiva para o ENEM.
- Avaliar redações pelas cinco competências oficiais.
- Acompanhar evolução individual e coletiva.
- Recomendar intervenções pedagógicas.

### 1.6 Princípios do produto

1. A avaliação deve respeitar a etapa escolar.
2. A IA deve apoiar o professor, não substituí-lo.
3. Toda avaliação precisa apresentar critérios e evidências.
4. O estudante deve receber feedback construtivo.
5. A evolução deve ser acompanhada ao longo do tempo.
6. Resultados só devem ser comparados quando as avaliações forem pedagogicamente equivalentes.
7. O sistema deve diferenciar avaliação formativa de preparação para exames.
8. O produto deve atender tanto ao desenvolvimento da alfabetização quanto à preparação para o ENEM.

---

## 2. Modelo comercial

O DIDAX Letramento será comercializado como módulo adicional.

### 2.1 Regras comerciais

- Não será um novo plano de assinatura.
- Poderá ser contratado por escolas de qualquer nível.
- Será compatível com Essencial, Engajamento e Vida Escolar.
- A contratação será controlada pelas permissões da escola.
- As funcionalidades respeitarão o licenciamento contratado.

### 2.2 Apresentação comercial

**Letramento** — Para desenvolver e acompanhar a evolução da leitura e da escrita dos alunos.

Inclui:

- Avaliação de fluência leitora.
- Compreensão e interpretação textual.
- Produção textual e redação com IA.
- Correção inteligente de redações.
- Preparação progressiva para o ENEM.
- Acompanhamento da evolução em leitura e escrita.

---

## 3. Público-alvo e personas

### 3.1 Professor

Responsável por criar atividades, acompanhar avaliações e orientar estudantes. Poderá criar atividades, gerar propostas com IA, selecionar textos, aplicar avaliações, consultar correções, revisar resultados, publicar feedback, acompanhar evolução e recomendar atividades.

### 3.2 Estudante

Poderá consultar atividades, realizar avaliações de leitura, gravar áudio, responder questões, produzir textos digitalmente, enviar redações manuscritas, consultar feedback, reescrever produções e acompanhar sua evolução.

### 3.3 Coordenação pedagógica

Poderá consultar indicadores por turma, acompanhar evolução, identificar dificuldades recorrentes, consultar resultados de redação, acompanhar preparação ENEM e intervenções pedagógicas.

### 3.4 Administrador escolar

Poderá habilitar o módulo conforme licença, gerenciar acessos, configurar turmas, gerenciar professores e consultar indicadores institucionais.

---

## 4. Organização pedagógica

O sistema deverá adaptar atividades e critérios de avaliação de acordo com a etapa escolar.

### 4.1 Educação Infantil

**Objetivo:** desenvolver linguagem oral, escuta, vocabulário e aproximação com a linguagem escrita.

**Competências:** oralidade, escuta, vocabulário, consciência fonológica, imaginação, narrativa oral e escrita espontânea.

**Atividades:** contar e recontar histórias, criar narrativas a partir de imagens, identificar sons e rimas, reconhecer letras, relacionar imagens e palavras e registrar desenhos e primeiras manifestações de escrita.

**Regras:** não utilizar correção convencional de redação; não atribuir nota ENEM; não tratar dificuldades como diagnósticos clínicos; priorizar observação e acompanhamento do desenvolvimento.

### 4.2 Ensino Fundamental — Anos Iniciais

**1º ano**

- Leitura: reconhecimento de letras, relação grafema-fonema, leitura de palavras e decodificação inicial.
- Escrita: letras, sílabas, palavras, frases simples e escrita espontânea.

**2º ano**

- Leitura: decodificação, precisão, fluência inicial e compreensão de textos curtos.
- Escrita: construção de frases, pequenos textos, narrativas simples e ortografia inicial.

**3º ano**

- Leitura: fluência, compreensão, localização de informações e inferências simples.
- Escrita: narrativas, descrições, relatos e organização textual.

**4º ano**

- Leitura: interpretação, inferência, vocabulário contextual e ideias principais.
- Escrita: diferentes gêneros, organização de parágrafos, coerência e revisão ortográfica.

**5º ano**

- Leitura: compreensão aprofundada, leitura crítica inicial e interpretação de diferentes gêneros.
- Escrita: textos organizados, narrativas, relatos, resumos e introdução à argumentação.

### 4.3 Ensino Fundamental — Anos Finais

- **6º ano:** compreensão textual, identificação de informações, inferência, produção narrativa, descrição e organização de parágrafos.
- **7º ano:** análise de diferentes gêneros, argumentação inicial, produção de textos de opinião e inferência.
- **8º ano:** leitura crítica, identificação de argumentos, construção de tese, coerência, coesão e produção argumentativa.
- **9º ano:** leitura crítica, argumentação estruturada, construção de tese, introdução, desenvolvimento e conclusão, repertório sociocultural, produção dissertativo-argumentativa e introdução progressiva às competências do ENEM.

O 9º ano deverá possuir uma trilha específica de preparação para redação ENEM. A avaliação será formativa e contextualizada, sem exigir o domínio completo esperado de um concluinte do Ensino Médio.

### 4.4 Ensino Médio

- **1º ano** — consolidar a estrutura dissertativo-argumentativa: interpretação de temas, tese, argumentos, introdução, desenvolvimento, conclusão, repertório sociocultural, coesão, coerência e introdução às cinco competências.
- **2º ano** — aperfeiçoar argumentação: repertório produtivo, argumentação aprofundada, desenvolvimento de parágrafos, articulação de argumentos, coesão, proposta de intervenção e simulados.
- **3º ano** — preparação ENEM: simulados completos, temas sociais, produção dentro do tempo de prova, avaliação pelas cinco competências, gestão do tempo, análise de desempenho, repertório, proposta de intervenção e reescrita.

---

## 5. Área 1 — Fluência Leitora

### 5.1 Objetivo

Avaliar e acompanhar a capacidade do estudante de realizar leitura oral, considerando precisão, velocidade, expressividade e compreensão.

### 5.2 Biblioteca de leitura

**Metadados:** título, conteúdo, autor, fonte, gênero textual, etapa, ano escolar, nível de dificuldade, extensão e habilidades curriculares.

**Funcionalidades:** pesquisar e filtrar textos, associar textos a atividades, criar textos próprios e utilizar textos gerados por IA sujeitos à revisão.

### 5.3 Avaliação de leitura

Fluxo:

1. Professor seleciona um texto.
2. Configura a avaliação.
3. Disponibiliza para a turma.
4. Estudante acessa a atividade.
5. Autoriza o microfone.
6. Realiza a leitura em voz alta.
7. Grava o áudio.
8. Envia a gravação.
9. Sistema processa o áudio.
10. Sistema gera indicadores.
11. Professor consulta o resultado.

### 5.4 Indicadores

- **Precisão:** palavras corretas, omissões, substituições, adições e palavras não reconhecidas.
- **Velocidade:** palavras corretas por minuto (PCPM), calculadas por (palavras totais − palavras incorretas) / tempo em minutos.
- **Expressividade:** estimativas de ritmo, pausas, entonação e prosódia.
- **Compreensão:** questões de múltipla escolha, resposta curta, resposta aberta, inferência, interpretação e localização de informações.

### 5.5 Regras de negócio

- Comparar a leitura com o texto de referência.
- Registrar o tempo.
- Distinguir falha de reconhecimento de fala de erro efetivo de leitura.
- Sinalizar gravações de baixa qualidade.
- Permitir revisão quando houver incerteza.
- Permitir consulta à gravação conforme permissões e política de retenção.
- Não utilizar velocidade isoladamente para determinar competência leitora.

---

## 6. Área 2 — Produção Textual

### 6.1 Objetivo

Oferecer ambiente para criação, aplicação, avaliação e acompanhamento de produções textuais.

### 6.2 Criação de propostas

O professor poderá criar propostas manualmente ou com IA.

**Configurações:** título, tema, descrição, etapa, ano, gênero textual, objetivo pedagógico, instruções, extensão orientativa, prazo, habilidades curriculares, rubrica, textos motivadores e imagens de referência.

### 6.3 Geração por IA

A IA deverá respeitar etapa, gênero, habilidades, linguagem apropriada e instruções claras; evitar temas inadequados e não inventar referências curriculares. O professor deverá aprovar o conteúdo antes da publicação.

### 6.4 Modalidades de produção

- **Digital:** editor de texto, contagem de palavras, salvamento automático, recuperação de rascunhos, envio e histórico de versões.
- **Manuscrita:** upload JPEG, PNG ou PDF; validação, processamento de imagem, OCR, transcrição, cálculo de confiança e validação humana quando necessária.
- **Híbrida:** aplicação impressa com recebimento, processamento e avaliação pelo DIDAX.

### 6.5 Correção inteligente

Avaliar adequação ao tema e gênero, estrutura, coerência, coesão, vocabulário, ortografia, gramática, pontuação, argumentação e autoria, conforme etapa e gênero.

### 6.6 Feedback

Apresentar pontos positivos, dificuldades, evidências no texto, sugestões, próximos passos e orientações para reescrita. O feedback deve ser construtivo e adequado à idade. A IA não deverá entregar uma redação pronta como substituição da produção do estudante.

### 6.7 Reescrita

Preservar a versão original, registrar versões subsequentes, comparar alterações, identificar melhorias e dificuldades persistentes, permitir nova avaliação e apresentar evolução por critério.

---

## 7. Área 3 — Redação ENEM

### 7.1 Objetivo

Implementar trilha progressiva de preparação para a redação do ENEM, do 9º ano do Ensino Fundamental ao 3º ano do Ensino Médio.

### 7.2 Organização da trilha

**9º ano — Introdução à redação ENEM**

- Compreensão de temas sociais.
- Identificação de problemas.
- Construção de ponto de vista.
- Introdução e tese.
- Desenvolvimento de argumentos.
- Organização de parágrafos e conclusão.
- Introdução às cinco competências.

Temas adequados à idade, textos motivadores acessíveis, exercícios progressivos e feedback formativo. Os cinco eixos de competência podem orientar a aprendizagem, mas a pontuação não deverá ser apresentada como previsão confiável da nota oficial.

**1º ano — Desenvolvimento:** interpretação da proposta, tese, argumentação, estrutura, coesão, repertório sociocultural e proposta de intervenção inicial.

**2º ano — Aperfeiçoamento:** repertório produtivo, argumentação aprofundada, seleção de informações, articulação de argumentos, coesão avançada, proposta de intervenção, revisão e simulados.

**3º ano — Preparação ENEM:** simulados completos, temas sociais, produção no tempo de prova, avaliação por competência, gestão do tempo, análise de desempenho e plano de melhoria.

### 7.3 Cinco competências oficiais

- **C1 — Domínio da modalidade escrita formal:** ortografia, gramática, sintaxe, construção dos períodos e registro formal.
- **C2 — Compreensão da proposta e repertório:** compreensão do tema, adequação ao gênero, desenvolvimento temático, repertório sociocultural e relação com a argumentação.
- **C3 — Seleção e organização de argumentos:** tese, organização, progressão das ideias, consistência e autoria.
- **C4 — Mecanismos linguísticos:** conectivos, operadores argumentativos, referenciação e articulação entre períodos e parágrafos.
- **C5 — Proposta de intervenção:** ação, agente, meio ou modo, efeito ou finalidade, detalhamento e respeito aos direitos humanos.

### 7.4 Pontuação

Cada competência poderá receber 0, 40, 80, 120, 160 ou 200 pontos. Pontuação máxima: 1.000 pontos.

### 7.5 Regras por série

- **Avaliação formativa — 9º ano:** critérios adaptados, prioridade ao feedback e sem apresentar a pontuação como equivalente à avaliação oficial.
- **Avaliação de desenvolvimento — 1º e 2º anos:** cinco competências, acompanhamento da progressão e pontuação estimada quando apropriado.
- **Simulado ENEM — 3º ano:** matriz vigente, cinco competências, pontuação estimada de 0 a 1.000, dificuldades recorrentes e evolução.

A interface deverá identificar claramente que a pontuação é estimativa do DIDAX, não nota oficial do Inep.

### 7.6 Simulados

**Configurações:** tema, textos motivadores, tempo, extensão orientativa, gênero, série e critérios.

**Funcionalidades:** cronômetro, editor, salvamento automático, controle de envio, bloqueio após entrega, correção, resultado e histórico.

### 7.7 Comparação de simulados

Comparar notas totais e competências, identificar evolução e dificuldades recorrentes, comparar versões e recomendar atividades. Não afirmar que a nota estimada representa a nota futura do estudante no ENEM.

### 7.8 Banco de temas

**Metadados:** tema, contextualização, etapa, ano, área temática, textos motivadores, fonte, data, habilidades e dificuldade.

A IA deverá evitar dados, referências e notícias inventadas, reprodução indevida de conteúdo protegido e temas inadequados à faixa etária.

### 7.9 Atualização da matriz

Versionar competências e rubricas, utilizar cartilha oficial vigente, registrar ano da matriz, preservar resultados anteriores e não alterar avaliações concluídas retroativamente.

---

## 8. Área 4 — Inteligência Pedagógica e Evolução

### 8.1 Perfil de aprendizagem

Cada estudante terá perfil consolidado com avaliações, habilidades, níveis de domínio, dificuldades, evolução de leitura e escrita, resultados ENEM, intervenções e recomendações.

### 8.2 Níveis de domínio

Quatro níveis configuráveis: Inicial, Em desenvolvimento, Adequado e Avançado. A interpretação dependerá da etapa e da rubrica aplicada.

### 8.3 Recomendações pedagógicas

A IA poderá recomendar exercícios de interpretação, parágrafos, vocabulário, coesão, tese, argumentos, revisão gramatical e intervenção. Cada recomendação deverá conter habilidade, evidência, justificativa, atividade e objetivo. O professor poderá aceitar, editar ou rejeitar.

### 8.4 Indicadores

- **Leitura:** palavras corretas por minuto, precisão, expressividade e compreensão.
- **Escrita:** coerência, coesão, vocabulário, ortografia, gramática e estrutura.
- **ENEM:** nota estimada, desempenho por competência, evolução, dificuldades e recomendações.

### 8.5 Indicadores coletivos

Desempenho por turma e habilidade, distribuição de níveis, evolução temporal, participação, desempenho em redação e competências com maiores dificuldades.

---

## 9. Integração curricular

### 9.1 BNCC

Relacionar atividades a etapa, ano ou grupo etário, componente curricular, campo de atuação, unidade temática quando aplicável, objeto de conhecimento, código, descrição oficial, fonte e versão. Associação manual ou recomendação de IA sujeita à validação.

### 9.2 SAEB

Permitir associação independente com matrizes e descritores do SAEB. Não confundir habilidades BNCC, descritores SAEB, critérios ENEM e rubricas próprias DIDAX.

### 9.3 ENEM

Manter estrutura curricular e avaliativa independente da BNCC, preservando as cinco competências e descrições conforme edição vigente.

### 9.4 Currículos adicionais

Permitir futuras associações com currículos estaduais, municipais e institucionais.

---

## 10. Requisitos funcionais

### Épico A — Gestão de atividades

- **RF-001:** Criar atividade de leitura e escrita.
- **RF-002:** Gerar atividade com IA a partir de parâmetros pedagógicos.
- **RF-003:** Biblioteca com pesquisa, filtros e reutilização.
- **RF-004:** Publicar atividades para turmas e estudantes.
- **RF-005:** Associar atividades a habilidades e referências curriculares.

### Épico B — Produção textual

- **RF-006:** Editor digital.
- **RF-007:** Upload manuscrito.
- **RF-008:** Transcrição de manuscrito via OCR.
- **RF-009:** Revisão de transcrições com baixa confiança.
- **RF-010:** Correção inteligente por rubrica.
- **RF-011:** Feedback pedagógico.
- **RF-012:** Reescrita.
- **RF-013:** Histórico de versões.

### Épico C — Redação ENEM

- **RF-014:** Trilha progressiva do 9º ano ao 3º ano.
- **RF-015:** Implementar cinco competências.
- **RF-016:** Resultado por competência.
- **RF-017:** Pontuação total de até 1.000 nos modos apropriados.
- **RF-018:** Criação de simulados.
- **RF-019:** Cronômetro.
- **RF-020:** Banco de temas.
- **RF-021:** Histórico e comparação.
- **RF-022:** Recomendações por competência.

### Épico D — Fluência Leitora

- **RF-023:** Biblioteca de textos.
- **RF-024:** Gravação de leitura.
- **RF-025:** Reconhecimento de fala.
- **RF-026:** Identificação de palavras corretas e incorretas quando possível.
- **RF-027:** Cálculo de velocidade.
- **RF-028:** Estimativa de expressividade.
- **RF-029:** Questões de compreensão.
- **RF-030:** Histórico de avaliações.

### Épico E — Inteligência Pedagógica

- **RF-031:** Perfil individual.
- **RF-032:** Níveis de domínio.
- **RF-033:** Recomendações.
- **RF-034:** Indicadores individuais.
- **RF-035:** Indicadores coletivos.
- **RF-036:** Histórico de intervenções.

---

## 11. Regras de negócio

- **RN-001:** Acesso depende da licença institucional.
- **RN-002:** Dados vinculados à instituição.
- **RN-003:** Estudantes acessam somente atividades disponibilizadas.
- **RN-004:** Professores consultam somente estudantes e turmas autorizados.
- **RN-005:** Avaliações concluídas preservam a versão original.
- **RN-006:** Rubricas são versionadas.
- **RN-007:** Alterações de rubrica não modificam avaliações anteriores.
- **RN-008:** Avaliações de IA possuem rastreabilidade.
- **RN-009:** Resultados incertos permitem revisão.
- **RN-010:** Professor pode revisar antes de publicar feedback.
- **RN-011:** Redação considera etapa e gênero.
- **RN-012:** Trilha ENEM progride por ano escolar.
- **RN-013:** Nota estimada não é nota oficial.
- **RN-014:** Ausência de avaliação não representa baixo desempenho.
- **RN-015:** Comparações consideram equivalência pedagógica.
- **RN-016:** IA não realiza diagnósticos clínicos.
- **RN-017:** Transcrição manuscrita possui indicador de confiança.
- **RN-018:** Arquivos respeitam política de retenção.
- **RN-019:** Recomendações que exigem decisão docente não são aplicadas automaticamente.
- **RN-020:** Alterações manuais em avaliações são registradas.

---

## 12. Experiência do usuário

### 12.1 Menu do professor

Visão geral; Fluência Leitora; Produção Textual; Redação ENEM; Atividades; Correções pendentes; Evolução dos estudantes; Relatórios.

### 12.2 Menu do estudante

Minhas atividades; Minhas leituras; Minhas produções; Minha preparação ENEM quando aplicável; Meus feedbacks; Minha evolução.

### 12.3 Menu da coordenação

Visão geral; Indicadores de leitura; Indicadores de escrita; Indicadores ENEM; Evolução por turma; Estudantes que precisam de acompanhamento; Intervenções pedagógicas.

### 12.4 Interface por idade

- **Educação Infantil e Anos Iniciais:** interface visual, instruções simples, elementos intuitivos, pouco texto e orientações passo a passo.
- **Anos Finais:** navegação independente, orientações pedagógicas, indicadores e feedback detalhado.
- **Ensino Médio:** ambiente de redação, simulados, cronômetro, competências, indicadores e histórico.

---

## 13. Arquitetura técnica

### 13.1 Diretrizes

Utilizar arquitetura existente do DIDAX: Go, MongoDB, API REST, workers assíncronos, processamento independente de arquivos e camada de integração com IA. Não criar microsserviços sem necessidade comprovada; começar com módulos bem delimitados no backend existente.

### 13.2 Componentes

- **Literacy Module:** coordenação do módulo.
- **Reading Module:** fluência e compreensão.
- **Writing Module:** produção textual.
- **ENEM Module:** preparação e simulados.
- **Assessment Engine:** avaliação e rubricas.
- **AI Gateway:** integração com IA.
- **OCR Processor:** transcrição.
- **Speech Processor:** áudio.
- **Curriculum Module:** BNCC e SAEB.
- **Progress Module:** evolução.
- **Notification Module:** notificações.

### 13.3 Integração com IA

Criar interfaces independentes de fornecedores: `TextGenerationProvider`, `TextEvaluationProvider`, `OCRProvider` e `SpeechRecognitionProvider`. Permitir substituição de fornecedores sem modificar regras de negócio.

### 13.4 Processamento assíncrono

**Fluxo:** receber submissão; validar autorização; persistir; armazenar arquivo temporariamente quando aplicável; criar tarefa; executar OCR; validar confiança; executar avaliação; validar resultado estruturado; persistir avaliação; atualizar status; notificar usuários autorizados.

O processamento deverá possuir retentativas controladas, idempotência, tratamento de falhas, dead-letter ou equivalente e rastreabilidade por identificador de tarefa.

### 13.5 Arquivos

Imagens e gravações serão tratadas como arquivos temporários de processamento, respeitando necessidades pedagógicas e legais de retenção. A política será configurável e documentada. Evitar cópias redundantes sem finalidade.

### 13.6 Observabilidade

Logs estruturados, métricas de processamento, rastreamento, tempo de resposta, taxa de falha, custo por avaliação, OCR e áudio, retentativas e falhas por fornecedor.

---

## 14. Modelo de dados — MongoDB

Coleções iniciais:

| Coleção | Responsabilidade |
|---|---|
| `literacy_activities` | Atividades |
| `reading_texts` | Biblioteca de textos |
| `reading_attempts` | Tentativas de leitura |
| `writing_prompts` | Propostas |
| `writing_submissions` | Submissões |
| `writing_versions` | Versões |
| `assessment_rubrics` | Rubricas |
| `assessment_results` | Avaliações |
| `enem_topics` | Temas ENEM |
| `enem_simulations` | Simulados |
| `curriculum_skills` | Habilidades curriculares |
| `student_learning_profiles` | Perfil de aprendizagem |
| `pedagogical_interventions` | Intervenções |
| `processing_jobs` | Processamento assíncrono |

### 14.1 WritingSubmission

**Campos:** `_id`, `tenant_id`, `student_id`, `class_id`, `activity_id`, `input_type`, `status`, `original_file_id`, `transcription`, `transcription_confidence`, `current_version_id`, `created_at` e `submitted_at`.

**Tipos:** `digital`, `handwritten`.

**Status:** `draft`, `submitted`, `processing`, `awaiting_validation`, `evaluating`, `completed` e `failed`.

### 14.2 WritingVersion

**Campos:** `_id`, `submission_id`, `version_number`, `content`, `word_count`, `source` e `created_at`.

### 14.3 AssessmentResult

**Campos:** `_id`, `tenant_id`, `student_id`, `submission_id`, `version_id`, `rubric_id`, `rubric_version`, `criteria_results`, `overall_score`, `mastery_level`, `feedback`, `evidence`, `model_metadata`, `review_status`, `reviewed_by` e `created_at`.

### 14.4 ReadingAttempt

**Campos:** `_id`, `tenant_id`, `student_id`, `activity_id`, `reference_text_id`, `audio_file_id`, `duration_seconds`, `total_words`, `correct_words`, `incorrect_words`, `words_per_minute`, `accuracy`, `prosody_result`, `comprehension_result`, `processing_status` e `created_at`.

### 14.5 ENEMAssessment

**Campos:** `_id`, `tenant_id`, `student_id`, `submission_id`, `school_year`, `assessment_mode`, `matrix_version`, `competency_1` a `competency_5`, `total_score`, `feedback`, `evidence`, `confidence` e `created_at`.

### 14.6 Regras de persistência

Toda entidade institucional deve possuir `tenant_id`; referências devem utilizar identificadores explícitos; avaliações concluídas não devem ser sobrescritas; versões preservadas; rubricas versionadas; resultados com metadados do modelo; índices orientados aos padrões de consulta; dados consolidados reconstruíveis a partir das avaliações originais.

---

## 15. Contratos de API

Os endpoints são propostas iniciais e devem respeitar os padrões existentes no DIDAX.

### 15.1 Atividades

- `POST /api/v1/literacy/activities`
- `GET /api/v1/literacy/activities`
- `GET /api/v1/literacy/activities/{id}`
- `PUT /api/v1/literacy/activities/{id}`
- `POST /api/v1/literacy/activities/{id}/publish`

### 15.2 Produção textual

- `POST /api/v1/literacy/writing/prompts`
- `GET /api/v1/literacy/writing/prompts`
- `GET /api/v1/literacy/writing/prompts/{id}`
- `POST /api/v1/literacy/writing/submissions`
- `POST /api/v1/literacy/writing/submissions/{id}/upload`
- `POST /api/v1/literacy/writing/submissions/{id}/submit`
- `GET /api/v1/literacy/writing/submissions/{id}`
- `POST /api/v1/literacy/writing/submissions/{id}/versions`
- `POST /api/v1/literacy/writing/submissions/{id}/validate-transcription`

### 15.3 Avaliações

- `POST /api/v1/literacy/assessments`
- `GET /api/v1/literacy/assessments/{id}`
- `POST /api/v1/literacy/assessments/{id}/review`

### 15.4 Fluência

- `POST /api/v1/literacy/reading/activities`
- `POST /api/v1/literacy/reading/attempts`
- `POST /api/v1/literacy/reading/attempts/{id}/audio`
- `GET /api/v1/literacy/reading/attempts/{id}`

### 15.5 ENEM

- `GET /api/v1/literacy/enem/topics`
- `POST /api/v1/literacy/enem/simulations`
- `GET /api/v1/literacy/enem/simulations`
- `POST /api/v1/literacy/enem/simulations/{id}/start`
- `POST /api/v1/literacy/enem/simulations/{id}/submit`
- `GET /api/v1/literacy/enem/assessments/{id}`
- `GET /api/v1/literacy/enem/students/{student_id}/progress`

### 15.6 Evolução

- `GET /api/v1/literacy/students/{id}/progress`
- `GET /api/v1/literacy/classes/{id}/progress`
- `GET /api/v1/literacy/classes/{id}/interventions`

---

## 16. Motor de avaliação por IA

### 16.1 Objetivo

Avaliar produções textuais e gerar resultados estruturados.

### 16.2 Fluxo

Receber submissão; identificar atividade, etapa, gênero e rubrica; validar conteúdo; executar avaliação por critério; identificar evidências; validar resposta; calcular resultado; persistir; disponibilizar para revisão.

### 16.3 Contrato de avaliação

Cada critério deverá retornar nome, pontuação, nível, evidências, justificativa, feedback e confiança.

### 16.4 Regras obrigatórias

- O modelo não calcula sozinho a nota final.
- O backend calcula a pontuação.
- A IA não inventa evidências ou referências.
- A IA sinaliza insuficiência de informação.
- A IA considera a etapa escolar.
- A avaliação utiliza rubrica versionada.
- Resultados possuem rastreabilidade.

### 16.5 Avaliação ENEM

Utilizar prompt e rubrica específicos, avaliando cada competência separadamente. Retornar pontuação, justificativa, trechos de evidência, pontos positivos, problemas e sugestões. O backend calcula a pontuação total. A avaliação é estimativa pedagógica, não correção oficial do Inep.

---

## 17. Requisitos não funcionais

- **RNF-001 — Segurança:** autenticação, autorização por perfil, isolamento institucional, validação no backend, comunicação criptografada, proteção de arquivos e registro de operações sensíveis.
- **RNF-002 — LGPD:** minimização de dados, finalidade definida, retenção documentada, controle de acesso, proteção de gravações e imagens, transparência sobre IA, gestão de fornecedores, atendimento aos direitos dos titulares e melhor interesse de crianças e adolescentes.
- **RNF-003 — Performance:** consultas comuns p95 inferior a 500 ms; escritas simples p95 inferior a 1 segundo; IA assíncrona; upload desacoplado da avaliação; workers escaláveis.
- **RNF-004 — Disponibilidade:** meta inicial de 99,5% mensal.
- **RNF-005 — Escalabilidade:** OCR, áudio e IA processados independentemente.
- **RNF-006 — Acessibilidade:** navegação por teclado, contraste adequado, leitores de tela, instruções claras, interface adaptada à idade e consideração de necessidades específicas.

---

## 18. Métricas de sucesso

- **Adoção:** professores ativos, estudantes ativos, atividades criadas, avaliações realizadas, taxa de conclusão e redações submetidas.
- **Operação:** tempo médio de processamento, sucesso do OCR, taxa de falhas, tempo de correção, avaliações revisadas, custo por avaliação e custo por aluno ativo.
- **Aprendizagem:** evolução da precisão leitora, velocidade, compreensão, critérios de escrita, competências ENEM, taxa de reescrita, melhoria entre versões e habilidades desenvolvidas.

Métricas de aprendizagem devem utilizar avaliações comparáveis e contextualizadas.

---

## 19. Plano de implementação

### Fase 1 — Fundação e Produção Textual

**Entregas:** estrutura do módulo, licenciamento, permissões, gestão de propostas, biblioteca, editor digital, upload manuscrito, OCR, transcrição, validação, rubricas, correção por IA, feedback, revisão docente, reescrita, histórico e integração inicial BNCC.

**Aceite:** professor cria proposta; estudante envia produção digital ou manuscrita; sistema processa e avalia; professor revisa e disponibiliza resultado.

### Fase 2 — Redação ENEM

**Entregas:** trilha do 9º ao 3º ano, estrutura dissertativo-argumentativa, cinco competências, rubricas versionadas, banco de temas, textos motivadores, avaliação por competência, pontuação estimada, simulados, cronômetro, histórico, relatórios e recomendações.

**Aceite:** estudante realiza redação, recebe avaliação por competência, consulta feedback e acompanha evolução.

### Fase 3 — Fluência Leitora

**Entregas:** biblioteca, atividades, gravação, reconhecimento de fala, identificação de erros, velocidade, precisão, expressividade, compreensão e relatórios.

**Aceite:** professor aplica avaliação e consulta indicadores.

### Fase 4 — Inteligência Pedagógica

**Entregas:** perfil individual, evolução longitudinal, indicadores por habilidade, recomendações, intervenções, painel da coordenação e relatórios coletivos.

**Aceite:** coordenação identifica dificuldades coletivas e professor acompanha evolução individual.

---

## 20. Testes e qualidade

### Testes unitários

Priorizar testes table-driven em Go sempre que apropriado.

Cobrir regras de pontuação, precisão, velocidade, rubricas, versões, permissões, status, cálculo ENEM e associação curricular.

### Testes de integração

MongoDB, upload, OCR, workers, filas, provedores de IA, processamento de áudio e persistência.

### Testes de contrato

APIs, schemas, respostas de provedores, contratos dos workers e motor de avaliação.

### Testes de qualidade da IA

Criar conjunto de redações de referência anonimizadas e autorizadas, cobrindo etapas, gêneros, níveis, erros ortográficos, coerência, argumentação e competências ENEM. Comparar com correções humanas qualificadas.

**Métricas:** concordância por competência, diferença média de pontuação, avaliações inconsistentes, precisão das evidências e taxa de resultados inconclusivos. Não exigir respostas textualmente idênticas do modelo.

### Testes de segurança

Isolamento entre escolas, acesso indevido, manipulação de identificadores, upload malicioso, permissões e exposição de dados de menores.

---

## 21. Riscos e mitigações

| Risco | Mitigação |
|---|---|
| Transcrição incorreta | Confiança e validação |
| Correção inconsistente | Rubricas e conjunto de referência |
| Avaliação inadequada à idade | Contextualização pedagógica |
| Nota ENEM imprecisa | Validação humana e transparência |
| Custo elevado | Limites e monitoramento |
| Dependência de fornecedor | Camada de abstração |
| Áudio ruim | Validação técnica |
| Uso inadequado dos dados | LGPD e controle de acesso |
| Comparações incorretas | Normalização pedagógica |
| Conteúdo inadequado | Moderação e revisão |

---

## 22. Fora do escopo

- Diagnóstico de transtornos de aprendizagem.
- Substituição do professor.
- Correção oficial do ENEM.
- Garantia de nota futura.
- Ranking público de estudantes.
- Comparação competitiva entre escolas.
- Correção de todas as disciplinas.
- Ensino completo de idiomas estrangeiros.
- Decisões pedagógicas de alto impacto tomadas exclusivamente pela IA.

---

## 23. Critérios gerais de aceite

Uma funcionalidade será concluída quando atender aos critérios de aceite, possuir validação de dados, respeitar permissões e isolamento institucional, tratamento de erros, logs, testes unitários e de integração quando aplicável, documentação, regressão aprovada e experiência validada, sem vulnerabilidades críticas conhecidas.

---

## 24. Definição de pronto

O módulo estará pronto para disponibilização comercial quando:

1. Estiver integrado ao licenciamento DIDAX.
2. Professores criarem e aplicarem atividades.
3. Estudantes realizarem atividades.
4. Produções digitais e manuscritas forem suportadas.
5. Avaliação assistida por IA estiver funcional.
6. Professores revisarem resultados.
7. Trilha ENEM funcionar do 9º ao 3º ano.
8. Avaliações ENEM utilizarem rubricas versionadas.
9. Fluência Leitora estiver funcional.
10. Indicadores individuais estiverem disponíveis.
11. Controles de segurança estiverem implementados.
12. Testes de qualidade estiverem aprovados.
13. Documentação técnica estiver atualizada.

---

## 25. Resultado esperado

O DIDAX Letramento deverá se tornar um ambiente completo de desenvolvimento e acompanhamento das competências de leitura e escrita.

Na Educação Infantil, apoiará linguagem e aproximação com a escrita. No Ensino Fundamental, alfabetização, fluência, compreensão e produção textual. No 9º ano, iniciará preparação estruturada para redação dissertativo-argumentativa e ENEM. No Ensino Médio, oferecerá desenvolvimento argumentativo, simulados, correção por competências e acompanhamento.

O professor terá mais capacidade de identificar dificuldades e planejar intervenções. O estudante poderá praticar, receber feedback e evoluir. A escola terá indicadores para acompanhar o desenvolvimento das turmas.

**Posicionamento final:** O DIDAX Letramento transforma leitura e escrita em um processo contínuo de desenvolvimento, avaliação e evolução, utilizando inteligência artificial para apoiar o trabalho pedagógico e potencializar a aprendizagem.

---

## 26. Referências oficiais e governança curricular

A implementação deverá manter referências atualizadas e versionadas:

- BNCC — Base Nacional Comum Curricular.
- Matrizes de Referência do SAEB.
- Matriz de Referência da Redação do ENEM.
- Cartilha do Participante do ENEM, edição vigente.
- Documentos oficiais de avaliação e correção do Inep.

As rubricas ENEM deverão ser atualizadas conforme a documentação oficial vigente, preservando versões históricas.

---

**Documento:** PRD DIDAX Letramento | **Versão:** 2.0

**Próximo entregável:** especificação técnica detalhada da Fase 1, com histórias de usuário, contratos, modelos MongoDB, tarefas de backend, frontend, IA e critérios de aceite.
