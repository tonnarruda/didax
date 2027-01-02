

# DIDAX RADAR
## Product Requirements Document (PRD)

**Identificação:** DIDAX-PRD-RADAR-001  
**Versão:** 1.0  
**Status:** Proposta para aprovação  
**Produto:** DIDAX  
**Módulo:** Radar — Inteligência de Aprendizagem  
**Estratégia:** Adaptive Learning  
**Público-alvo:** Educação Infantil, Ensino Fundamental e Ensino Médio  
**Mercado:** Escolas privadas, grupos educacionais e redes públicas.

---

# 1. VISÃO GERAL

## 1.1. Resumo executivo

O DIDAX Radar é um módulo de inteligência pedagógica que transforma evidências de aprendizagem em diagnósticos, investigações adaptativas e recomendações de intervenções pedagógicas.

Seu propósito é ajudar instituições de ensino a compreender não apenas os resultados obtidos pelos estudantes, mas também quais habilidades foram desenvolvidas, quais apresentam dificuldades e quais ações podem melhorar a aprendizagem.

Diferentemente de sistemas tradicionais de avaliação, que apresentam notas e médias, o Radar analisa o conhecimento demonstrado pelos estudantes e identifica possíveis lacunas de aprendizagem.

Quando as evidências disponíveis não forem suficientes para compreender uma dificuldade, o próprio sistema poderá iniciar uma investigação adaptativa, selecionando ou gerando questões direcionadas para aprofundar a análise.

A partir dos resultados, o Radar recomenda intervenções pedagógicas e acompanha sua execução e eficácia.

## 1.2. Problema

As instituições de ensino possuem diferentes fontes de informações sobre os estudantes:

- Notas e resultados de avaliações.
- Provas e exercícios.
- Atividades realizadas em sala.
- Redações.
- Registros de leitura.
- Observações dos professores.
- Resultados de avaliações externas.

Entretanto, essas informações frequentemente permanecem fragmentadas.

Os sistemas tradicionais conseguem demonstrar que um estudante obteve determinada nota, mas não necessariamente conseguem explicar:

- Quais habilidades foram efetivamente desenvolvidas.
- Quais habilidades apresentam dificuldades.
- Quais conhecimentos anteriores podem estar comprometendo a aprendizagem.
- Se a dificuldade é pontual ou recorrente.
- Qual intervenção pedagógica é mais adequada.
- Se a intervenção produziu resultados.

Como consequência, professores e coordenadores precisam interpretar manualmente os dados, identificar dificuldades e planejar intervenções.

Esse processo consome tempo e dificulta o acompanhamento individualizado.

## 1.3. Proposta de valor

O DIDAX Radar transforma dados educacionais em inteligência pedagógica acionável.

**Proposta central:**

Identificar o que os estudantes aprenderam, investigar o que ainda não aprenderam e orientar os profissionais sobre como melhorar esses resultados.

## 1.4. Objetivos do produto

1. Centralizar evidências de aprendizagem.
2. Mapear evidências às habilidades curriculares.
3. Construir perfis dinâmicos de aprendizagem.
4. Identificar lacunas individuais e coletivas.
5. Investigar dificuldades por avaliações adaptativas.
6. Recomendar intervenções pedagógicas.
7. Acompanhar a execução das intervenções.
8. Medir a evolução dos estudantes.
9. Oferecer inteligência pedagógica para escolas e redes de ensino.

## 1.5. Princípios fundamentais

- Nota não é sinônimo de aprendizagem.
- Uma resposta incorreta não significa necessariamente ausência de domínio.
- Ausência de evidências não significa ausência de aprendizagem.
- Toda inferência precisa possuir justificativa rastreável.
- A IA deve apoiar decisões pedagógicas, não substituir profissionais.
- O acompanhamento deve considerar a evolução individual.
- As recomendações precisam gerar ações concretas.
- O produto deve aproveitar os recursos existentes do DIDAX.

---

# 2. PÚBLICO-ALVO E PERSONAS

## 2.1. Professor

**Objetivo:** compreender as dificuldades dos estudantes e melhorar o planejamento pedagógico.

Necessidades:
- Identificar lacunas individuais.
- Entender dificuldades recorrentes.
- Receber recomendações pedagógicas.
- Gerar atividades de recuperação.
- Acompanhar resultados das intervenções.

## 2.2. Coordenador pedagógico

**Objetivo:** acompanhar a aprendizagem e orientar o trabalho dos professores.

Necessidades:
- Identificar habilidades críticas.
- Comparar resultados entre turmas.
- Acompanhar intervenções.
- Identificar estudantes que precisam de acompanhamento.
- Orientar ações pedagógicas.

## 2.3. Diretor escolar

**Objetivo:** acompanhar os resultados educacionais da instituição.

Necessidades:
- Visão consolidada da aprendizagem.
- Identificação de problemas recorrentes.
- Acompanhamento dos resultados.
- Indicadores de evolução.

## 2.4. Secretário de Educação

**Objetivo:** acompanhar a aprendizagem da rede de ensino e definir prioridades.

Necessidades:
- Comparação entre escolas.
- Identificação de dificuldades regionais.
- Acompanhamento de habilidades prioritárias.
- Planejamento de ações educacionais.
- Monitoramento de resultados.

## 2.5. Estudante

**Objetivo:** desenvolver suas habilidades e superar dificuldades.

