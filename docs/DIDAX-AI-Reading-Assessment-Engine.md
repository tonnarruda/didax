# PRD — DIDAX AI Reading Assessment Engine
**Motor de Avaliação Automatizada de Fluência Leitora por Inteligência Artificial**

| Campo | Definição |
|---|---|
| Produto | DIDAX |
| Módulo | Fluência Leitora |
| Componente | AI Reading Assessment Engine |
| Identificador | DIDAX-PRD-FL-001 |
| Versão | 1.0 |
| Prioridade | Crítica — implementação urgente |
| Status | Proposta para desenvolvimento |
| Público | Estudantes do Ensino Fundamental, professores, coordenadores e gestores |
| Responsável pelo produto | DIDAX |

---

# 1. Visão geral

## 1.1. Objetivo

Desenvolver um motor de inteligência artificial capaz de analisar gravações de estudantes realizando leitura em voz alta e produzir avaliações automatizadas de fluência leitora.

O sistema deverá avaliar três dimensões principais:

1. **Precisão:** capacidade de ler corretamente as palavras apresentadas.
2. **Velocidade:** quantidade de palavras lidas corretamente por minuto.
3. **Prosódia:** qualidade expressiva da leitura, incluindo pausas, ritmo, entonação e continuidade.

O resultado deverá ser estruturado, auditável e disponibilizado no módulo de Fluência Leitora da DIDAX.

A avaliação automática deverá permitir revisão humana, correção de resultados e registro de justificativas.

## 1.2. Problema

A avaliação tradicional de fluência leitora exige que profissionais escutem individualmente as gravações dos estudantes, identifiquem erros, contabilizem palavras e atribuam indicadores de desempenho.

Esse processo apresenta dificuldades:

- Alto custo operacional.
- Tempo elevado de correção.
- Subjetividade na avaliação.
- Dificuldade de aplicação em larga escala.
- Demora na disponibilização dos resultados.
- Dificuldade de consolidar indicadores por escola, turma e rede.

A DIDAX deverá automatizar a maior parte desse processo sem eliminar a possibilidade de intervenção humana.

## 1.3. Resultado esperado

Após o envio de uma gravação, a plataforma deverá:

1. Validar a qualidade do áudio.
2. Identificar a fala do estudante.
3. Transcrever o conteúdo.
4. Comparar a leitura realizada com o texto esperado.
5. Identificar palavras corretas, incorretas, omitidas e inseridas.
6. Calcular indicadores de precisão e velocidade.
7. Avaliar aspectos de prosódia.
8. Calcular a confiança da avaliação.
9. Encaminhar casos duvidosos para revisão humana.
10. Gerar o resultado individual e atualizar os indicadores pedagógicos.

---

# 2. Escopo funcional

## 2.1. Funcionalidades incluídas

| ID | Funcionalidade | Prioridade |
|---|---|---|
| FL-001 | Recebimento e armazenamento de áudio | P0 |
| FL-002 | Validação da qualidade do áudio | P0 |
| FL-003 | Reconhecimento automático de fala (ASR) | P0 |
| FL-004 | Alinhamento entre texto esperado e fala | P0 |
| FL-005 | Identificação de erros de leitura | P0 |
| FL-006 | Cálculo de precisão | P0 |
| FL-007 | Cálculo de palavras corretas por minuto | P0 |
| FL-008 | Avaliação automatizada de prosódia | P0 |
| FL-009 | Índice de confiança da avaliação | P0 |
| FL-010 | Revisão humana de resultados | P0 |
| FL-011 | Painel de resultados individuais | P0 |
| FL-012 | Histórico e auditoria | P0 |
| FL-013 | Relatórios por turma e escola | P1 |
| FL-014 | Consolidação de indicadores da rede | P1 |
| FL-015 | Exportação CSV e Excel | P1 |
| FL-016 | Reprocessamento de avaliações | P1 |
| FL-017 | Monitoramento operacional do processamento | P1 |

P0 representa o conjunto necessário para a primeira versão operacional. P1 representa funcionalidades complementares para ampliar a operação.

## 2.2. Fora do escopo inicial

- Diagnóstico clínico de transtornos de aprendizagem.
- Diagnóstico de dislexia.
- Avaliação psicológica.
- Reconhecimento de emoções.
- Avaliação de inteligência ou capacidade cognitiva.
- Substituição da avaliação pedagógica realizada pelo professor.
- Geração automática de decisões sobre aprovação ou reprovação.

A solução deverá avaliar o desempenho de leitura, não diagnosticar condições clínicas.

