# PRD-01 — Módulo Fluência Leitora do Didax

**Versão:** 1.1  
**Data:** 25/12/2026  
**Status:** Especificação inicial  
**Categoria:** EdTech / Inteligência Artificial aplicada à alfabetização  
**Modelo de negócio:** recurso do catálogo do Didax, contratado à parte  
**Plataforma:** Didax web  
**Nome no código:** `leitura`  
**Idioma:** Português brasileiro (pt-BR)

---

# 0. O QUE É DO DIDAX E O QUE É DO MÓDULO

A Fluência Leitora é um módulo separado dentro do Didax. Não é um segundo SaaS.

| Parte | Dono |
|---|---|
| Escola, turma, matrícula, aluno, professor, login, papéis | Didax, já existe |
| Contrato, planos, bloqueio por recurso, backoffice, auditoria | Didax, já existe |
| Textos, listas de palavras, avaliações, gravações, resultados, evolução, telas | Módulo `leitura` |
| Análise do áudio | Motor de leitura, serviço em Python (PRD-02 e ADR-01) |

Regras de separação:

1. O módulo não importa código do Letramento, e o Letramento não importa código do módulo.
2. O módulo usa os alunos e as turmas do Didax. Não guarda cópia do cadastro.
3. Só o módulo conversa com o motor. O navegador nunca chama o motor.
4. O módulo é um recurso próprio no catálogo, em grupo próprio, vendido sem exigir o Letramento.

Nome no código: `leitura`. Os nomes `fluencia`, `Fluency*` e `/v1/fluency/*` já existem no Didax e controlam o acesso ao Letramento. A chave `fluencia_leitora` era do módulo antigo e é ignorada em contratos antigos. Nenhum dos três deve ser reaproveitado. A escola continua vendo "Fluência Leitora".

---

# 1. VISÃO DO PRODUTO

## 1.1. Objetivo

Desenvolver um módulo do Didax que utilize inteligência artificial e processamento de áudio para avaliar, acompanhar e analisar a fluência leitora de estudantes do 1º ao 5º ano do Ensino Fundamental.

O módulo permitirá que os alunos realizem atividades de leitura de palavras isoladas e textos de diferentes extensões, gravando sua leitura para posterior processamento e avaliação automatizada.

A partir do áudio, o sistema deverá identificar como o estudante realizou a leitura, reconhecer padrões de dificuldade, calcular indicadores de desempenho e produzir uma classificação pedagógica.

A classificação principal será composta por quatro níveis:

1. Pré-leitor.
2. Leitor iniciante.
3. Leitor em desenvolvimento.
4. Leitor fluente.

O sistema também deverá permitir avaliações recorrentes para acompanhar a evolução individual e coletiva dos estudantes.

## 1.2. Problema que o produto resolve

A avaliação individual da leitura exige tempo do professor, principalmente quando uma turma possui muitos estudantes.

O professor precisa ouvir cada aluno, identificar erros, registrar observações, calcular indicadores e comparar resultados ao longo do tempo.

Esse processo apresenta desafios:

- Avaliações pouco padronizadas.
- Dificuldade para registrar todos os erros.
- Falta de histórico estruturado.
- Pouca visibilidade sobre dificuldades específicas.
- Dificuldade para identificar alunos que necessitam de intervenção.
- Pouco tempo disponível para avaliações individuais recorrentes.

O módulo pretende automatizar a parte operacional dessa avaliação, mantendo o professor como responsável pela interpretação pedagógica e pelas decisões de intervenção.

## 1.3. Proposta de valor

Transformar a leitura oral de cada estudante em dados pedagógicos estruturados, permitindo que o professor identifique dificuldades, acompanhe a evolução e tome decisões baseadas em evidências.

---

# 2. PÚBLICO-ALVO

## 2.1. Público principal

Estudantes do 1º ao 5º ano do Ensino Fundamental.

## 2.2. Usuários do módulo

São os papéis que já existem no Didax:

- Professor.
- Coordenador.
- Diretor e administrador da escola.
- Aluno.
- Equipe Didax, pelo backoffice.

O responsável (família) não vê a Fluência Leitora na primeira versão.

## 2.3. Modelo organizacional

Vale o do Didax: escola → turmas → professores e alunos. Todo dado do módulo carrega a escola, e nenhuma consulta cruza escolas.

## 2.4. Perfis de acesso

| Papel | Permissões no módulo |
|---|---|
| Professor | Criar textos, listas e avaliações; acompanhar, ouvir e revisar os alunos das suas turmas |
| Coordenador | Acompanhar indicadores, alunos e turmas |
| Diretor e administrador | Acompanhar indicadores da escola |
| Aluno | Realizar as próprias atividades de leitura |
| Equipe Didax | Ligar o recurso no contrato e ver consumo e falhas, sem ouvir áudio de aluno |

O aluno não vê relatórios nem resultados de outros estudantes.

Em aberto: se a coordenação e a direção podem ouvir as gravações ou só ver os indicadores.

# 3. ESCOPO FUNCIONAL

O módulo será dividido em sete partes:

1. Biblioteca de leitura.
2. Atividades e avaliações.
3. Experiência do aluno.
4. Motor de processamento de áudio.
5. Avaliação pedagógica.
6. Acompanhamento da evolução.
7. Relatórios e recomendações.

A gestão escolar não faz parte do módulo: é a do Didax (seção 4).

---

# 4. GESTÃO ESCOLAR (JÁ EXISTE NO DIDAX)

Nada a construir. O módulo usa o cadastro do Didax:

- Escola, professores, turmas, matrículas e ano letivo.
- Aluno único por escola, com histórico entre turmas e anos.
- Acesso do aluno, já criado pela turma.

O módulo aparece apenas para turmas do 1º ao 5º ano, pela série já gravada na turma.

A avaliação guarda a turma e a série do aluno na data da leitura, para o histórico não mudar na virada do ano.

---

# 5. MÓDULO DE BIBLIOTECA DE LEITURA

## 5.1. Biblioteca de textos

Cada texto deverá possuir:

