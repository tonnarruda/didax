# ADR-01 — Arquitetura de Inteligência Artificial e Reading Intelligence Engine

**Produto:** Módulo Fluência Leitora do Didax  
**Documento:** ADR-01  
**Versão:** 2.1  
**Data:** 25/12/2026  
**Status:** Proposta arquitetural para validação na POC  
**Decisão principal:** Arquitetura híbrida modular, orientada por um Reading Intelligence Engine (RIE).

---

# 1. Contexto

O módulo precisa avaliar a leitura de crianças do 1º ao 5º ano do Ensino Fundamental, utilizando gravações de áudio para identificar características do comportamento de leitura.

A avaliação não pode se limitar à transcrição do áudio. É necessário compreender como a criança está lendo, identificar ocorrências, calcular indicadores, avaliar a confiabilidade das evidências e produzir informações pedagogicamente relevantes.

O problema envolve diferentes dimensões:

- Reconhecimento de fala infantil em português brasileiro.
- Identificação de palavras pronunciadas, omitidas, substituídas ou inseridas.
- Identificação de hesitações, repetições, autocorreções e pausas.
- Alinhamento temporal entre áudio e texto esperado.
- Cálculo de métricas de fluência.
- Classificação do desempenho leitor.
- Interpretação pedagógica dos resultados.
- Acompanhamento da evolução do estudante.

Nenhum modelo isolado resolve satisfatoriamente todas essas necessidades.

Portanto, a arquitetura deverá combinar modelos de inteligência artificial, processamento de áudio, algoritmos determinísticos, critérios pedagógicos e mecanismos de validação.

# 2. Decisão arquitetural

Adotar uma arquitetura híbrida e modular, tendo o **Reading Intelligence Engine (RIE)** como componente central de inteligência do produto.

O Reading Intelligence Engine será responsável por combinar evidências provenientes dos modelos de áudio, algoritmos de processamento, mecanismos de confiança e regras pedagógicas.

Não será simplesmente um LLM ou um modelo de reconhecimento de fala.

Será um conjunto coordenado de componentes responsáveis por interpretar o comportamento de leitura da criança.

A arquitetura deverá permitir:

1. Substituir fornecedores e modelos sem reescrever o produto.
2. Utilizar tecnologias open source sempre que tecnicamente viável.
3. Introduzir modelos especializados em leitura infantil brasileira.
4. Aprimorar a precisão com dados autorizados e avaliações humanas.
5. Versionar modelos, algoritmos e critérios pedagógicos.
6. Explicar os resultados com base em evidências rastreáveis.
7. Manter as métricas e classificações independentes de respostas generativas de LLMs.

## 2.1. Onde cada parte roda

| Parte | Onde |
|---|---|
| Cadastro, login, contrato, telas, fila, áudio, histórico, LLM | Didax: `frontend/` e `backend/` |
| Preparação do áudio, VAD, ASR, alinhamento e RIE | Motor de leitura: serviço em Python, sem estado |

O motor não tem banco, fila nem armazenamento, e não sabe quem é o aluno. Motivos:

1. A API cifra o áudio antes de gravar no R2. Para o motor ler de lá, seria preciso dar a ele a chave que protege também as provas e redações.
2. Sem dado de criança guardado no motor, há um lugar só para reter, exportar e apagar.
3. O motor pode ser trocado ou desligado sem migração de dados.

# 3. Visão geral da arquitetura

A arquitetura será organizada em cinco camadas principais:

1. Application Layer — telas e regras do módulo `leitura`, no frontend e na API do Didax.
2. Audio Processing Layer — processamento e extração de informações do áudio.
3. Reading Intelligence Engine — núcleo de inteligência e interpretação da leitura.
4. Pedagogical Intelligence Layer — interpretação pedagógica e geração de recomendações.
5. Data and Learning Layer — armazenamento, rastreabilidade e evolução dos modelos.

## 3.1. Diagrama arquitetural

