# TASKS — SPEC-004 IA pedagógica e créditos

Deriva de [spec.md](spec.md). Cada task cita os IDs que implementa e termina com um comando de verificação. Uma task
só vira `[x]` quando esse comando passa; `[~]` = feito, verificação pendente.

`[ ]` não feito · `[~]` feito, verificação pendente · `[x]` concluído

Integração = `make test-integration` (Mongo local na porta 27028, banco descartável por teste). Ponta a ponta =
`make test-e2e`. **Nenhum teste chama a API real da Anthropic (NF-11).**

Ordem: T-01 → T-02 → (T-03, T-04, T-05) → T-06 → T-07 → T-08 → T-09 → T-10 → T-11 → T-12 → T-13 → T-14 → T-15.

---

## Bloqueios

Nenhum. D-29..D-33 aceitas em 2026-12-15.

## Lacunas registradas

- **Extrato mensal sem job** (2026-12-15, T-08): a cota é renovada no primeiro uso do mês (AC-65); escola sem uso
  no mês não tem a linha `MONTHLY_RESET` desse mês. O saldo está sempre certo; um histórico mês a mês completo para
  faturamento exigiria um job.

## Fase 1 — Base

- [x] **T-01 · Esqueleto e configuração.** `services/pedagogical-ai` (`api`, `internal/…`, `module.go`) no `archtest`
  (prefixo `ai_` já reservado); variáveis da §4.4 no `config` com validação (chave obrigatória em produção; faixas de
  `AI_EFFORT`, `AI_MAX_TOKENS`, `AI_TIMEOUT`). ~~SDK da Anthropic no `go.mod`~~ (movido para a T-07).
  - **Refs:** AR-11, AR-12, §4.4
  - **Verificação:** `go test ./config/... ./archtest/...`; produção sem chave sai com código 2
  - **Resultado (2026-12-15):** `config.AI` (`APIKey`, `Model`, `Effort`, `MaxTokens`, `Timeout`) com os padrões da
    `main` (`claude-sonnet-5`, `medium`, 8.192, 120 s) e as faixas da §4.4; chave por `ANTHROPIC_API_KEY` ou, como na
    `main`, `CLAUDE_API_KEY`; obrigatória com `ENV=production` (o processo sai com código 2 antes de conectar ao banco;
    caso novo no teste do AC-35 do `cmd/api`). `AI.String()` mascara a chave: a configuração impressa com `%v`/`%+v`
    mostra `APIKey:***` (achado durante a task: o `TestDefaults` imprime a configuração inteira quando falha).
    `services/pedagogical-ai` com `api` (só documentação: nenhum serviço consome o pacote nesta spec) e `module.go`
    (monta no gateway sem rotas; `AIEnabled`); o `archtest` já cobre o serviço (conferido com uma collection `sch_`
    plantada no módulo: a AR-05 acusou). `.env.example` com as variáveis, sem valor de chave. O SDK foi para a T-07:
    o Go tira do `go.mod` dependência que nenhum código importa, e quem importa é o adaptador. Suíte completa,
    `make lint` e IDE verdes. Mutações pegas (5): collection de outro serviço; produção sem chave aceita; chave
    impressa; `CLAUDE_API_KEY` ignorada; esforço sem validação.

- [x] **T-02 · Cota negociada na SPEC-003.** `aiMonthlyCredits` no cadastro da escola, no `SchoolCreated`, na
  assinatura, no PATCH e no `SubscriptionUpdated`; contrato em `specs/contracts/events.md`.
  - **Refs:** FR-62, D-30
  - **Verificação:** testes de contrato dos eventos; integração do cadastro e do PATCH; `make test-e2e`
  - **Resultado (2026-12-15):** `aiMonthlyCredits` (0 a 1.000.000, `billingapi.MaxAIMonthlyCredits`) percorre o mesmo
    caminho das vagas: corpo do `POST /backoffice/schools` (obrigatório, 422 sem ele) → domínio da escola → `SchoolCreated`
    → assinatura (`bill_subscriptions.aiMonthlyCredits`) → `PATCH …/subscription` → `SubscriptionUpdated` e
    `billingapi.Subscription` (listagem do backoffice). Contrato em `specs/contracts/events.md` com o campo nos dois
    eventos; os testes de forma JSON e de documento × código passaram a exigir o campo. Testes novos: limites no
    domínio da escola e do billing, mudança só da cota publica o evento, valor no client; no E2E, cota do cadastro na
    assinatura, PATCH para 720 e 422 com -1. Achado: a chave de log `ai_monthly_credits` tinha a forma de uma
    collection do `pedagogical-ai` e a AR-05 acusou no serviço da escola; virou `monthly_ai_credits`. Assinaturas já
    gravadas sem o campo leem 0 (nenhuma em produção). Suíte completa, `make lint` e IDE verdes. Mutações pegas (7):
    escola sem mandar no evento; billing sem ler do evento; `SubscriptionUpdated` sem o campo (refeita: a 1ª tentativa
    não aplicou a troca); store sem gravar no PATCH; PATCH ignorando o campo; cadastro sem exigir; mudança da cota não
    contando como mudança.

## Fase 2 — Domínio

