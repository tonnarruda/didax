# PRD-02 — Motor de Fluência Leitora com Inteligência Artificial

**Produto:** Plataforma SaaS de Avaliação de Fluência Leitora  
**Documento:** PRD-02  
**Versão:** 1.0  
**Data:** 25/12/2026  
**Status:** Especificação funcional para validação e implementação da POC  
**Dependência:** PRD-01 — Plataforma SaaS de Avaliação de Fluência Leitora com Inteligência Artificial

---

# 1. Objetivo

Especificar o funcionamento do Motor de Fluência Leitora, responsável por processar gravações de leitura realizadas por estudantes, identificar eventos durante a leitura, calcular indicadores de desempenho e produzir uma avaliação pedagógica.

O motor deverá transformar uma gravação de áudio e seu respectivo texto de referência em dados estruturados que permitam compreender:

- O que o estudante efetivamente leu.
- Quais palavras foram lidas corretamente.
- Quais palavras foram omitidas, substituídas ou adicionadas.
- Onde ocorreram repetições e autocorreções.
- Como foi o ritmo da leitura.
- Quais pausas e hesitações foram identificadas.
- Qual foi a precisão da leitura.
- Qual foi a quantidade de palavras corretas por minuto.
- Qual é o nível de fluência leitora demonstrado.
- Qual é o nível de confiança da avaliação.

O motor deverá funcionar de maneira consistente, rastreável, escalável e independente do fornecedor de inteligência artificial utilizado.

# 2. Princípios fundamentais

O desenvolvimento deverá respeitar os seguintes princípios:

## 2.1. Evidência antes de classificação

Nenhuma classificação pedagógica poderá ser produzida sem evidências suficientes.

O motor deverá distinguir:
- Resultado calculado com evidências confiáveis.
- Resultado calculado com ressalvas.
- Resultado inconclusivo.
- Avaliação que exige revisão humana.

## 2.2. Separação entre processamento e interpretação

O motor deverá separar quatro responsabilidades:

1. Processamento técnico do áudio.
2. Identificação dos eventos de leitura.
3. Cálculo dos indicadores.
4. Interpretação pedagógica.

Um modelo generativo não deverá ser responsável por inventar ou calcular métricas que podem ser determinadas matematicamente.

## 2.3. Transparência

Todo resultado deverá permitir rastrear:

- Áudio de origem.
- Texto esperado.
- Transcrição reconhecida.
- Alinhamento temporal.
- Eventos identificados.
- Métricas calculadas.
- Versão dos algoritmos utilizados.
- Nível de confiança.
- Eventuais revisões humanas.

## 2.4. Não confundir erro de reconhecimento com erro de leitura

O motor deverá considerar que crianças podem apresentar:

- Sotaques regionais.
- Variações de pronúncia.
- Reduções naturais da fala.
- Dificuldades articulatórias.
- Variações de velocidade.
- Interferência de ruído.
- Pronúncias que não são reconhecidas corretamente pelo ASR.

Uma divergência entre a transcrição automática e o texto esperado não poderá ser automaticamente contabilizada como erro cometido pelo estudante.

# 3. Escopo funcional

O motor deverá possuir os seguintes componentes:

| Componente | Responsabilidade |
|---|---|
| Audio Intake | Receber e validar gravações |
| Audio Preprocessor | Preparar o áudio para análise |
| Speech Detection | Detectar fala, silêncio e pausas |
| ASR Engine | Transcrever a leitura |
| Forced Alignment | Alinhar palavras e trechos ao áudio |
| Text Comparison | Comparar leitura e texto esperado |
| Event Detection | Identificar eventos de leitura |
| Metrics Engine | Calcular indicadores |
| Fluency Classifier | Classificar o desempenho |
| Confidence Engine | Avaliar a confiabilidade |
| Pedagogical Interpreter | Produzir interpretação pedagógica |
| Result Aggregator | Consolidar os resultados |

