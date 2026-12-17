# PRD — Correção de discursiva online pela IA, por questão, com cache (P3)

> **Experiência substituída em 16/12/2026 por `prd/correcao-unificada.md`** (um ponto de entrada, caderno com QR, IA só nas discursivas). O motor descrito aqui segue valendo onde aquele documento diz; a Área do professor (nota pintada na folha) é DEPRECATED.


## 1. Identificação

| Campo | Valor |
|---|---|
| Nome | Correção de discursiva online pela IA, por questão |
| Parte | **P3** da série de correção com custo baixo de IA (P1 e P2: `prd/correcao-impressa-sem-ia.md`) |
| Domínio | DIDAX Core: avaliações e correções |
| Base | SPEC-009 (correções), `prd/calibracao-creditos-ia.md`, `prd/modelo-cobranca-assento.md` |
| Fora do escopo por decisão | Módulo Letramento (redação): não muda |
| Data | 16/12/2026 |
| Status | **PROPOSTA**: falta a aprovação do Ton. Revisão 2: a IA corrige por padrão (pedido do Ton) |

Classificação: **CONFIRMADO** (lido no código ou decidido), **PROPOSTA** (recomendação deste documento) e **PENDENTE** (decisão necessária).

## 2. Contexto e problema

Depois da P1 e da P2, a prova impressa não usa mais IA. A maior fonte de custo de IA que sobrou fora do Letramento é a **discursiva respondida no app**. Todos os itens abaixo são CONFIRMADO, lidos no código:

1. A correção é **aluno por aluno**: em cada submissão, **Corrigir pelo gabarito** chama o Sonnet 5.5 e cobra 2 créditos por entrega (`httpapi/corrections.go:199-211`, peso v12 de `correcao_aberta`).
2. Cada chamada leva **uma submissão**: as discursivas de um aluno. O enunciado e o gabarito são repetidos a cada aluno (`ports.OpenGradeInput`, `corrections/service.go:398`).
3. O cache de prompt existente cobre só o prompt de sistema e as ferramentas, por 5 minutos (`adapters/ai/claude.go:362`). O bloco da questão e as respostas vão inteiros em toda chamada.
4. Duas respostas iguais de alunos diferentes custam duas chamadas, e a IA já deu notas diferentes para respostas idênticas (QA IA-PROFESSOR, A-30 e A-32).
5. A mesma prova aplicada em duas turmas é corrigida do zero nas duas.
6. Custo medido: **US$ 0,008 por entrega**, cerca de **R$ 1,68 por prova** numa turma de 35 (`prd/calibracao-creditos-ia.md`).

**O problema:** o Didax paga a IA várias vezes pelo mesmo trabalho (o mesmo enunciado, a mesma resposta, a mesma prova em outra turma), e o professor revisa aluno por aluno uma nota que poderia revisar uma vez por grupo.

## 3. Objetivo

A **IA corrige as discursivas da turma inteira**, questão por questão, e o professor revisa por grupo de respostas iguais. A IA nunca é chamada duas vezes para o mesmo trabalho:

| Camada | O que evita pagar de novo | Economia esperada |
|---|---|---|
| **1. Agrupamento na turma** | A mesma resposta de alunos diferentes vai **uma vez** para a IA | proporcional aos grupos (ver 17) |
| **2. Cache de resultado** | Resposta já corrigida antes (outra turma, reaplicação, novo envio) **não vai para a IA**: reaproveita a nota, com prioridade para a nota do professor | 100% do que já foi visto |
| **3. Cache de prompt** | Instruções, ferramentas e o bloco da questão (enunciado, gabarito, nota máxima) são cobrados a 10% nas chamadas seguintes da mesma questão | a parte fixa do prompt |

E mais um modo opcional:

| Modo | O que muda | Economia |
|---|---|---|
| **Correção em segundo plano** (Message Batches) | A correção da prova inteira vai para a fila de lote da Anthropic, com resultado em minutos (garantido em até 24 h) | 50% sobre o que sobrar das camadas 1 a 3 |