---

# 3. Fluxo principal de processamento

## 3.1. Fluxo de ponta a ponta

O processo será dividido em etapas independentes.

1. O estudante realiza a leitura.
2. O aplicativo grava o áudio.
3. O áudio é enviado para a plataforma.
4. O backend registra a avaliação.
5. O serviço de IA valida o áudio.
6. O mecanismo ASR identifica o conteúdo falado.
7. O alinhador compara o conteúdo com o texto esperado.
8. O motor calcula precisão e velocidade.
9. O motor avalia prosódia.
10. O mecanismo de confiança determina a necessidade de revisão.
11. O resultado é publicado ou enviado para revisão humana.
12. Os indicadores pedagógicos são atualizados.

## 3.2. Diagrama de arquitetura lógica

```mermaid
flowchart TD
    A[Estudante realiza leitura] --> B[Aplicativo DIDAX]
    B --> C[Upload do áudio]
    C --> D[Backend Go]
    D --> E[Validação do áudio]
    E --> F[Speech Recognition ASR]
    F --> G[Forced Alignment]
    G --> H[Análise de erros]
    H --> I[Precisão e velocidade]
    H --> J[Análise de prosódia]
    I --> K[Confidence Engine]
    J --> K
    K --> L{Confiança suficiente?}
    L -->|Sim| M[Resultado automático]
    L -->|Não| N[Revisão humana]
    N --> O[Resultado validado]
    M --> P[Indicadores DIDAX]
    O --> P
```

---

# 4. Arquitetura técnica

## 4.1. Princípio arquitetural

O motor de IA deverá ser desenvolvido como um serviço independente, integrado ao backend existente da DIDAX.

Não recomendo implementar todo o processamento de áudio diretamente na API principal em Go.

A arquitetura proposta:

| Componente | Responsabilidade |
|---|---|
| Frontend DIDAX | Gravação, envio e visualização |
| Backend Go | Autenticação, orquestração e regras de negócio |
| Audio Storage | Armazenamento dos arquivos |
| Queue | Processamento assíncrono |
| AI Processing Service | Orquestração dos modelos de IA |
| ASR Engine | Reconhecimento de fala |
| Alignment Engine | Alinhamento da fala ao texto |
| Prosody Engine | Avaliação da expressividade |
| Confidence Engine | Confiança e decisão de revisão |
| PostgreSQL | Dados transacionais e resultados |
| Dashboard | Indicadores pedagógicos |

## 4.2. Tecnologias recomendadas

A recomendação é utilizar tecnologias especializadas em áudio, evitando depender exclusivamente de um LLM generativo.

| Camada | Tecnologia sugerida |
|---|---|
| API principal | Golang |
| Serviço de IA | Python |
| Framework de IA | PyTorch |
| Reconhecimento de fala | Whisper ou modelo ASR especializado em português |
| Alinhamento | WhisperX ou forced alignment equivalente |
| Análise acústica | librosa |
| Análise de áudio | torchaudio |
| Processamento | FFmpeg |
| Mensageria | Cloudflare Queues ou alternativa compatível |
| Storage | Cloudflare R2 ou armazenamento S3 compatível |
| Banco | PostgreSQL |
| Monitoramento | Logs estruturados e métricas de processamento |

**Decisão importante:** Whisper é uma alternativa inicial para reconhecimento de fala, não um avaliador completo de fluência. Seu resultado precisa ser complementado pelo alinhamento forçado e pela análise acústica.

## 4.3. Separação dos serviços

### Serviço 1 — Audio Processing

Responsável por:

- Receber arquivos.
- Validar formatos.
- Normalizar áudio.
- Identificar duração.
- Verificar silêncio.
- Verificar clipping.
- Detectar baixa qualidade.
- Preparar o arquivo para processamento.

### Serviço 2 — Speech Recognition

Responsável por:

- Reconhecer palavras pronunciadas.
- Gerar transcrição.
- Identificar timestamps.
- Retornar confiança por segmento, quando disponível.
- Preservar a transcrição original para auditoria.

### Serviço 3 — Text Alignment

Responsável por comparar:

- Texto esperado.
- Texto reconhecido.
- Sequência de palavras.
- Tempo de cada palavra.

O serviço deverá produzir uma estrutura de alinhamento entre o conteúdo esperado e a leitura realizada.

### Serviço 4 — Fluency Scoring

Responsável por calcular:

- Palavras lidas.
- Palavras corretas.
- Palavras incorretas.
- Palavras omitidas.
- Palavras inseridas.
- Precisão.
- Velocidade.
- Pausas.
- Continuidade.