# 4. Entradas do motor

Cada avaliação deverá receber os seguintes dados:

| Campo | Obrigatório | Descrição |
|---|---|---|
| student_id | Sim | Identificador do estudante |
| assessment_id | Sim | Identificador da avaliação |
| expected_text | Sim | Texto que deverá ser lido |
| audio_file | Sim | Arquivo de áudio |
| grade | Sim | Ano escolar |
| assessment_type | Sim | Palavras ou texto |
| language | Sim | Idioma da avaliação |
| expected_duration | Não | Duração estimada |
| reading_session_id | Não | Identificador da sessão |

O motor deverá suportar dois tipos principais de avaliação:

**A. Leitura de palavras isoladas**

O estudante lê uma lista de palavras apresentadas individualmente.

**B. Leitura de texto**

O estudante realiza a leitura contínua de um texto apresentado na plataforma.

Os dois tipos deverão possuir métricas e critérios de interpretação próprios.

# 5. Pipeline de processamento

## 5.1. Etapa 1 — Audio Intake

Responsável por receber e validar o arquivo de áudio.

Validações:

- Formato suportado.
- Arquivo íntegro.
- Duração permitida.
- Tamanho máximo.
- Presença de áudio.
- Qualidade mínima para processamento.
- Identificação da sessão de avaliação.

Se o arquivo estiver inválido, o motor deverá interromper o processamento e retornar um erro estruturado.

## 5.2. Etapa 2 — Audio Preprocessor

Preparar o áudio para as etapas seguintes.

Responsabilidades:

- Normalização de volume quando apropriado.
- Conversão para formato interno padronizado.
- Tratamento técnico de canais.
- Análise de ruído.
- Verificação de clipping.
- Identificação de trechos com baixa qualidade.

O pré-processamento não poderá modificar artificialmente características importantes da pronúncia.

## 5.3. Etapa 3 — Speech Detection

Identificar:

- Início da fala.
- Final da fala.
- Trechos de silêncio.
- Pausas.
- Interrupções.
- Possíveis trechos sem fala.

O resultado deverá conter timestamps para permitir relacionar os eventos ao áudio original.

## 5.4. Etapa 4 — ASR Engine

O ASR (Automatic Speech Recognition) será responsável por converter a fala em texto.

Saída esperada:

- Transcrição completa.
- Segmentos identificados.
- Timestamps disponíveis.
- Confiança do reconhecimento, quando fornecida.
- Identificação de trechos incertos.

A transcrição deverá preservar informações necessárias para a análise da leitura.

O motor deverá manter a transcrição original, sem correção automática que esconda os erros cometidos pelo estudante.

Exemplo:

Texto esperado:

"O menino foi à escola."

Leitura reconhecida:

"O menino foi escola."

A transcrição deverá preservar a ausência da palavra "à".

## 5.5. Etapa 5 — Forced Alignment

O Forced Alignment deverá relacionar o texto de referência e os segmentos de áudio, estimando onde cada palavra foi pronunciada.

Para cada palavra, deverá ser possível obter:

- Texto esperado.
- Posição na sequência.
- Início estimado.
- Final estimado.
- Duração.
- Evidência de correspondência.
- Confiança do alinhamento, quando disponível.

O alinhamento não deverá ser tratado como prova isolada de que a palavra foi pronunciada corretamente.

## 5.6. Etapa 6 — Text Comparison

Comparar o texto esperado com a leitura reconhecida.

A comparação deverá identificar:

- Correspondências.
- Omissões.
- Substituições.
- Inserções.
- Repetições.
- Autocorreções.
- Divergências de pronúncia.
- Trechos inconclusivos.

O algoritmo deverá considerar a sequência de palavras e não apenas comparar strings completas.

Deverá suportar alinhamento de sequências por técnicas como distância de edição e variantes de alinhamento de palavras, com regras específicas para eventos de leitura.