```mermaid
flowchart TD
    A[Aluno / navegador] --> B[API do Didax: módulo leitura]
    B --> C[R2: áudio cifrado]
    B --> D[Fila no MongoDB]
    D -->|bytes do áudio + texto esperado| E1

    subgraph M[Motor de leitura, Python, sem estado]
      E1[Preparação do áudio] --> E2[VAD]
      E2 --> E3[ASR]
      E3 --> E4[Forced Alignment]
      E4 --> F1[Comparação com o texto]
      F1 --> F2[Eventos]
      F2 --> F3[Métricas]
      F3 --> F4[Confiança]
      F4 --> F5[Classificação]
      F5 --> F6[Resultado com evidências]
    end

    F6 --> H[Tentativa no MongoDB]
    H --> G[LLM: interpretação pedagógica]
    G --> H
    H --> I[Telas do professor]
    I --> J[Revisão humana]
    J --> H
```

O fluxo de treinamento e evolução dos modelos deverá ser controlado e separado do processamento operacional das avaliações.

# 4. Reading Intelligence Engine (RIE)

## 4.1. Definição

O Reading Intelligence Engine será o principal núcleo tecnológico do produto.

Sua responsabilidade será transformar evidências extraídas das gravações em uma avaliação estruturada e confiável do comportamento de leitura.

O RIE deverá responder a perguntas como:

- A criança leu o texto apresentado?
- Quais palavras foram pronunciadas corretamente?
- Quais palavras foram omitidas ou substituídas?
- Houve inserções, repetições ou autocorreções?
- A criança demonstrou hesitação ou dificuldade na leitura?
- Qual foi o ritmo de leitura?
- Qual é a precisão da leitura?
- Quais evidências sustentam a classificação?
- O resultado possui confiança suficiente para ser apresentado?
- Quais aspectos precisam de revisão humana?

## 4.2. Responsabilidades

O RIE será responsável por:

- Consolidar os resultados dos modelos de áudio.
- Comparar o texto esperado com o conteúdo reconhecido.
- Identificar eventos de leitura.
- Analisar evidências temporais e fonéticas disponíveis.
- Calcular métricas.
- Avaliar a confiança das evidências.
- Aplicar critérios pedagógicos versionados.
- Classificar o desempenho leitor.
- Produzir um resultado estruturado e rastreável.
- Identificar situações inconclusivas.
- Registrar informações para evolução futura dos modelos.

## 4.3. Componentes internos

### A. Audio Evidence Adapter

Recebe e padroniza as saídas dos componentes de processamento de áudio.

Deve permitir que diferentes fornecedores de ASR, alinhamento e modelos especializados sejam utilizados sem acoplamento ao restante do motor.

### B. Text Comparison Engine

Compara o texto esperado com o texto reconhecido.

Identifica possíveis:

- Omissões.
- Substituições.
- Inserções.
- Repetições.
- Divergências entre palavras esperadas e reconhecidas.

A comparação textual não deve ser considerada evidência definitiva de erro. Deve ser confrontada com as informações disponíveis do áudio.

### C. Reading Event Detection Engine

Identifica e classifica eventos relacionados ao comportamento de leitura.

Eventos previstos:

| Evento | Descrição |
|---|---|
| Omissão | Palavra esperada não identificada na leitura |
| Substituição | Palavra diferente da esperada |
| Inserção | Palavra adicional |
| Repetição | Repetição de palavra ou trecho |
| Autocorreção | Criança corrige uma leitura anterior |
| Hesitação | Interrupção ou incerteza durante a leitura |
| Pausa | Intervalo sem produção de fala |
| Silabação | Leitura segmentada em sílabas |
| Reinício | Retomada de uma palavra ou trecho |
| Divergência fonética | Pronúncia divergente que exige análise |
| Não reconhecida | Evidência insuficiente para identificar a palavra |

Cada evento deverá armazenar sua posição, evidência, confiança, origem e possibilidade de revisão.

### D. Metrics Engine

Responsável pelo cálculo determinístico das métricas.

Indicadores iniciais:

- Palavras corretas por minuto (PCPM).
- Palavras por minuto (PPM).
- Precisão da leitura.
- Taxa de erros.
- Quantidade e tipos de ocorrências.
- Duração total da leitura.
- Tempo de pausas.
- Frequência de autocorreções.

As fórmulas e regras de contabilização deverão ser versionadas.