| Campo | Descrição |
|---|---|
| Título | Nome do texto |
| Conteúdo | Texto completo |
| Ano escolar | Ano recomendado |
| Extensão | Pequeno, médio ou grande |
| Gênero textual | Narrativo, informativo etc. |
| Quantidade de palavras | Calculada automaticamente |
| Nível de dificuldade | Classificação pedagógica |
| Vocabulário | Complexidade lexical |
| Status | Publicado ou rascunho |

### Extensão dos textos

Parâmetros iniciais configuráveis:

| Tipo | Faixa sugerida |
|---|---:|
| Pequeno | 30–60 palavras |
| Médio | 80–150 palavras |
| Grande | 180–300 palavras |

Essas faixas deverão ser validadas pedagogicamente e poderão variar conforme o ano escolar.

### Requisitos

- Criar textos manualmente.
- Editar textos.
- Importar textos.
- Duplicar textos.
- Arquivar textos.
- Associar textos aos anos escolares.
- Definir nível de dificuldade.
- Visualizar quantidade de palavras.
- Preservar versões utilizadas em avaliações anteriores.

Nenhuma alteração em um texto deverá modificar silenciosamente avaliações já realizadas.

## 5.2. Biblioteca de palavras

O professor deverá poder criar listas de palavras individuais.

Campos:

- Nome da lista.
- Ano escolar recomendado.
- Palavras.
- Categoria fonológica ou ortográfica.
- Nível de dificuldade.
- Ordem de apresentação.
- Quantidade de palavras.

Categorias iniciais:

- Sílabas simples.
- Sílabas complexas.
- Dígrafos.
- Encontros consonantais.
- Nasalização.
- Palavras polissílabas.
- Palavras com maior complexidade ortográfica.

Exemplos:

| Categoria | Exemplos |
|---|---|
| Sílabas simples | casa, bola, pato |
| Sílabas complexas | prato, bloco |
| Dígrafos | chuva, folha |
| Encontros consonantais | planta, grande |
| Nasalização | campo, canto |
| Polissílabas | borboleta, bicicleta |

As categorias deverão ser configuráveis.

## 5.3. Geração de conteúdos com IA

Funcionalidade prevista para evolução:

- Gerar textos adequados ao ano escolar.
- Gerar listas de palavras.
- Controlar extensão.
- Controlar complexidade.
- Selecionar estruturas silábicas.
- Evitar vocabulário inadequado para a faixa etária.
- Submeter conteúdos à aprovação humana.

Conteúdos gerados por IA não deverão entrar automaticamente na biblioteca oficial sem revisão.

---

# 6. MÓDULO DE ATIVIDADES E AVALIAÇÕES

## 6.1. Criação de avaliação

O professor deverá conseguir criar uma avaliação selecionando:

- Nome da avaliação.
- Tipo de atividade.
- Ano escolar.
- Turma.
- Alunos participantes.
- Conteúdo da biblioteca.
- Data de disponibilização.
- Prazo para realização.
- Quantidade de tentativas permitidas.
- Configuração de gravação.

## 6.2. Tipos de avaliação

### A. Avaliação de palavras

O aluno recebe palavras individualmente ou em sequência, conforme a configuração da atividade.

### B. Avaliação de textos

O aluno recebe um texto na tela e realiza a leitura em voz alta.

## 6.3. Modalidades

### Avaliação diagnóstica

Objetivo: identificar o nível de leitura do estudante em determinado momento.

Características:

- Aplicação inicial.
- Registro do nível de fluência.
- Identificação das principais dificuldades.
- Geração de diagnóstico individual.
- Identificação de necessidades de intervenção.

### Avaliação de acompanhamento

Objetivo: medir a evolução do estudante.

Características:

- Reaplicação periódica.
- Comparação de indicadores.
- Comparação de categorias.
- Histórico de dificuldades.
- Identificação de avanços e regressões.

### Avaliação personalizada

Objetivo: investigar uma dificuldade específica.

Exemplos:

- Leitura de palavras com encontros consonantais.
- Leitura de palavras polissílabas.
- Leitura de textos com maior complexidade.
- Avaliação de precisão.

## 6.4. Tentativas

O sistema deverá registrar todas as tentativas.

Cada tentativa terá:

- Identificador.
- Aluno.
- Atividade.
- Data e horário.
- Áudio.
- Duração.
- Status do processamento.
- Resultado da análise.
- Indicador de confiança.
- Versão do algoritmo utilizado.

O professor poderá configurar se a avaliação aceitará uma ou mais tentativas.

A avaliação oficial e as tentativas de treinamento deverão ser diferenciadas.

---

# 7. EXPERIÊNCIA DO ALUNO

## 7.1. Tela inicial

O aluno deverá acessar uma área com suas atividades disponíveis.

Cada atividade apresentará:

- Nome.
- Tipo.
- Instrução.
- Status.
- Botão para iniciar.

## 7.2. Fluxo de leitura

1. Aluno acessa a atividade.
2. Sistema apresenta instruções.
3. Sistema solicita autorização para utilizar o microfone.
4. Sistema verifica disponibilidade do microfone.
5. Aluno visualiza o texto ou as palavras.
6. Aluno inicia a gravação.
7. Sistema registra a leitura.
8. Aluno finaliza a atividade.
9. Sistema envia o áudio.
10. Sistema confirma recebimento.
11. Sistema processa a gravação.
12. Sistema disponibiliza o resultado ao professor.

## 7.3. Requisitos da gravação

- Solicitar autorização de microfone.
- Testar disponibilidade do microfone.
- Permitir teste de áudio.
- Gravar sem interrupções desnecessárias.
- Mostrar indicador de gravação.
- Permitir finalizar.
- Permitir ouvir a própria gravação, quando habilitado.
- Enviar áudio para processamento.
- Exibir status de processamento.
- Permitir retomar uma atividade interrompida, quando possível.

## 7.4. Requisitos técnicos

- Captura de áudio pelo navegador.
- Preferência por WebM/Opus, quando suportado.
- Fallback para formatos compatíveis.
- Gravação mono.
- Frequência de amostragem configurável.
- Normalização técnica no backend.
- Verificação de silêncio.
- Verificação de arquivo corrompido.
- Controle de duração máxima.
- Upload resiliente em conexões instáveis.

A dificuldade de leitura não deverá impedir a realização da atividade.

---

# 8. ENGINE DE PROCESSAMENTO DE ÁUDIO