Necessidades:
- Receber atividades adequadas ao seu nível.
- Ter oportunidades de demonstrar aprendizagem.
- Receber experiências de avaliação apropriadas.
- Evoluir sem ser rotulado por dificuldades anteriores.

---

# 3. ESCOPO DO PRODUTO

## 3.1. Escopo funcional

O DIDAX Radar será composto por oito capacidades:

1. Learning Knowledge.
2. Evidence Hub.
3. Learning Profile.
4. Gap Detection.
5. Adaptive Assessment.
6. Intervention Engine.
7. Progress Tracking.
8. Radar Analytics.

## 3.2. Fora do escopo inicial

Não fazem parte do MVP:

- Substituição do sistema acadêmico.
- Gestão financeira escolar.
- Gestão de matrículas.
- LMS completo.
- Tutor conversacional genérico.
- Diagnóstico clínico.
- Predição de evasão.
- Substituição de avaliações oficiais.
- Modelos avançados de inteligência artificial sem dados suficientes para validação.

---

# 4. ARQUITETURA FUNCIONAL

## 4.1. Learning Knowledge — Conhecimento curricular

Responsável por estruturar o conhecimento curricular utilizado pelo Radar.

Funcionalidades:

- Cadastro de matrizes curriculares.
- Organização por etapa de ensino.
- Organização por ano escolar.
- Organização por componente curricular.
- Cadastro de competências.
- Cadastro de habilidades.
- Relacionamento entre habilidades.
- Definição de pré-requisitos.
- Mapeamento de questões.
- Versionamento curricular.

### Requisitos funcionais

**RF-001 — Gerenciamento curricular**

O sistema deve disponibilizar uma estrutura curricular organizada e versionada.

Critérios de aceite:

- Deve suportar a BNCC.
- Deve permitir diferentes matrizes curriculares.
- Deve suportar diferentes etapas e anos escolares.
- Deve permitir múltiplas habilidades relacionadas.
- Deve preservar versões anteriores.
- Deve permitir habilitar e desabilitar matrizes.

**RF-002 — Relacionamento entre habilidades**

O sistema deve permitir relacionar habilidades por dependência e associação pedagógica.

Critérios de aceite:

- Uma habilidade pode possuir múltiplos pré-requisitos.
- Uma habilidade pode estar relacionada a outras habilidades.
- As relações devem possuir tipo e justificativa.
- O sistema deve permitir navegação entre habilidades relacionadas.

**RF-003 — Mapeamento curricular de questões**

O sistema deve permitir associar questões existentes e novas questões às habilidades curriculares.

Critérios de aceite:

- Uma questão pode avaliar múltiplas habilidades.
- Cada associação deve possuir nível de confiança.
- O sistema deve permitir revisão humana.
- O mapeamento deve possuir histórico.
- O mapeamento deve preservar a versão curricular utilizada.

---

## 4.2. Evidence Hub — Central de evidências

Responsável por centralizar evidências de aprendizagem provenientes dos módulos do DIDAX.

### Fontes de evidência

1. Avaliações objetivas.
2. Avaliações discursivas.
3. Questões abertas.
4. Atividades.
5. Tarefas.
6. Correções automáticas.
7. Redações.
8. Fluência leitora.
9. Avaliações adaptativas.
10. Observações pedagógicas.

### RF-004 — Registro de evidências

O sistema deve registrar evidências de aprendizagem com identificação de origem.

Critérios de aceite:

- Toda evidência deve possuir identificação única.
- Deve estar relacionada a um estudante.
- Deve possuir data de ocorrência.
- Deve possuir origem identificada.
- Deve permitir relacionamento com habilidades.
- Deve preservar a avaliação ou atividade original.
- Deve registrar os critérios utilizados na correção.

### RF-005 — Integração com módulos existentes

O Radar deve consumir dados dos módulos existentes do DIDAX.

Critérios de aceite:

- Deve integrar com avaliações.
- Deve integrar com banco de questões.
- Deve integrar com correção automática.
- Deve integrar com redações.
- Deve integrar com fluência leitora.
- Deve integrar com planejamento pedagógico quando houver evidências pertinentes.
- Deve evitar processamento duplicado.
- Deve preservar referências aos registros originais.

### RF-006 — Qualidade das evidências

O sistema deve classificar a qualidade das evidências.

Critérios de aceite:

- Deve considerar confiabilidade do mapeamento curricular.
- Deve considerar critérios de correção.
- Deve considerar disponibilidade de informações.
- Deve diferenciar evidências fortes e fracas.
- Deve permitir identificar evidências conflitantes.
- Deve permitir desconsiderar evidências inválidas sem apagar o histórico.

---

## 4.3. Learning Profile — Perfil de aprendizagem

Responsável por representar o conhecimento demonstrado pelo estudante.

### Informações do perfil

- Identificação do estudante.
- Etapa de ensino.
- Ano escolar.
- Componente curricular.
- Habilidades avaliadas.
- Estimativa de domínio.
- Confiança da estimativa.
- Quantidade de evidências.
- Histórico de evolução.
- Lacunas identificadas.
- Investigações realizadas.
- Intervenções executadas.

### RF-007 — Construção do perfil

O sistema deve construir e atualizar automaticamente o perfil de aprendizagem.

Critérios de aceite:

- Deve considerar evidências disponíveis.
- Deve permitir múltiplos componentes curriculares.
- Deve apresentar estimativas por habilidade.
- Deve apresentar confiança das estimativas.
- Deve apresentar histórico.
- Deve identificar falta de evidências.
- Deve permitir atualização após novas evidências.

