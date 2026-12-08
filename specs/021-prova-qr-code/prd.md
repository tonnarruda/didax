# DIDAX — Plataforma Unificada de Avaliações
## Especificação de Produto e Arquitetura Técnica (PRD)

**Produto:** DIDAX  
**Módulo:** Assessment Engine + DIDAX Scan  
**Versão:** 1.0  
**Status:** Proposta para desenvolvimento  
**Banco de dados:** MongoDB  
**Backend:** Go  
**Processamento de imagem:** Python + OpenCV  

---

# 1. Visão do produto

O DIDAX deverá oferecer uma plataforma unificada para criação, aplicação, correção e análise de avaliações escolares.

A plataforma suportará três modalidades:

1. Avaliações digitais.
2. Avaliações impressas com correção automática.
3. Avaliações híbridas.

As três modalidades deverão utilizar a mesma estrutura de avaliação, banco de questões, gabarito, critérios de pontuação e motor de resultados.

O objetivo é permitir que escolas e professores escolham como aplicar suas avaliações sem perder padronização, rastreabilidade ou capacidade de análise pedagógica.

## 1.1 Objetivos

- Permitir avaliações digitais e físicas.
- Automatizar a correção de questões objetivas.
- Reduzir o trabalho operacional dos professores.
- Consolidar resultados independentemente da modalidade.
- Identificar dificuldades de aprendizagem.
- Gerar indicadores por aluno, turma, disciplina e habilidade BNCC.
- Permitir avaliações com aplicação híbrida.
- Criar uma arquitetura escalável para múltiplas escolas.

## 1.2 Escopo inicial

Incluído:

- Questões de alternativa única.
- Questões de múltiplas respostas.
- Questões de verdadeiro ou falso.
- Gabaritos e pontuação.
- Aplicação digital.
- Geração de provas impressas.
- QR Code individualizado.
- Leitura OMR.
- Upload de fotografias.
- Upload de PDFs multipágina.
- Correção automática.
- Revisão manual de leituras duvidosas.
- Consolidação dos resultados.
- Relatórios de desempenho.

Fora do escopo inicial:

- Correção automática de questões discursivas.
- Reconhecimento de escrita manual.
- Redação e interpretação textual por IA.
- Provas adaptativas em tempo real.
- Reconhecimento facial.
- Monitoramento biométrico de alunos.

---

# 2. Conceito arquitetural

## 2.1 Arquitetura unificada

O DIDAX deverá possuir um único Assessment Engine, responsável por controlar todas as avaliações.

As modalidades digital, impressa e híbrida serão implementações diferentes da camada de aplicação e captura de respostas.

```mermaid
flowchart TD
    A[Professor] --> B[Assessment Management]
    B --> C[Question Bank]
    B --> D[Assessment Engine]

    D --> E[Digital Assessment]
    D --> F[Printed Assessment]
    D --> G[Hybrid Assessment]

    E --> H[Digital Response Capture]
    F --> I[QR Code + OMR]
    G --> J[Hybrid Response Capture]

    H --> K[Unified Correction Engine]
    I --> K
    J --> K

    K --> L[Assessment Results]
    L --> M[Student Performance]
    L --> N[Class Analytics]
    L --> O[BNCC Analytics]
```

## 2.2 Princípio fundamental

Não deverá existir um motor de correção diferente para cada modalidade.

Todas as respostas deverão ser convertidas para um modelo padronizado.

Exemplo:

```json
{
  "assessment_id": "assessment_123",
  "student_id": "student_456",
  "question_id": "question_001",
  "response": ["B"],
  "source": "printed",
  "status": "recognized"
}
```

O campo `source` identifica a origem da resposta:

- `digital`
- `printed`

Na modalidade híbrida, uma mesma avaliação poderá possuir respostas com ambas as origens.

O motor de correção não deverá depender da origem da resposta.

---

# 3. Modalidade 1 — Avaliação Digital

## 3.1 Descrição

O aluno acessa o DIDAX, visualiza a avaliação e responde diretamente pela plataforma.

A aplicação deverá funcionar em computadores, tablets e smartphones.

## 3.2 Fluxo do professor