Este será o principal componente tecnológico do produto.

O motor deverá receber o áudio e o conteúdo esperado, processar a leitura e produzir evidências estruturadas.

## 8.1. Pipeline de processamento

1. Recebimento do áudio.
2. Validação do arquivo.
3. Pré-processamento.
4. Detecção de fala e silêncio.
5. Reconhecimento automático de fala (ASR).
6. Transcrição com timestamps.
7. Forced Alignment.
8. Comparação com o texto esperado.
9. Identificação de eventos de leitura.
10. Extração de indicadores.
11. Avaliação pedagógica.
12. Verificação de confiança.
13. Geração do resultado estruturado.

## 8.2. Validação do áudio

O sistema deverá verificar:

- Existência do arquivo.
- Formato.
- Duração.
- Tamanho.
- Integridade.
- Presença de fala.
- Volume.
- Qualidade mínima.
- Possíveis interrupções.

Status possíveis:

- Recebido.
- Aguardando processamento.
- Processando.
- Processado.
- Processado com baixa confiança.
- Falha no processamento.
- Necessita revisão.

## 8.3. Reconhecimento automático de fala (ASR)

ASR significa Automatic Speech Recognition.

É a tecnologia responsável por transformar o áudio em texto.

O sistema deverá:

- Reconhecer português brasileiro.
- Produzir transcrição.
- Identificar palavras reconhecidas.
- Disponibilizar timestamps.
- Retornar confiança quando disponível.
- Identificar segmentos de fala.
- Registrar trechos não reconhecidos.

## 8.4. Forced Alignment

O Forced Alignment realiza o alinhamento entre o áudio e o texto esperado.

Sua função é identificar em que momento cada palavra do texto foi pronunciada.

Esse alinhamento permite identificar pausas, duração de palavras e possíveis omissões.

O alinhamento não deverá ser utilizado isoladamente para identificar substituições e omissões. O sistema deverá combinar transcrição livre, alinhamento e análise fonética.

## 8.5. Identificação dos eventos de leitura

O motor deverá comparar o texto esperado com o conteúdo efetivamente pronunciado.

### Taxonomia de eventos

| Código | Evento | Descrição |
|---|---|---|
| OMIT | Omissão | Palavra esperada não pronunciada |
| SUBS | Substituição | Palavra substituída por outra |
| INS | Inserção | Palavra adicionada |
| REP | Repetição | Palavra ou trecho repetido |
| SELF_CORR | Autocorreção | Aluno corrige a própria leitura |
| HES | Hesitação | Interrupção ou dificuldade de continuidade |
| PAUSE | Pausa | Intervalo prolongado |
| SYLL | Silabação | Leitura fragmentada em sílabas |
| RESTART | Reinício | Reinicia palavra ou trecho |
| UNREC | Não reconhecida | Trecho sem reconhecimento confiável |
| PRON | Divergência fonética | Possível diferença na realização dos sons |

Cada ocorrência deverá possuir:

- Código do evento.
- Palavra original.
- Palavra pronunciada.
- Posição no texto.
- Timestamp inicial.
- Timestamp final.
- Gravidade pedagógica.
- Confiança da detecção.
- Evidência do áudio.
- Status de revisão.

## 8.6. Regras de interpretação

### Omissão

Texto: O menino foi à escola.

Leitura: O menino foi escola.

Resultado: possível omissão de "à".

### Substituição

Texto: O gato subiu na árvore.

Leitura: O gato subiu na casa.

Resultado: substituição de "árvore" por "casa".

### Inserção

Texto: A menina correu.

Leitura: A menina correu muito.

Resultado: inserção de "muito".

### Repetição

Texto: O cachorro correu.

Leitura: O cachorro, cachorro correu.

Resultado: repetição de "cachorro".

### Autocorreção

Texto: O menino abriu a porta.

Leitura: O menino fechou... abriu a porta.

Resultado: tentativa inicial seguida de autocorreção.

## 8.7. Regras obrigatórias

O sistema não deverá assumir que toda divergência de transcrição representa erro de leitura.

Deverá considerar:

- Variações regionais de pronúncia.
- Reduções fonéticas naturais.
- Características da fala infantil.
- Homofonia.
- Ambiguidade do reconhecimento.
- Ruído ambiente.
- Palavras pronunciadas, mas não reconhecidas pelo modelo.

Quando não houver evidência suficiente, a ocorrência deverá ser classificada como inconclusiva.

## 8.8. Identificação de leitura silabada

O sistema deverá identificar quando o aluno realiza a leitura de uma palavra por fragmentos.

Exemplo:

Palavra esperada: BONECA.

Possível leitura silabada: BO... NE... CA.

O motor deverá analisar:

- Intervalo entre sílabas.
- Duração de cada fragmento.
- Continuidade da pronúncia.
- Pausas internas.
- Fluidez da palavra.

Não basta detectar pausas entre palavras. É necessário identificar pausas internas à palavra.

## 8.9. Análise de prosódia

A prosódia envolve:

- Entonação.
- Ritmo.
- Pausas.
- Expressividade.
- Adequação da leitura à pontuação.
- Segmentação de frases.

Rubrica inicial:

| Nível | Descrição |
|---|---|
| 1 | Leitura muito fragmentada, sem ritmo |
| 2 | Ritmo irregular e pouca expressividade |
| 3 | Leitura relativamente contínua, com algumas inadequações |
| 4 | Leitura contínua, expressiva e adequada à pontuação |

A prosódia deverá ser avaliada separadamente da velocidade.

---

# 9. MOTOR DE AVALIAÇÃO DE FLUÊNCIA LEITORA

O motor pedagógico deverá ser independente do provedor de IA.

Sua responsabilidade será transformar os eventos detectados em indicadores, aplicar critérios e produzir a classificação.

## 9.1. Indicadores quantitativos

### Total de palavras

Quantidade total de palavras do texto esperado.

### Palavras corretas

Quantidade de palavras pronunciadas corretamente, considerando a regra de avaliação.

### Palavras incorretas

Quantidade de palavras com erros confirmados.

### Palavras corretas por minuto

PCPM = (Palavras corretas / Tempo em segundos) × 60.

### Precisão

Precisão = (Palavras corretas / Total de palavras esperadas) × 100.

### Taxa de erros