- [x] **T-03 · Créditos.** Tabela versionada (BR-40); carteira com renovação do mês (America/Sao_Paulo), reserva por
  origem, confirmação, devolução (cota de mês vencido não volta), concessão, nova cota (FR-58); decisão do varredor.
  - **Refs:** BR-40..BR-45, FR-57, FR-58, FR-61, AC-61, AC-65, D-29, D-35, NF-12
  - **Verificação:** `go test -cover ./services/pedagogical-ai/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `services/pedagogical-ai/internal/domain` com 97,9% de cobertura, `-race`; suíte
    completa, `make lint` e IDE verdes. `credits.go`: tabela da `main` (`CLARIFY 1`, `GENERATE_LESSON 6`,
    `GENERATE_ANNUAL 7`, `TRANSFORM 1`, `ADAPT 1`, versão `2026-12-v1`; ação fora da tabela é erro interno) e o mês
    civil em America/Sao_Paulo. `wallet.go`: carteira com `Version` para o CAS do store; `Rollover` renova a cota
    (os extras ficam) e devolve o período novo para o `MONTHLY_RESET`; `Reserve` renova antes, tira da cota e depois
    dos extras, recusa operação repetida (409) e, sem saldo para o custo inteiro, devolve 402 sem mudar nada;
    `Confirm` retira sem devolver; `Release` devolve extras sempre e cota só do mês corrente; `Grant` (1 a 100.000,
    motivo de 3 a 200 caracteres); `SetAllowance` (aumento vale já, redução no mês seguinte); `Stale` para o
    varredor. `ledger.go`: débito com `_id` = `operationID`, concessão, e renovação com `_id` = `reset:<escola>:<mês>`
    (idempotentes). Cota zero é aceita (escola sem IA negociada). Mutações pegas (11): plano custando 5; período em
    UTC; extras antes da cota; reserva parcial sem saldo; reserva sem renovar antes; renovação zerando extras; cota de
    mês vencido voltando; redução valendo já; operação repetida aceita; débito com ID próprio; varredor pegando
    reserva nova.

- [x] **T-04 · Briefing e plano.** Briefing com os limites da FR-63 (aula, anual, livro); plano de aula e anual
  (campos e limites da §5); pós-processamento da BR-50 (tipo, limpeza de BNCC, ajuste de etapas, obrigatórios);
  validação de forma para edição manual (FR-76); permissões da §6.6.
  - **Refs:** FR-63, FR-74..FR-76, BR-49, BR-50, AC-80, D-33, NF-12
  - **Verificação:** `go test -cover ./services/pedagogical-ai/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `internal/domain` com 98,9% de cobertura, `-race`; suíte completa, `make lint` e IDE
    verdes. Lidos direto na `main` (`lessonplan/wizard.go`, `content.go`, `annual.go`, `ai.go`, `app/plans/bncc.go` e
    `service.go`) e portados: `briefing.go` (normalização com os padrões da `main`, validação do assistente, tipo do
    arquivo pelos bytes, briefing gravado sem os bytes); `plan.go` (conteúdo, anual sem datas, limites de forma,
    plano à mão e edição com versão; código BNCC de fora da série e disciplina → `NOT_IN_GRADE_SUBJECT`);
    `postprocess.go` (`PostProcess` na ordem da `main`: tipo, estrutura do anual imposta pelo briefing, limpeza da
    BNCC com descrição oficial, ajuste das etapas, contrato da geração; falha → 502 `BAD_GATEWAY`); `access.go`
    (§6.6). Erros novos em `shared/errs`: `BadGateway` (502) e `Unavailable` (503), com o código no `httpx`.
    **Correção da spec:** a FR-63 tinha limites inventados (tema 500, textos 2.000, 10 habilidades, 20 a 300 min) e
    metodologia e idioma livres; passou a ter os da `main` (300, 20.000, 50, 1 a 1.440) e as listas fixas dela.
    Diferença deliberada da `main`: a limpeza da BNCC usa as candidatas da série e disciplina, não o catálogo
    inteiro (AC-80). Mutações pegas (15): BNCC fora da lista aceita; descrição da IA mantida; etapas sem ajuste; IA
    decidindo a estrutura do ano; etapa vazia aceita; plano sem competência; tema obrigatório no anual; tipo do
    arquivo pelo nome; arquivo de 13 MB; bytes gravados no plano; edição sem versão; código de outra série na
    edição; professor vendo plano alheio; coordenador alterando plano alheio (refeita: a 1ª versão não compilava e
    foi pega pelo motivo errado); período sem nome padrão.

- [x] **T-05 · Ações e guardas.** As 15 ações e as seções (FR-71), restrições do anual (FR-72), adaptações e
  títulos (FR-73), guardas da BR-53, esclarecimento (limpeza das perguntas da FR-66).
  - **Refs:** FR-66, FR-71..FR-73, BR-53, NF-12
  - **Verificação:** `go test -cover ./services/pedagogical-ai/internal/domain/...` ≥ 80%
  - **Resultado (2026-12-15):** `internal/domain/actions.go`, portado de `lessonplan/ai_guard.go`, `clarify.go` e
    `app/plans/ai.go` e `adaptations.go` da `main`; domínio com 97,6% de cobertura, `-race`; suíte completa, `make lint`
    e IDE verdes. As 15 ações (sem os encaminhamentos para slides e avaliações), seções, seção-alvo de cada ação,
    anual só com reescrita e seção `all`; `CheckAdaptable` (só plano de aula original); `CheckRevision` com as guardas
    na ordem da `main` (limpar enchimento, recusar seção alvo ou mais da metade apagadas, devolver seção esquecida,
    mesclar só a seção pedida, manter observações e tarefa de casa do professor, limpar a BNCC e recusar quem perde
    todas as habilidades, conferir que encurtar/ampliar mudou a carga e escrever o resumo pelo servidor, ajustar as
    etapas, validar); no anual, a estrutura do ano continua a do professor; `CleanQuestions` e anual sem
    esclarecimento. **Correções da spec:** rótulo "baixa alfabetização" (a spec dizia "baixo letramento"); adaptação
    só de plano original; anual não passa pelo esclarecimento e não é cobrado. **Não portado:** a conferência de
    enchimento depois da limpeza (`checkPlaceholders` da `main`), que nunca achava nada porque o `CleanFiller` roda
    antes. Achados nos testes: duas expectativas minhas erradas (etapa só com enchimento é recusada, como na `main`) e
    um teste fraco (comparava com uma cópia nova do plano, e não pegaria pedido que compartilha o conteúdo; corrigido).
    Mutações pegas (15): inserção no anual; anual respeitando seção; adaptação de adaptação; seção esquecida sem
    voltar; IA mexendo fora da seção; observações da IA aceitas; alvo apagado aceito (refeita: a 1ª não compilava);
    metade apagada aceita; plano perdendo a BNCC; encurtar sem encurtar; IA mudando a divisão do ano; 4 perguntas;
    opção repetida; frase "sem tarefa" mantida; pedido compartilhando o conteúdo (pega depois do teste corrigido).