1. Criar avaliação.
2. Selecionar questões do banco de questões.
3. Configurar pontuação.
4. Associar a avaliação a uma turma.
5. Definir data e período de aplicação.
6. Publicar avaliação.
7. Acompanhar a execução.
8. Consultar resultados.

## 3.3 Fluxo do aluno

1. Acessar sua conta.
2. Visualizar avaliações disponíveis.
3. Iniciar avaliação.
4. Responder questões.
5. Navegar entre questões.
6. Salvar respostas.
7. Finalizar avaliação.
8. Visualizar resultado conforme as regras de publicação.

## 3.4 Requisitos funcionais

| ID | Requisito |
|---|---|
| DIG-001 | Permitir acesso às avaliações disponíveis |
| DIG-002 | Exibir questões e alternativas |
| DIG-003 | Permitir selecionar uma alternativa |
| DIG-004 | Permitir selecionar múltiplas alternativas |
| DIG-005 | Permitir responder verdadeiro ou falso |
| DIG-006 | Salvar respostas automaticamente |
| DIG-007 | Permitir navegar entre questões |
| DIG-008 | Exibir progresso da avaliação |
| DIG-009 | Permitir finalizar avaliação |
| DIG-010 | Impedir alterações após encerramento, conforme configuração |
| DIG-011 | Registrar horário de início e conclusão |
| DIG-012 | Impedir duplicidade de submissões |
| DIG-013 | Permitir retomada de avaliações interrompidas, conforme configuração |

## 3.5 Requisitos não funcionais

- Persistência das respostas durante a execução.
- Controle de concorrência.
- Validação de autorização.
- Isolamento dos dados por escola.
- Registro de eventos relevantes.
- Compatibilidade com dispositivos móveis.

---

# 4. Modalidade 2 — Avaliação Impressa com Correção Automática

## 4.1 Descrição

O professor cria a avaliação no DIDAX e gera documentos imprimíveis.

Cada aluno recebe uma folha de respostas identificada por QR Code.

Após a aplicação, o professor fotografa as folhas ou envia um PDF com múltiplas páginas.

O DIDAX identifica os alunos, interpreta as marcações e corrige automaticamente as respostas.

## 4.2 Geração da avaliação impressa

O sistema deverá gerar:

- Caderno de questões.
- Folha de respostas.
- QR Code individual.
- Identificação da avaliação.
- Identificação visual da folha.
- Marcas de referência para processamento óptico.

A folha deverá possuir um template padronizado para leitura pelo OMR.

### Regras do QR Code

O QR Code deverá identificar uma folha específica, sem armazenar dados pessoais diretamente.

Exemplo:

```json
{
  "version": 1,
  "token": "random_sheet_token",
  "signature": "signed_token"
}
```

O servidor deverá resolver o token e identificar:

- Escola.
- Avaliação.
- Aluno.
- Turma.
- Versão da avaliação.
- Template utilizado.

O token deverá ser aleatório, não sequencial e validado no servidor.

## 4.3 Fluxo do professor

1. Criar avaliação.
2. Selecionar modalidade impressa.
3. Selecionar questões.
4. Selecionar turma.
5. Gerar folhas individuais.
6. Baixar PDF.
7. Imprimir e aplicar avaliação.
8. Acessar módulo de correção.
9. Enviar fotografias ou PDF.
10. Acompanhar processamento.
11. Revisar respostas duvidosas.
12. Confirmar resultados.
13. Publicar notas.

## 4.4 Fluxo de processamento

```mermaid
flowchart TD
    A[Upload de foto ou PDF] --> B[Validação do arquivo]
    B --> C[Separação das páginas]
    C --> D[Leitura do QR Code]
    D --> E{QR válido?}
    E -->|Não| F[Erro de identificação]
    E -->|Sim| G[Resolver aluno e avaliação]
    G --> H[Pré-processamento OpenCV]
    H --> I[Correção de perspectiva]
    I --> J[Leitura das alternativas]
    J --> K[Classificação das respostas]
    K --> L{Leitura confiável?}
    L -->|Sim| M[Correction Engine]
    L -->|Não| N[Revisão manual]
    N --> M
    M --> O[Persistência dos resultados]
    O --> P[Publicação]
```

## 4.5 Processamento OMR

O processamento será executado por um serviço Python independente.

Tecnologias:

- Python.
- OpenCV.
- ZXing.
- Pillow.
- PyMuPDF ou biblioteca equivalente para renderização de PDFs.

### Etapas

**1. Leitura do documento**

- Validar formato.
- Verificar resolução.
- Identificar quantidade de páginas.
- Extrair imagens do PDF.

**2. Identificação**

- Localizar QR Code.
- Validar token.
- Identificar folha e avaliação.

**3. Alinhamento**

- Detectar marcas de referência.
- Corrigir rotação.
- Corrigir perspectiva.
- Normalizar dimensões.

**4. Leitura**

- Identificar regiões das alternativas.
- Calcular preenchimento.
- Comparar alternativas.
- Classificar resposta.

**5. Resultado**

Cada questão deverá receber um dos seguintes estados:

| Estado | Descrição |
|---|---|
| recognized | Resposta identificada |
| blank | Questão não respondida |
| multiple | Múltiplas alternativas marcadas |
| ambiguous | Leitura duvidosa |
| unreadable | Região ilegível |

A confiança de leitura deverá ser registrada para auditoria.

Não será permitido selecionar automaticamente uma resposta quando houver ambiguidade.

## 4.6 Formas de envio

### Fotografia

Formatos aceitos:

- JPG.
- JPEG.
- PNG.
- HEIC, mediante conversão.

Requisitos:

- Uma folha por fotografia.
- Validação de qualidade.
- Detecção de desfoque.
- Correção de perspectiva.
- Identificação automática.

### PDF

Requisitos:

- PDF multipágina.
- Separação automática das páginas.
- Identificação independente por QR Code.
- Processamento assíncrono.
- Controle de páginas duplicadas.
- Relatório de páginas inválidas.

A ordem das páginas não deverá ser relevante para a identificação dos alunos.

## 4.7 Requisitos funcionais

| ID | Requisito |
|---|---|
| OMR-001 | Gerar folhas individualizadas |
| OMR-002 | Gerar QR Code exclusivo por folha |
| OMR-003 | Gerar PDF para impressão |
| OMR-004 | Permitir upload de fotografias |
| OMR-005 | Permitir upload de PDF multipágina |
| OMR-006 | Identificar aluno automaticamente |
| OMR-007 | Identificar avaliação e versão |
| OMR-008 | Corrigir perspectiva da imagem |
| OMR-009 | Identificar respostas preenchidas |
| OMR-010 | Identificar questões em branco |
| OMR-011 | Identificar múltiplas marcações |
| OMR-012 | Identificar leituras duvidosas |
| OMR-013 | Permitir revisão manual |
| OMR-014 | Impedir duplicidade de correções |
| OMR-015 | Permitir reprocessamento |
| OMR-016 | Gerar resultado individual |
| OMR-017 | Gerar relatório do lote |
| OMR-018 | Registrar histórico do processamento |

---

# 5. Modalidade 3 — Avaliação Híbrida

## 5.1 Descrição

A modalidade híbrida permitirá que uma avaliação combine questões respondidas digitalmente e questões respondidas em papel.

O professor poderá escolher quais questões serão digitais e quais serão impressas.

O aluno terá uma única avaliação lógica, independentemente da forma de resposta.

O resultado deverá ser consolidado pelo Assessment Engine.

## 5.2 Exemplo

Uma avaliação de Matemática possui 20 questões.

| Questões | Modalidade |
|---|---|
| 1 a 5 | Digital |
| 6 a 15 | Impressa |
| 16 a 20 | Digital |

O aluno responde às primeiras cinco questões no DIDAX, recebe uma folha de respostas para as dez questões impressas e finaliza as últimas cinco digitalmente.

O sistema consolida as 20 respostas.

## 5.3 Fluxo do professor

1. Criar avaliação.
2. Selecionar questões.
3. Escolher modalidade híbrida.
4. Definir origem de cada questão.
5. Selecionar turma.
6. Gerar material impresso.
7. Publicar parte digital.
8. Aplicar avaliação.
9. Receber respostas digitais.
10. Receber folhas impressas.
11. Processar OMR.
12. Consolidar respostas.
13. Revisar pendências.
14. Publicar resultado final.

## 5.4 Fluxo do aluno