A avaliação de palavras isoladas deverá utilizar métricas próprias, sem aplicar automaticamente indicadores de leitura de texto contínuo.

### E. Confidence Engine

Avalia a confiabilidade do resultado.

Deverá considerar:

- Qualidade da gravação.
- Clareza da fala.
- Confiança do reconhecimento de fala, quando disponível.
- Qualidade do alinhamento temporal.
- Consistência entre transcrição e evidências acústicas.
- Concordância entre componentes.
- Condições de gravação.

Estados iniciais:

- Alta confiança.
- Média confiança.
- Baixa confiança.
- Inconclusivo.

A confiança deverá ser calibrada com dados reais e avaliações humanas, e não baseada apenas em scores fornecidos por um modelo.

### F. Fluency Classifier

Responsável pela classificação do desempenho leitor.

Categorias iniciais:

1. Pré-leitor.
2. Leitor iniciante.
3. Leitor em desenvolvimento.
4. Leitor fluente.

A classificação deverá utilizar critérios pedagógicos configuráveis e versionados, considerando o ano escolar, o instrumento de avaliação e o tipo de atividade.

Os parâmetros definitivos deverão ser estabelecidos com validação pedagógica.

O classificador não deverá depender de respostas livres de um LLM.

### G. Evidence Aggregator

Consolida as evidências dos componentes anteriores.

Produz o resultado estruturado que será utilizado pela camada pedagógica e pelo módulo `leitura`.

Deverá manter rastreabilidade entre:

- Áudio original.
- Transcrição.
- Alinhamento.
- Eventos identificados.
- Métricas.
- Confiança.
- Classificação.
- Versões dos modelos e regras utilizadas.

# 5. Audio Processing Layer

Essa camada será responsável por transformar a gravação original em evidências utilizáveis pelo Reading Intelligence Engine.

## 5.1. Audio Intake

Na API do Didax: receber a gravação, limitar tamanho e duração, cifrar, gravar no R2, criar a tentativa e colocar na fila.

No motor: validar formato, integridade, duração e qualidade.

## 5.2. Audio Preprocessing

Tecnologias candidatas:

- FFmpeg.
- Librosa.
- NumPy.
- SoundFile.

Responsabilidades:

- Normalização de áudio quando apropriado.
- Conversão de formatos.
- Ajustes de canais e sample rate.
- Remoção de ruídos quando tecnicamente justificada.
- Preparação para os modelos seguintes.

O áudio original é preservado pela API para reprocessamento, até o fim do prazo de retenção. O motor descarta a cópia ao responder.

## 5.3. Voice Activity Detection (VAD)

**Tecnologia inicial:** Silero VAD.

Responsabilidade:

Identificar segmentos de fala e silêncio.

Aplicações:

- Identificação de pausas.
- Separação de trechos de fala.
- Apoio ao cálculo de duração.
- Identificação de gravações sem fala suficiente.

O VAD não deverá ser tratado como detector de erros de leitura.

## 5.4. Automatic Speech Recognition (ASR)

**Tecnologia inicial:** Whisper / faster-whisper.

Responsabilidade:

Converter a fala da criança em texto.

A primeira implementação deverá utilizar processamento local, permitindo avaliar custos e desempenho sem depender inicialmente de uma API comercial.

A escolha definitiva dependerá dos resultados da POC com gravações reais de crianças brasileiras.

Pontos críticos:

- Reconhecimento de fala infantil.
- Sotaques regionais brasileiros.
- Pronúncia em desenvolvimento.
- Vocabulário infantil.
- Leitura lenta e segmentada.
- Baixa intensidade de voz.
- Ruídos ambientais.

A transcrição deverá ser considerada uma hipótese de reconhecimento, não uma verdade absoluta.

## 5.5. Forced Alignment

**Tecnologia inicial:** WhisperX.

Responsabilidade:

Associar palavras e segmentos da transcrição a posições temporais no áudio.

Permite:

- Localizar palavras.
- Estimar duração.
- Analisar pausas.
- Relacionar eventos com trechos específicos da gravação.

Forced alignment não comprova que uma palavra foi pronunciada corretamente. É uma fonte adicional de evidência.

# 6. Pedagogical Intelligence Layer