# 6. Taxonomia de eventos

O motor deverá reconhecer os seguintes eventos.

## 6.1. Leitura correta

O estudante pronunciou a palavra esperada de forma compatível com os critérios definidos para o instrumento.

## 6.2. Omissão

Uma palavra esperada não foi identificada na leitura.

Exemplo:

Esperado: "A menina gosta de brincar."

Lido: "A menina gosta brincar."

Evento: omissão de "de".

## 6.3. Substituição

O estudante leu uma palavra diferente daquela apresentada.

Exemplo:

Esperado: "O cachorro correu."

Lido: "O cachorro pulou."

Evento: substituição de "correu" por "pulou".

O motor deverá distinguir substituição efetiva de erro de reconhecimento automático.

## 6.4. Inserção

O estudante pronunciou uma palavra que não estava no texto de referência.

Exemplo:

Esperado: "O menino brincou."

Lido: "O menino pequeno brincou."

Evento: inserção de "pequeno".

## 6.5. Repetição

O estudante repetiu uma palavra ou trecho durante a leitura.

Exemplo:

Esperado: "O menino correu."

Lido: "O menino menino correu."

O motor deverá identificar a repetição sem contabilizar a segunda ocorrência como uma nova palavra correta do texto.

## 6.6. Autocorreção

O estudante inicia uma leitura incorreta e corrige espontaneamente.

Exemplo:

Esperado: "A menina brincava."

Lido: "A men... menina brincava."

O motor deverá registrar:

- Palavra inicialmente tentada.
- Correção realizada.
- Tempo até a correção.
- Resultado final.
- Ocorrência de autocorreção.

A autocorreção deverá ser contabilizada separadamente dos erros não corrigidos.

## 6.7. Hesitação

Interrupção ou indecisão perceptível durante a leitura.

Exemplos:

- Início de uma palavra seguido de interrupção.
- Pausa acompanhada de tentativa de retomada.
- Repetição de fragmentos enquanto o estudante tenta decodificar uma palavra.

A hesitação não deverá ser confundida automaticamente com silêncio.

## 6.8. Pausa

Intervalo sem fala durante a leitura.

O motor deverá registrar:

- Início.
- Final.
- Duração.
- Localização em relação ao texto.
- Contexto linguístico.

As pausas deverão ser interpretadas de acordo com pontuação e estrutura sintática.

## 6.9. Silabação

Leitura fragmentada de uma palavra por meio de suas sílabas.

Exemplo:

Esperado: "boneca".

Leitura: "bo-ne-ca".

O motor deverá registrar a ocorrência de leitura silabada quando houver evidência suficiente.

A silabação não deverá ser considerada automaticamente um erro de leitura. Sua interpretação dependerá do objetivo pedagógico e do instrumento.

## 6.10. Reinício

O estudante interrompe uma sequência e recomeça a leitura de uma palavra ou trecho.

## 6.11. Divergência fonética

A pronúncia reconhecida apresenta diferença em relação à forma esperada, mas pode decorrer de variação regional, característica de fala ou dificuldade de reconhecimento.

Esse evento deverá ser encaminhado para análise cuidadosa, não sendo automaticamente classificado como substituição.

## 6.12. Não reconhecido

O sistema não possui evidência suficiente para determinar o que foi pronunciado.

Deverá ser diferente de uma omissão confirmada.

# 7. Regras de contabilização

O motor deverá manter três dimensões distintas:

1. Palavras esperadas.
2. Ocorrências efetivamente pronunciadas.
3. Eventos identificados.

Uma palavra poderá possuir mais de um evento associado.

Exemplo:

Uma palavra pode ter sido iniciada incorretamente, repetida e posteriormente autocorrigida.

O motor deverá preservar esse histórico sem contabilizar o mesmo evento várias vezes.

## 7.1. Palavras corretas

Quantidade de palavras do texto de referência lidas corretamente, conforme as regras do instrumento.