### Serviço 5 — Prosody Analysis

Responsável pela análise de:

- Entonação.
- Variação de frequência fundamental (F0).
- Ritmo.
- Pausas.
- Continuidade.
- Expressividade.
- Agrupamento prosódico.

### Serviço 6 — Confidence Engine

Responsável por determinar:

- Confiabilidade do reconhecimento.
- Confiabilidade do alinhamento.
- Confiabilidade das métricas.
- Necessidade de revisão humana.
- Elegibilidade para publicação automática.

---

# 5. Requisitos de inteligência artificial

## 5.1. Reconhecimento automático de fala (ASR)

O sistema deverá converter o áudio do estudante em uma transcrição textual.

### Requisitos

- Suporte ao português brasileiro.
- Identificação de palavras pronunciadas.
- Identificação de timestamps.
- Suporte a gravações infantis.
- Capacidade de trabalhar com áudios de baixa complexidade.
- Retorno de informações suficientes para o alinhamento.
- Registro do modelo e versão utilizados.

### Regra importante

O texto de referência deverá ser conhecido antes do processamento.

O ASR não deverá decidir sozinho se uma palavra foi pronunciada corretamente.

A transcrição será utilizada como evidência para o alinhamento, e não como resultado definitivo.

## 5.2. Alinhamento entre texto esperado e leitura

Esta é uma das partes mais importantes do motor.

O sistema deverá comparar cada palavra do texto de referência com a sequência identificada no áudio.

Exemplo:

**Texto esperado:**

"O menino caminhou até a escola."

**Transcrição reconhecida:**

"O menino caminhou para escola."

Resultado:

| Palavra esperada | Palavra reconhecida | Resultado |
|---|---|---|
| O | O | Correta |
| menino | menino | Correta |
| caminhou | caminhou | Correta |
| até | para | Substituição |
| a | — | Omissão |
| escola | escola | Correta |

O mecanismo deverá identificar quatro categorias principais:

- Correct: palavra correta.
- Substitution: palavra substituída.
- Omission: palavra omitida.
- Insertion: palavra inserida.

Também deverá permitir identificar repetições, hesitações e autocorreções.

### Algoritmo recomendado

Utilizar alinhamento baseado em distância de edição (Levenshtein), combinado com alinhamento temporal do áudio.

A comparação deverá considerar normalização de texto, pontuação, contrações e variações ortográficas.

O sistema não deverá considerar automaticamente toda diferença de transcrição como erro cometido pelo estudante. Uma falha do ASR precisa ser distinguida de um erro real de leitura.

## 5.3. Cálculo de precisão

A precisão representa a proporção de palavras corretamente lidas entre as palavras esperadas que foram alcançadas na avaliação.

Fórmula:

Precisão (%) = (Palavras corretas / Palavras esperadas alcançadas) × 100

Exemplo:

- Palavras esperadas alcançadas: 80.
- Palavras corretas: 72.
- Palavras incorretas: 8.

Precisão = 90%.

A aplicação deverá preservar os dados brutos de contagem, para permitir auditoria e recalcular indicadores.

## 5.4. Cálculo de velocidade

O indicador principal será WCPM (Words Correct Per Minute).

Fórmula:

WCPM = Palavras corretas / Tempo em minutos.

Exemplo:

- Palavras corretas: 72.
- Tempo: 1 minuto.

Resultado: 72 WCPM.

Para avaliações interrompidas antes de 60 segundos, o sistema deverá considerar o tempo efetivo de leitura, conforme a regra metodológica aprovada.

Não deverá confundir palavras pronunciadas com palavras corretamente lidas.

## 5.5. Avaliação de prosódia

A prosódia é o componente mais complexo da solução.

O sistema deverá avaliar:

1. Pausas.
2. Entonação.
3. Ritmo.
4. Continuidade.
5. Expressividade.
6. Adequação da leitura à estrutura do texto.

### Indicadores técnicos

| Indicador | Evidência acústica |
|---|---|
| Pausas | Duração e frequência dos silêncios |
| Entonação | Variação de F0 |
| Ritmo | Regularidade temporal |
| Continuidade | Interrupções e hesitações |
| Expressividade | Variação de entonação e intensidade |
| Agrupamento | Pausas e padrões de fraseamento |

### Modelo de pontuação

O motor deverá produzir uma pontuação de prosódia de acordo com uma rubrica pedagógica validada.

Sugestão inicial:

| Dimensão | Peso sugerido |
|---|---:|
| Entonação | 30% |
| Ritmo | 25% |
| Pausas e fraseamento | 25% |
| Continuidade | 20% |

Esses pesos são uma proposta inicial de engenharia, não parâmetros oficiais do edital.

A pontuação deverá ser calibrada com avaliações humanas realizadas por especialistas em alfabetização e fluência leitora.

**Não utilizar somente um LLM para atribuir nota de prosódia.** A avaliação precisa estar apoiada em características acústicas e critérios pedagógicos verificáveis.

## 5.6. Avaliação de confiança

Cada avaliação deverá possuir um índice de confiança.

O índice não representa a probabilidade de a criança ter lido corretamente. Representa a confiabilidade técnica da análise.

Deverá considerar:

- Qualidade do áudio.
- Confiança do ASR.
- Qualidade do alinhamento.
- Presença de ruído.
- Sobreposição de vozes.
- Estabilidade da detecção de pausas.
- Confiabilidade da análise de prosódia.

Classificação operacional sugerida:

| Confiança | Resultado |
|---|---|
| 90–100 | Elegível para publicação automática |
| 70–89 | Publicação condicionada ou revisão por amostragem |
| Abaixo de 70 | Revisão humana obrigatória |

Os limiares deverão ser calibrados com um conjunto de gravações avaliadas por especialistas. Não deverão ser tratados como parâmetros já validados.

---

# 6. Revisão humana

## 6.1. Objetivo

Permitir que profissionais revisem avaliações que apresentem baixa confiança ou inconsistências.

A solução também deverá suportar a revisão amostral exigida no escopo da contratação.

A operação deverá contemplar, no mínimo, a revisão da amostra de 10% mencionada no levantamento do edital, observando exatamente a regra de seleção e o universo definidos no Termo de Referência.

## 6.2. Interface de revisão

A interface deverá apresentar:

- Áudio original.
- Texto esperado.
- Transcrição reconhecida.
- Palavras alinhadas.
- Erros identificados.
- Indicadores calculados.
- Pontuação de prosódia.
- Confiança da análise.

O revisor deverá conseguir:

- Ouvir o áudio.
- Ouvir trechos específicos.
- Corrigir a transcrição.
- Marcar palavras como corretas ou incorretas.
- Corrigir omissões e substituições.
- Ajustar a classificação de prosódia.
- Registrar justificativa.
- Aprovar ou rejeitar o resultado.

## 6.3. Auditoria

Toda alteração humana deverá registrar:

- Usuário responsável.
- Data e horário.
- Resultado anterior.
- Resultado atualizado.
- Justificativa.
- Versão da avaliação.
- Versão do modelo de IA.

A avaliação original nunca deverá ser sobrescrita sem histórico.

---

# 7. Requisitos funcionais detalhados

## FL-001 — Recebimento de áudio

O sistema deverá aceitar arquivos de áudio gravados pelo aplicativo DIDAX.

Critérios:

- Formatos suportados: WAV, MP3, M4A e WebM, conforme capacidade validada.
- Validação do MIME type.
- Validação do tamanho máximo.
- Associação ao estudante e à avaliação.
- Armazenamento seguro.
- Geração de identificador único.
- Controle de duplicidade.
- Registro de data e horário.

## FL-002 — Validação de áudio

O sistema deverá verificar:

- Arquivo corrompido.
- Áudio vazio.
- Duração insuficiente.
- Silêncio excessivo.
- Volume muito baixo.
- Distorção.
- Ruído excessivo.
- Presença de múltiplas vozes, quando detectável.

Arquivos inválidos não deverão receber pontuação.

## FL-003 — Processamento assíncrono

O processamento deverá ser assíncrono.

Estados possíveis:

- RECEIVED
- VALIDATING
- VALIDATION_FAILED
- QUEUED
- PROCESSING
- ASR_COMPLETED
- ALIGNMENT_COMPLETED
- SCORING_COMPLETED
- HUMAN_REVIEW_REQUIRED
- APPROVED
- COMPLETED
- FAILED

A API não deverá aguardar o processamento completo do áudio para responder ao frontend.

## FL-004 — Resultado individual

O resultado deverá apresentar:

- Nome do estudante.
- Escola.
- Turma.
- Ano escolar.
- Avaliação aplicada.
- Texto de referência.
- Palavras lidas.
- Palavras corretas.
- Palavras incorretas.
- Palavras omitidas.
- Palavras inseridas.
- Precisão.
- WCPM.
- Prosódia.
- Confiança.
- Status da avaliação.