## Fase 3 — Prompts, gerador e persistência

- [x] **T-06 · Prompts.** Os 5 prompts da `main` portados (`plano-gerar`, `plano-anual`, `perguntas-plano`,
  `plano-revisar`, `plano-anual-revisar`) e a regra de isolamento, embutidos, com modelo, esforço e tokens por ação
  (§4.5); montagem do pedido com as tags de dados (BR-48), habilidades candidatas (15 do tema + 150 da série e
  disciplina) e arquivos como blocos.
  - **Refs:** BR-48, §4.5, FR-68, AC-69, AC-79
  - **Verificação:** testes do prompt montado (isolamento, respostas do esclarecimento dentro da tag, candidatas)
  - **Resultado (2026-12-15):** `internal/prompts` com 97,5% de cobertura, `-race`; suíte completa, `make lint` e IDE
    verdes. Os 6 arquivos da `main` (`plano-gerar`, `plano-anual`, `perguntas-plano`, `plano-revisar`,
    `plano-anual-revisar`, `isolamento`) copiados **sem mudança** (conferido byte a byte com `git show main:`), embutidos,
    com o cabeçalho lido sem YAML (chave desconhecida ou valor inválido derrubam o processo ao iniciar, como na `main`)
    e a regra de isolamento no fim de todo prompt de sistema. Montagem portada de `prompts.go`, `plan_bncc.go` e
    `annual.go` da `main`: briefing dentro de `<briefing_do_professor>` (tag injetada pelo professor é removida),
    resumo do livro em `<resumo_do_livro>`, lista `<habilidades_bncc_do_recorte>` logo depois do briefing (até 15
    ligadas ao tema com texto oficial e o resto até 150 encurtado; ramo da Educação Infantil com o grupo etário),
    arquivos por último como bloco de documento ou imagem (cópia dos bytes); esclarecimento com o texto do briefing;
    revisão da aula com o plano em texto, o lembrete de completude e a orientação do professor em
    `<orientacao_do_professor>`; revisão do anual com o plano em JSON. Textos das 15 ações e das seções da `main`.
    Mensagens neutras (`Block`), sem depender do SDK. **Diferenças da `main`:** as respostas do esclarecimento entram
    como item próprio do briefing (a `main` colava em "objetos de conhecimento"); as habilidades ligadas ao tema são
    escolhidas por palavras do tema sem acento, porque o catálogo novo não tem a busca da `main`. **Regra da `main`
    que faltou na T-05 e entrou aqui:** `KeepAnnualStructure` (na revisão do anual, período a mais sai, esquecido
    volta, nomes do original). Mutações pegas (10): sistema sem isolamento; tag injetada sobrevivendo; cabeçalho com
    chave nova; respostas fora do briefing; recorte depois dos arquivos; tema com acento sem casar; recorte sem
    limite; orientação fora da tag; aba sem restrição; arquivo compartilhado (refeita: a 1ª não compilava).

- [x] **T-07 · Gerador (adaptador da Anthropic).** Porta `Generator` e adaptador em `internal/llm`: streaming com
  aviso de progresso por campo, saída estruturada estrita por ação, prazo, `refusal` e `max_tokens` como falha,
  tokens e custo pela tabela de preços (`priced`, `partial`), registro em `ai_calls` mesmo na falha.
  - **Refs:** AR-11, AR-12, BR-47, BR-49, BR-51, D-32, D-34 (o SDK `anthropic-sdk-go/v2` entra no `go.mod` aqui)
  - **Verificação:** `go test ./services/pedagogical-ai/internal/llm/...` contra `httptest` que imita a API de
    Mensagens (SSE): sucesso, 5xx, prazo, recusa, `max_tokens`, JSON inválido, corte no meio
  - **Resultado (2026-12-15):** `internal/llm` com 94,6% de cobertura, `-race`, contra um `httptest` que imita a API
    de Mensagens com SSE (nenhuma chamada real); suíte completa, `make lint` e IDE verdes. SDK
    `github.com/anthropics/anthropic-sdk-go/v2` v2.22.0 no `go.mod` (a `main` usava a v1.61; as chamadas foram
    conferidas contra o compilador). Porta `Generator` (`Generate`, `Clarify`, `Transform`), sempre devolvendo o `Call`
    (modelo, tokens de entrada, saída e cache, custo em micro-dólar, `priced`, `partial`, duração, tipo de erro) também
    na falha. Adaptador `Claude`: streaming com `Message.Accumulate`, ferramenta estrita com os esquemas e nomes da
    `main` (`emitir_plano_de_aula`, `emitir_plano_anual`, `emitir_perguntas`; `snake_case`, porque os prompts citam
    esses campos), escolha forçada da ferramenta e `auto` para os modelos que recusam a forçada (Opus 5.5, Sonnet 5.5,
    Fable/Mythos 5.1 e 5.2, como o recuo da `main`), esforço em `output_config`, prazo por chamada, PDF como bloco de
    documento e imagem como bloco de imagem. Erros: rede, prazo e resposta de erro da API → `Unavailable` (503);
    recusa, `max_tokens`, resposta sem a ferramenta e JSON fora do esquema → `BadGateway` (502). Corte no meio do stream
    estima a saída a 3 bytes por token e marca `partial`. Tabela de preços (BR-47) com leitura de cache a 0,1× e escrita
    a 1,25× da entrada, e o preço maior do Haiku 5.5 acima de 100 mil tokens. Progresso: um leitor do JSON parcial
    devolve as chaves do topo na ordem em que o modelo as escreve. **Não verificado com a API real:** se o
    `claude-sonnet-5` e o `claude-haiku-5-5` aceitam a escolha forçada junto com o raciocínio adaptativo padrão (a
    `main` usava assim em produção; a rodada real da T-13 confirma). Mutações pegas (15): ferramenta não estrita;
    sempre `auto`; sem esforço; recusa aceita; corte sem estimativa; custo sem cache; falha sem custo; prazo ignorado;
    progresso não chamado (refeita: a 1ª não compilava); sem os padrões da configuração; PDF como imagem; Haiku longo
    sem o preço maior; escape quebrando o leitor do progresso (sobreviveu na 1ª rodada: o teste usava uma aspa
    escapada que não mudava o resultado; caso novo com aspa escapada seguida de dois-pontos); resumo perdido na
    revisão. Uma mutação equivalente (conferência de profundidade redundante no leitor) mostrou código inútil, que saiu.