## 7.2. Erros não corrigidos

Quantidade de palavras esperadas lidas incorretamente e não corrigidas pelo estudante.

Omissões e substituições deverão ser identificadas separadamente.

## 7.3. Autocorreções

Quantidade de tentativas incorretas corrigidas espontaneamente pelo estudante.

A contabilização deverá permitir relatórios com e sem penalização da tentativa inicial, conforme a metodologia pedagógica adotada.

## 7.4. Repetições

Quantidade de ocorrências de repetição, sem aumentar artificialmente a quantidade de palavras corretas.

## 7.5. Inserções

Quantidade de palavras adicionais pronunciadas que não pertencem ao texto esperado.

O motor deverá preservar as inserções como eventos independentes.

# 8. Indicadores de desempenho

## 8.1. Palavras corretas por minuto (PCPM)

Indicador que representa a quantidade de palavras corretas lidas por minuto.

Fórmula:

PCPM = Palavras corretas / Tempo de leitura em minutos.

O cálculo deverá considerar o tempo efetivo da leitura conforme a metodologia definida para o instrumento.

O motor deverá registrar também a duração total da sessão, para permitir auditoria.

## 8.2. Precisão da leitura

Representa a proporção de palavras esperadas lidas corretamente.

Fórmula inicial:

Precisão (%) = (Palavras corretas / Total de palavras esperadas) × 100.

O cálculo deverá considerar a regra de autocorreção definida para o instrumento.

## 8.3. Taxa de erros

Taxa de erros (%) = (Erros não corrigidos / Total de palavras esperadas) × 100.

O relatório deverá apresentar também os números absolutos de omissões, substituições e outros eventos.

## 8.4. Indicadores de ritmo

O motor deverá calcular:

- Tempo total de leitura.
- Tempo médio por palavra.
- Distribuição das pausas.
- Quantidade de pausas relevantes.
- Frequência de hesitações.
- Variação do ritmo ao longo do texto.

## 8.5. Indicadores qualitativos

Quando houver evidência acústica suficiente, o motor poderá analisar:

- Continuidade.
- Fragmentação.
- Leitura palavra por palavra.
- Prosódia.
- Entonação.
- Respeito à pontuação.
- Fluidez.

Esses indicadores deverão ser apresentados separadamente dos indicadores objetivos.

O motor não deverá afirmar que avaliou compreensão textual apenas com base na leitura em voz alta.

# 9. Avaliação de palavras isoladas

A avaliação de palavras isoladas deverá possuir regras próprias.

O sistema deverá medir:

- Palavras lidas corretamente.
- Palavras lidas incorretamente.
- Palavras não reconhecidas.
- Tempo de resposta.
- Hesitações.
- Tentativas e autocorreções.
- Padrões de dificuldade observados.

A velocidade de leitura não deverá ser interpretada da mesma maneira que a velocidade de leitura de um texto contínuo.

O resultado deverá apresentar um perfil específico de reconhecimento e decodificação de palavras.

# 10. Avaliação de texto contínuo

A avaliação de texto deverá consolidar:

- Precisão.
- PCPM.
- Erros não corrigidos.
- Autocorreções.
- Pausas.
- Hesitações.
- Continuidade.
- Prosódia, quando mensurável.

O resultado deverá permitir análise por trecho e por palavra.

O motor deverá identificar possíveis padrões de dificuldade ao longo do texto.

# 11. Classificação de fluência leitora

O motor deverá suportar quatro categorias:

1. Pré-leitor.
2. Leitor iniciante.
3. Leitor em desenvolvimento.
4. Leitor fluente.

## 11.1. Regras gerais

A classificação deverá considerar:

- Ano escolar.
- Tipo de instrumento.
- Complexidade do texto.
- Precisão.
- PCPM, quando aplicável.
- Eventos de leitura.
- Indicadores qualitativos.
- Confiabilidade dos dados.