Meta de custo por prova com 2 discursivas, turma de 35: de ~R$ 1,68 para **~R$ 0,20 na 1ª turma** e ~R$ 0,08 nas seguintes. **[Palpite]** Estimativa, ver seção 17.

## 4. Justificativa de negócio

- **Margem:** o custo deixa de crescer por aluno e passa a crescer por resposta **distinta e nova**.
- **Consistência:** respostas iguais recebem a mesma nota, na turma e entre turmas. Isso resolve a variação dos achados A-30 e A-32.
- **O professor ensina a IA da escola:** quando ele ajusta a nota de um grupo, a nota ajustada vale para a mesma resposta nas outras turmas.
- **Valor para a coordenação:** grupos e erros mais frequentes por questão ficam visíveis.

## 5. Personas envolvidas

| Persona | Papel aqui |
|---|---|
| Professor | Pede a correção da turma, revisa por grupo, ajusta e conclui |
| Aluno | Responde no app, como hoje. Vê a nota e o comentário depois da correção concluída |
| Coordenação | Vê as notas e, se aprovado (pendência 18.4), o resumo dos grupos por questão |

## 6. Escopo

- Tela **Corrigir por questão**, por avaliação e turma, que já abre com a correção da IA.
- Agrupamento de respostas iguais (camada 1).
- Cache de resultado por escola (camada 2).
- Prompt por lote, com o bloco da questão no prefixo em cache (camada 3).
- Revisão por grupo: aceitar, ajustar a nota, desfazer o grupo e comentar.
- **Corrigir pelo gabarito**, por aluno, passa a usar as camadas 2 e 3.
- Modo **Corrigir em segundo plano** (Message Batches), na fase 2.

## 7. Fora de escopo

- Letramento e redação.
- Prova impressa (P1 e P2). As submissões lidas pela folha não entram, porque o texto delas está no papel.
- Agrupar respostas **parecidas** por sentido. A P3 agrupa só as **iguais depois de normalizadas**. Agrupar por semântica fica como evolução.
- Compartilhar o cache entre escolas: o cache é sempre da escola (seção 12).
- Rubrica com critérios: a nota continua sendo pontos de 0 à máxima.

## 8. Regras de negócio

### Correção pela IA

| ID | Regra | Status |
|---|---|---|
| RN-P3-01 | A tela lista as submissões **online** da avaliação na turma escolhida que têm ao menos uma discursiva. Submissão lida pela folha fica de fora, com um aviso de quantas e por quê | PROPOSTA |
| RN-P3-02 | Ao abrir a tela, o professor vê o botão **Corrigir a turma com IA**, com o custo estimado em créditos já descontado o que está em cache ("12 respostas novas · 2 créditos"). Um clique corrige **todas as discursivas** da turma, questão por questão | PROPOSTA |
| RN-P3-03 | Para cada questão, a IA recebe **só as respostas distintas que não estão em cache** (camadas 1 e 2). O que está em cache entra direto, sem chamada | PROPOSTA |
| RN-P3-04 | Uma chamada por questão, com até **40 respostas distintas**. Acima disso, a questão é dividida em partes iguais, todas com o mesmo prefixo em cache (camada 3) | PROPOSTA |
| RN-P3-05 | A IA devolve, para cada resposta, os pontos (0 à máxima, uma casa decimal) e um comentário curto. A resposta é validada: todo número enviado volta, e nenhuma nota passa da máxima. Resposta inválida da IA refaz **só os números com problema**, uma vez | PROPOSTA |
| RN-P3-06 | **Em branco** vale 0, sem IA e sem crédito, como hoje (`openItemsToGrade` descarta a discursiva em branco) | CONFIRMADO |
| RN-P3-07 | As notas da IA entram como **sugestão**: a submissão fica pendente até o professor concluir, como hoje (decisão de 29/11/2026) | CONFIRMADO (mantém a regra atual) |

### Agrupamento (camada 1)