### RF-008 — Classificação das habilidades

O sistema deve classificar as habilidades em estados de aprendizagem.

Estados:

- Não avaliada.
- Evidências insuficientes.
- Em desenvolvimento.
- Domínio demonstrado.
- Necessita investigação.
- Evidências conflitantes.

Critérios de aceite:

- A classificação deve considerar estimativa e confiança.
- Os limites devem ser configuráveis.
- Uma única resposta não deve determinar automaticamente o estado.
- O sistema deve permitir rastrear as evidências que sustentam a classificação.

### RF-009 — Histórico de aprendizagem

O sistema deve preservar a evolução do perfil.

Critérios de aceite:

- Deve permitir consulta histórica.
- Deve registrar alterações de estimativas.
- Deve preservar as versões dos modelos.
- Deve permitir comparar períodos.
- Deve permitir identificar evolução e regressão de desempenho.

---

## 4.4. Gap Detection — Identificação de lacunas

Responsável por identificar possíveis dificuldades de aprendizagem.

### RF-010 — Identificação de lacunas

O sistema deve identificar habilidades que apresentam evidências de dificuldade.

Critérios de aceite:

- Deve considerar resultados individuais.
- Deve considerar histórico.
- Deve considerar pré-requisitos.
- Deve considerar recorrência de erros.
- Deve considerar qualidade das evidências.
- Deve apresentar justificativa.
- Deve diferenciar dificuldade demonstrada de incerteza.

### RF-011 — Identificação de possíveis causas

O sistema deve apresentar hipóteses pedagógicas relacionadas às lacunas.

Exemplos:

- Dificuldade no conhecimento de pré-requisito.
- Dificuldade de interpretação.
- Dificuldade de aplicação de conceitos.
- Dificuldade de execução de procedimentos.
- Dificuldade pontual ainda não confirmada.

Critérios de aceite:

- Deve apresentar as evidências utilizadas.
- Deve identificar hipóteses como hipóteses.
- Deve apresentar grau de confiança.
- Deve evitar diagnósticos clínicos.
- Deve permitir revisão do professor.

### RF-012 — Priorização das lacunas

O sistema deve permitir organizar lacunas por prioridade pedagógica.

Critérios:

- Impacto sobre outras habilidades.
- Recorrência.
- Nível de domínio estimado.
- Confiança das evidências.
- Importância curricular.
- Tempo desde a última avaliação.

A priorização não deve ser baseada apenas na nota.

---

## 4.5. Adaptive Assessment — Avaliação adaptativa

Este módulo representa o principal diferencial tecnológico do DIDAX Radar.

Sua função é investigar dificuldades e coletar novas evidências de aprendizagem.

### RF-013 — Iniciar investigação

O sistema deve permitir iniciar uma investigação adaptativa para uma habilidade.

Critérios de aceite:

- Deve permitir investigação automática por regra.
- Deve permitir início manual pelo professor.
- Deve identificar habilidade-alvo.
- Deve consultar pré-requisitos.
- Deve verificar evidências já existentes.
- Deve evitar repetir desnecessariamente questões já respondidas.

### RF-014 — Seleção adaptativa de questões

O sistema deve selecionar questões com base nas evidências disponíveis.

Critérios de aceite:

- Deve considerar habilidade-alvo.
- Deve considerar pré-requisitos.
- Deve considerar dificuldade da questão.
- Deve considerar histórico do estudante.
- Deve considerar qualidade do mapeamento curricular.
- Deve selecionar questões adequadas à investigação.
- Deve permitir utilização de questões existentes.

### RF-015 — Geração adaptativa de questões

O sistema deve permitir gerar novas questões com IA quando não houver questões adequadas disponíveis.

Critérios de aceite:

- Deve receber habilidade-alvo.
- Deve receber objetivo diagnóstico.
- Deve considerar ano escolar.
- Deve considerar dificuldade desejada.
- Deve validar formato e estrutura.
- Deve verificar resposta correta quando aplicável.
- Deve evitar ambiguidade.
- Deve registrar a origem da questão.
- Deve preservar a versão do prompt e do modelo.

Questões abertas e discursivas devem utilizar critérios específicos de avaliação.

### RF-016 — Processamento das respostas

O sistema deve processar cada resposta recebida.

Critérios de aceite:

- Deve registrar resposta original.
- Deve registrar resultado.
- Deve relacionar resposta à questão.
- Deve relacionar questão à habilidade.
- Deve atualizar evidências.
- Deve atualizar estimativa de domínio.
- Deve determinar a próxima ação da investigação.

### RF-017 — Seleção da próxima questão

Após cada resposta, o sistema deve decidir qual questão deverá ser aplicada em seguida.

Possibilidades:

- Investigar pré-requisito.
- Aprofundar a habilidade-alvo.
- Aumentar a dificuldade.
- Reduzir a dificuldade.
- Investigar outra hipótese.
- Encerrar investigação.

### RF-018 — Critérios de encerramento

A investigação deve ser encerrada quando:

- Existirem evidências suficientes.
- O limite de questões for atingido.
- O estudante interromper a atividade.
- O professor decidir encerrar.
- Houver falha técnica que impeça continuidade.

Critérios de aceite:

- Deve registrar motivo de encerramento.
- Deve preservar respostas.
- Deve permitir retomada quando aplicável.
- Deve identificar resultados inconclusivos.
- Deve atualizar o perfil de aprendizagem.