Não deverá existir uma única tabela universal de PCPM aplicada indistintamente a todos os anos escolares.

## 11.2. Parâmetros configuráveis

O motor deverá permitir configurar critérios por:

- Ano escolar.
- Período letivo.
- Tipo de avaliação.
- Instrumento utilizado.
- Complexidade do texto.
- Metodologia pedagógica adotada.

Os parâmetros deverão ser versionados.

## 11.3. Classificação inconclusiva

O motor deverá retornar classificação inconclusiva quando:

- O áudio não possuir qualidade suficiente.
- A transcrição apresentar incerteza relevante.
- O alinhamento for inconsistente.
- Houver divergências que impeçam uma avaliação confiável.
- O instrumento não for adequado ao ano escolar.
- Não houver dados suficientes.

## 11.4. Separação entre leitura de palavras e fluência textual

O desempenho em palavras isoladas não deverá ser automaticamente convertido em classificação de fluência textual.

O sistema deverá manter os dois resultados separados.

Uma classificação geral somente poderá ser consolidada quando houver evidências suficientes e critérios pedagógicos definidos.

# 12. Confidence Engine

O motor deverá avaliar a confiabilidade da análise.

A confiança não deverá ser tratada como uma simples média das probabilidades fornecidas pelo ASR.

Deverá considerar:

- Qualidade do áudio.
- Ruído.
- Clipping.
- Confiabilidade da transcrição.
- Consistência do alinhamento.
- Ambiguidade dos eventos.
- Quantidade de trechos não reconhecidos.
- Consistência entre evidências acústicas e textuais.

## 12.1. Estados de confiança

Estados iniciais propostos:

- Alta: análise consistente e com evidências suficientes.
- Média: análise utilizável, mas com ressalvas.
- Baixa: análise pouco confiável.
- Inconclusiva: impossibilidade de produzir resultado seguro.

Os limites numéricos deverão ser definidos após a POC, usando dados reais e validação humana.

## 12.2. Comportamento por confiança

| Estado | Comportamento |
|---|---|
| Alta | Resultado disponível |
| Média | Resultado com ressalvas |
| Baixa | Solicitar revisão ou nova gravação |
| Inconclusiva | Não classificar |

# 13. Pedagogical Interpreter

Componente responsável por transformar indicadores técnicos em informações compreensíveis para professores e coordenadores.

Poderá utilizar um LLM, mas deverá receber apenas dados estruturados produzidos pelo motor.

Responsabilidades:

- Resumir o desempenho.
- Destacar dificuldades observadas.
- Identificar tendências.
- Sugerir atividades pedagógicas.
- Comparar avaliações anteriores.
- Produzir devolutivas adequadas ao perfil do estudante.

Restrições:

- Não inventar erros.
- Não modificar métricas.
- Não criar classificações sem evidências.
- Não emitir diagnósticos clínicos.
- Não confundir sotaque com dificuldade de aprendizagem.
- Não afirmar dificuldades que não estejam sustentadas pelos dados.

Toda recomendação deverá possuir relação identificável com uma ou mais evidências da avaliação.

# 14. Resultado estruturado

O motor deverá retornar um objeto estruturado contendo:

- Identificação da avaliação.
- Transcrição.
- Texto esperado.
- Alinhamento por palavra.
- Eventos identificados.
- Métricas.
- Classificação.
- Confiança.
- Alertas.
- Interpretação pedagógica.
- Versões dos componentes utilizados.

Exemplo conceitual:

```json
{
  "assessment_id": "assessment-001",
  "status": "completed",
  "reading_type": "continuous_text",
  "transcription": "O menino foi escola.",
  "metrics": {
    "expected_words": 5,
    "correct_words": 4,
    "uncorrected_errors": 1,
    "pcpm": null,
    "accuracy_percent": 80.0
  },
  "events": [
    {
      "type": "omission",
      "expected_word": "à",
      "position": 4,
      "confidence": null
    }
  ],
  "classification": {
    "level": null,
    "status": "pending_rules"
  },
  "confidence": {
    "level": "pending_validation"
  }
}
```