## FL-005 — Comparação entre avaliações

Quando existirem avaliações diagnósticas e somativas, o sistema deverá permitir comparar:

- Precisão inicial e final.
- Velocidade inicial e final.
- Prosódia inicial e final.
- Evolução por estudante.
- Evolução por turma.
- Evolução por escola.

A comparação deverá considerar textos e metodologias equivalentes. Resultados de instrumentos diferentes não deverão ser comparados como se fossem diretamente equivalentes.

---

# 8. Modelo de dados

A implementação deverá preservar os registros existentes de Fluência Leitora e adicionar as entidades necessárias ao motor.

## 8.1. ReadingAssessment

Representa uma avaliação aplicada.

```json
{
  "id": "uuid",
  "student_id": "uuid",
  "school_id": "uuid",
  "classroom_id": "uuid",
  "assessment_id": "uuid",
  "reference_text_id": "uuid",
  "assessment_type": "diagnostic",
  "status": "processing",
  "audio_id": "uuid",
  "created_at": "timestamp"
}
```

## 8.2. ReadingAudio

Representa o arquivo de áudio.

```json
{
  "id": "uuid",
  "assessment_id": "uuid",
  "storage_key": "reading/audio/file.wav",
  "mime_type": "audio/wav",
  "duration_ms": 60000,
  "sample_rate": 16000,
  "channels": 1,
  "file_size": 1024000,
  "audio_quality": "good",
  "created_at": "timestamp"
}
```

## 8.3. ReadingAnalysis

Representa o processamento realizado pela IA.

```json
{
  "id": "uuid",
  "assessment_id": "uuid",
  "transcription": "O menino caminhou para escola",
  "reference_text": "O menino caminhou até a escola",
  "recognition_model": "model-name",
  "recognition_model_version": "1.0",
  "alignment_model": "model-name",
  "analysis_version": "1.0",
  "confidence_score": 92,
  "processing_status": "completed",
  "created_at": "timestamp"
}
```

## 8.4. ReadingWordAnalysis

Representa a análise de cada palavra.

```json
{
  "id": "uuid",
  "analysis_id": "uuid",
  "position": 4,
  "expected_word": "até",
  "recognized_word": "para",
  "result": "substitution",
  "start_ms": 12000,
  "end_ms": 13500,
  "confidence": 0.91
}
```

## 8.5. ReadingMetrics

Representa os indicadores calculados.

```json
{
  "analysis_id": "uuid",
  "total_expected_words": 100,
  "words_attempted": 80,
  "correct_words": 72,
  "incorrect_words": 8,
  "omitted_words": 20,
  "inserted_words": 0,
  "accuracy_percentage": 90,
  "wcpm": 72,
  "prosody_score": 3,
  "prosody_rubric_version": "1.0"
}
```

## 8.6. HumanReview

Representa a revisão humana.

```json
{
  "id": "uuid",
  "analysis_id": "uuid",
  "reviewer_id": "uuid",
  "review_status": "approved",
  "original_score": 90,
  "final_score": 92,
  "justification": "Transcrição corrigida após revisão do áudio",
  "reviewed_at": "timestamp"
}
```

Os exemplos são contratos conceituais. Os tipos, índices, relacionamentos e nomes definitivos deverão respeitar o schema atual do banco DIDAX.

---

# 9. API

As rotas abaixo são propostas para integração com o backend Go.

## POST /api/v1/reading-assessments/{id}/audio

Realiza upload do áudio.

Resposta:

```json
{
  "audio_id": "uuid",
  "status": "received"
}
```

## POST /api/v1/reading-assessments/{id}/analyze

Solicita o processamento da gravação.

Resposta:

```json
{
  "analysis_id": "uuid",
  "status": "queued"
}
```

## GET /api/v1/reading-assessments/{id}/analysis

Consulta o processamento.

Resposta:

```json
{
  "analysis_id": "uuid",
  "status": "completed",
  "confidence_score": 92,
  "metrics": {
    "accuracy": 90,
    "wcpm": 72,
    "prosody": 3
  },
  "human_review_required": false
}
```

## GET /api/v1/reading-assessments/{id}/words

Retorna o alinhamento e a classificação de cada palavra.

## GET /api/v1/reading-assessments/{id}/review

Retorna os dados da revisão humana.

## POST /api/v1/reading-assessments/{id}/review

Registra uma revisão humana.

## POST /api/v1/reading-assessments/{id}/reanalyze

Solicita novo processamento, preservando o histórico anterior.