1. Acessar avaliação digital.
2. Responder questões digitais.
3. Receber instruções para responder questões impressas.
4. Preencher folha de respostas.
5. Entregar a folha ao professor.
6. Aguardar processamento.
7. Consultar resultado consolidado.

## 5.5 Regras de negócio

- Cada questão deverá possuir uma modalidade de resposta definida.
- O mesmo aluno não poderá responder a mesma questão duas vezes sem uma regra explícita de substituição.
- Respostas digitais e impressas deverão compartilhar o mesmo identificador de avaliação.
- O resultado final deverá considerar todas as questões.
- Questões pendentes de processamento impedirão a publicação definitiva, conforme configuração.
- A pontuação deverá ser calculada uma única vez.
- A modalidade de origem deverá permanecer registrada.

## 5.6 Requisitos funcionais

| ID | Requisito |
|---|---|
| HYB-001 | Permitir selecionar modalidade híbrida |
| HYB-002 | Definir origem por questão |
| HYB-003 | Gerar folhas impressas individualizadas |
| HYB-004 | Publicar questões digitais |
| HYB-005 | Receber respostas digitais |
| HYB-006 | Receber respostas impressas |
| HYB-007 | Consolidar respostas |
| HYB-008 | Identificar questões pendentes |
| HYB-009 | Detectar respostas duplicadas |
| HYB-010 | Calcular nota consolidada |
| HYB-011 | Exibir origem de cada resposta |
| HYB-012 | Permitir revisão antes da publicação |

---

# 6. Assessment Engine — Motor Unificado

## 6.1 Responsabilidade

O Assessment Engine será responsável por:

- Gerenciar avaliações.
- Controlar questões.
- Gerenciar gabaritos.
- Registrar respostas.
- Aplicar critérios de correção.
- Calcular notas.
- Controlar tentativas.
- Consolidar resultados.

Não deverá depender da modalidade de aplicação.

## 6.2 Tipos de questões

O escopo inicial contempla:

| Tipo | Identificador | Regra |
|---|---|---|
| Alternativa única | single_choice | Uma alternativa correta |
| Múltiplas respostas | multiple_choice | Uma ou mais alternativas corretas |
| Verdadeiro ou falso | true_false | Uma resposta por afirmação |

A arquitetura deverá permitir inclusão de novos tipos futuramente.

## 6.3 Regras de pontuação

Cada questão deverá possuir um valor de pontuação.

Exemplo:

| Questão | Pontuação |
|---|---:|
| 1 | 0,5 |
| 2 | 0,5 |
| 3 | 1,0 |
| 4 | 1,0 |
| 5 | 2,0 |
| Total | 5,0 |

### Alternativa única

A resposta deverá ser comparada com a alternativa correta.

### Múltiplas respostas

A regra padrão do MVP será pontuação integral somente quando o conjunto selecionado corresponder exatamente ao gabarito.

Pontuação parcial poderá ser implementada como política configurável posteriormente.

### Verdadeiro ou falso

Cada afirmação será avaliada individualmente conforme o gabarito definido.

### Questões em branco

Receberão zero pontos, salvo regra específica configurada pelo professor.

---

# 7. Modelo de dados — MongoDB

## 7.1 Princípios

O MongoDB continuará sendo o banco oficial do DIDAX.

As coleções deverão seguir estes princípios:

- Separação por escola.
- Documentos com identificadores estáveis.
- Índices para consultas frequentes.
- Versionamento de avaliações.
- Controle de duplicidade.
- Histórico de correção.
- Evitar documentos excessivamente grandes.
- Não armazenar imagens diretamente nas coleções.

## 7.2 Coleções principais

| Coleção | Responsabilidade |
|---|---|
| assessments | Avaliações |
| assessment_questions | Questões associadas |
| assessment_attempts | Tentativas dos alunos |
| assessment_responses | Respostas individuais |
| assessment_sheets | Folhas geradas |
| assessment_templates | Templates OMR |
| correction_batches | Lotes de correção |
| correction_submissions | Arquivos enviados |
| correction_pages | Páginas processadas |
| correction_results | Resultados |
| correction_reviews | Revisões manuais |

## 7.3 Documento de avaliação