- [x] **T-08 · Stores.** `ai_wallets` (CAS por `version`, reservas embutidas), `ai_usage_ledger` (só inserção,
  `_id` idempotente), `ai_calls`, `ai_lesson_plans` (cursor; idempotência e adaptação únicas parciais; versão), índices
  da §5.
  - **Refs:** §5, BR-41, BR-45, FR-70, FR-73, FR-75
  - **Verificação:** integração; 20 reservas simultâneas com saldo para 5 → 5 vencem, saldo nunca negativo
  - **Resultado (2026-12-15):** `internal/store` com 88,8% de cobertura, integração com `-race`; suíte completa,
    `make lint` e IDE verdes. Carteira: criação idempotente pelo índice único (2ª entrega → `created false`),
    `SaveWallet` por compare-and-set na `version` (versão velha → `Conflict` `MsgStale`, `IsStale` para o laço do caso
    de uso), reservas embutidas, `WalletsWithReservationsBefore` pelo índice parcial para o varredor. **Verificação da
    task:** 20 reservas simultâneas, cada uma no laço ler → reservar no domínio → gravar pela versão, com saldo para 5:
    5 vencem, 15 recebem 402, saldo final 0, nunca negativo. Ledger só de inserção com `_id` idempotente (débito e
    renovação repetidos → `inserted false`), `LedgerExists` para o varredor, extrato do mais novo para o mais velho.
    `ai_calls` com soma do custo do período e contagem das chamadas sem preço (FR-60). Planos: ida e volta completa
    (aula, anual, briefing sem os bytes do arquivo), códigos BNCC do plano gravados em `bnccSkillCodes`, versão
    concorrente, exclusão, chave de idempotência única por autor e adaptação única pelos índices parciais, listagem
    sem conteúdo com cursor (`createdAt` + `_id`) e filtros. Mutações pegas (12): CAS sem versão; versão sem subir;
    carteira duplicada virando erro; débito repetido virando erro; plano sem versão concorrente; plano de outra
    escola; listagem com conteúdo; cursor sem desempate (sobreviveu na 1ª rodada: os planos do teste tinham horários
    diferentes; caso novo com 5 planos no mesmo instante); varredor sem filtro de data; custo sem contar os sem preço;
    chave de idempotência sem índice único. Uma mutação equivalente ("bytes gravados") mostrou que a garantia é o
    próprio tipo do documento (só nome e tipo do arquivo); a chamada redundante saiu.

## Fase 4 — Casos de uso

- [x] **T-09 · Carteira.** Assinantes de `SchoolCreated` e `SubscriptionUpdated`; consultas (FR-59, FR-60);
  concessão (FR-61); varredor no boot e a cada 5 min; limites de uso (BR-46).
  - **Refs:** FR-57..FR-61, BR-44, BR-46, AC-58, AC-63, AC-65, AC-77, AC-78
  - **Verificação:** integração cobrindo os AC citados
  - **Resultado (2026-12-15):** `internal/app` com 91,4% de cobertura (o que falta é erro de banco e log), `-race`;
    suíte completa (40 pacotes), `make lint` e IDE verdes. `updateWallet` é o laço do compare-and-set (até 20
    tentativas, depois `Internal`) e grava o `MONTHLY_RESET` quando a escrita renovou o mês. AC-58: 2ª entrega de
    `SchoolCreated` não muda a carteira. AC-77: aumento soma já, redução só no mês seguinte, escola antiga sem carteira
    ganha uma; também pelo bus de verdade. AC-65: admin e coordenador veem tudo com 50 movimentos, professor só
    `{period, available}`, papel sem escola ou da plataforma → 403; a virada do mês aparece na leitura sem ser gravada.
    AC-78 e FR-60: extra soma ao disponível, `GRANT` com autor e motivo normalizado, escola sem carteira → 404,
    backoffice com 100 movimentos e custo do mês civil de Brasília (limites de 00:00 testados dos dois lados). AC-63:
    reserva esquecida com débito é retirada, sem débito volta; no limite exato ainda não é esquecida; erro ao ler o
    ledger não mexe na reserva. Prazo de esquecimento = 2 × (3 tentativas × `AI_TIMEOUT`). BR-46: 60/min por usuário e
    1.000/h por escola com `Retry-After` do fim da janela; recusa não conta. Mutações pegas (18), entre elas: laço sem
    retentativa, renovação sem ledger, assinatura sem criar carteira, professor vendo tudo, varredor com o ramo trocado,
    mês em UTC, motivo sem normalizar, limite dos 50 e dos 100 (sobreviveram na 1ª rodada: faltava teste com mais de
    100 movimentos), número de tentativas do CAS, recusa contando para o usuário.