Taxa de erros = (Palavras com erros confirmados / Total de palavras esperadas) × 100.

Uma autocorreção bem-sucedida poderá ser contabilizada como leitura correta na métrica final, mas deverá permanecer registrada como evento.

## 9.2. Indicadores qualitativos

- Continuidade.
- Silabação.
- Hesitações.
- Autocorreções.
- Prosódia.
- Dificuldade de decodificação.
- Complexidade das palavras com erros.
- Padrões recorrentes de dificuldade.

## 9.3. Indicadores da leitura de palavras

Para palavras isoladas, o motor deverá avaliar:

- Palavras corretas.
- Palavras incorretas.
- Palavras não reconhecidas.
- Tempo médio por palavra.
- Tempo total.
- Precisão.
- Estruturas silábicas com maior dificuldade.
- Padrões de substituição.
- Tentativas de autocorreção.

A leitura de palavras isoladas não deverá ser confundida com leitura contextualizada de textos.

Os resultados deverão ser apresentados separadamente.

---

# 10. SISTEMA DE CLASSIFICAÇÃO DOS LEITORES

## 10.1. Categorias

| Categoria | Características |
|---|---|
| Pré-leitor | Ainda não demonstra domínio consistente da decodificação |
| Leitor iniciante | Reconhece e lê palavras simples, com dificuldades frequentes |
| Leitor em desenvolvimento | Lê textos, mas apresenta dificuldades de precisão, automatização ou prosódia |
| Leitor fluente | Apresenta leitura precisa, contínua e expressiva, adequada à etapa escolar |

## 10.2. Critérios de classificação

A classificação deverá considerar:

1. Precisão.
2. Velocidade.
3. Continuidade.
4. Prosódia.
5. Decodificação.
6. Complexidade dos textos.
7. Ano escolar.
8. Resultados de diferentes instrumentos.

Não deverá existir uma fórmula universal de classificação.

O motor utilizará uma matriz de critérios configurável por ano escolar, com faixas de referência validadas pedagogicamente.

## 10.3. Regras

- A leitura de palavras isoladas deverá gerar classificação de reconhecimento e decodificação.
- A leitura de textos deverá gerar classificação de fluência textual.
- O perfil geral deverá consolidar as dimensões quando houver evidências suficientes.
- A ausência de evidências deverá gerar avaliação insuficiente.
- A baixa confiança deverá impedir classificação automática definitiva.
- O professor poderá revisar o resultado, justificando sua decisão.
- Toda alteração manual deverá ser auditável.

## 10.4. Confiança

O sistema deverá apresentar indicador de confiança da avaliação.

A confiança deverá considerar:

- Qualidade do áudio.
- Qualidade da transcrição.
- Qualidade do alinhamento.
- Consistência das evidências.
- Confiabilidade dos eventos identificados.

Não deverá ser simplesmente a média das probabilidades do ASR.

---

# 11. PERFIL DE FLUÊNCIA LEITORA

Cada aluno deverá possuir um perfil longitudinal.

## 11.1. Informações

- Categoria atual.
- Data da última avaliação.
- Precisão atual.
- PCPM atual.
- Resultado de leitura de palavras.
- Resultado de leitura de textos.
- Principais dificuldades.
- Histórico de avaliações.
- Evolução.
- Intervenções registradas.

## 11.2. Evolução individual

O sistema deverá permitir visualizar a evolução do aluno por período.

Indicadores:

- Evolução de palavras corretas por minuto.
- Evolução da precisão.
- Redução de omissões.
- Redução de substituições.
- Evolução da leitura de palavras complexas.
- Evolução da prosódia.

## 11.3. Comparação de avaliações

O sistema deverá permitir comparar:

- Mesmo texto.
- Textos de dificuldade equivalente.
- Mesmo instrumento.
- Mesmo conjunto de palavras.
- Períodos diferentes.

Não deverá interpretar aumento de velocidade como evolução automática se houver perda significativa de precisão.

---

# 12. DASHBOARD DO PROFESSOR

## 12.1. Visão geral

Informações:

- Total de alunos.
- Alunos avaliados.
- Avaliações pendentes.
- Distribuição por categoria.
- Alunos com dificuldades prioritárias.
- Evolução geral da turma.
- Últimas avaliações.

## 12.2. Distribuição dos níveis

Apresentar gráfico com quantidade e percentual de estudantes por categoria.

## 12.3. Lista de alunos

Colunas:

- Nome.
- Categoria.
- Precisão.
- PCPM.
- Última avaliação.
- Indicador de evolução.
- Ação para visualizar perfil.

## 12.4. Alertas pedagógicos

Exemplos:

- Aluno sem avaliação recente.
- Aluno com queda de precisão.
- Aluno com dificuldades recorrentes.
- Aluno sem evolução entre avaliações.
- Aluno com alto índice de omissões.
- Aluno com dificuldades persistentes em estruturas silábicas específicas.

Os alertas deverão ajudar o professor a priorizar o acompanhamento, sem substituir sua avaliação profissional.

---

# 13. RECOMENDAÇÕES PEDAGÓGICAS COM IA

A IA deverá receber os resultados estruturados e produzir recomendações fundamentadas nas evidências disponíveis.

Exemplo:

Diagnóstico:

O aluno apresenta dificuldades recorrentes na leitura de palavras com encontros consonantais e demonstra baixa automatização em palavras polissílabas.

Intervenções recomendadas:

1. Atividades de consciência fonológica.
2. Leitura guiada de palavras com encontros consonantais.
3. Exercícios de reconhecimento rápido de palavras.
4. Leitura repetida de pequenos textos.

## 13.1. Requisitos

- Recomendações baseadas nos erros reais.
- Adequação ao ano escolar.
- Identificação das habilidades trabalhadas.
- Explicação do motivo da recomendação.
- Sugestão de frequência.
- Registro de intervenção realizada.
- Possibilidade de acompanhar resultados posteriores.

A IA não poderá inventar dificuldades que não estejam presentes nas evidências da avaliação.

---

# 14. RELATÓRIOS

## 14.1. Relatório individual

Deverá conter:

- Identificação do aluno.
- Ano escolar.
- Data da avaliação.
- Tipo de avaliação.
- Categoria.
- Indicadores quantitativos.
- Eventos de leitura.
- Principais dificuldades.
- Recomendações.
- Histórico de evolução.
- Áudio ou referência para reprodução, conforme permissões.

## 14.2. Relatório da turma

- Distribuição das categorias.
- Média de precisão.
- Média de PCPM, contextualizada pelo instrumento.
- Dificuldades recorrentes.
- Alunos que necessitam de acompanhamento.
- Evolução coletiva.

## 14.3. Exportação

Formatos:

- PDF.
- CSV.
- XLSX.

A exportação deverá respeitar as permissões de acesso e o isolamento dos dados.

---

# 15. ARQUITETURA TÉCNICA

## 15.1. Frontend

Telas novas no `frontend/` do Didax, em React com Vite, com o design system e os componentes que já existem.

Requisitos:

- Funcionar em computadores, tablets e smartphones.
- Compatibilidade com navegadores modernos.
- Interface adequada para telas sensíveis ao toque.
- Gravação de áudio pelo navegador, sem instalar aplicativo.
- Suporte a conexão instável.
- Feedback visual claro para o aluno.

## 15.2. Backend

No `backend/` do Didax, em Go, na mesma arquitetura dos outros módulos:

- Pacotes próprios: `domain/leitura`, `app/leitura`, portas e adaptadores.
- Rotas em `/v1/leitura/*`, bloqueadas pelo recurso `leitura`.
- Login, papéis, auditoria e limite de requisições do Didax.
- Fila de processamento no MongoDB, própria do módulo.

## 15.3. Processamento de IA

Serviço separado em Python (o motor), descrito no PRD-02 e no ADR-01.

Tecnologias candidatas:

- FastAPI.
- faster-whisper para ASR.
- WhisperX ou alternativa para alinhamento.
- Silero VAD.
- Algoritmos próprios de comparação textual e identificação de eventos.

Modelos locais deverão ser priorizados durante a validação econômica, desde que a qualidade seja suficiente.

## 15.4. Banco de dados

MongoDB do Didax, em coleções próprias com o prefixo `leitura_`. O prefixo `reading_` não deve ser usado: era do módulo antigo e pode haver dados dele em produção.

Escola, usuário, turma, aluno e auditoria ficam nas coleções que já existem.

## 15.5. Armazenamento de áudio

Cloudflare R2, pelo armazenamento que o Didax já usa, em prefixo próprio.

Requisitos:

- O áudio é cifrado pela API antes de ir para o R2. Por isso não há URL temporária direta: quem tem permissão ouve pela API.
- Exclusão automática por prazo.
- Separação por escola na chave do arquivo.
- Metadados no MongoDB. O áudio nunca fica no banco.

## 15.6. Arquitetura de alto nível

Navegador → API do Didax → MongoDB e R2.

Fila do módulo (na API) → motor de leitura → resultado gravado pela API.

A API envia ao motor os bytes do áudio, o texto esperado, a série e o tipo de avaliação. Não envia nome, escola nem ID do aluno.

O LLM é usado só para interpretação pedagógica e recomendações, pelo provedor de IA que o Didax já tem.

---

# 16. MODELO DE DADOS

Coleções do módulo:

| Coleção | Conteúdo |
|---|---|
| `leitura_conteudos` | Textos e listas de palavras, com versões imutáveis |
| `leitura_avaliacoes` | Avaliação criada pelo professor: turma, conteúdo e versão, prazo, tentativas |
| `leitura_tentativas` | Leitura do aluno: referência do áudio, estado, resultado do motor, revisão do professor |
| `leitura_jobs` | Fila de processamento |
| `leitura_criterios` | Critérios de classificação por série e instrumento, com versão |

Eventos, métricas, confiança e revisão ficam dentro da tentativa, porque são sempre lidos junto com ela.

## 16.1. Regras de persistência

- Datas em UTC.
- Escola em todo documento.
- Histórico de alterações pela auditoria do Didax.
- Critérios de classificação versionados.
- Resultados históricos preservados.
- Exclusão definitiva de dados pessoais e áudios.

Uma avaliação guarda a versão exata do conteúdo, dos critérios e do motor.

---

# 17. CONTRATOS DE API

Base: `/v1/leitura`. Cadastro de escola, usuário, turma e aluno usa as rotas que o Didax já tem.

## 17.1. Biblioteca

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /conteudos | Criar texto ou lista de palavras |
| GET | /conteudos | Listar |
| GET | /conteudos/{id} | Consultar |
| PUT | /conteudos/{id} | Editar, criando nova versão |
| POST | /conteudos/{id}/arquivar | Arquivar |

## 17.2. Avaliações

| Método | Endpoint | Descrição |
|---|---|---|
| POST | /avaliacoes | Criar e atribuir à turma ou a alunos |
| GET | /avaliacoes | Listar |
| GET | /avaliacoes/{id} | Consultar, com o andamento por aluno |

## 17.3. Aluno

| Método | Endpoint | Descrição |
|---|---|---|
| GET | /minhas | Atividades do aluno logado |
| POST | /avaliacoes/{id}/tentativas | Enviar a gravação |

## 17.4. Resultados

| Método | Endpoint | Descrição |
|---|---|---|
| GET | /tentativas/{id} | Resultado e estado |
| GET | /tentativas/{id}/audio | Ouvir a gravação |
| POST | /tentativas/{id}/reprocessar | Tentar de novo após falha |
| PATCH | /tentativas/{id}/eventos/{eventId} | Revisar uma ocorrência |
| POST | /tentativas/{id}/revisao | Revisar a avaliação, com justificativa |
| GET | /turmas/{id}/painel | Painel da turma |
| GET | /alunos/{id}/evolucao | Evolução do aluno |

## 17.5. Estados do processamento

| Estado | Significado |
|---|---|
| queued | Áudio recebido, na fila |
| processing | No motor |
| completed | Resultado disponível |
| review_required | Baixa confiança ou inconclusivo: pede revisão ou nova gravação |
| failed | O motor falhou depois das retentativas |

A tela acompanha o estado consultando a API de tempos em tempos.

---

# 18. INTELIGÊNCIA ARTIFICIAL E PROMPTS

## 18.1. Estratégia

Não utilizar um prompt genérico para avaliar diretamente o áudio e determinar o nível de leitura.