Todas as rotas deverão respeitar autenticação, autorização por escola/rede, isolamento de tenant e trilha de auditoria.

---

# 10. Experiência do usuário

## 10.1. Professor

O professor deverá conseguir:

- Visualizar os estudantes avaliados.
- Consultar resultados.
- Identificar estudantes com dificuldades.
- Escutar gravações quando autorizado.
- Consultar erros por palavra.
- Comparar avaliações.
- Visualizar evolução da turma.

## 10.2. Coordenador

O coordenador deverá conseguir:

- Acompanhar resultados da escola.
- Consultar estudantes que precisam de atenção.
- Identificar padrões de dificuldades.
- Acompanhar a evolução das turmas.
- Consultar avaliações pendentes de revisão.

## 10.3. Revisor

O revisor deverá possuir uma fila específica com:

- Avaliações pendentes.
- Motivo do encaminhamento.
- Tempo aguardando revisão.
- Áudio.
- Transcrição.
- Indicadores calculados.
- Ações de aprovação e correção.

---

# 11. Segurança, privacidade e LGPD

Como o sistema processará gravações de voz de crianças, privacidade e segurança são requisitos críticos.

Requisitos:

1. Criptografia em trânsito e em repouso.
2. Controle de acesso por perfil.
3. Isolamento dos dados por rede e escola.
4. URLs temporárias para acesso aos áudios.
5. Registro de acesso e alterações.
6. Política de retenção e descarte de gravações.
7. Proteção contra acesso indevido.
8. Não utilizar gravações para treinamento de modelos sem base legal e autorização adequada.
9. Definição de responsabilidades entre controlador e operador.
10. Observância do melhor interesse da criança e do adolescente.
11. Processo de atendimento aos direitos dos titulares.
12. Avaliação de impacto à proteção de dados, quando aplicável.

A DIDAX deverá validar com o contratante a base legal, as autorizações e as responsabilidades referentes à coleta e ao tratamento das gravações.

---

# 12. Requisitos não funcionais

| ID | Requisito | Critério |
|---|---|---|
| NFR-001 | Disponibilidade | Monitoramento e recuperação de falhas |
| NFR-002 | Escalabilidade | Processamento paralelo de gravações |
| NFR-003 | Segurança | Criptografia e autorização |
| NFR-004 | Rastreabilidade | Histórico completo das análises |
| NFR-005 | Idempotência | Não duplicar processamento |
| NFR-006 | Observabilidade | Logs, métricas e alertas |
| NFR-007 | Performance | Processamento assíncrono |
| NFR-008 | Precisão | Validação contra avaliações humanas |
| NFR-009 | Recuperação | Retentativas controladas |
| NFR-010 | Multi-tenancy | Isolamento por rede e escola |

## 12.1. Escalabilidade

O sistema deverá suportar o volume contratado por meio de:

- Filas de processamento.
- Workers independentes.
- Limitação de concorrência por provedor.
- Retentativas com backoff.
- Dead Letter Queue.
- Monitoramento de backlog.
- Reprocessamento seguro.

Não dimensionar a infraestrutura apenas com base no volume médio. Utilizar o volume máximo esperado por janela de aplicação.

---

# 13. Qualidade e validação do modelo

A DIDAX não deverá colocar o motor em produção pública apenas porque o modelo conseguiu gerar transcrições.

Será necessário construir um conjunto de referência.

## 13.1. Dataset de validação

Preparar gravações reais, autorizadas e anonimizadas sempre que possível, contemplando:

- Crianças com diferentes níveis de leitura.
- Diferentes velocidades.
- Diferentes sotaques regionais.
- Erros de pronúncia.
- Omissões.
- Substituições.
- Repetições.
- Hesitações.
- Ruído ambiental.
- Diferentes dispositivos de gravação.

Cada gravação deverá possuir avaliação de referência feita por especialistas.

## 13.2. Métricas de validação

| Métrica | Finalidade |
|---|---|
| Word Error Rate (WER) | Avaliar qualidade da transcrição |
| Word Alignment Accuracy | Avaliar alinhamento |
| Precision/Recall dos erros | Avaliar identificação de erros de leitura |
| MAE de WCPM | Comparar velocidade automática e humana |
| Correlação da prosódia | Comparar avaliação automática e especialistas |
| Taxa de encaminhamento | Medir revisões humanas necessárias |
| Taxa de falso aceite | Medir resultados incorretamente publicados automaticamente |

## 13.3. Metas iniciais de engenharia

Estas metas são propostas para o piloto e deverão ser confirmadas com dados reais.