```json
{
  "_id": "assessment_123",
  "school_id": "school_001",
  "title": "Avaliação de Matemática",
  "subject_id": "math",
  "class_id": "class_001",
  "mode": "hybrid",
  "status": "published",
  "questions": [
    {
      "question_id": "q001",
      "position": 1,
      "source": "digital",
      "points": 1
    },
    {
      "question_id": "q002",
      "position": 2,
      "source": "printed",
      "points": 1
    }
  ],
  "version": 1,
  "created_at": "2026-12-07T12:00:00Z"
}
```

## 7.4 Documento de resposta

```json
{
  "_id": "response_001",
  "school_id": "school_001",
  "assessment_id": "assessment_123",
  "student_id": "student_001",
  "question_id": "q001",
  "selected_options": ["B"],
  "source": "digital",
  "status": "submitted",
  "submitted_at": "2026-12-07T12:00:00Z"
}
```

## 7.5 Documento de submissão impressa

```json
{
  "_id": "submission_001",
  "school_id": "school_001",
  "assessment_id": "assessment_123",
  "student_id": "student_001",
  "sheet_id": "sheet_001",
  "batch_id": "batch_001",
  "file_reference": "storage/path/file.jpg",
  "status": "processing",
  "processing_attempts": 0,
  "created_at": "2026-12-07T12:00:00Z"
}
```

## 7.6 Documento de resultado

```json
{
  "_id": "result_001",
  "school_id": "school_001",
  "assessment_id": "assessment_123",
  "student_id": "student_001",
  "total_questions": 20,
  "correct_answers": 16,
  "incorrect_answers": 3,
  "blank_answers": 1,
  "score": 8.0,
  "maximum_score": 10.0,
  "status": "corrected",
  "published": false,
  "version": 1,
  "created_at": "2026-12-07T12:00:00Z"
}
```

Os exemplos são contratos conceituais. Os tipos definitivos deverão seguir os padrões de identificadores, datas e estruturas já existentes no DIDAX.

## 7.7 Índices recomendados

```javascript
db.assessments.createIndex({
  school_id: 1,
  class_id: 1,
  status: 1
});

db.assessment_responses.createIndex({
  school_id: 1,
  assessment_id: 1,
  student_id: 1,
  question_id: 1
}, {
  unique: true
});

db.assessment_sheets.createIndex({
  school_id: 1,
  token_hash: 1
}, {
  unique: true
});

db.correction_submissions.createIndex({
  school_id: 1,
  assessment_id: 1,
  student_id: 1
});

db.correction_results.createIndex({
  school_id: 1,
  assessment_id: 1,
  student_id: 1
}, {
  unique: true
});
```

A unicidade deverá considerar o modelo de tentativas e versões adotado no DIDAX. Os índices devem ser ajustados antes da implantação para não conflitar com dados existentes.

---

# 8. Arquitetura técnica

## 8.1 Stack

| Camada | Tecnologia |
|---|---|
| Frontend | Stack atual do DIDAX |
| Backend | Go |
| Banco | MongoDB |
| OMR | Python + OpenCV |
| QR Code | ZXing |
| Fila | Redis + Asynq |
| Arquivos | Object Storage |
| Comunicação | REST API |
| Observabilidade | Logs estruturados e métricas |

## 8.2 Componentes

### Go API

Responsável por:

- Gestão das avaliações.
- Gestão de questões.
- Controle de alunos.
- Controle de permissões.
- Geração de folhas.
- Recebimento de arquivos.
- Gerenciamento de lotes.
- Consulta de resultados.
- Publicação de notas.

### Python OMR Worker

Responsável por:

- Processamento das imagens.
- Leitura de QR Codes.
- Alinhamento de páginas.
- Identificação das alternativas.
- Classificação de respostas.
- Retorno dos resultados de leitura.

O serviço Python não deverá ter responsabilidade sobre o cálculo final das notas.

### Redis + Asynq

Responsável por:

- Fila de processamento.
- Controle de tentativas.
- Retentativas de tarefas.
- Processamento paralelo.
- Controle de tarefas pendentes.

### Object Storage

Responsável por armazenar:

- Fotografias originais.
- PDFs enviados.
- Imagens normalizadas.
- Evidências de processamento, quando necessário.

---

# 9. APIs