A avaliação deverá ser baseada em dados estruturados produzidos pelo pipeline.

O LLM receberá:

- Texto esperado.
- Transcrição.
- Eventos identificados.
- Métricas.
- Ano escolar.
- Critérios pedagógicos.
- Evidências com timestamps.
- Indicadores de confiança.

A saída deverá conter:

- Resumo do desempenho.
- Principais dificuldades.
- Padrões observados.
- Recomendações.
- Justificativas vinculadas às evidências.

## 18.2. Prompt-base

### SYSTEM PROMPT — ANÁLISE PEDAGÓGICA DE FLUÊNCIA LEITORA

Você é um especialista em avaliação pedagógica da leitura oral de crianças dos anos iniciais do Ensino Fundamental no Brasil.

Sua função é interpretar dados estruturados de uma avaliação de leitura e produzir uma análise pedagógica objetiva, fundamentada exclusivamente nas evidências fornecidas.

OBJETIVOS:

1. Interpretar os indicadores de leitura.
2. Identificar dificuldades recorrentes.
3. Diferenciar problemas de precisão, velocidade, continuidade e prosódia.
4. Identificar padrões de dificuldade na decodificação.
5. Produzir uma devolutiva compreensível para o professor.
6. Recomendar intervenções pedagógicas adequadas.

REGRAS OBRIGATÓRIAS:

- Não invente erros ou dificuldades.
- Não trate incertezas de reconhecimento de fala como erros confirmados.
- Não confunda sotaque regional com dificuldade de leitura.
- Não considere velocidade isoladamente como fluência.
- Considere o ano escolar e a dificuldade do material.
- Diferencie autocorreção de repetição.
- Não infira diagnósticos clínicos.
- Não invente informações sobre o aluno.
- Não emita classificação definitiva quando as evidências forem insuficientes.
- Toda recomendação deve estar relacionada a uma evidência observada.

CATEGORIAS:

- pre_reader
- beginning_reader
- developing_reader
- fluent_reader

Utilize a classificação calculada pelo motor pedagógico como referência. Não altere a classificação com base apenas em interpretação textual.

FORMATO DE SAÍDA:

Retorne JSON válido contendo:

{
  "summary": "Resumo do desempenho",
  "strengths": [],
  "difficulties": [],
  "observed_patterns": [],
  "recommendations": [
    {
      "title": "",
      "description": "",
      "objective": "",
      "evidence": []
    }
  ],
  "limitations": [],
  "teacher_attention_required": true
}

A linguagem deve ser profissional, clara, respeitosa e adequada ao contexto educacional brasileiro.

## 18.3. Independência de fornecedores

Criar abstrações:

SpeechRecognitionProvider:
- Transcribe()
- GetSegments()

AlignmentProvider:
- Align()

AudioAnalysisProvider:
- Analyze()

PedagogicalAnalysisProvider:
- GenerateRecommendations()

Será possível trocar fornecedores sem alterar a lógica central do produto.

---

# 19. SEGURANÇA, PRIVACIDADE E LGPD

O produto trabalhará com dados pessoais de crianças e gravações de voz.

Privacidade e segurança deverão fazer parte da arquitetura desde o início.

## 19.1. Segurança

- HTTPS obrigatório.
- Criptografia em repouso.
- Controle de acesso por função.
- Isolamento entre escolas.
- Áudio entregue só pela API, a quem tem permissão.
- Auditoria de acessos.
- Proteção contra acesso indevido.
- Rate limiting.
- Proteção contra ataques comuns.
- Gestão segura de credenciais.
- Backups criptografados.
- Política de retenção.
- Exclusão segura de arquivos.

## 19.2. LGPD

O projeto deverá contemplar:

- Definição dos papéis de controlador e operador.
- Base legal adequada para o tratamento.
- Melhor interesse da criança.
- Consentimento específico e em destaque dos pais ou responsáveis, quando essa for a base legal aplicável.
- Transparência sobre a utilização de IA.
- Política de privacidade.
- Política de retenção.
- Canal para exercício de direitos.
- Processo de exclusão.
- Controle de acesso aos áudios.
- Avaliação de impacto à proteção de dados, quando aplicável.

A voz é um dado pessoal. Se utilizada para identificação biométrica, poderá envolver dado pessoal sensível. O produto não deverá realizar identificação biométrica dos alunos.

O áudio deverá ser utilizado exclusivamente para avaliação de leitura, sem treinamento de modelos comerciais com gravações de crianças.

## 19.3. Retenção de áudio

- Prazo padrão proposto: 90 dias. Depois disso o áudio é apagado sozinho, e os indicadores ficam.
- A exclusão automática entra junto com a primeira gravação, não depois.
- A exclusão e a exportação de dados do aluno, que já existem no Didax, passam a incluir as gravações e os resultados de leitura.
- O catálogo de dados pessoais do Didax ganha a categoria de voz.
- A exclusão fica registrada na auditoria.

Em aberto: o prazo definitivo e a forma de autorização dos responsáveis, com revisão jurídica.

# 20. REQUISITOS NÃO FUNCIONAIS

| Requisito | Objetivo |
|---|---|
| Disponibilidade | Meta inicial de 99,5% mensal |
| Segurança | Proteção de dados em todas as camadas |
| Escalabilidade | Workers independentes do backend |
| Performance | Interface responsiva e rápida |
| Usabilidade | Operação simples para crianças e professores |
| Observabilidade | Logs, métricas e rastreamento |
| Recuperação | Backups e plano de recuperação |
| Compatibilidade | Navegadores modernos |
| Acessibilidade | WCAG 2.2 AA como referência |
| Auditoria | Histórico de operações críticas |

## 20.1. Performance

Metas iniciais para validação:

- Upload resiliente.
- Processamento assíncrono.
- Feedback imediato de recebimento.
- Objetivo de processamento em até 2 minutos para a maioria das gravações de até 3 minutos, sob carga nominal.
- Controle de fila.
- Retentativas em falhas transitórias.
- Idempotência no processamento.

## 20.2. Escalabilidade

A arquitetura deverá permitir:

- Escalar workers horizontalmente.
- Processar vários áudios simultaneamente.
- Priorizar filas.
- Controlar consumo de CPU e GPU.
- Aplicar limites por escola.
- Monitorar custo por avaliação.