### RF-019 — Experiência adaptativa

O estudante deve receber uma experiência de avaliação apropriada à idade e à etapa escolar.

Critérios de aceite:

- Interface responsiva.
- Questões apresentadas individualmente ou em pequenos grupos.
- Compatibilidade com os tipos de questões suportados.
- Registro de progresso.
- Tratamento de interrupções.
- Acessibilidade.
- Não exposição de classificações internas de dificuldade.

---

## 4.6. Intervention Engine — Inteligência de intervenção

Responsável por transformar as lacunas em ações pedagógicas.

### RF-020 — Recomendações pedagógicas

O sistema deve gerar recomendações com base nas evidências.

Critérios de aceite:

- Deve identificar habilidade-alvo.
- Deve apresentar justificativa.
- Deve apresentar objetivo de aprendizagem.
- Deve recomendar estratégias.
- Deve sugerir atividades.
- Deve indicar critérios de sucesso.
- Deve permitir edição pelo professor.

### RF-021 — Geração de atividades

O sistema deve utilizar recursos existentes do DIDAX para gerar atividades de recuperação.

Critérios de aceite:

- Deve utilizar habilidade-alvo.
- Deve considerar ano escolar.
- Deve considerar nível de domínio.
- Deve considerar objetivos pedagógicos.
- Deve permitir adaptação de atividades existentes.
- Deve permitir criar atividades novas.
- Deve relacionar a atividade à intervenção.

### RF-022 — Aprovação de intervenções

Toda intervenção sugerida deve passar por validação humana.

Critérios de aceite:

- Deve permitir aprovar.
- Deve permitir rejeitar.
- Deve permitir editar.
- Deve registrar responsável.
- Deve registrar data.
- Deve preservar histórico.

### RF-023 — Execução de intervenções

O sistema deve acompanhar a execução das intervenções.

Critérios de aceite:

- Deve registrar início.
- Deve registrar conclusão.
- Deve permitir observações.
- Deve permitir associar atividades.
- Deve permitir registrar evidências.
- Deve permitir reavaliação.

---

## 4.7. Progress Tracking — Acompanhamento da evolução

Responsável por medir resultados após as intervenções.

### RF-024 — Avaliação de progresso

O sistema deve comparar evidências anteriores e posteriores.

Critérios de aceite:

- Deve comparar habilidades equivalentes.
- Deve considerar diferenças de dificuldade.
- Deve considerar critérios de avaliação.
- Deve apresentar evolução estimada.
- Deve indicar quando a comparação não for confiável.

### RF-025 — Atualização do perfil

O sistema deve atualizar o perfil após novas evidências.

Critérios de aceite:

- Deve atualizar estimativas.
- Deve atualizar estados das habilidades.
- Deve identificar lacunas resolvidas.
- Deve identificar lacunas persistentes.
- Deve preservar histórico.

### RF-026 — Histórico das intervenções

O sistema deve manter histórico de intervenções e seus resultados.

Critérios de aceite:

- Deve registrar recomendações.
- Deve registrar aprovações.
- Deve registrar execução.
- Deve relacionar avaliações posteriores.
- Deve permitir consultar resultados anteriores.

---

## 4.8. Radar Analytics — Inteligência institucional

Responsável pela consolidação dos indicadores.

### RF-027 — Visão do estudante

Deve apresentar:

- Habilidades.
- Domínio estimado.
- Confiança.
- Lacunas.
- Evidências.
- Investigações.
- Intervenções.
- Evolução.

### RF-028 — Visão da turma

Deve apresentar:

- Distribuição de domínio.
- Habilidades críticas.
- Lacunas recorrentes.
- Estudantes que precisam de investigação.
- Intervenções pendentes.
- Evolução coletiva.

### RF-029 — Visão da escola

Deve apresentar:

- Indicadores por turma.
- Indicadores por ano.
- Indicadores por componente.
- Habilidades críticas.
- Evolução institucional.
- Acompanhamento de intervenções.

### RF-030 — Visão da rede

Deve apresentar:

- Indicadores consolidados.
- Comparação entre escolas.
- Comparação entre anos escolares.
- Habilidades prioritárias.
- Distribuição regional.
- Evolução da rede.
- Ações pedagógicas prioritárias.

### RF-031 — Filtros e segmentação

O sistema deve permitir filtrar informações por:

- Período.
- Escola.
- Turma.
- Ano escolar.
- Componente curricular.
- Habilidade.
- Situação de aprendizagem.
- Intervenção.

---

# 5. MOTORES DE INTELIGÊNCIA ARTIFICIAL

## 5.1. Arquitetura híbrida

O DIDAX Radar deverá utilizar uma combinação de:

1. Regras determinísticas.
2. Modelos estatísticos.
3. Grafos de conhecimento.
4. Modelos de linguagem.
5. Validação humana.

O LLM não deverá ser responsável isoladamente por estimar domínio ou tomar decisões pedagógicas.

## 5.2. Knowledge Engine

Responsabilidades:

- Interpretar estrutura curricular.
- Relacionar habilidades.
- Identificar pré-requisitos.
- Mapear questões.
- Apoiar classificação curricular.

## 5.3. Evidence Intelligence Engine

Responsabilidades:

- Processar evidências.
- Classificar qualidade.
- Identificar origem.
- Interpretar respostas.
- Relacionar resultados às habilidades.