| ID | Regra | Status |
|---|---|---|
| RN-P3-08 | Respostas com o mesmo texto depois da normalização formam um grupo. Normalização: sem espaços no início e no fim, espaços repetidos viram um, sem diferença de maiúsculas e minúsculas, sem acento, sem pontuação no fim. A tela mostra o texto original e quantos alunos estão no grupo | PROPOSTA |
| RN-P3-09 | Os grupos aparecem do **mais frequente** para o menos frequente; respostas únicas vêm depois | PROPOSTA |
| RN-P3-10 | A nota do grupo vale para todos os alunos do grupo. O professor pode desfazer o grupo e dar nota individual | PROPOSTA |

### Cache de resultado (camada 2)

| ID | Regra | Status |
|---|---|---|
| RN-P3-11 | **Chave do cache:** hash de escola + bloco da questão (enunciado, gabarito e nota máxima, normalizados) + resposta normalizada. Mudar o enunciado, o gabarito ou a nota máxima muda a chave: a correção antiga deixa de valer sozinha | PROPOSTA |
| RN-P3-12 | **O que o cache guarda:** pontos, comentário, origem (IA ou professor), versão do prompt, modelo e data. **Não guarda o texto da resposta**: só o hash (seção 12) | PROPOSTA |
| RN-P3-13 | **Prioridade:** nota do professor > nota da IA. Quando o professor ajusta ou confirma a nota de um grupo, ela entra no cache com origem "professor" e passa a valer para a mesma resposta nas outras turmas e nas reaplicações da escola | PROPOSTA |
| RN-P3-14 | **Nota da IA no cache** só vale enquanto a versão do prompt e o modelo forem os mesmos. A nota do professor vale até a questão mudar | PROPOSTA |
| RN-P3-15 | Nota vinda do cache aparece com o rótulo de origem: "mesma resposta corrigida antes (IA)" ou "mesma resposta corrigida antes por você". O professor pode ajustar como qualquer outra | PROPOSTA |
| RN-P3-16 | Resultado em cache **não cobra crédito** | PROPOSTA |
| RN-P3-17 | O cache acompanha o ciclo da escola: é apagado com a avaliação e no fechamento do ano letivo, e segue a mesma purga de dados de aluno da escola | PROPOSTA |

### Cache de prompt (camada 3)

| ID | Regra | Status |
|---|---|---|
| RN-P3-18 | Ordem fixa da requisição: ferramentas → prompt de sistema → **bloco da questão** (enunciado, gabarito, nota máxima, critério) → respostas numeradas. A marca de cache fica depois do bloco da questão, e o que varia (respostas) fica depois dela | PROPOSTA |
| RN-P3-19 | O bloco da questão é **byte a byte igual** entre as partes da mesma questão: sem data, sem nome de aluno, sem ID de submissão, e com chaves em ordem fixa | PROPOSTA |
| RN-P3-20 | Validade do cache de prompt: 5 minutos (padrão), suficiente para as partes da mesma questão e para o professor que corrige a outra turma em seguida. O uso real é conferido em `usage.cache_read_input_tokens`, gravado no log de chamadas | PROPOSTA |

### Revisão e conclusão

| ID | Regra | Status |
|---|---|---|
| RN-P3-21 | Revisão por grupo, com atalhos: **A** (aceitar a nota da IA), **0** (zero), **M** (metade), **C** (cheia), **Enter** (próximo grupo), **↑ ↓** (navegar) e campo livre | PROPOSTA |
| RN-P3-22 | **Concluir a questão** grava a nota e o comentário em todas as submissões da tela, de uma vez. Quando todas as discursivas de uma submissão estiverem concluídas, a submissão fica concluída | PROPOSTA · **PENDENTE** (18.1) |
| RN-P3-23 | Origem da nota: aceita sem mudança = "IA, revisada pelo professor" (rótulo que já existe); ajustada = "professor"; do cache = RN-P3-15 | PROPOSTA |
| RN-P3-24 | Período fechado recusa a nota daquele aluno (SPEC-017 BL-07); os demais são gravados | CONFIRMADO (regra atual) |
| RN-P3-25 | Submissão já concluída num grupo: aviso no grupo, e concluir pede confirmação antes de mudar a nota | PROPOSTA |

### Correção por aluno