Os valores são ilustrativos. A implementação deverá utilizar evidências reais, sem preencher artificialmente campos desconhecidos.

# 15. Histórico e evolução

O motor deverá permitir comparar avaliações realizadas pelo mesmo estudante.

Deverá armazenar:

- Resultados anteriores.
- Indicadores históricos.
- Evolução da PCPM.
- Evolução da precisão.
- Redução ou aumento de erros.
- Mudanças no perfil de leitura.
- Evolução da confiança das avaliações.

As comparações deverão considerar diferenças entre instrumentos, textos e níveis de dificuldade.

O sistema não deverá interpretar automaticamente resultados de instrumentos diferentes como uma evolução diretamente comparável.

# 16. API e contratos

A arquitetura deverá permitir execução assíncrona.

Endpoints conceituais:

**POST /api/v1/fluency/assessments**

Cria uma avaliação.

**POST /api/v1/fluency/assessments/{id}/audio**

Envia a gravação.

**POST /api/v1/fluency/assessments/{id}/process**

Solicita o processamento.

**GET /api/v1/fluency/assessments/{id}/status**

Consulta o status.

**GET /api/v1/fluency/assessments/{id}/result**

Consulta o resultado.

**GET /api/v1/fluency/assessments/{id}/events**

Consulta os eventos identificados.

**GET /api/v1/fluency/students/{id}/history**

Consulta a evolução do estudante.

O processamento deverá suportar os estados:

- pending
- validating
- processing
- completed
- completed_with_warnings
- review_required
- failed

# 17. Requisitos de qualidade e validação

O motor deverá ser validado com gravações reais de crianças, obtidas com autorização e tratamento adequado dos dados.

Será necessário construir um conjunto de referência anotado por avaliadores humanos.

Cada gravação deverá possuir, quando possível:

- Texto esperado.
- Transcrição revisada.
- Palavras corretas.
- Omissões.
- Substituições.
- Inserções.
- Repetições.
- Autocorreções.
- Pausas.
- Hesitações.
- Classificação humana.
- Observações do avaliador.

## 17.1. Métricas técnicas

- Word Error Rate (WER).
- Taxa de acerto de identificação de eventos.
- Precisão, recall e F1 por categoria de evento.
- Erro de alinhamento temporal.
- Taxa de avaliações inconclusivas.
- Taxa de falhas de processamento.

## 17.2. Métricas pedagógicas

- Concordância entre motor e avaliadores humanos.
- Concordância da classificação.
- Consistência entre avaliações.
- Taxa de falsos erros.
- Taxa de erros não identificados.
- Qualidade das recomendações pedagógicas.

Os critérios numéricos de aprovação deverão ser definidos no POC-01, antes da validação final.

# 18. Requisitos não funcionais

- Processamento assíncrono.
- Idempotência das solicitações.
- Rastreabilidade de cada execução.
- Versionamento dos modelos.
- Versionamento das regras pedagógicas.
- Armazenamento seguro dos áudios.
- Controle de acesso por instituição.
- Isolamento dos dados entre instituições.
- Logs técnicos sem exposição desnecessária de dados pessoais.
- Capacidade de substituir fornecedores de ASR.
- Capacidade de reprocessar avaliações quando houver atualização do motor.

# 19. Privacidade e proteção de dados

Como o produto processará gravações de crianças, deverá observar a LGPD e o melhor interesse da criança.

Requisitos:

- Definir e documentar a base legal adequada para cada operação.
- Implementar os mecanismos de autorização e transparência aplicáveis.
- Restringir acesso aos áudios.
- Criptografar dados em trânsito e em repouso.
- Definir política de retenção e descarte.
- Registrar acessos e operações relevantes.
- Não utilizar gravações para treinamento de modelos comerciais sem autorização e fundamento jurídico apropriado.
- Evitar identificação biométrica.
- Não utilizar reconhecimento de voz para identificar a criança.

# 20. Critérios de aceite do motor

O motor será considerado funcionalmente implementado quando:

1. Receber texto de referência e gravação de áudio.
2. Validar a gravação.
3. Produzir transcrição preservando divergências.
4. Alinhar palavras ao áudio quando tecnicamente possível.
5. Identificar eventos de leitura.
6. Calcular métricas objetivas.
7. Separar leitura de palavras e leitura de texto.
8. Produzir classificação apenas quando houver regras e evidências suficientes.
9. Retornar nível de confiança.
10. Sinalizar avaliações inconclusivas.
11. Armazenar evidências e versões do processamento.
12. Permitir auditoria dos resultados.

# 21. Fora do escopo inicial

Não fazem parte da primeira versão do motor:

- Diagnóstico clínico de dislexia ou outros transtornos.
- Avaliação de compreensão textual completa.
- Reconhecimento biométrico de voz.
- Identificação automática de emoções.
- Avaliação de inteligência ou capacidade cognitiva.
- Classificação baseada exclusivamente em velocidade.
- Comparação de estudantes entre instituições.
- Treinamento automático de modelos com gravações dos usuários.

# 22. Estratégia de implementação

A implementação deverá ocorrer em etapas.

**Etapa 1 — Motor básico**

- Recebimento de áudio.
- ASR.
- Comparação com texto esperado.
- Identificação inicial de omissões, substituições e inserções.
- Cálculo de precisão.

**Etapa 2 — Análise temporal**

- Forced Alignment.
- Identificação de pausas.
- Cálculo de PCPM.
- Análise de duração e ritmo.

**Etapa 3 — Eventos avançados**

- Repetições.
- Autocorreções.
- Hesitações.
- Silabação.
- Reinícios.
- Divergências fonéticas.

**Etapa 4 — Classificação pedagógica**

- Parâmetros por ano escolar.
- Regras por instrumento.
- Classificação em quatro categorias.
- Confidence Engine.
- Revisão humana.

**Etapa 5 — Inteligência pedagógica**

- Interpretação de resultados.
- Recomendações.
- Comparação longitudinal.
- Relatórios.

# 23. Decisões pendentes

As decisões abaixo deverão ser resolvidas antes de considerar o motor pronto para produção:

1. Quais parâmetros pedagógicos serão utilizados para cada ano escolar?
2. Qual metodologia de referência será adotada para definir fluência?
3. Como serão contabilizadas as autocorreções?
4. Qual será a regra para pausas consideradas relevantes?
5. Como distinguir hesitação de pausa natural?
6. Quais critérios determinarão a classificação inconclusiva?
7. Qual nível de concordância com avaliadores humanos será exigido?
8. Quais fornecedores e modelos de ASR serão aprovados?
9. Como serão tratados sotaques e variações regionais?
10. Qual será a política de retenção dos áudios?

Essas decisões deverão ser documentadas e versionadas, sem introduzir parâmetros pedagógicos arbitrários.

# 24. Resultado esperado

Ao final da implementação, o Motor de Fluência Leitora deverá ser capaz de receber uma gravação, analisar a leitura, identificar eventos, calcular indicadores, avaliar a confiabilidade e fornecer uma representação estruturada do desempenho do estudante.

O motor será o núcleo tecnológico e pedagógico da plataforma SaaS.

Sua qualidade deverá ser medida não apenas pela capacidade de transcrever corretamente, mas principalmente pela capacidade de interpretar corretamente o comportamento de leitura da criança.

---

**Próximo artefato:** ADR-01 — Arquitetura de IA, após a validação funcional deste documento e a definição dos critérios de sucesso do POC-01.