- [x] **T-10 · Esclarecer e gerar.** Busca de habilidades (FR-67), esclarecimento (FR-66), geração de aula e anual
  com livro e referência (FR-68), progresso (FR-69), idempotência (FR-70), com gerador falso.
  - **Refs:** FR-63..FR-70, BR-42, BR-43, BR-50, NF-13, AC-59..AC-62, AC-64, AC-66..AC-72, AC-80, D-31 (`CanConsumeAi` da SPEC-003 sem mudança)
  - **Verificação:** integração cobrindo os AC citados; contagem de chamadas da NF-13
  - **Resultado (2026-12-15):** `internal/app` com 92,3% de cobertura, `-race`; suíte completa (40 pacotes),
    `make lint` e IDE verdes. Ordem de uma ação: briefing (FR-63, FR-64) → `Idempotency-Key` → papel → limite de uso
    → acesso (`SchoolClient`) → repetição pela chave → assinatura (D-31) → catálogo e habilidades pedidas → IA ligada →
    reserva → modelo (prazo 3 × `AI_TIMEOUT`) → `ai_calls` sempre, sem cancelamento → pós-processamento → plano →
    débito → retirada da reserva. AC-59 com 594 restantes, débito com `operationId`, versão da tabela e plano;
    `ai_calls` com tokens e custo; prompt com a habilidade pedida e a descrição oficial, as respostas do
    esclarecimento e a lista do recorte. **NF-13:** a geração faz sempre 1 acesso, 1 billing, 3 catálogo, 1 modelo, 2
    leituras e 2 gravações da carteira, 1 `ai_calls`, 1 plano e 1 ledger (teste compara o mapa inteiro). AC-60 sem
    reservar e sem modelo; AC-61 com 3 da cota e 3 dos extras; AC-62 e AC-80 (5xx, recusa, fora do schema, só códigos
    inventados, tipo trocado) devolvem a reserva, sem débito nem plano, `ai_calls` com `ok: false`; cliente que
    desconecta no meio também devolve. AC-64: com saldo para uma, uma 201 e uma 402, saldo 2. AC-66: 409 durante,
    a repetição devolve o mesmo plano sem ir ao billing, à carteira ou ao modelo; outra chave e a mesma chave de outro
    usuário passam; corrida em que outra execução grava antes devolve o plano dela sem cobrar. AC-67, AC-68, habilidade
    fora da série (422 com `preferredSkills.<código>`), sem escola ativa, admin da plataforma, IA desligada (503) e
    escola sem carteira (402) recusam antes de reservar. AC-69: esclarecer cobra 1, limpa as perguntas (3, opções sem
    repetição) e o anual devolve lista vazia sem IA e sem cobrar. AC-71 com 4 bimestres e custo 7. AC-72: PDF de 1 MB
    vai como documento e os bytes não são gravados; `.exe` renomeado e PDF de 13 MB → 422. FR-67: busca sem acento
    nos dois sentidos, por código, por lista e com limite. Ledger fora do ar depois do plano gravado: a reserva volta e
    a escola não paga. O progresso (FR-69) chega na ordem do modelo; o SSE é da T-12. `prompts.fold` virou `Fold`
    (a busca usa a mesma normalização do recorte). Mutações pegas (33); sobreviventes da 1ª rodada que viraram
    teste: chave sem o usuário no prefixo, repetição sem a conferência inicial (a corrida a salvava, mas com chamada
    ao modelo), habilidades pedidas fora do prompt na geração e no esclarecimento, `ai_calls` do esclarecimento.
    Mutante equivalente: tirar `Briefing.Stored()` não muda nada porque o documento do store só guarda nome e tipo do
    arquivo (T-08); a chamada fica como primeira barreira. **Correções da spec:** BR-43 agora grava resultado →
    débito → retirada (a spec dizia débito antes do resultado; queda no meio cobraria por um plano que não existe);
    FR-70 vale para gerar e adaptar, e a chave fica ligada ao plano enquanto ele existir (o índice único não tem
    validade; repetir depois de 24 h devolve o mesmo plano em vez de gerar de novo).

- [x] **T-11 · Ações, adaptações e plano gravado.** FR-71..FR-76 com gerador falso: tentativas e um débito só,
  versão concorrente, adaptação única, plano à mão, listagem, leitura, edição, exclusão.
  - **Refs:** FR-71..FR-76, BR-52, BR-53, AC-73..AC-76
  - **Verificação:** integração cobrindo os AC citados
  - **Resultado (2026-12-15):** `internal/app` com 92,6% de cobertura, `-race`; suíte completa (40 pacotes),
    `make lint` e IDE verdes. Ação sobre o plano: plano visível (senão 404) → autor (403 `MsgOnlyAuthor`) →
    `expectedVersion` (409 antes de cobrar e de chamar a IA) → ação e seção (422) → limite de uso → acesso atual à
    disciplina → assinatura → catálogo → IA ligada → reserva → até 3 tentativas enquanto a saída for recusada (502),
    sem repetir quando a IA está fora (503) → plano com `version + 1` gravado pela versão → débito → retirada. AC-73:
    `simplify` em `stages` troca só as etapas (objetivos e observações que a IA mexeu voltam), `version` 2, custo 1;
    versão velha → 409 sem cobrar. AC-74: 3 recusas → 502, 3 chamadas em `ai_calls`, reserva devolvida, sem débito;
    recusa na 1ª e aceite na 2ª → um débito só. Edição em outra aba durante a ação → 409 e a reserva volta. FR-72:
    anual recusa inserção (422) e usa o prompt `plano-anual-revisar`. AC-75: TEA cria plano novo "… (TEA)" com
    `sourcePlanId`, custo `ADAPT`; a 2ª vez devolve o mesmo sem ir ao billing nem à IA; a mesma adaptação em
    andamento → 409 (outra adaptação passa); adaptação de adaptação, de anual ou com ação que não é adaptação → 422;
    corrida em que outra execução grava antes devolve a dela sem cobrar. FR-74: plano à mão com os padrões (título,
    50 min, anual sem duração), sem billing mesmo com a assinatura bloqueada, código BNCC de fora → 422. AC-76:
    professor lista só os próprios, coordenador todos, com o nome do autor numa ida só ao identity (página vazia não
    vai); outro professor por ID → 404. FR-76: edição do autor com versão, código de fora → 422, coordenador → 403;
    exclusão pelo autor ou pelo admin, o débito fica. NF-13 da ação também comparada pelo mapa inteiro. Mutações pegas
    (32); sobreviventes da 1ª rodada que viraram teste: transformação sem a regra do autor (o 403 vinha do acesso à
    disciplina, motivo errado), limite de uso e IA desligada nas ações, prefixo da adaptação em andamento, erro do
    `UpdatePlan` na edição, lista de adaptações sem o filtro do plano de origem. Também corrigido o gerador falso, que
    escolhia a resposta pelo total de mensagens (a geração de preparo contava) e travava o teste de concorrência.