- WER inferior a 10% em áudios elegíveis.
- Erro médio absoluto de WCPM de até 5 palavras por minuto.
- Concordância de pelo menos 85% na classificação de erros.
- Correlação de pelo menos 0,80 entre avaliação automatizada e referência humana de prosódia.
- 100% dos resultados com rastreabilidade do modelo.
- 100% dos casos de baixa confiança encaminhados para revisão.

Não liberar a avaliação automática em produção sem verificar o desempenho por grupos de estudantes, condições acústicas e níveis de leitura.

---

# 14. Estratégia de implementação urgente

A implementação deverá priorizar capacidade operacional e validação, sem comprometer a qualidade da avaliação.

## Fase 1 — Motor mínimo funcional

**Objetivo:** conseguir receber um áudio e gerar avaliação de precisão e velocidade.

Entregas:

- Upload de áudio.
- Validação.
- ASR.
- Alinhamento.
- Identificação de erros.
- Cálculo de precisão.
- Cálculo de WCPM.
- Persistência dos resultados.
- Consulta pelo frontend.

## Fase 2 — Prosódia e confiança

Entregas:

- Extração de características acústicas.
- Análise de pausas.
- Análise de entonação.
- Análise de ritmo.
- Rubrica de prosódia.
- Confidence Engine.
- Encaminhamento para revisão.

## Fase 3 — Revisão humana

Entregas:

- Fila de avaliações.
- Interface de revisão.
- Edição da transcrição.
- Correção das palavras.
- Aprovação.
- Auditoria.
- Histórico.

## Fase 4 — Escala e operação

Entregas:

- Processamento em lote.
- Controle de concorrência.
- Observabilidade.
- Indicadores consolidados.
- Exportação.
- Testes de carga.
- Monitoramento operacional.

---

# 15. Plano de execução sugerido

| Período | Entrega |
|---|---|
| Dias 1–2 | Contratos de dados, upload e validação |
| Dias 3–4 | ASR e transcrição |
| Dias 5–6 | Alinhamento e identificação de erros |
| Dias 7–8 | Precisão e velocidade |
| Dias 9–11 | Prosódia e confiança |
| Dias 12–13 | Revisão humana |
| Dias 14–15 | Integração, testes e piloto |

**Importante:** esse cronograma representa uma meta agressiva para uma equipe pequena e pressupõe que a infraestrutura atual de gravação e o módulo de Fluência Leitora já estejam funcionando. Não representa garantia de validação pedagógica em 15 dias.

A validação com especialistas deve ocorrer paralelamente à implementação.

---

# 16. Estratégia de testes

## 16.1. Testes unitários

- Normalização de texto.
- Comparação de palavras.
- Distância de edição.
- Identificação de omissões.
- Identificação de substituições.
- Cálculo de precisão.
- Cálculo de WCPM.
- Cálculo de pausas.
- Cálculo de confiança.

## 16.2. Testes de integração

- Upload e storage.
- API e fila.
- Fila e worker.
- Worker e ASR.
- ASR e alinhamento.
- Alinhamento e scoring.
- Scoring e banco.
- Resultado e frontend.
- Revisão e auditoria.

## 16.3. Testes end-to-end

Cenários obrigatórios:

1. Estudante lê corretamente o texto.
2. Estudante omite palavras.
3. Estudante substitui palavras.
4. Estudante repete palavras.
5. Estudante apresenta hesitações.
6. Estudante interrompe a leitura.
7. Áudio apresenta ruído.
8. Áudio contém duas vozes.
9. Áudio apresenta silêncio excessivo.
10. ASR não consegue reconhecer a gravação.
11. Avaliação é encaminhada para revisão.
12. Revisor corrige e aprova o resultado.
13. Reprocessamento gera nova versão.
14. Usuário de outra escola tenta acessar a gravação.

## 16.4. Testes de carga

Simular:

- Upload concorrente.
- Processamento simultâneo.
- Pico de solicitações.
- Falha do provedor de IA.
- Retomada após indisponibilidade.
- Reprocessamento em lote.

---

# 17. Critérios de aceite do produto

O motor estará apto para piloto quando:

- [ ] Receber e armazenar áudios corretamente.
- [ ] Validar a qualidade da gravação.
- [ ] Reconhecer fala em português brasileiro.
- [ ] Alinhar a fala ao texto esperado.
- [ ] Identificar erros de leitura.
- [ ] Calcular precisão.
- [ ] Calcular WCPM.
- [ ] Produzir indicadores de prosódia.
- [ ] Produzir índice de confiança.
- [ ] Encaminhar avaliações duvidosas para revisão.
- [ ] Permitir correção humana.
- [ ] Registrar auditoria.
- [ ] Exibir resultados no módulo DIDAX.
- [ ] Garantir isolamento entre escolas.
- [ ] Passar pelos testes de qualidade.
- [ ] Apresentar resultados comparados com avaliações de especialistas.

A liberação para uma rede pública em larga escala exigirá validação adicional de capacidade, segurança, metodologia e operação.

---

# 18. Riscos técnicos

| Risco | Impacto | Mitigação |
|---|---|---|
| ASR interpreta incorretamente a fala infantil | Alto | Dataset específico e revisão |
| Prosódia não acompanha avaliação humana | Alto | Rubrica e calibração |
| Ruído prejudica a gravação | Alto | Validação e nova gravação |
| Alto custo de processamento | Alto | Benchmark de provedores e otimização |
| Volume de áudios acima da capacidade | Alto | Filas e workers escaláveis |
| Falsos erros de leitura | Alto | Alinhamento e revisão |
| Falhas de conectividade | Médio/alto | Upload resiliente e retomada |
| Vazamento de gravações | Crítico | Controle de acesso e criptografia |

---

# 19. Custos de IA

O custo deverá ser calculado por gravação processada.

Variáveis:

- Duração do áudio.
- Modelo ASR.
- Modelo de alinhamento.
- Processamento acústico.
- Reprocessamentos.
- Revisão humana.

A DIDAX deverá implementar métricas internas:

- Custo médio por áudio.
- Custo por estudante.
- Custo por avaliação.
- Custo por escola.
- Custo por rede.
- Percentual de reprocessamento.
- Percentual de revisão humana.

O motor não deverá depender de chamadas a LLM para cada palavra. O processamento principal deverá utilizar modelos de reconhecimento de fala e análise acústica, reservando modelos generativos para tarefas auxiliares que realmente agreguem valor.

Antes de fechar o contrato, deverá existir um benchmark de custo e capacidade com gravações representativas do público atendido.

---

# 20. Definition of Done

Uma funcionalidade será considerada concluída quando:

1. Implementação realizada.
2. Testes unitários aprovados.
3. Testes de integração aprovados.
4. Testes end-to-end aplicáveis aprovados.
5. Logs e métricas implementados.
6. Tratamento de erros implementado.
7. Segurança validada.
8. Documentação técnica atualizada.
9. Critérios de aceite atendidos.
10. Evidências de validação registradas.

---

# 21. Decisões técnicas obrigatórias antes da implementação

1. Definir o provedor/modelo ASR após benchmark com áudios infantis em português brasileiro.
2. Definir o modelo de forced alignment.
3. Definir a metodologia pedagógica de prosódia com especialistas.
4. Definir limiares de confiança com dados reais.
5. Definir a política de retenção dos áudios.
6. Definir a operação de revisão humana.
7. Definir o volume de processamento por janela.
8. Definir custos e limites operacionais.
9. Definir os critérios de validação e aceite com o contratante.

---

# 22. Resultado final esperado

Ao concluir o projeto, a DIDAX terá um motor de avaliação automatizada de fluência leitora integrado à plataforma.

O professor poderá consultar a leitura de cada estudante, identificar palavras incorretas, acompanhar precisão e velocidade e visualizar indicadores de prosódia.

O coordenador poderá acompanhar resultados consolidados e identificar estudantes e turmas que precisam de atenção.

A operação terá rastreabilidade, revisão humana, controle de qualidade e indicadores de processamento.

**A IA será responsável por acelerar a avaliação e padronizar a análise. A responsabilidade pedagógica continuará sendo humana.**

---

# 23. Ordem de implementação para engenharia

A ordem recomendada para começar imediatamente:

1. Criar o serviço `reading-ai-engine`.
2. Criar o contrato de integração com o backend Go.
3. Implementar o pipeline de áudio.
4. Integrar o primeiro modelo ASR.
5. Implementar o alinhamento forçado.
6. Implementar o cálculo de erros de leitura.
7. Implementar precisão e WCPM.
8. Implementar a primeira versão de prosódia.
9. Implementar confiança e revisão humana.
10. Integrar os resultados ao módulo de Fluência Leitora existente.

**Diretriz final:** não reescrever o módulo atual. Evoluir o que já existe, isolando o processamento de IA em um serviço próprio e mantendo o backend principal como responsável pelas regras de negócio, permissões e persistência transacional.