## 5.4. Learning Mastery Engine

Responsabilidades:

- Estimar domínio.
- Calcular confiança.
- Considerar quantidade de evidências.
- Considerar dificuldade das questões.
- Atualizar perfil.

O MVP deve utilizar estimadores probabilísticos explicáveis e calibrados por tipo de questão.

Modelos avançados como BKT e IRT poderão ser incorporados posteriormente, após validação com dados suficientes.

## 5.5. Gap Detection Engine

Responsabilidades:

- Identificar lacunas.
- Identificar recorrência.
- Considerar pré-requisitos.
- Detectar evidências conflitantes.
- Priorizar investigações.

## 5.6. Adaptive Engine

Responsabilidades:

- Selecionar questões.
- Determinar dificuldade.
- Selecionar pré-requisitos.
- Identificar hipóteses.
- Atualizar estimativas.
- Decidir continuidade.
- Determinar encerramento.

## 5.7. Intervention Engine

Responsabilidades:

- Gerar recomendações.
- Selecionar estratégias.
- Recomendar atividades.
- Estabelecer critérios de sucesso.
- Apoiar acompanhamento.

## 5.8. Progress Engine

Responsabilidades:

- Comparar evidências.
- Medir evolução.
- Identificar dificuldades persistentes.
- Atualizar perfis.
- Avaliar resultados das intervenções.

---

# 6. REGRAS DE NEGÓCIO

**RN-001 — Nota não equivale a domínio.**

Notas isoladas não devem determinar domínio de uma habilidade.

**RN-002 — Evidências insuficientes.**

Ausência de evidências não deve ser interpretada como ausência de aprendizagem.

**RN-003 — Múltiplas evidências.**

A estimativa deve considerar diferentes evidências quando disponíveis.

**RN-004 — Pré-requisitos.**

Dificuldades em habilidades anteriores devem ser consideradas na investigação.

**RN-005 — Incerteza.**

O sistema deve apresentar incerteza quando os dados forem insuficientes.

**RN-006 — Validação humana.**

Intervenções devem ser aprovadas por profissionais autorizados.

**RN-007 — Rastreabilidade.**

Toda inferência deve possuir referências às evidências utilizadas.

**RN-008 — Não rotulação.**

O sistema não deve classificar estudantes de maneira discriminatória ou atribuir diagnósticos clínicos.

**RN-009 — Reavaliação.**

Lacunas podem ser resolvidas, persistir ou reaparecer conforme novas evidências.

**RN-010 — Integridade curricular.**

Toda evidência deve preservar a versão curricular correspondente.

**RN-011 — Integridade de avaliação.**

Questões inadequadas, ambíguas ou com correção inconsistente não devem alimentar automaticamente estimativas de domínio.

**RN-012 — Controle de acesso.**

Informações individuais devem estar disponíveis somente para usuários autorizados.

**RN-013 — Integridade histórica.**

Alterações em modelos e critérios não devem modificar silenciosamente resultados históricos.

**RN-014 — Não automatização de decisões sensíveis.**

O Radar deve apoiar, mas não substituir decisões pedagógicas que exigem julgamento profissional.

---

# 7. MODELO DE DADOS

## 7.1. Coleções MongoDB

| Coleção | Finalidade |
|---|---|
| curricula | Matrizes curriculares |
| learning_skills | Habilidades |
| skill_prerequisites | Pré-requisitos |
| skill_question_mappings | Mapeamento de questões |
| learning_evidence | Evidências |
| learning_profiles | Perfis |
| learning_gaps | Lacunas |
| adaptive_assessment_sessions | Sessões |
| adaptive_assessment_responses | Respostas |
| intervention_plans | Intervenções |
| intervention_activities | Atividades |
| learning_progress_records | Evolução |
| radar_analysis_jobs | Jobs |
| radar_audit_logs | Auditoria |

## 7.2. Estrutura de Learning Evidence

Campos obrigatórios:

- `_id`
- `tenant_id`
- `student_id`
- `school_id`
- `class_id`
- `source`
- `skill_ids`
- `result`
- `quality`
- `occurred_at`
- `created_at`

A origem deve identificar o módulo, atividade e questão correspondente quando aplicável.

## 7.3. Estrutura de Learning Profile

Campos:

- `_id`
- `tenant_id`
- `student_id`
- `school_id`
- `grade`
- `subject`
- `skills`
- `calculated_at`
- `model_version`

Cada habilidade deverá armazenar:

- `skill_id`
- `mastery_estimate`
- `confidence`
- `evidence_count`
- `status`
- `last_evidence_at`

## 7.4. Estrutura de Learning Gap

Campos:

- `_id`
- `tenant_id`
- `student_id`
- `skill_id`
- `status`
- `reason_codes`
- `supporting_evidence_ids`
- `investigation`
- `created_at`
- `updated_at`

## 7.5. Estrutura de Adaptive Assessment Session

Campos:

- `_id`
- `tenant_id`
- `student_id`
- `skill_id`
- `status`
- `strategy`
- `question_limit`
- `questions_answered`
- `hypotheses`
- `stopping_reason`
- `started_at`
- `completed_at`

## 7.6. Estrutura de Intervention Plan

Campos:

- `_id`
- `tenant_id`
- `student_id`
- `skill_ids`
- `source_gap_ids`
- `objective`
- `strategy`
- `activities`
- `status`
- `created_by`
- `approved_by`
- `success_criteria`
- `created_at`
- `updated_at`