## Fase 5 — HTTP, composição e mock

- [x] **T-12 · HTTP.** Rotas de `/api/v1/ai/*` (escola ativa pelo gateway), multipart, SSE e as do backoffice da
  carteira; mapeamento dos erros (402, 409, 429, 502, 503).
  - **Refs:** FR-59..FR-76, D-36
  - **Verificação:** integração com serviço falso para os mapeamentos; SSE lido por um cliente de teste
  - **Resultado (2026-12-15):** `internal/httpapi` com 98,3% de cobertura, `-race`; suíte completa (41 pacotes),
    `make lint` e IDE verdes. 14 rotas (D-36): carteira, backoffice da carteira e concessão, busca BNCC, esclarecer,
    gerar, plano à mão, listar, abrir, editar, apagar, ação de IA, adaptar e listar adaptações. As rotas ainda não
    estão montadas no módulo: isso é da T-13 (composição). Testes pelo gateway de verdade com o autenticador de dev e
    serviço falso. Mapeamento: 402 (saldo e assinatura), 409, 429 com `Retry-After` arredondado para cima, 502 e 503
    com a mensagem da spec, 403, 404, 422 com `details`. Multipart (FR-64): `payload` com as mesmas regras do JSON
    (campo desconhecido 422, quebrado 400), `bookFile`/`referenceFile` lidos até 1 byte além de 12 MB (o domínio
    recusa), parte desconhecida, repetida ou sem payload → 422, teto do corpo → 400. SSE (FR-69) lido por cliente
    HTTP real: o 1º `progress` chega antes de a geração terminar (sem flush o teste falha), depois `plan`; falha no
    meio vira `error {error, status}`; erro antes do 1º progresso sai como JSON comum com o status certo; cabeçalhos
    `no-cache` e `X-Accel-Buffering: no`. Ida e volta domínio → JSON → domínio de plano anual completo, conteúdo e
    briefing (sem os bytes do arquivo na resposta). **Achado:** o servidor tem `WriteTimeout` de 60 s
    (`cmd/api/main.go:181`) e uma ação pode levar 3 × `AI_TIMEOUT`; as rotas de IA estendem o próprio prazo de escrita
    (prazo da ação + 30 s) e de leitura (2 min para o upload) por `http.ResponseController`, provado contra um
    servidor com `WriteTimeout` de 300 ms. **Mudança em `shared/httpx`:** 502 e 503 passam a levar a mensagem escrita
    pelo serviço ("Seus créditos não foram debitados.", BR-49 e BR-51); o 500 continua genérico (a BR-03 da SPEC-001
    trata só dele) e nenhum 5xx leva causa nem `details`, com teste próprio. Mutações pegas (28), entre elas prazo
    sem estender, professor vendo a carteira toda, custo em US$ com escala errada, status 201/200/204, chave sem
    aparar, stream detectado só por `?stream=1`, flush, cabeçalhos do SSE, limite do arquivo, teto do corpo, status
    do evento de erro, versão obrigatória, listagem com conteúdo. Mutante equivalente: o `WriteHeader(200)` explícito
    do SSE (o Go manda 200 na primeira escrita), que saiu. O teste do SSE foi reescrito para falhar em vez de travar
    quando o flush falta.