| ID | Regra | Status |
|---|---|---|
| RN-P3-26 | **Corrigir pelo gabarito**, por aluno, consulta o cache (camada 2) antes de chamar a IA e manda só as discursivas sem resultado em cache. Se todas estiverem em cache, não há chamada nem crédito | PROPOSTA |

### Cobrança

| ID | Regra | Status |
|---|---|---|
| RN-P3-27 | Cobrança por **resposta enviada à IA**, em blocos de 10 (`correcao_aberta_lote`): 1 a 10 respostas novas = 1 bloco. Resposta em cache, resposta em branco e resposta repetida no grupo não contam | PROPOSTA · **PENDENTE** peso (18.2) |
| RN-P3-28 | A estimativa de créditos aparece **antes** do clique (RN-P3-02). Falha da IA devolve o débito daquela parte, como hoje | PROPOSTA |

### Modo em segundo plano (fase 2)

| ID | Regra | Status |
|---|---|---|
| RN-P3-29 | **Corrigir em segundo plano**: as questões da prova vão para a fila de lote da Anthropic (Message Batches, metade do preço). O professor fecha a tela e recebe uma notificação quando terminar. As camadas 1 a 3 valem igual | PROPOSTA · **PENDENTE** (18.3) |
| RN-P3-30 | No modo em segundo plano, o débito acontece na entrega do resultado, e o que a fila não completar em 24 h é devolvido e pode ser refeito na hora | PROPOSTA |

## 9. Fluxos principais

### Fluxo A: a IA corrige a turma (padrão)

1. Em **Correções**, com o filtro de avaliação aplicado, o professor clica em **Corrigir por questão** e escolhe a turma 9º A.
2. A tela mostra: 35 submissões, 2 discursivas, "**48 respostas novas · 5 créditos**" e o botão **Corrigir a turma com IA**.
3. O professor clica. Para a Q4: 31 respostas não vazias formam 9 grupos, e os 9 vão numa chamada. Para a Q5: 28 grupos numa chamada.
4. Em segundos, a tela abre na Q4 com os grupos já pontuados. O maior grupo (14 alunos, "a inclinação do eixo da terra") veio com 3 de 3.
5. O professor aceita com **A**, ajusta um grupo de 2 alunos para 1,5 e conclui a questão. Faz o mesmo com a Q5.
6. As submissões com as duas discursivas concluídas ficam concluídas.

### Fluxo B: a mesma prova na outra turma

1. No dia seguinte, o professor abre a mesma prova na 9º B.
2. A tela mostra "**33 respostas · 21 já corrigidas antes · 12 novas · 2 créditos**".
3. As 21 entram com a nota que ele mesmo deu na 9º A (origem "corrigida antes por você"). Só as 12 novas vão para a IA.

### Fluxo C: correção por aluno

1. O professor abre um aluno e clica em **Corrigir pelo gabarito**.
2. As objetivas são pontuadas pelo gabarito. Das discursivas, as que já estão em cache entram direto, e só as outras vão para a IA (RN-P3-26).

### Fluxo D: em segundo plano (fase 2)

1. Numa prova de 6 discursivas e 3 turmas, o professor escolhe **Corrigir em segundo plano**.
2. A tela confirma ("o resultado chega em alguns minutos, você recebe um aviso") e libera o professor.
3. A notificação chega; ao abrir, a tela está como no passo 4 do fluxo A.

## 10. Requisitos funcionais