## 6.1. Objetivo

Transformar os resultados estruturados do Reading Intelligence Engine em informações compreensíveis e úteis para o professor.

Essa camada não deverá executar novamente a avaliação técnica da leitura.

Sua função será interpretar os resultados já produzidos.

## 6.2. LLM Provider

**Tecnologia inicial:** o provedor de IA do Didax, que já permite trocar de fornecedor. A chamada sai da API, não do motor.

Responsabilidades:

- Interpretar indicadores.
- Explicar dificuldades identificadas.
- Identificar padrões de comportamento leitor.
- Produzir devolutivas pedagógicas.
- Recomendar atividades.
- Apoiar o professor no planejamento de intervenções.
- Comparar avaliações anteriores quando houver dados suficientes.

O LLM deverá receber dados estruturados do RIE, e não ser responsável pelo processamento primário do áudio.

## 6.3. Regras de utilização do LLM

O LLM:

- Não deverá calcular métricas.
- Não deverá alterar eventos identificados.
- Não deverá classificar diretamente a criança.
- Não deverá inventar evidências.
- Não deverá produzir diagnóstico clínico.
- Deverá indicar limitações quando os dados forem insuficientes.
- Deverá vincular suas interpretações aos indicadores disponíveis.

A interpretação pedagógica deverá ser validada por critérios de qualidade e avaliação humana.

# 7. Data and Learning Layer

## 7.1. Objetivo estratégico

Construir uma base de dados de qualidade que permita evoluir continuamente a inteligência do produto.

O objetivo de longo prazo é reduzir a dependência de modelos genéricos, desenvolvendo capacidades especializadas em leitura infantil em português brasileiro.

O diferencial competitivo não deverá ser a utilização de Whisper, Claude ou qualquer outro fornecedor específico.

Deverá ser o conhecimento acumulado pelo produto sobre como crianças brasileiras aprendem a ler.

## 7.2. Dados a armazenar

Conforme consentimento, finalidade, necessidade e política de retenção:

- Áudio original.
- Metadados da avaliação.
- Texto esperado.
- Transcrição produzida.
- Eventos identificados.
- Métricas calculadas.
- Classificação.
- Scores de confiança.
- Versões dos modelos.
- Resultado da revisão humana.
- Correções realizadas pelos avaliadores.
- Interpretação pedagógica.
- Feedback sobre recomendações.

## 7.3. Human-in-the-loop

O produto deverá permitir que avaliadores humanos revisem resultados quando necessário.

A revisão poderá identificar:

- Erros de reconhecimento de fala.
- Eventos classificados incorretamente.
- Problemas de alinhamento.
- Divergências de interpretação.
- Classificações inadequadas.

Os resultados revisados poderão compor um conjunto de dados de referência, desde que atendidos os requisitos de autorização, governança e qualidade.

A avaliação humana deverá possuir critérios claros e, nos casos críticos, mecanismos de concordância entre avaliadores.

## 7.4. Evolução para modelos especializados

A arquitetura deverá permitir uma evolução gradual:

**Fase 1 — Utilização de modelos genéricos**

- Whisper para reconhecimento.
- Silero para detecção de fala.
- WhisperX para alinhamento.
- Algoritmos próprios para análise.

**Fase 2 — Especialização e calibração**

- Construção de conjuntos de dados anotados.
- Avaliação sistemática de erros.
- Ajuste de parâmetros.
- Adaptação de modelos quando tecnicamente justificada.
- Comparação com avaliações humanas.

**Fase 3 — Modelos especializados**

- Modelos de reconhecimento adaptados à fala infantil brasileira.
- Modelos especializados em eventos de leitura.
- Modelos de identificação de padrões fonéticos e prosódicos.
- Modelos auxiliares de avaliação de características da leitura.

**Fase 4 — Inteligência proprietária**

- Modelos próprios ou adaptados.
- Combinação de modelos especializados.
- Calibração por faixa escolar e instrumento.
- Avaliação contínua de desempenho.
- Monitoramento de deriva dos modelos.
- Redução progressiva da dependência de fornecedores genéricos.