- [x] **T-13 · Composição e mock.** `pedagogical-ai` no `cmd/api/compose` (assinantes, varredor junto com o
  despachante; gerador real só com chave; `compose.New` aceita um gerador injetado, usado pelos testes de ponta a
  ponta); `cmd/mock-anthropic` que imita a API de Mensagens com streaming para as 5 ações; `make run-mock-ai`.
  - **Refs:** AR-12, NF-11
  - **Verificação:** integração; manual com `make run-jwt` + mock: escola, convites, esclarecer, gerar com
    progresso, ação de IA, adaptação, plano anual, ver débitos e saldo, esgotar (402), conceder extras e gerar de
    novo; o log do mock prova que nenhuma chamada saiu para a Anthropic
  - **Resultado (2026-12-15):** suíte completa (42 pacotes), `make lint` e IDE verdes. `compose.New` recebe o
    `config.AI` e monta o `pedagogical-ai` com os clients dos quatro serviços; assinantes ligados ao bus (teste da
    composição publica `SchoolCreated` e `SubscriptionUpdated` e acha a carteira com a cota nova); índices `ai_*` na
    montagem; 14 rotas; varredor sobe no boot junto com o despachante e para no shutdown; o boot diz como a IA ficou
    (sem chave, bloqueada, mock ou API real) sem mostrar a chave. **Guarda da NF-11 (`AI_ALLOW_REAL_CALLS`):** fora de
    produção, com chave e apontando para a API real (URL vazia ou `api.anthropic.com`), a IA fica desligada (503) a
    menos que `AI_ALLOW_REAL_CALLS=true`; o módulo nem cria o gerador nesse caso. Produção recusa `ANTHROPIC_BASE_URL`
    fora da Anthropic. `config` com 99,1%. `cmd/mock-anthropic` (pacote `anthropicmock`, 97,8%): imita POST
    `/v1/messages` com streaming e sem streaming para as 3 ferramentas, JSON na ordem do schema e um delta por
    parâmetro de primeiro nível, como a API real sem `eager_input_streaming` (um mock que fatiasse em bytes provaria um
    progresso mais fino que o real; a mesma diferença já enganou um QA da `main`), códigos BNCC tirados do próprio pedido, encurtar/ampliar mudando a carga, marcadores de falha para
    o QA (`[mock:503]`, `[mock:recusa]`, `[mock:max_tokens]`, `[mock:invalido]`, `[mock:lento]`), `GET /mock/calls`,
    nunca registra cabeçalhos. `make run-mock-ai` e `make run-jwt-mock` (fixa `ANTHROPIC_API_KEY=mock-local`: a chave
    real do `.env` não chega nem ao mock). **Verificação manual** com a API em `run-jwt` + mock, num banco local
    separado (`didax_qa_t13`) e um platform admin de QA com senha descartável: 24/24 — escola com cota 20, convites,
    carteira do professor `{period, available}`, busca BNCC sem acento, esclarecer (1), gerar com 13 eventos de
    progresso (6), plano só com habilidades da série, `simplify` (1), versão velha 409, adaptação TEA 201 e 200 na 2ª,
    anual em 4 bimestres (7), extrato do coordenador com os 5 débitos e saldo 4, esgotar → 402, 10 extras → 14, gerar
    de novo → 8, mesma `Idempotency-Key` → 200 sem cobrar, `[mock:503]` → 503 e `[mock:invalido]`/`[mock:recusa]` →
    502 com a mensagem da spec e saldo intacto, backoffice com custo do mês em US$; as 11 chamadas foram ao mock (o
    529 do `[mock:503]` conta 3 pelas tentativas do SDK) e o log do mock não tem chave. Mutações pegas (22);
    sobreviventes da 1ª rodada que viraram teste, as duas no coração da NF-11: módulo criando o gerador só pela chave
    (ignorando o bloqueio) e adaptador ignorando `Config.BaseURL` (o teste aponta `ANTHROPIC_BASE_URL` do processo
    para uma porta morta, então o mutante falha sem nunca chegar à API real). **Correção da task:** o gerador não pode
    ser injetado de fora (`internal/` do serviço não é importável por `cmd/`, AR-06); a montagem recebe a URL do mock,
    e a T-14 passa pelo adaptador real contra o `anthropicmock`, cobrindo também o adaptador.

## Fase 6 — Fechamento

- [x] **T-14 · E2E.** `cmd/api/e2e/ai_test.go` com a montagem real e o `anthropicmock` pela URL (correção da T-13): backoffice cria
  escola com cota → carteira → professor esclarece e gera → saldo e ledger → ação de IA e adaptação → coordenador vê,
  professor de outra disciplina não → assinatura suspensa bloqueia → extras liberam.
  - **Refs:** DO-06
  - **Verificação:** `make test-e2e`
  - **Resultado (2026-12-15):** `make test-e2e`, suíte completa (42 pacotes), `make lint` e IDE verdes. O harness
    ganhou `newE2EWithAI`; a IA passa pelo adaptador real da Anthropic contra o `anthropicmock` num `httptest`.
    `TestIntegrationAICycle`: backoffice cria a escola com cota 20 → carteira do professor `{period, available: 20}`
    → busca BNCC sem acento → esclarecer (1) → gerar por SSE com 13 eventos na ordem do schema (6), só habilidades do
    6º ano, respostas no `wizardInput` → `simplify` (versão 2) e versão velha 409 → adaptação TEA 201 e 200 sem
    cobrar → anual em 4 bimestres (7) → extrato com os 5 débitos e saldo 4 → coordenador lista os 3 planos com o nome
    do autor; a professora de Português não vê nem abre os de Matemática e não gera para Matemática (403) → sem saldo
    402 → 10 extras → assinatura `SUSPENDED` e `PAST_DUE` bloqueiam com saldo (402, D-31) → reativada,
    `Idempotency-Key` repetida devolve o mesmo plano com um débito → `[mock:503]` 503 e `[mock:invalido]`,
    `[mock:recusa]`, `[mock:max_tokens]` 502 com "Seus créditos não foram debitados." e saldo intacto → backoffice
    com o extrato e o custo do mês → `ai_calls` com 3 falhas e 7 sucessos (`ok` é a chamada ao modelo: no
    `[mock:invalido]` a chamada deu certo e quem recusou foram as guardas) → cada ferramenta no modelo da D-32
    (esclarecer e ações em `claude-haiku-5-5`, geração em `claude-sonnet-5`). `TestIntegrationAIBookUpload`: PDF do
    livro por multipart (201, bytes não gravados), código do 9º ano citado no tema sai do plano e volta em
    `bnccRemoved` (AC-80), `.exe` renomeado e PDF de 13 MB → 422, só o 1º cobrou. Mutações de ligação pegas pelos
    testes de ponta a ponta (6): assinante da carteira fora da composição, billing liberando sem assinatura, modelo
    padrão no lugar do modelo da ação, progresso sem ligação ao SSE, URL do mock ignorada, limpeza da BNCC com a lista
    errada (sobreviveu na 1ª rodada: o mock só cita códigos do pedido; virou o caso do 9º ano no tema). Mutante
    equivalente conhecido: `Briefing.Stored()` (T-10).