| ID | Requisito |
|---|---|
| RF-01 | `GET /v1/assessments/{id}/open-answers?class_id=`: por questão, os grupos (RN-P3-08), os alunos de cada grupo, a nota atual e a origem, e quantas respostas estão em cache. Inclui a estimativa de créditos (RN-P3-02). Só o dono da avaliação |
| RF-02 | `POST /v1/assessments/{id}/open-grades/ai`: `{class_id, item_indexes?, mode: "now" | "background"}`. Aplica as camadas 1 e 2, cobra os blocos das respostas novas, chama a IA por questão (RN-P3-04) e devolve as sugestões. Não grava a nota final |
| RF-03 | `POST /v1/assessments/{id}/open-grades`: `{class_id, item_index, grades: [{group_key, submission_ids, points, comment, accepted_ai}]}`. Grava em lote, atualiza o cache com a nota do professor (RN-P3-13) e aplica as RN-P3-22, 24 e 25. Idempotente por (submissão, questão) |
| RF-04 | Coleção `open_grade_cache`: `_id` = hash da chave (RN-P3-11), `tenant_id`, `assessment_id`, `item_index`, `points`, `comment`, `source` (`ai`/`teacher`), `prompt_version`, `model`, `updated_at`. Índice único no `_id` e índice por `tenant_id + assessment_id` para a purga (RN-P3-17). Sem texto da resposta |
| RF-05 | Prompt novo `correcao-aberta-lote.md`. O bloco da questão vai numa mensagem própria, antes das respostas, com `cache_control` (RN-P3-18 e 19). Saída por ferramenta, com uma entrada por número de resposta |
| RF-06 | Gravar em `ai_calls` os tokens de cache lidos e escritos de cada chamada, para medir a camada 3 no backoffice |
| RF-07 | Tela **Corrigir por questão** (RN-P3-21 a 25), com o painel de custo (respostas, em cache, novas, créditos) e os rótulos de origem |
| RF-08 | **Corrigir pelo gabarito** por aluno, com a consulta ao cache (RN-P3-26) |
| RF-09 | Peso `correcao_aberta_lote` na tabela de créditos e na calibração do backoffice, com a contagem de acertos do cache |
| RF-10 | Fase 2: envio pela Message Batches API, acompanhamento da fila, notificação ao professor e devolução do que não completar (RN-P3-29 e 30) |

## 11. Requisitos não funcionais

- **Custo:** nenhuma resposta é enviada duas vezes à IA para o mesmo bloco de questão, na mesma escola, enquanto o prompt e o modelo não mudarem.
- **Tempo:** a correção imediata de uma prova de 2 discursivas, turma de 35, termina em até 30 s, com as questões em paralelo.
- **Cache de prompt verificável:** a partir da 2ª parte da mesma questão, `cache_read_input_tokens > 0`. Se ficar em zero, há algo invalidando o prefixo (RN-P3-19).
- **Consistência:** respostas do mesmo grupo nunca terminam com notas diferentes, a menos que o professor desfaça o grupo.

## 12. Permissões, acesso e privacidade

| Ação | Quem |
|---|---|
| Abrir, pedir a correção, revisar e concluir | Dono da avaliação (`access.Correction, Manage`), como hoje |
| Ver notas | Quem já vê a correção hoje |
| Aluno | Só a própria nota e o comentário, depois de concluída |

- **O cache é da escola:** a chave inclui a escola, e nenhuma correção é reaproveitada entre escolas.
- **Sem texto de aluno no cache:** só o hash da resposta normalizada, a nota e o comentário. O comentário da IA fala da resposta, não do aluno, e o prompt já proíbe dado pessoal (prompt `isolamento.md`).
- O texto das respostas continua indo à Anthropic só no que vai para a IA, como hoje.

## 13. Estados e exceções

| Situação | Comportamento |
|---|---|
| Tudo em cache | "Todas as respostas já foram corrigidas antes · 0 crédito"; o botão aplica sem chamar a IA |
| Sem saldo de crédito | O botão mostra o motivo; o que está em cache entra mesmo assim, e o professor pode corrigir o resto à mão |
| A IA falha numa parte | As outras partes valem; a parte com falha mostra "tentar de novo", e o débito dela volta |
| Resposta inválida da IA | Refaz só os números com problema, uma vez (RN-P3-05); persistindo, aqueles grupos ficam para nota manual |
| Aluno envia a resposta depois da correção | Aparece como "nova" na tela; se for igual a um grupo já corrigido, recebe a nota do cache, sem crédito |
| Professor muda o gabarito ou a nota máxima depois | A chave muda (RN-P3-11): a próxima correção é nova, e as notas já concluídas não mudam sozinhas |
| Submissão lida pela folha | Fora da lista (RN-P3-01) |
| Fase 2: a fila demora mais de 24 h | O débito volta, e o professor pode corrigir na hora |

## 14. Integrações e dependências