## 7.7. Persistência e índices

Todos os documentos operacionais deverão respeitar o isolamento multi-tenant.

Índices recomendados:

- Evidence: tenant, student, skill e data.
- Profile: tenant, student, componente e ano.
- Gap: tenant, escola, status e habilidade.
- Adaptive Session: tenant, estudante e status.
- Intervention: tenant, estudante e status.
- Learning Skill: currículo, versão e código.

O perfil será uma projeção recalculável. O histórico das evidências deverá ser preservado.

---

# 8. INTEGRAÇÕES COM O DIDAX EXISTENTE

O Radar deverá reutilizar funcionalidades existentes sempre que possível.

## 8.1. Avaliações

Consumir resultados, respostas, questões e critérios de correção.

## 8.2. Banco de questões

Reutilizar questões disponíveis para avaliações adaptativas.

## 8.3. Correção automática

Consumir resultados de correção objetiva e discursiva.

## 8.4. Redações

Utilizar critérios de avaliação e resultados para produzir evidências relacionadas às competências de escrita.

## 8.5. Fluência leitora

Consumir resultados relacionados à leitura, considerando precisão, velocidade e compreensão quando essas dimensões estiverem disponíveis.

## 8.6. Planejamento pedagógico

Utilizar habilidades e objetivos dos planejamentos para recomendar intervenções alinhadas às aulas.

## 8.7. Autenticação e autorização

Reutilizar os mecanismos existentes de autenticação e autorização.

## 8.8. Controle de IA

Reutilizar mecanismos de controle de consumo e registro de custos de IA.

---

# 9. API E CONTRATOS DE INTEGRAÇÃO

As rotas abaixo são propostas e devem seguir os padrões existentes de versionamento e autorização.

| Método | Endpoint | Descrição |
|---|---|---|
| GET | /radar/students/{id}/profile | Consultar perfil |
| GET | /radar/students/{id}/gaps | Consultar lacunas |
| POST | /radar/students/{id}/analyze | Solicitar análise |
| POST | /radar/students/{id}/adaptive-assessments | Iniciar investigação |
| GET | /radar/adaptive-assessments/{id} | Consultar sessão |
| POST | /radar/adaptive-assessments/{id}/responses | Registrar resposta |
| POST | /radar/adaptive-assessments/{id}/complete | Encerrar investigação |
| GET | /radar/classes/{id}/overview | Visão da turma |
| GET | /radar/classes/{id}/gaps | Lacunas da turma |
| POST | /radar/interventions | Criar intervenção |
| PATCH | /radar/interventions/{id} | Atualizar intervenção |
| POST | /radar/interventions/{id}/approve | Aprovar |
| POST | /radar/interventions/{id}/complete | Concluir |
| GET | /radar/analytics/school | Indicadores escolares |
| GET | /radar/analytics/network | Indicadores da rede |

## 9.1. Eventos internos

- AssessmentCompleted.
- QuestionAnswered.
- EvidenceCreated.
- LearningProfileUpdated.
- LearningGapDetected.
- AdaptiveAssessmentStarted.
- AdaptiveAssessmentCompleted.
- InterventionProposed.
- InterventionApproved.
- InterventionCompleted.
- ProgressEvaluated.

Os eventos devem possuir identificadores únicos e mecanismos de idempotência.

---

# 10. EXPERIÊNCIA DO USUÁRIO

## 10.1. Navegação

O Radar deverá ser disponibilizado dentro da navegação existente do DIDAX.

Estrutura proposta:

Radar de Aprendizagem
- Visão geral.
- Turmas.
- Estudantes.
- Habilidades.
- Investigações adaptativas.
- Intervenções.
- Indicadores.

A disponibilidade das opções dependerá do papel e das permissões do usuário.

## 10.2. Dashboard do professor

Deverá apresentar:

- Resumo da turma.
- Habilidades críticas.
- Alunos com dificuldades.
- Investigações pendentes.
- Intervenções em andamento.
- Evolução recente.

## 10.3. Perfil individual

Deverá apresentar:

- Resumo de aprendizagem.
- Habilidades.
- Evidências.
- Lacunas.
- Hipóteses de dificuldade.
- Investigações.
- Intervenções.
- Histórico.

## 10.4. Investigação adaptativa

Deverá permitir:

- Visualizar objetivo da investigação.
- Responder questões.
- Registrar progresso.
- Retomar sessões.
- Visualizar conclusão.

## 10.5. Intervenção

Deverá permitir:

- Visualizar diagnóstico.
- Consultar justificativas.
- Gerar atividades.
- Editar recomendações.
- Aprovar.
- Registrar execução.
- Solicitar reavaliação.

## 10.6. Dashboard institucional

Deverá apresentar:

- Indicadores por série.
- Indicadores por turma.
- Habilidades críticas.
- Evolução.
- Intervenções.
- Comparações autorizadas.

---

# 11. REQUISITOS NÃO FUNCIONAIS

**RNF-001 — Arquitetura**

Preservar a arquitetura e os padrões atuais do DIDAX.

**RNF-002 — Backend**

Implementar os novos domínios no backend Go existente.

**RNF-003 — Frontend**

Implementar as funcionalidades no frontend React existente.

**RNF-004 — Persistência**

Utilizar MongoDB existente.

**RNF-005 — Multi-tenancy**

Garantir isolamento entre escolas e redes.

**RNF-006 — Segurança**