O desenvolvimento de modelos próprios não deverá ser uma obrigação do MVP. Só deverá ocorrer quando os dados disponíveis demonstrarem benefício mensurável em precisão, custo, latência ou capacidade de avaliação.

# 8. Arquitetura tecnológica proposta

| Componente | Tecnologia inicial | Estratégia |
|---|---|---|
| Módulo `leitura` | Go e React | No backend e no frontend do Didax |
| Motor de leitura (`reading-engine/`) | Python + FastAPI | Serviço independente e sem estado |
| Processamento de áudio | FFmpeg, Librosa, NumPy | Open source |
| VAD | Silero VAD | Modelo local |
| ASR | Whisper / faster-whisper | Modelo local |
| Conferência pelo som | wav2vec2 em português (CTC) | Modelo local. No lugar do WhisperX: mede se o áudio sustenta cada erro, em vez de só dar tempos |
| Reading Intelligence Engine | Python | Desenvolvimento próprio |
| Metrics Engine | Python | Determinístico |
| Fluency Classifier | Python | Regras versionadas |
| LLM | Provedor de IA do Didax | Substituível |
| Fila | MongoDB | Mesmo modelo de fila que o Didax já usa |
| Banco de dados | MongoDB do Didax | Coleções `leitura_*` |
| Armazenamento de áudio | Cloudflare R2 do Didax | Cifrado pela API |
| Observabilidade | Logs estruturados | Sem dado pessoal |

PostgreSQL, Redis e Celery saíram da proposta: seriam mais um banco e uma fila para manter e proteger, sem ganho nesta etapa. Redis volta à mesa se a fila no MongoDB virar gargalo medido.

As tecnologias são candidatas iniciais, não decisões irreversíveis.

A infraestrutura deverá começar em CPU na POC. GPU será considerada somente se os benchmarks justificarem o investimento.

Hospedagem em aberto. A API roda hoje no plano gratuito do Render, que dorme após 15 minutos sem acesso, e a fila para junto. O motor precisa de um serviço próprio, com memória para os modelos. O POC-01 deve medir memória, tempo por minuto de áudio e custo mensal antes da escolha.

# 9. Fluxo operacional completo

1. Professor inicia uma avaliação.
2. Sistema identifica estudante, ano escolar e instrumento.
3. Estudante realiza a leitura.
4. Gravação é enviada e armazenada.
5. Sistema cria uma tarefa assíncrona.
6. Audio Processing Layer prepara o áudio.
7. VAD identifica segmentos de fala.
8. ASR produz a transcrição.
9. Forced Alignment produz evidências temporais.
10. Reading Intelligence Engine compara texto e transcrição.
11. Reading Intelligence Engine identifica eventos.
12. Metrics Engine calcula indicadores.
13. Confidence Engine avalia a confiabilidade.
14. Fluency Classifier aplica critérios pedagógicos.
15. Evidence Aggregator consolida o resultado.
16. Pedagogical Intelligence Layer utiliza o LLM para produzir a interpretação.
17. Resultado é disponibilizado ao professor.
18. Casos de baixa confiança podem ser encaminhados para revisão humana.
19. Dados revisados e autorizados alimentam o processo de evolução dos modelos.

# 10. Contrato de integração entre os componentes

O RIE deverá receber uma estrutura padronizada, independente do fornecedor de áudio.

Exemplo conceitual:

```json
{
  "request_id": "req-123",
  "grade": "2",
  "assessment_type": "text",
  "expected_text": "Texto esperado da avaliação",
  "audio": {
    "duration_ms": 45000
  },
  "asr": {
    "provider": "faster-whisper",
    "model_version": "model-version",
    "recognized_text": "Texto reconhecido",
    "segments": []
  },
  "alignment": {
    "provider": "whisperx",
    "words": []
  },
  "context": {
    "instrument_version": "1.0",
    "pedagogical_rules_version": "1.0"
  }
}
```

Saída conceitual:

```json
{
  "request_id": "req-123",
  "status": "completed",
  "reading_events": [],
  "metrics": {},
  "confidence": {
    "level": "medium",
    "reasons": []
  },
  "classification": {
    "level": "inconclusive",
    "rules_version": "1.0"
  },
  "evidence": [],
  "model_versions": {},
  "review_required": true
}
```