| Dependência | Situação |
|---|---|
| Cache de prompt no prompt de sistema e nas ferramentas | CONFIRMADO: existe (`claude.go:362`). A P3 acrescenta a marca depois do bloco da questão |
| Correção de discursiva (`GradeOpenAnswers`, prompt `correcao-aberta.md`, Sonnet 5.5) | CONFIRMADO: existe. A P3 cria a variação por lote |
| `correction.ScoreItems`, `GradeItems`, rótulos de origem | CONFIRMADO: existem |
| Tamanho mínimo de cache do modelo | **PENDENTE de medição.** Abaixo do mínimo, a API ignora a marca sem erro (comentário em `claude.go:358`). Medir se instruções + bloco da questão passam do mínimo do modelo escolhido |
| Message Batches API (fase 2) | Não usada hoje no Didax. Exige processamento assíncrono e notificação |
| Prazo de entrega da avaliação | **Não existe** no domínio. Não dá para corrigir automaticamente "ao fim do prazo"; a correção é disparada pelo professor |
| Mock local da Anthropic | Precisa responder ao prompt novo e simular `cache_read_input_tokens`, para a QA |

## 15. Critérios de aceite

- Na Q4 com 35 submissões, 4 em branco e as respostas "A inclinação do eixo da Terra." / "a inclinação do eixo da terra" / "A inclinação do eixo da terra!", a IA recebe **uma** entrada para essas três, e a tela mostra um grupo de 3 e "4 em branco: 0 ponto".
- **Corrigir a turma com IA** faz uma chamada por questão (até 40 respostas distintas) e cobra só os blocos das respostas novas.
- Abrir a mesma prova em outra turma, com as mesmas respostas, não faz chamada nem cobra crédito, e as notas aparecem com o rótulo de cache.
- Ajustar a nota de um grupo na 9º A faz a mesma resposta aparecer na 9º B com a nota ajustada e a origem "corrigida antes por você".
- Mudar o gabarito da questão faz a correção seguinte chamar a IA de novo.
- Na 2ª parte da mesma questão, o log mostra `cache_read_input_tokens > 0`.
- A coleção do cache não contém o texto de nenhuma resposta.
- Uma escola nunca recebe nota do cache de outra escola com a mesma prova.
- A nota da IA aceita sem mudança fica com "IA, revisada pelo professor"; a ajustada, com "professor".
- **Corrigir pelo gabarito** por aluno, com as discursivas em cache, não chama a IA.
- Professor que não é dono da avaliação recebe 404 nas três rotas.
- **Falsificação:** uma resposta diferente (mesmo que só por uma palavra) nunca recebe a nota de outra pelo cache. Se receber, o critério falhou.

## 16. Cenários de validação

1. **Turma sintética de 35**: 4 em branco, 1 grupo de 14, 3 grupos de 3 a 5, e o resto único. Conferir os grupos enviados à IA e os créditos.
2. **Duas turmas**: a 9º B com 60% das respostas iguais às da 9º A. Conferir as chamadas, os créditos e os rótulos.
3. **Professor ajusta, outra turma herda** (RN-P3-13).
4. **Mudança de gabarito** invalida o cache (RN-P3-11).
5. **Cache de prompt** com chamada real autorizada: questão com 80 respostas distintas (2 partes), conferindo `cache_read_input_tokens` na 2ª parte.
6. **Qualidade**: as mesmas 100 respostas corrigidas por aluno (fluxo atual) e por lote (novo). Medir a concordância das notas e a variação em respostas iguais. Repetir com Haiku 5.5 (pendência 18.5).
7. **Regressão**: correção por aluno, prova impressa (P1 e P2) e importação por foto.
8. **Layout** (QA com tela): painel de custo, grupo com 20 alunos, texto longo, lista com 1 e com 40 grupos, desktop e celular. Comparar com a revisão do lote de folhas.

## 17. Métricas e estimativa de custo