## 9.1 Avaliações

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /api/assessments | Criar avaliação |
| GET | /api/assessments/{id} | Consultar avaliação |
| PUT | /api/assessments/{id} | Atualizar avaliação |
| POST | /api/assessments/{id}/publish | Publicar avaliação |
| GET | /api/assessments/{id}/results | Consultar resultados |

## 9.2 Avaliação digital

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /api/assessments/{id}/attempts | Iniciar tentativa |
| POST | /api/attempts/{id}/responses | Salvar resposta |
| POST | /api/attempts/{id}/submit | Finalizar avaliação |
| GET | /api/attempts/{id} | Consultar tentativa |

## 9.3 Avaliação impressa

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /api/assessments/{id}/sheets/generate | Gerar folhas |
| GET | /api/assessments/{id}/sheets/download | Baixar PDF |
| POST | /api/assessments/{id}/corrections | Criar lote |
| POST | /api/corrections/{id}/uploads | Enviar arquivos |
| GET | /api/corrections/{id} | Consultar lote |
| GET | /api/corrections/{id}/results | Consultar resultados |
| GET | /api/corrections/{id}/reviews | Consultar pendências |
| PATCH | /api/corrections/reviews/{id} | Revisar resposta |
| POST | /api/corrections/{id}/publish | Publicar notas |

## 9.4 Serviço OMR

Contrato interno de processamento:

```json
{
  "submission_id": "submission_001",
  "sheet_token": "token_001",
  "template_id": "template_001",
  "answers": [
    {
      "question_id": "q001",
      "selected_options": ["A"],
      "confidence": 0.99,
      "status": "recognized"
    },
    {
      "question_id": "q002",
      "selected_options": [],
      "confidence": 0.98,
      "status": "blank"
    }
  ]
}
```

A API interna deverá autenticar os workers e validar a origem de cada processamento.

---

# 10. Segurança e LGPD

Requisitos obrigatórios:

- Isolamento de dados por escola.
- Controle de acesso por perfil.
- QR Code sem informações pessoais.
- Tokens não previsíveis.
- Armazenamento protegido de imagens.
- URLs temporárias para arquivos.
- Criptografia em trânsito.
- Política de retenção.
- Registro de auditoria.
- Controle de acesso aos resultados.
- Proteção contra submissões duplicadas.
- Exclusão de dados conforme política de retenção e obrigações legais.

O tratamento deverá observar a LGPD e o melhor interesse de crianças e adolescentes.

---

# 11. Observabilidade e monitoramento

O sistema deverá monitorar:

| Métrica | Objetivo |
|---|---|
| processing_time | Tempo médio por página |
| omr_recognition_rate | Taxa de reconhecimento |
| ambiguous_answers | Quantidade de respostas duvidosas |
| invalid_qr_codes | QR Codes inválidos |
| failed_pages | Páginas com falha |
| queue_size | Tamanho da fila |
| retry_count | Quantidade de retentativas |
| duplicate_submissions | Submissões duplicadas |
| manual_review_rate | Percentual de revisões manuais |

O dashboard administrativo deverá apresentar o volume de avaliações processadas e a qualidade do reconhecimento.

---

# 12. Plano de testes e qualidade

## 12.1 Testes funcionais

- Criar avaliação digital.
- Criar avaliação impressa.
- Criar avaliação híbrida.
- Gerar folhas individualizadas.
- Receber fotografias.
- Receber PDF multipágina.
- Identificar QR Code.
- Corrigir respostas.
- Consolidar resultados.
- Revisar respostas.
- Publicar notas.

## 12.2 Testes OMR

Criar uma massa de testes com:

- Imagens inclinadas.
- Diferentes condições de iluminação.
- Fotografias de diferentes celulares.
- Folhas amassadas.
- Marcações fracas.
- Rasuras.
- Alternativas múltiplas.
- Questões em branco.
- Imagens desfocadas.
- QR Codes danificados.
- PDFs com páginas fora de ordem.

## 12.3 Critérios de aceite