O formato definitivo deverá ser estabelecido durante a implementação e versionado como contrato de integração.

# 11. APIs e comunicação

O motor expõe só `POST /v1/analyze` e `GET /v1/health` (PRD-02, seção 16). A chamada é síncrona. Quem torna o processo assíncrono é a fila do módulo, na API.

As rotas usadas pelas telas ficam em `/v1/leitura/*` e os estados do processamento estão no PRD-01, seção 17.

# 12. Segurança, privacidade e LGPD

As gravações envolvem dados pessoais de crianças e exigem controles rigorosos.

Requisitos:

- Consentimento e base legal adequados ao tratamento.
- Observância do melhor interesse da criança.
- Controle de acesso por escola e perfil.
- Criptografia em trânsito e em repouso.
- Armazenamento seguro de gravações.
- Política de retenção e descarte.
- Registro de acesso e processamento.
- Separação lógica dos dados das escolas.
- Anonimização ou pseudonimização quando aplicável.
- Governança específica para utilização de dados em treinamento.
- Proibição de utilização para treinamento de modelos sem autorização e fundamento jurídico adequados.
- Avaliação dos fornecedores e contratos de processamento de dados.

A utilização de gravações para desenvolver modelos especializados deverá ser tratada como finalidade própria, com governança e autorização adequadas, não como consequência automática da realização de uma avaliação.

# 13. Observabilidade e rastreabilidade

Cada avaliação deverá permitir identificar:

- Modelo ASR utilizado.
- Versão do modelo.
- Modelo de alinhamento.
- Versão do RIE.
- Versão das regras pedagógicas.
- Tempo de processamento.
- Custos estimados.
- Erros técnicos.
- Nível de confiança.
- Necessidade de revisão humana.

Indicadores operacionais:

- Taxa de processamento concluído.
- Latência média e percentis.
- Custo por avaliação.
- Taxa de avaliações inconclusivas.
- Taxa de revisão humana.
- Concordância entre motor e avaliadores.
- Taxa de erro por componente.
- Desempenho por ano escolar e tipo de atividade.

# 14. Estratégia de validação da arquitetura

A arquitetura não deverá ser considerada validada apenas porque os modelos executam corretamente.

A POC deverá demonstrar que o conjunto consegue avaliar leituras infantis com qualidade mensurável.

## 14.1. Conjunto de validação

Criar uma base inicial de gravações autorizadas, contemplando:

- Diferentes anos escolares.
- Diferentes níveis de leitura.
- Diferentes sotaques brasileiros.
- Leitura lenta e rápida.
- Leitura silabada.
- Hesitações.
- Autocorreções.
- Omissões.
- Substituições.
- Repetições.
- Condições variadas de gravação.

As gravações deverão possuir transcrições e anotações de referência realizadas por avaliadores humanos.

## 14.2. Métricas de validação

| Dimensão | Indicador |
|---|---|
| ASR | Word Error Rate (WER) |
| Detecção de eventos | Precisão, recall e F1 |
| Alinhamento | Erro temporal |
| Métricas | Erro em relação à referência humana |
| Classificação | Concordância com avaliadores |
| Confiança | Calibração |
| Operação | Latência e custo por avaliação |

Os resultados deverão ser analisados separadamente por ano escolar, tipo de leitura e condições de gravação.

Não utilizar somente uma média geral para declarar a solução adequada.

## 14.3. Critério de avanço

O MVP deverá avançar para produção quando:

- O motor apresentar desempenho validado no conjunto de referência.
- Os principais eventos tiverem qualidade mensurável.
- Os resultados inconclusivos forem corretamente tratados.
- As métricas forem reproduzíveis.
- A classificação tiver critérios pedagógicos validados.
- Os custos e tempos de processamento forem conhecidos.
- A revisão humana estiver disponível para casos necessários.

Os limites quantitativos de aprovação serão definidos após a construção da linha de base da POC.

# 15. Roadmap arquitetural