Aplicar autorização em todas as operações.

**RNF-007 — LGPD**

Tratar dados de crianças e adolescentes de acordo com a legislação e o melhor interesse do estudante.

**RNF-008 — Auditoria**

Registrar operações relevantes e alterações em planos e inferências.

**RNF-009 — Performance**

O processamento de análises demoradas deve ser assíncrono.

**RNF-010 — Idempotência**

Eventos e operações de processamento não podem gerar evidências duplicadas.

**RNF-011 — Observabilidade**

Registrar falhas, latência, consumo de IA e execução dos jobs.

**RNF-012 — Versionamento**

Registrar versões de modelos, prompts, critérios e matrizes curriculares.

**RNF-013 — Acessibilidade**

As interfaces devem seguir boas práticas de acessibilidade digital.

**RNF-014 — Escalabilidade**

A arquitetura deve permitir crescimento por escola, turma e volume de evidências sem exigir reescrita do módulo.

**RNF-015 — Integridade**

Não permitir que falhas de IA comprometam a integridade dos dados de aprendizagem.

---

# 12. SEGURANÇA E PRIVACIDADE

O DIDAX Radar tratará informações educacionais de crianças e adolescentes, exigindo controles específicos.

Requisitos:

1. Restringir acesso a dados individuais.
2. Respeitar hierarquia de permissões.
3. Não utilizar dados de uma escola para exposição a outra.
4. Registrar acesso a informações sensíveis.
5. Proteger informações em trânsito e em repouso.
6. Minimizar informações enviadas aos provedores de IA.
7. Evitar enviar identificadores pessoais desnecessários aos modelos.
8. Estabelecer políticas de retenção.
9. Permitir atendimento aos direitos dos titulares.
10. Documentar finalidades de tratamento.
11. Aplicar controles específicos para dados de menores.
12. Preservar histórico de decisões automatizadas e intervenções humanas.

A estimativa de domínio não poderá ser utilizada isoladamente para decisões de promoção, reprovação, exclusão ou restrição de oportunidades educacionais.

---

# 13. CRITÉRIOS DE QUALIDADE PEDAGÓGICA

O Radar deverá ser validado por profissionais de educação.

Cenários mínimos:

**Cenário 1 — Erro isolado**

Um aluno erra uma questão.

Resultado esperado: não concluir automaticamente que existe lacuna.

**Cenário 2 — Erros recorrentes**

Um aluno apresenta dificuldades repetidas em questões equivalentes.

Resultado esperado: identificar possível lacuna e apresentar evidências.

**Cenário 3 — Pré-requisito comprometido**

Um aluno apresenta dificuldades em divisão e também em multiplicação.

Resultado esperado: investigar a habilidade anterior.

**Cenário 4 — Evidências conflitantes**

O aluno apresenta resultados positivos e negativos para a mesma habilidade.

Resultado esperado: indicar incerteza e buscar novas evidências.

**Cenário 5 — Evolução após intervenção**

O estudante realiza uma intervenção e apresenta melhora em uma avaliação equivalente.

Resultado esperado: registrar evolução com a devida contextualização.

**Cenário 6 — Evidência insuficiente**

O estudante nunca foi avaliado em determinada habilidade.

Resultado esperado: apresentar situação não avaliada, sem presumir dificuldade.

---

# 14. ROADMAP DE IMPLEMENTAÇÃO

## Fase 0 — Fundação

Entregas:

- Auditoria do código existente.
- Auditoria das avaliações.
- Auditoria do banco de questões.
- Auditoria dos mapeamentos BNCC.
- Definição do modelo de evidências.
- Definição dos contratos de integração.

Critério de conclusão: arquitetura e dependências validadas com o repositório real.

## Fase 1 — Learning Intelligence

Entregas:

- Learning Knowledge.
- Evidence Hub.
- Learning Profile.
- Learning Mastery Engine.
- Gap Detection.
- Dashboard individual.
- Dashboard da turma.

Critério de conclusão: o DIDAX consegue identificar e explicar lacunas utilizando evidências existentes.

## Fase 2 — Adaptive Assessment

Entregas:

- Adaptive Assessment Engine.
- Seleção de questões.
- Investigação de pré-requisitos.
- Geração assistida de questões.
- Processamento de respostas.
- Critérios de encerramento.
- Histórico das investigações.

Critério de conclusão: o DIDAX consegue investigar uma dificuldade de maneira adaptativa.

## Fase 3 — Intervention Intelligence

Entregas:

- Recomendações pedagógicas.
- Geração de atividades.
- Planos de intervenção.
- Aprovação.
- Registro de execução.
- Reavaliação.
- Acompanhamento de resultados.

Critério de conclusão: o DIDAX consegue transformar uma lacuna em intervenção acompanhada.

## Fase 4 — Network Intelligence

Entregas:

- Analytics escolar.
- Analytics da rede.
- Comparação entre turmas.
- Comparação entre escolas.
- Priorização institucional.
- Indicadores consolidados.

Critério de conclusão: gestores conseguem utilizar o Radar para orientar decisões pedagógicas institucionais.

---

# 15. MÉTRICAS DE SUCESSO

## 15.1. Inteligência

- Percentual de habilidades com evidências suficientes.
- Concordância entre estimativas e avaliações posteriores.
- Taxa de investigações conclusivas.
- Taxa de hipóteses confirmadas ou revisadas.
- Qualidade dos mapeamentos curriculares.

## 15.2. Operação