- [x] **T-15 · Rastreabilidade.** `traceability.md` com todo ID da spec; correções de spec ao fim deste arquivo.
  - **Refs:** todos
  - **Verificação:** `make check-traceability`
  - **Resultado (2026-12-15):** `make check-traceability` OK nas 4 specs; SPEC-004 com os 70 IDs da spec (mais DO-01 e
    DO-06 do PRD) e 130 testes citados, todos existentes e no pacote certo. Falsificação do verificador: um teste
    inventado e uma linha apagada (AC-63) fazem a verificação falhar com os dois apontados. **A AR-11 não tinha
    teste:** ganhou a regra no `archtest` (só `ai/internal/llm` importa o SDK da Anthropic, qualquer versão), com 7
    casos sintéticos e a base real limpa; 3 mutações da regra pegas. Domínio com 97,7% de cobertura (NF-12).

## Correções de spec feitas durante a implementação

| Onde | Antes | Depois | Por quê |
|---|---|---|---|
| FR-63 | Limites inventados (tema 500, textos 2.000, 10 habilidades, aula de 20 a 300 min) | Limites da `main`: tema 300, textos 20.000, até 50 habilidades de até 40 caracteres, aula de 1 a 1.440 min (padrão 50), 10 metodologias, 3 idiomas | O briefing tem de aceitar o que o sistema antigo aceitava (T-05) |
| FR-73 | Rótulo "baixo letramento"; adaptação de qualquer plano | "baixa alfabetização"; só plano de aula **original** é adaptado | Rótulos e regra da `main` (T-05) |
| FR-66 | Esclarecer também no anual | Anual devolve lista vazia, sem IA e sem cobrar | Comportamento da `main` (T-05) |
| §4.5 (`perguntas-plano.md`) | Prompt de esclarecimento copiado da `main` | Prompt reescrito pelo Ton; a seção 6 pede a ferramenta `emitir_perguntas` | Decisão do Ton (commit `c3c203d`) |
| BR-43 | Débito no ledger antes de gravar o resultado | Resultado → débito → retirada da reserva | Queda entre o débito e o resultado cobraria por um plano que não existe; na ordem nova, a queda faz o varredor devolver a reserva (T-10) |
| FR-70 | Repetição por 24 h, em toda ação cobrada | Chave ligada ao plano enquanto ele existir; vale para gerar e adaptar (esclarecer não grava resultado; transformar já é protegido pela `expectedVersion`) | O índice único não tem validade: repetir depois de 24 h daria conflito de chave em vez de gerar de novo (T-10) |
| AC-62 | `ai_calls` com `ok: false` para "saída fora do schema" | `ok` é a chamada ao modelo: JSON inválido, recusa, `max_tokens`, rede → `ok: false`; saída válida recusada pelas guardas do domínio → `ok: true`, 502 e sem débito | A chamada foi paga e entregou o que o schema pede; quem recusou foi o servidor (T-10, provado na T-14) |
| BR-49, BR-51 (SPEC-001 BR-03) | Todo 5xx com mensagem genérica | 502 e 503 com a mensagem do serviço ("Seus créditos não foram debitados."), sem causa nem `details`; o 500 continua genérico | A BR-03 trata do 500; a spec exige a mensagem no 502/503 (T-12, `shared/httpx`) |
| BR-51 | Prazo só no contexto da ação | Rotas de IA estendem o prazo de escrita do servidor (prazo da ação + 30 s) e o de leitura do upload (2 min) | O servidor corta a escrita em 60 s e uma ação leva até 3 × `AI_TIMEOUT` (T-12) |
| T-13 / T-14 | `compose.New` com gerador falso injetado | A montagem recebe a URL do mock (`anthropicmock`); a T-14 passa pelo adaptador real contra o mock | O `internal/` do serviço não é importável por `cmd/` (AR-06); o caminho novo cobre também o adaptador |
| NF-11 | Só o mock local | Guarda `AI_ALLOW_REAL_CALLS`: fora de produção, com chave e apontando para a API real, a IA fica desligada (503) e o módulo nem cria o gerador; produção recusa `ANTHROPIC_BASE_URL` fora da Anthropic | `backend/.env` tem chave real: subir a API sem as variáveis do mock gastaria crédito (T-13) |
| FR-69 (mock) | JSON da ferramenta em pedaços de 64 bytes | Um delta por parâmetro de primeiro nível | É como a API real entrega sem `eager_input_streaming`; um mock mais fino que o real já enganou um QA da `main` (T-13) |
| AR-11 | Regra só no texto | Regra no `archtest` | Sem teste, a fronteira dependia de revisão (T-15) |
| BR-50 | Limpeza da BNCC contra o catálogo inteiro (`main`) | Contra as habilidades da série e disciplina da turma | Mais estrita que a `main`; sem objeção do Ton (T-06) |

## Pendências para depois da SPEC-004

- ~~**Numeração:** a SPEC-001 reserva a SPEC-006 para o e2e e a SPEC-004 (D-33) a dá ao bloco B.~~ Resolvida em
  2026-12-15: SPEC-005 frontend e backoffice, SPEC-006 e2e de navegador, SPEC-007 ciclo de vida do plano (bloco B).
- **Chamada real autorizada:** o progresso por campo e as guardas foram provados contra o mock; o tempo real do
  stream (inclusive o pensamento antes da ferramenta) só se confirma com uma rodada curta na API real, que depende
  da autorização do Ton (NF-11).
- **Extrato mensal sem job** (lacuna da T-08, acima).