| Fase | Entrega |
|---|---|
| POC-01 | Pipeline de áudio com VAD, Whisper e WhisperX |
| POC-02 | Primeira versão do Reading Intelligence Engine |
| POC-03 | Eventos, métricas e Confidence Engine |
| POC-04 | Fluency Classifier e validação pedagógica |
| MVP-01 | Módulo `leitura` no Didax: biblioteca, gravação, resultado e revisão humana |
| MVP-02 | Interpretação pedagógica por LLM |
| MVP-03 | Conjunto de dados de referência a partir das revisões autorizadas |
| Evolução 01 | Calibração e especialização dos modelos |
| Evolução 02 | Modelos especializados em leitura infantil brasileira |
| Evolução 03 | Inteligência proprietária e monitoramento contínuo |

# 16. Decisões pendentes

As decisões abaixo deverão ser tomadas durante a POC:

1. Qual versão do Whisper apresenta melhor desempenho com crianças brasileiras?
2. O WhisperX oferece alinhamento suficientemente confiável para leitura infantil?
3. Quais eventos podem ser detectados automaticamente com qualidade aceitável?
4. Como diferenciar uma dificuldade de leitura de uma falha do reconhecimento de fala?
5. Quais parâmetros pedagógicos serão utilizados por ano escolar?
6. Qual metodologia de referência será adotada?
7. Como tratar autocorreções, pausas e hesitações?
8. Quais critérios determinam um resultado inconclusivo?
9. Como será realizada a validação humana?
10. Qual o custo real de processamento por avaliação?
11. Qual modelo de LLM apresenta melhor relação entre qualidade e custo?
12. Quando haverá dados suficientes para especializar modelos próprios?
13. De onde virão as gravações autorizadas e quem fará a anotação humana?
14. O Whisper corrige sozinho as palavras lidas errado, escondendo o erro? Com que frequência?
15. Onde o motor será hospedado e quanto custa por mês?

# 17. Consequências da decisão

## Positivas

- Arquitetura independente de fornecedores.
- Maior controle sobre a qualidade das avaliações.
- Separação entre evidência técnica e interpretação pedagógica.
- Possibilidade de evolução contínua.
- Formação de uma base proprietária de conhecimento.
- Possibilidade de modelos especializados em português brasileiro.
- Redução progressiva da dependência de modelos genéricos.
- Maior capacidade de explicar e auditar resultados.

## Negativas e riscos

- Maior complexidade de implementação.
- Necessidade de validação pedagógica especializada.
- Necessidade de conjunto de dados de qualidade.
- Custos de armazenamento e processamento.
- Trabalho contínuo de avaliação dos modelos.
- Necessidade de governança rigorosa sobre gravações infantis.
- Risco de viés e desempenho desigual entre diferentes grupos de estudantes.

# 18. Princípios arquiteturais inegociáveis

1. O Reading Intelligence Engine será o núcleo de inteligência do produto.
2. Nenhum fornecedor de IA poderá ser um ponto de dependência arquitetural.
3. Métricas deverão ser calculadas deterministicamente.
4. Classificações deverão utilizar critérios pedagógicos explícitos e versionados.
5. O LLM será responsável pela interpretação, não pela geração de evidências.
6. Resultados deverão ser rastreáveis até suas evidências de origem.
7. Incerteza deverá ser tratada explicitamente.
8. A revisão humana deverá fazer parte da evolução do produto.
9. Dados de crianças não poderão ser utilizados automaticamente para treinamento.
10. Modelos próprios deverão ser desenvolvidos somente quando houver evidência de benefício técnico e econômico.

# 19. Decisão final proposta

Adotar o Reading Intelligence Engine como núcleo central da arquitetura de inteligência do módulo.

Os modelos de reconhecimento de fala, alinhamento e processamento de áudio serão componentes de entrada. Os algoritmos e regras pedagógicas serão responsáveis pela avaliação estruturada. O LLM será utilizado para interpretação pedagógica e geração de recomendações.

A arquitetura deverá permitir que, ao longo do tempo, os componentes genéricos sejam complementados ou substituídos por modelos especializados em leitura infantil em português brasileiro.

**A vantagem competitiva não será simplesmente utilizar inteligência artificial para transcrever uma criança lendo. Será construir inteligência capaz de compreender, com evidências e critérios pedagógicos, como crianças brasileiras estão aprendendo a ler.**