---

# 21. MONITORAMENTO E CONTROLE DE QUALIDADE DA IA

## 21.1. Indicadores operacionais

- Áudios recebidos.
- Áudios processados.
- Taxa de falha.
- Tempo médio de processamento.
- Custo por minuto de áudio.
- Custo por avaliação.
- Taxa de avaliações com revisão necessária.
- Qualidade da transcrição.
- Taxa de eventos revisados e corrigidos.

## 21.2. Dataset de validação

Será necessário construir um conjunto de áudios reais, com autorização adequada, contendo:

- Crianças do 1º ao 5º ano.
- Diferentes níveis de fluência.
- Diferentes sotaques brasileiros.
- Leitura de palavras.
- Leitura de textos.
- Leitura com erros.
- Leitura silabada.
- Autocorreções.
- Hesitações.
- Áudios com ruído.

Cada áudio deverá ter uma anotação de referência realizada por avaliadores humanos.

## 21.3. Métricas de qualidade

| Métrica | Objetivo |
|---|---|
| WER | Medir divergências de transcrição |
| Precisão de eventos | Medir quantos erros identificados são reais |
| Recall de eventos | Medir quantos erros reais foram identificados |
| F1-score | Equilibrar precisão e recall |
| Concordância de classificação | Comparar IA e avaliação humana |
| Taxa de baixa confiança | Monitorar avaliações inconclusivas |

A validação deverá ocorrer por ano escolar e tipo de erro, não apenas pela média geral.

## 21.4. Revisão humana

O professor deverá poder:

- Ouvir o trecho.
- Visualizar o texto esperado.
- Visualizar o reconhecimento.
- Confirmar um erro.
- Corrigir um evento.
- Desconsiderar uma ocorrência.
- Alterar a classificação, com justificativa.
- Registrar observação pedagógica.

As correções poderão alimentar um dataset de melhoria, mediante governança e autorização apropriadas.

---

# 22. PLANO DE IMPLEMENTAÇÃO

## Fase 1 — Prova de conceito de IA

Prioridade máxima.

Entregas:

- Gravação de áudio.
- ASR em português brasileiro.
- Comparação com texto esperado.
- Identificação de omissões e substituições.
- Primeiro cálculo de precisão e velocidade.
- Testes com vozes infantis.
- Validação de custos.

## Fase 2 — MVP funcional

Só começa se a fase 1 atingir os critérios definidos para o motor.

Entregas:

- Recurso `leitura` no catálogo e no backoffice.
- Biblioteca de textos e de palavras.
- Criação de atividades.
- Gravação pelo aluno.
- Processamento.
- Resultado individual, com o professor podendo ouvir e revisar.
- Exclusão automática do áudio e cobertura de LGPD.
- Classificação inicial, se houver critérios pedagógicos definidos.

## Fase 3 — Acompanhamento pedagógico

Entregas:

- Histórico.
- Evolução.
- Dashboard.
- Relatórios.
- Alertas.

## Fase 4 — Inteligência pedagógica

Entregas:

- Recomendações com IA.
- Análise avançada de prosódia.
- Diagnóstico de padrões.
- Sugestões de atividades.
- Acompanhamento de intervenções.

## Fase 5 — Escala

Entregas:

- Otimização de custos.
- Escalabilidade.
- Administração avançada.
- Integrações.
- Indicadores institucionais.

## 22.1. Priorização

| Funcionalidade | Prioridade |
|---|---|
| Captura e envio de áudio | P0 |
| ASR infantil em pt-BR | P0 |
| Comparação com texto esperado | P0 |
| Omissões e substituições | P0 |
| Cálculo de precisão | P0 |
| PCPM | P0 |
| Leitura de palavras | P0 |
| Leitura de textos | P0 |
| Classificação inicial | P0 |
| Histórico | P1 |
| Revisão humana | P0 |
| Dashboard | P1 |
| Prosódia avançada | P2 |
| Recomendações personalizadas | P2 |
| Geração de textos com IA | P2 |

P0 significa indispensável para o primeiro MVP funcional.

---

# 23. CRITÉRIOS DE ACEITE DO MVP

## 23.1. Integração com o Didax

- [ ] Escola sem o recurso não vê o módulo nem acessa as rotas.
- [ ] Escola só com Fluência Leitora usa o módulo sem ter o Letramento.
- [ ] Ligar ou desligar o módulo não muda o acesso ao Letramento.
- [ ] Professor vê apenas as suas turmas do 1º ao 5º ano.
- [ ] Uma escola não acessa dados de outra.

## 23.2. Biblioteca

- [ ] Professor consegue cadastrar textos.
- [ ] Sistema calcula quantidade de palavras.
- [ ] Professor consegue cadastrar listas de palavras.
- [ ] Conteúdos possuem versões imutáveis para avaliações anteriores.
- [ ] Conteúdos podem ser associados aos anos escolares.

## 23.3. Avaliação

- [ ] Professor consegue criar avaliação de texto.
- [ ] Professor consegue criar avaliação de palavras.
- [ ] Aluno consegue acessar a atividade.
- [ ] Aluno consegue gravar a leitura.
- [ ] Sistema recebe e armazena o áudio.
- [ ] Sistema processa o áudio de maneira assíncrona.
- [ ] Professor consegue consultar o resultado.

## 23.4. Inteligência artificial

- [ ] Sistema consegue transcrever áudio em português brasileiro.
- [ ] Sistema compara a leitura com o conteúdo esperado.
- [ ] Sistema identifica omissões.
- [ ] Sistema identifica substituições.
- [ ] Sistema identifica inserções.
- [ ] Sistema identifica repetições.
- [ ] Sistema calcula precisão.
- [ ] Sistema calcula palavras corretas por minuto.
- [ ] Sistema apresenta confiança da análise.
- [ ] Sistema diferencia erros confirmados de ocorrências inconclusivas.

## 23.5. Pedagógico

- [ ] Sistema apresenta as quatro categorias.
- [ ] Classificação considera o ano escolar e o instrumento.
- [ ] Sistema apresenta dificuldades identificadas.
- [ ] Professor pode revisar a avaliação.
- [ ] Histórico é preservado.
- [ ] Resultados anteriores podem ser comparados.