| Cenário | Resultado esperado |
|---|---|
| Resposta claramente preenchida | Identificação correta |
| Questão em branco | Classificação blank |
| Duas alternativas preenchidas | Classificação multiple |
| Baixa confiança | Revisão manual |
| QR inválido | Bloqueio |
| Página duplicada | Não duplicar nota |
| PDF com várias páginas | Identificação independente |
| Reprocessamento | Resultado idempotente |
| Avaliação híbrida | Consolidação das duas origens |
| Gabarito alterado | Histórico preservado |

### Meta de qualidade

Meta inicial: pelo menos 99% de concordância na leitura automática de marcações válidas em uma massa de testes representativa.

A taxa de reconhecimento deverá ser calculada por questão, comparando o resultado automático com o gabarito humano de referência.

Casos ambíguos não deverão ser contabilizados como respostas reconhecidas corretamente.

---

# 13. Roadmap de desenvolvimento

## Fase 1 — Assessment Engine

**Objetivo:** estabelecer a estrutura unificada.

Entregas:

- Modelo unificado de avaliação.
- Tipos de questões.
- Gabarito.
- Regras de pontuação.
- Registro de respostas.
- Motor de correção.
- Persistência MongoDB.

## Fase 2 — Avaliação Digital

**Objetivo:** consolidar a aplicação digital.

Entregas:

- Interface do aluno.
- Salvamento automático.
- Controle de tentativas.
- Finalização.
- Resultados.
- Relatórios básicos.

## Fase 3 — DIDAX Scan

**Objetivo:** implementar correção física.

Entregas:

- Gerador de folhas.
- QR Code.
- Template OMR.
- Serviço Python.
- OpenCV.
- Upload de fotos.
- Processamento de PDFs.
- Fila assíncrona.
- Revisão manual.
- Correção automática.

## Fase 4 — Avaliação Híbrida

**Objetivo:** permitir múltiplas origens na mesma avaliação.

Entregas:

- Configuração por questão.
- Aplicação digital e impressa.
- Consolidação de respostas.
- Identificação de pendências.
- Correção unificada.
- Publicação de resultados.

## Fase 5 — Inteligência Pedagógica

**Objetivo:** transformar resultados em indicadores educacionais.

Entregas:

- Relatório por aluno.
- Relatório por turma.
- Indicadores por disciplina.
- Indicadores por habilidade BNCC.
- Questões com maior índice de erro.
- Evolução do desempenho.
- Comparação entre avaliações.

---

# 14. Critérios de conclusão do projeto

O projeto será considerado funcional quando:

1. O professor conseguir criar uma avaliação.
2. O professor conseguir aplicar a avaliação digitalmente.
3. O professor conseguir gerar uma prova impressa.
4. O sistema conseguir identificar alunos por QR Code.
5. O sistema conseguir ler alternativas preenchidas.
6. O sistema conseguir processar fotografias e PDFs.
7. O professor conseguir revisar leituras duvidosas.
8. O sistema conseguir calcular notas automaticamente.
9. O professor conseguir combinar questões digitais e impressas.
10. O sistema conseguir consolidar todas as respostas.
11. Os resultados forem consultáveis por aluno e turma.
12. O processamento possuir rastreabilidade e controle de duplicidade.

---

# 15. Decisões arquiteturais

| Decisão | Definição |
|---|---|
| Banco oficial | MongoDB |
| Backend principal | Go |
| Serviço OMR | Python |
| Processamento de imagem | OpenCV |
| Identificação física | QR Code |
| Fila | Redis + Asynq |
| Armazenamento de arquivos | Object Storage |
| Motor de correção | Unificado |
| Modalidades | Digital, impressa e híbrida |
| Questões iniciais | Objetivas |
| Revisão humana | Obrigatória para casos ambíguos |
| Resultados | Consolidados por avaliação e aluno |

## 16. Diretriz final de arquitetura

O DIDAX não deverá tratar avaliação digital, impressa e híbrida como três produtos diferentes.

Deverá existir um único sistema de avaliações, com três mecanismos de aplicação e captura de respostas.

Essa decisão reduz duplicação de código, simplifica manutenção, facilita evolução e permite que a escola escolha a modalidade de aplicação sem alterar a estrutura pedagógica ou os relatórios.

**Nome do módulo:** DIDAX Assessment Engine  
**Nome do módulo de leitura física:** DIDAX Scan  
**Resultado esperado:** uma plataforma única de criação, aplicação, correção e análise de avaliações escolares.