- Investigações realizadas.
- Tempo médio de investigação.
- Recomendações aprovadas.
- Intervenções executadas.
- Estudantes reavaliados.

## 15.3. Aprendizagem

- Evolução das habilidades trabalhadas.
- Redução de lacunas persistentes.
- Percentual de estudantes que atingem os objetivos.
- Evolução após intervenções.

As métricas de resultado educacional devem ser interpretadas considerando o contexto e a qualidade das avaliações.

---

# 16. ESTRATÉGIA DE TESTES

## 16.1. Testes unitários

Cobrir:

- Cálculo de domínio.
- Qualidade de evidências.
- Detecção de lacunas.
- Seleção de questões.
- Critérios de encerramento.
- Atualização de perfis.
- Regras de intervenção.

## 16.2. Testes de integração

Cobrir:

- MongoDB.
- Isolamento multi-tenant.
- Integração com avaliações.
- Integração com banco de questões.
- Correção automática.
- Processamento de IA.
- Processamento assíncrono.

## 16.3. Testes E2E

Cenários:

1. Consultar Radar da turma.
2. Abrir perfil do estudante.
3. Identificar lacuna.
4. Iniciar investigação.
5. Responder questão.
6. Receber próxima questão adaptativa.
7. Encerrar investigação.
8. Gerar intervenção.
9. Aprovar intervenção.
10. Registrar execução.
11. Reavaliar.
12. Visualizar evolução.

## 16.4. Testes de segurança

- Isolamento de tenants.
- Controle de acesso.
- Acesso indevido a estudantes.
- Manipulação de identificadores.
- Integridade de registros.
- Proteção de dados.

---

# 17. DEFINIÇÃO DO MVP

O MVP deverá contemplar:

1. Mapeamento de questões para habilidades.
2. Centralização das evidências de avaliações.
3. Perfil individual de aprendizagem.
4. Estimativa de domínio.
5. Identificação de lacunas.
6. Investigação adaptativa.
7. Seleção dinâmica de questões.
8. Geração assistida de questões.
9. Recomendações pedagógicas.
10. Geração de atividades de recuperação.
11. Aprovação de intervenções.
12. Acompanhamento inicial dos resultados.
13. Dashboard individual e por turma.

A integração com redações e fluência leitora deverá ser preparada arquiteturalmente, mas sua entrada no cálculo de domínio dependerá de mapeamentos e critérios de avaliação adequados para cada modalidade.

## Critérios de aceite global do MVP

O MVP será considerado funcional quando:

- O Radar receber evidências de avaliações existentes.
- As evidências forem relacionadas a habilidades.
- O perfil individual for atualizado.
- O sistema identificar possíveis lacunas.
- O sistema conseguir iniciar uma investigação adaptativa.
- A próxima questão puder mudar conforme a resposta anterior.
- O sistema conseguir apresentar resultado diagnóstico rastreável.
- O professor conseguir aprovar uma intervenção.
- O DIDAX conseguir acompanhar uma reavaliação.
- Os dados permanecerem isolados entre tenants.

---

# 18. DECISÕES ARQUITETURAIS

| Decisão | Definição |
|---|---|
| Produto | Módulo nativo do DIDAX |
| Backend | Go existente |
| Frontend | React existente |
| Banco | MongoDB existente |
| Arquitetura | Hexagonal |
| Inteligência | Híbrida |
| Currículo | BNCC versionada |
| Evidências | Múltiplas fontes |
| Diagnóstico | Adaptativo |
| IA generativa | Apoio à análise e geração |
| Validação | Humana |
| Processamento | Assíncrono quando necessário |
| Isolamento | Multi-tenant |
| Histórico | Rastreável e versionado |

---

# 19. RISCOS E MITIGAÇÕES

| Risco | Mitigação |
|---|---|
| Mapeamento curricular incorreto | Validação pedagógica |
| Estimativas pouco confiáveis | Exibir confiança e quantidade de evidências |
| Questões inadequadas | Validação estrutural e pedagógica |
| Alucinações de IA | Regras determinísticas e validação |
| Custo elevado de IA | Reutilização de questões e modelos híbridos |
| Baixa adesão docente | Fluxos simples e integração com módulos existentes |
| Dados insuficientes | Classificar incerteza e solicitar investigação |
| Comparações injustas | Critérios equivalentes e contextualização |
| Vazamento de dados | Isolamento, autorização e auditoria |
| Dependência de provedor | Abstração dos provedores de IA |

---

# 20. DEFINIÇÃO FINAL DO PRODUTO

O DIDAX Radar não é um dashboard de notas, um gerador de provas ou um chatbot pedagógico.

É um sistema de inteligência de aprendizagem que conecta evidências, conhecimento curricular, avaliações adaptativas e intervenções pedagógicas.

Sua função é ajudar cada profissional da educação a compreender melhor a aprendizagem dos estudantes e agir de maneira mais precisa.

## Posicionamento

**DIDAX Radar — Inteligência de aprendizagem para transformar evidências em evolução.**

## Ciclo central do produto

**MEDIR → INVESTIGAR → COMPREENDER → INTERVIR → ACOMPANHAR → EVOLUIR**

O sucesso do DIDAX Radar será determinado pela sua capacidade de transformar informações educacionais em decisões pedagógicas melhores e resultados de aprendizagem demonstráveis.

---

**Fim do documento — DIDAX-PRD-RADAR-001 — Versão 1.0**