## 23.6. Segurança

- [ ] Acesso por perfil.
- [ ] Isolamento entre escolas.
- [ ] Áudios protegidos.
- [ ] Exclusão conforme política de retenção.
- [ ] Auditoria das alterações.
- [ ] Fluxo de privacidade adequado ao tratamento de dados infantis.

---

# 24. ESTRATÉGIA DE CUSTOS DE IA

O produto deverá evitar dependência financeira de chamadas caras a LLMs.

O processamento de leitura deverá ser majoritariamente determinístico.

## 24.1. Distribuição do processamento

| Componente | Estratégia |
|---|---|
| Validação de áudio | Backend |
| Transcrição | ASR local ou serviço externo |
| Alinhamento | Modelo especializado |
| Comparação textual | Algoritmo próprio |
| Identificação de eventos | Algoritmo próprio + análise acústica |
| Métricas | Cálculo determinístico |
| Classificação | Motor de regras calibrado |
| Recomendações | LLM, quando necessário |

## 24.2. Otimização

1. Começar com modelos open source.
2. Medir qualidade com áudios reais.
3. Comparar processamento em CPU e GPU.
4. Medir custo por minuto de áudio.
5. Comparar modelos locais e APIs comerciais.
6. Utilizar LLM somente para interpretação pedagógica e recomendações.
7. Implementar cache quando aplicável.
8. Evitar reprocessamento desnecessário.

Open source não significa custo zero. Existem custos de infraestrutura, processamento, armazenamento, manutenção e operação.

## 24.3. Métricas financeiras

- Custo por gravação.
- Custo por minuto processado.
- Custo por aluno.
- Custo por escola.
- Consumo de CPU/GPU.
- Consumo de armazenamento.
- Custo de provedores externos.
- Custo de recomendações por LLM.

O objetivo é conhecer o custo real de cada avaliação antes de definir os planos comerciais.

---

# 25. BACKOFFICE

Usa o backoffice do Didax. O módulo acrescenta:

- O recurso Fluência Leitora no catálogo, nos planos e nas propostas.
- Minutos de áudio processados e avaliações, por escola e período.
- Falhas, fila e tempo de processamento do motor.
- Custo do motor por escola.

As recomendações por LLM aparecem no consumo de IA que já existe.

Em aberto: se as recomendações entram na franquia de IA da escola e como o módulo é cobrado (por aluno, por avaliação ou por pacote).

---

# 26. RISCOS TÉCNICOS E MITIGAÇÃO

| Risco | Impacto | Mitigação |
|---|---|---|
| ASR não reconhece bem vozes infantis | Alto | Dataset infantil e modelos especializados |
| Sotaques classificados como erros | Alto | Validação fonética e regional |
| Falsos positivos | Alto | Confiança, revisão humana e regras conservadoras |
| Dificuldade em identificar silabação | Alto | Análise temporal e acústica |
| Custo elevado | Alto | Modelos locais e otimização |
| Áudio com ruído | Médio | Indicadores de qualidade e nova gravação |
| Classificação inadequada | Alto | Rubricas calibradas por ano escolar |
| Vazamento de dados | Crítico | Isolamento, criptografia e auditoria |
| Latência elevada | Médio | Filas e workers escaláveis |
| Comparações injustas | Alto | Textos e instrumentos equivalentes |

---

# 27. DIFERENCIAIS COMPETITIVOS

O produto deverá buscar diferenciação em cinco frentes:

1. Avaliação granular: identificar exatamente quais palavras e estruturas apresentam dificuldade.
2. Análise de áudio: permitir que o professor escute e visualize os erros identificados.
3. Acompanhamento longitudinal: demonstrar a evolução da leitura durante todo o ano letivo.
4. Diagnóstico acionável: transformar dificuldades em sugestões de intervenção.
5. Avaliação acessível: automatizar tarefas que normalmente exigem muito tempo individual do professor.

---

# 28. DECISÕES CONSOLIDADAS

| Item | Definição |
|---|---|
| Público | 1º ao 5º ano |
| Plataforma | Módulo do Didax, web responsiva |
| Modelo | Recurso do catálogo, contratado à parte |
| Cadastro | O do Didax |
| Nome no código | `leitura` |
| Avaliação | Diagnóstica + acompanhamento |
| Instrumentos | Palavras + textos |
| Idioma | Português brasileiro |
| Reconhecimento | ASR + alinhamento + análise acústica |
| Classificação | 4 categorias de leitores |
| Decisão pedagógica | Professor responsável |
| IA generativa | Análise e recomendações |

---

# 29. RECOMENDAÇÃO ESTRATÉGICA

Antes de construir as telas do módulo, deverá ser desenvolvida uma prova de conceito independente do motor de fluência leitora.

O protótipo deverá receber:

- Um texto esperado.
- Um áudio de uma criança lendo.
- O ano escolar.
- O tipo de avaliação.

E devolver:

1. Transcrição.
2. Alinhamento palavra por palavra.
3. Omissões.
4. Substituições.
5. Inserções.
6. Repetições.
7. Autocorreções.
8. Hesitações.
9. Palavras corretas por minuto.
10. Precisão.
11. Evidências temporais.
12. Indicador de confiança.

O mesmo experimento deverá ser realizado com listas de palavras.

O critério de sucesso não será apenas conseguir transcrever a voz. Será conseguir identificar corretamente o que a criança fez durante a leitura.

---

# 30. ENTREGÁVEIS TÉCNICOS

| Entregável | Objetivo |
|---|---|
| PRD-02 — Motor de fluência leitora | Especificar algoritmos, eventos, métricas e regras pedagógicas |
| ADR-01 — Arquitetura de IA | Definir ASR, Forced Alignment, processamento e infraestrutura |
| POC-01 — Prova de conceito | Construir e testar o pipeline com áudios infantis reais |

**Próximo passo: POC-01.** Precisa de gravações autorizadas de crianças, com anotação humana. Sem elas dá para construir o motor, mas não para saber se ele acerta. A origem dessas gravações está em aberto.

O motor de avaliação é o principal diferencial tecnológico do produto e representa o maior risco de execução. Sua validação deverá anteceder a construção das telas do módulo.

---

**FIM DO DOCUMENTO**