| Métrica | Meta em 60 dias de piloto |
|---|---|
| Custo de IA da discursiva online por prova, turma de 35 | ≤ R$ 0,35 na 1ª turma (hoje ~R$ 1,68) |
| Percentual das respostas servidas pelo cache (camada 2) | registrar por escola; esperado acima de 30% a partir da 2ª turma |
| Tamanho médio dos grupos (camada 1) | registrar |
| `cache_read_input_tokens` ÷ entrada total (camada 3) | registrar |
| Notas da IA aceitas sem mudança | ≥ 80% |
| Tempo do professor por discursiva da turma | registrar e comparar com o fluxo por aluno |

**Estimativa [Palpite], Sonnet 5.5 (US$ 2 por milhão de tokens de entrada e US$ 10 por milhão de saída), câmbio de R$ 6:**

| Cenário (prova com 2 discursivas, turma de 35) | O que vai para a IA | Custo por prova |
|---|---|---|
| Hoje, por aluno (medido) | 35 chamadas, uma por entrega, a US$ 0,008 | ~US$ 0,28 (≈ R$ 1,68) |
| P3, 1ª turma, ~22 grupos distintos por questão (camada 1) | 2 chamadas, ~22 respostas cada (~1,5 mil tokens de entrada e ~1,4 mil de saída por chamada) | ~US$ 0,034 (≈ R$ 0,20) |
| P3, 2ª turma, 60% em cache (camada 2) | 2 chamadas, ~9 respostas novas cada | ~US$ 0,014 (≈ R$ 0,08) |
| Fase 2 (Message Batches) | os mesmos | metade dos dois acima |

A saída (comentário por resposta) pesa mais que a entrada. Por isso a camada 1 e a camada 2 economizam mais que a camada 3. A camada 3 importa nas partes de uma questão grande e nas correções seguidas.

## 18. Riscos e pendências

### Riscos

| Risco | Mitigação |
|---|---|
| A normalização agrupar respostas que não são iguais (pontuação que muda o sentido) | Normalização conservadora; o texto original fica visível; desfazer o grupo |
| O cache espalhar uma nota errada da IA para outras turmas | Nota da IA no cache vale só com o mesmo prompt e o mesmo modelo (RN-P3-14); o rótulo mostra a origem; a nota do professor tem prioridade |
| O professor aceitar tudo sem ler | A nota da IA continua sugestão (RN-P3-07); "IA, revisada pelo professor" fica no histórico |
| Qualidade do lote pior que a correção por aluno | Cenário 6 antes de ligar em produção |
| O prefixo da questão ficar abaixo do mínimo de cache do modelo | Medir (seção 14); se ficar abaixo, a camada 3 só vale para instruções e ferramentas, que já estão em cache |
| Comentário da IA citar algo que identifique o aluno e voltar pelo cache | O prompt de isolamento já proíbe; o cache guarda o comentário sobre a resposta, que é igual para todos do grupo |

### Pendências

1. **PENDENTE (RN-P3-22):** concluir a submissão sozinha quando todas as discursivas estiverem concluídas na tela por questão? Eu recomendo que sim.
2. **PENDENTE (RN-P3-27):** peso de `correcao_aberta_lote`. Pela calibração (custo ÷ US$ 0,009), 10 respostas ≈ US$ 0,008 dá **1 crédito por bloco de 10 respostas novas**. Fixar depois do cenário 5.
3. **PENDENTE (RN-P3-29):** fazer o modo em segundo plano na fase 2? Ele corta 50%, mas o resultado não é na hora e exige fila e notificação.
4. **PENDENTE:** a coordenação vê o resumo dos grupos por questão já na P3?
5. **PENDENTE:** testar o **Haiku 5.5** na correção por lote (US$ 0,10 / 0,50, cerca de 20 vezes mais barato que o Sonnet). Se a concordância do cenário 6 for aceitável, ele reduz o custo da camada que sobra quase a zero.

### Ordem de entrega sugerida

1. Prompt por lote com o bloco da questão em cache, agrupamento e tela por questão (RF-01, 02, 05, 06, 07). Medir cache e qualidade com chamada real autorizada.
2. Cache de resultado por escola, com a nota do professor priorizada (RF-03, 04) e o uso dele no Corrigir pelo gabarito (RF-08).
3. Peso e calibração (RF-09).
4. Fase 2: modo em segundo plano (RF-10), se aprovado.
