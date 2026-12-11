# Letramento: decisões de produto e arquitetura

Decisões tomadas sobre o [PRD do Letramento](prd.md). Cada uma vale até ser revogada aqui, com data.

## D-01 · Ordem das fases segue o PRD (10/12/2026)

As fases seguem o §19 do PRD sem reordenar: 1) Fundação e Produção Textual, 2) Redação ENEM,
3) Fluência Leitora, 4) Inteligência Pedagógica. A fluência atual não é reescrita antes da Fase 3.

## D-02 · Rotas e coleções seguem o PRD (10/12/2026)

Endpoints do §15 com o prefixo que o código já usa: `/v1/literacy/...`, sem `/api`. O próprio §15 manda
"respeitar os padrões existentes no DIDAX", e todas as rotas atuais começam em `/v1/` (ajuste de 10/12/2026,
ver spec LF-02). Coleções do §14. As rotas atuais `/v1/fluency-*`
são substituídas na Fase 3. O pacote `internal/app/letramento/` (licença por professor) é mantido.
**Em aberto:** a migração do id interno do módulo `fluencia` (spec 022, MD-03) e o tratamento dos
dados de fluência já gravados.

## D-03 · Fluência: a IA avalia, o sistema conta (10/12/2026)

Para escola e aluno, a experiência é "grava e a IA avalia e classifica no nível". Por dentro:

| Etapa | Responsável |
|---|---|
| Transcrição palavra a palavra, com tempo de cada palavra | Provedor de fala (`SpeechRecognitionProvider`) |
| Alinhamento com o texto de referência: acertos, omissões, substituições, adições | Backend, determinístico |
| Palavras corretas por minuto (fórmula do §5.4) | Backend, determinístico |
| Expressividade (ritmo, pausas, entonação), como estimativa | IA, ouvindo o áudio |
| Classificação no nível da escala, com justificativa e evidências | IA, recebendo as contagens já calculadas |
| Feedback e correção das questões de compreensão | IA |

**Por quê:** o §5.4 fixa a fórmula, o §5.5 exige comparar com a referência e proíbe decidir o nível
só pela velocidade, e a RN-008 exige rastreabilidade. Se a IA desse a nota direto do áudio, não
haveria evidência por palavra e a nota não seria reproduzível.

**Alternativa descartada:** a IA ouve o áudio e devolve a nota final.

**Ainda não decidido:** o fornecedor de fala. Vai ser escolhido num teste com 20 a 30 gravações
reais de crianças (com autorização), comparando cada candidato com a contagem feita por uma pessoa.
Candidatos: Azure Speech com avaliação de pronúncia, e transcrição genérica com alinhamento próprio.
Risco a medir: o modelo "corrigir" o erro de leitura da criança.

## D-04 · Fluência usa a escala nacional das redes públicas (10/12/2026)

A classificação de fluência usa a escala das avaliações de fluência das redes públicas:
Pré-leitor 1, Pré-leitor 2, Pré-leitor 3, Pré-leitor 4, Leitor iniciante e Leitor fluente.

**Por quê:** é a escala que as secretarias já leem. Isso pesa na venda para prefeituras.

**Origem da escala (levantamento de 10/12/2026, [pesquisa-escala-fluencia.md](pesquisa-escala-fluencia.md)):**
não é do MEC nem do Inep. São os "perfis de leitor" da Avaliação de Fluência em Leitura do **CAEd/UFJF**,
aplicada na PARC e por redes como SP, PR, ES e Curitiba. A interface e o material comercial nunca dizem
"escala do MEC"; dizem "perfis de leitor usados nas avaliações de fluência das redes (CAEd)".

**Cortes conhecidos (só para o 2º ano, leitura de 60 s):** Pré-leitor 1 a 3 são qualitativos (não lê, nomeia
letras, lê silabando); Pré-leitor 4, até 10 palavras e 5 pseudopalavras; Leitor iniciante, 11 ou mais palavras
e 6 ou mais pseudopalavras; Leitor fluente, mais de 65 palavras corretas por minuto no texto e mais de 90% de
precisão. A prosódia é registrada mas não muda o perfil.

**Consequências:**
- A escala é uma rubrica versionada, como a matriz ENEM (§7.9 e RN-006/007), com fonte e ano registrados.
- **O teste da escala tem três partes:** lista de palavras, lista de pseudopalavras e texto, com 60 s cada,
  mais perguntas de compreensão. A fluência atual do Didax só tem texto. Para classificar nesta escala, a Fase 3
  precisa das duas listas. Sem elas, Pré-leitor 4 e Leitor iniciante não podem ser distinguidos.
- O documento técnico primário do CAEd não está acessível (os links dão 404). Antes da Fase 3, os cortes
  precisam ser confirmados com o CAEd ou com uma rede parceira.
- O §8.2 prevê quatro níveis de domínio "configuráveis". Falta decidir como os seis níveis da
  fluência aparecem no perfil de aprendizagem da Fase 4: escala própria ou mapeamento para os quatro
  níveis. **Em aberto.**

## D-05 · Recorte por ano escolar da Fluência Leitora (10/12/2026)

A Área 1 do PRD (§5) junta leitura oral e compreensão. As duas metades têm recortes diferentes:

| | 1º ao 5º ano do EF | 6º ano do EF ao 3º do EM |
|---|---|---|
| Leitura oral gravada (palavras corretas por minuto, precisão, expressividade, nível da escala) | Trilha padrão | Só sob demanda: o professor aplica para o aluno com dificuldade identificada |
| Compreensão (questões sobre o texto) | Sim | Sim, é o foco |
| Classificação nos perfis de leitor (D-04) | **Só no 2º ano**, o único com cortes publicados. 1º, 3º, 4º e 5º anos mostram só as contagens | Não: mostra só as contagens, sem nível |

**Por quê:** o §4 só cita fluência no 2º e 3º ano. Do 6º ano em diante, a leitura do PRD é compreensão,
inferência e leitura crítica. Classificar o 6º ano em diante numa escala feita para alfabetização
quebra a equivalência pedagógica (princípio 6, RN-015).

**Educação Infantil:** fica fora da leitura oral gravada. O §4.1 prioriza oralidade e observação, sem avaliação convencional.

**Atualização de 10/12/2026:** o levantamento achou cortes públicos só para o 2º ano. O MEC diz que a fluência
do Compromisso Nacional Criança Alfabetizada vai do 2º ao 5º ano, mas não publica os cortes. Uma nota da Seduc-SP
(mar/2026) traz outro critério de fluente (45 a 60 palavras por minuto e 97% de precisão), de origem pouco clara.
Até haver régua oficial para o 3º, 4º e 5º ano, esses anos mostram as contagens sem perfil. **Não inventar cortes.**

## D-06 · Padrões da Fase 1 (10/12/2026)

As 7 perguntas abertas da [spec](spec.md) §17 foram aprovadas com o padrão proposto:

1. Educação Infantil fica fora da Fase 1.
2. A Produção Textual exige turma de Português, como a fluência.
3. A biblioteca da Fase 1 é a de propostas.
4. O lote impresso com QR fica fora da Fase 1. É candidato para a Fase 2.
5. A transcrição é validada pelo aluno do 6º ano em diante e pelo professor do 1º ao 5º.
6. O crédito da correção sai da franquia da escola, registrado no professor dono da atividade. Sem saldo, a correção espera.
7. A revisão docente é obrigatória na Fase 1.

**Risco aceito no item 5:** o aluno pode consertar a própria ortografia ao validar a transcrição. Isso é
mitigado pela diferença mostrada ao professor e pela sinalização de edição acima de 15% (MS-21). Revisar depois do piloto.

## D-07 · Feature flag da Produção Textual por escola, presa ao contrato (10/12/2026)

A Produção Textual é liberada por uma feature flag **por escola** (`School.LiteracyWriting`), ligada pela equipe
Didax no backoffice, no cartão Letramento da escola. Regras:

- Só liga com o módulo Letramento (`fluencia`) contratado. Se o módulo sair do contrato com a flag ligada, a
  Produção Textual some junto (`LiteracyWritingOn` = flag + módulo).
- Ordem das checagens na API: módulo (403 `module_disabled`), depois flag (403 `literacy_writing_disabled`),
  depois licença do professor (403 `letramento_not_allowed`).
- A sessão traz `features`, e o front esconde o menu e protege a rota com essa lista. Sem o campo, a flag vale
  "desligada" (fail-closed), ao contrário dos módulos.
- Toda troca vai para a auditoria do backoffice.

**Por quê:** pedido do Ton, "a FF respeita o contrato: se a escola contratar o módulo, ligo a FF". Por escola permite piloto.
**Substitui:** os flags de ambiente `LITERACY_WRITING_ENABLED` e `VITE_LITERACY_WRITING_ENABLED`, que exigiam deploy.

## D-08 · Execução autônoma das quatro fases (10/12/2026)

O Ton pediu a implementação das quatro fases do PRD sem novas perguntas. As decisões de produto e de
arquitetura ficam registradas aqui, e ele revisa no teste final. A QA no navegador fica para o final, e os
testes automatizados rodam a cada entrega.

## D-09 · Um pacote de domínio e um de aplicação para o Letramento (10/12/2026)

`domain/literacy` e `app/literacy`, em vez dos cinco pacotes do LF-06. Proposta, atividade, produção, versão,
rubrica e avaliação se referem umas às outras: em pacotes separados haveria dependência circular ou um pacote
"comum" artificial. Cada entidade fica num arquivo próprio. Séries em forma canônica (`EF1`..`EF9`,
`EM1`..`EM3`), convertidas a partir do texto livre das turmas por `ParseGrade`.

## D-10 · Valores provisórios da Fase 1 (10/12/2026)

Decididos sem os insumos externos; todos revisáveis sem migração:

- **Modelos:** proposta e correção no Sonnet 5.5; transcrição no Haiku 5.5 com imagem. Trocar no cabeçalho do prompt depois do teste com o conjunto de referência (D2).
- **Limiares:** confiança da transcrição 0,85; confiança baixa na correção 0,6; edição pesada na validação 15% das palavras.
- **Créditos:** proposta 3, transcrição 1, correção 4 (1 crédito = US$ 0,02). Escola nova nasce em modo sombra (SPEC-018), então não bloqueia ninguém até a calibração.
- **Rubricas DIDAX:** seis, marcadas `Provisional`, com critérios do PRD e descritores escritos pelo time técnico.
- **Arquivos:** só JPEG, PNG e PDF (HEIC recusado com orientação), como pede o PRD §6.4.
- **Retenção:** fotos até o fim do ano letivo seguinte; textos e correções sem prazo (histórico do aluno). Depende de aval jurídico (D3).
- **Atualização na tela:** o aluno recarrega para ver a correção publicada; sem polling ativo.

## D-11 · Uma feature flag para todo o Letramento novo (10/12/2026)

A flag por escola da D-07 (`literacy_writing`) libera o Letramento novo inteiro: Produção Textual, Redação ENEM e,
na Fase 3, a nova Fluência Leitora. A Fluência antiga (rotas `/v1/fluency-*`, flag de ambiente `FLUENCY_ENABLED`)
continua como está até a nova ficar pronta; quando a escola tem a flag ligada, o menu mostra a nova.


> Superada pela D-15: a Fluência antiga foi removida.
## D-12 · Expressividade por tempos de leitura e provedor de fala trocável (10/12/2026)

- **Expressividade:** o Claude não recebe áudio, então a "IA ouvindo o áudio" da D-03 não é viável com o provedor
  atual. A expressividade (PRD §5.4) vira uma estimativa calculada dos tempos de cada palavra: pausas em pontuação,
  pausas no meio da frase e regularidade do ritmo. Sempre rotulada como estimativa e nunca entra no perfil de leitor
  (o CAEd também não usa prosódia no corte, D-04).
- **Provedor de fala:** porta `SpeechRecognitionProvider` com palavras e tempos. Implementações: uma simulada
  (desenvolvimento e testes) e uma compatível com a API de transcrição da OpenAI (`/v1/audio/transcriptions`,
  `verbose_json` com tempo por palavra), com URL configurável para servir a qualquer serviço compatível (inclusive
  Whisper local). Ligada só com `STT_API_KEY`. A escolha final continua dependendo do teste com gravações reais (D-03),
  e o risco de o modelo "corrigir" a leitura da criança continua o principal a medir.

## D-13 · Perfil e indicadores calculados na leitura; só as intervenções são gravadas (10/12/2026)

- **Contexto:** a Fase 4 (PRD §8) pede perfil de aprendizagem por aluno, indicadores por turma e um painel para a
  coordenação. Gravar esses números em coleções próprias exigiria manter cópias sincronizadas a cada correção revista,
  republicada ou leitura ajustada.
- **Decisão:** perfil, indicadores da turma e visão da escola são calculados na hora a partir das correções e leituras
  **publicadas** (rubrica da versão usada em cada correção). Só a intervenção pedagógica é gravada
  (`pedagogical_interventions`), porque é decisão do professor e tem histórico próprio.
- **Regras:**
  - A posição de cada critério é o nível escolhido dividido pelo maior nível da rubrica (0 a 1), o que deixa comparar
    rubricas de tamanhos diferentes. Os quatro níveis do PRD §8.2 saem dessa posição em faixas de 0,25.
  - Recomendações são determinísticas (sem chamada de IA, sem crédito), por critério fraco, competência ENEM fraca e
    precisão ou ritmo de leitura baixos. Nenhuma vira intervenção sozinha (RN-019): o professor aceita, edita ou recusa.
  - Recusar vale só na tela (não é gravado). Se a recomendação continuar valendo, ela volta na próxima visita.
  - "Precisa de acompanhamento" exige avaliação publicada: aluno sem avaliação não aparece (RN-014).
  - O aluno vê a própria evolução sem recomendações, intervenções nem lista de dificuldades. No 9º ano a pontuação
    ENEM continua escondida (EN-09).
  - Concordância professor × IA (OB-03) no backoffice, por escola: critérios em que o nível publicado é igual ao
    sugerido. Publicar sem mexer conta como concordância, então a taxa é um teto, não prova de revisão.
- **Alternativas:** coleção de perfis atualizada por evento. Fica para quando o cálculo na hora ficar lento: hoje são
  algumas consultas por aluno, e a visão da escola percorre as turmas ativas.
- **Consequências:**
  - A visão da escola cresce com o número de alunos × avaliações. Precisa de medição numa escola grande antes de
    liberar para a rede.
  - O recorte da coordenação por turmas (`Scope`) ainda não é aplicado: a coordenação vê a escola toda.

## D-14 · Letramento como um item de menu, com seções dentro (10/12/2026)

- **Contexto:** Produção Textual, Redação ENEM e Evolução eram itens separados no menu. O contrato vende um módulo
  só (Letramento), e o pedido foi que professor, aluno, coordenação e direção encontrem tudo dentro dele.
- **Decisão:** um item "Letramento" no menu de cada papel (`/letramento`, com o prefixo do papel). Dentro dele, uma
  barra de seções com endereço próprio:
  - professor, coordenação e direção: Produção Textual · Fluência Leitora · Redação ENEM · Evolução;
  - aluno (PRD §12.2): Minhas redações (antes "Minhas produções") · Minhas leituras · Preparação ENEM · Minha evolução. Em Minhas redações, abas Para fazer (principal, abre nela) · Aguardando o professor · Corrigidas · Encerradas.
- **Detalhes:**
  - A Fluência Leitora deixa de ser aba da Produção Textual e vira seção (`/letramento/leitura`).
  - A Redação ENEM aparece também para a gestão, só leitura.
  - Os endereços antigos (`/producao-textual/…`, `/redacao-enem/…`, `/evolucao/…`) redirecionam para os novos, para
    que notificações já enviadas continuem abrindo. Notificações novas já apontam para `/letramento/…`.
  - ~~A Fluência antiga (sem a flag da escola) continua com o seu item, como antes (D-11).~~ Superado pela D-15.
- **Custo:** um clique a mais para chegar à Redação ENEM e à Evolução, compensado pelas seções sempre visíveis no topo
  do módulo.


## D-15 · Fluência antiga removida (10/12/2026)

- **Decisão:** sai tudo da Fluência antiga:
  - telas (`FluencyListPage`, `FluencyTaskPage`, `FluencyAttemptPage`, legenda de pontuação) e o item "Fluência" dos menus;
  - rotas `/v1/fluency-tasks…` e `/v1/fluency-attempts…`, serviço, domínio, portas e repositórios;
  - a pontuação simulada (`fluencykit.FakeSTT`/`FakeAI`) e a flag de ambiente `FLUENCY_ENABLED` (back) e `VITE_FLUENCY_ENABLED` (front).
- **O que fica, porque é do Letramento novo apesar do nome:**
  - o id de contrato `fluencia`;
  - as rotas `/v1/fluency/access` e `/v1/fluency/teachers` (licença por professor);
  - o campo `Fluency` da proposta comercial (Letramento contratado).
- **O que fica, por causa da LGPD:**
  - a coleção `fluency_attempts` continua no banco (nada foi apagado) e é lida só pela exportação e pela anonimização
    do aluno (`ports.LegacyReading`, `mongo.CollLegacyReadings`);
  - o store `fluency-audio` continua para a exclusão LGPD apagar os áudios e para a purga de 90 dias, que o esvazia.
- **Saída do resto:** quando `fluency_attempts` estiver vazia (ou for apagada com aval), removem-se `LegacyReading`, o
  store `fluency-audio` e a coleção. Em produção a Fluência antiga vinha desligada por padrão, então a coleção deve
  estar vazia; isso não foi verificado.
- **Consequências:**
  - Escola com o módulo contratado e a flag desligada não vê mais nada do Letramento até a flag ser ligada no
    backoffice.
  - Endereços `/fluencia/…` redirecionam para a Fluência Leitora nova (`/letramento/leitura`).
  - O aviso do backoffice ao desligar o módulo passa a contar as atividades do Letramento (`literacy_activities`), não
    as tarefas antigas.

## D-16 · Redação ENEM organizada pelo §7 e §12 do PRD (11/12/2026)

- **Contexto:** a seção Redação ENEM da equipe tinha só "Banco de temas" e "Trilha" (estática). O PRD §7 pede
  simulados aplicados com histórico (§7.6, RF-018/019), comparação e evolução (§7.7, RF-021) e, na coordenação,
  indicadores ENEM por turma (§12.3). O aluno não via, na própria seção, o que tinha para fazer (§12.2, §12.4).
- **Decisão:**
  - Equipe: abas Desempenho (padrão) · Redações e simulados · Banco de temas · Trilha por série.
  - Desempenho: turmas do 9º ao 3º EM; média de C1–C5 na última redação de cada aluno, total médio, competências
    mais fracas (empates entram todas; todas iguais, nenhuma) e, por aluno, última nota, variação desde a anterior e
    link para a evolução. Novo `GET /v1/literacy/enem/classes/{id}/progress`, com o acesso dos indicadores da turma.
  - Redações e simulados: as atividades com a matriz ENEM; simulado = atividade com tempo de prova.
  - Banco de temas: séries, dificuldade, contextualização, textos motivadores e fonte visíveis; tema da escola com
    séries, dificuldade e fonte (fonte obrigatória quando há texto motivador, §7.8).
  - Aluno: "Para fazer" (redações ENEM abertas, aviso de que o tempo do simulado começa ao abrir), trilha da série,
    última redação comparada com a anterior por competência, histórico e o que treinar. No 9º ano a comparação
    usa o número do nível, sem pontos (EN-09).
- **Por quê:** a criação do simulado continua pelo caminho tema → proposta → publicar com tempo, para não ter um
  segundo formulário de publicação; a seção passa a mostrar o que foi aplicado e o resultado, que era o que faltava.
- **Alternativas descartadas:** assistente próprio "Novo simulado" (duplicaria a publicação da Produção Textual);
  ranking da turma por nota (PRD §22, fora do escopo: a tabela vai em ordem alfabética).
- **Consequências:** atividade ENEM é reconhecida pela rubrica `rub_didax_enem`; uma cópia da matriz feita pela
  escola não entra nas listas da seção (não verificado se a escola consegue duplicar a matriz).

## D-17 · Sair da página entrega a redação digitada (11/12/2026)

- **Contexto:** pedido do produto, deliberado: com a redação digitada, o aluno não sai da página; se sair, ela vai
  para o professor do jeito que está. Muda o §6.4 do PRD (rascunho que se continua depois) para toda redação digitada,
  inclusive tarefa de casa.
- **Decisão:**
  - Vale para toda redação digitada (e para a reescrita). A entrega por foto não muda.
  - Dentro do app, sair pede confirmação ("Sair e enviar" / "Continuar escrevendo"); confirmando, entrega.
  - Fechar ou recarregar a aba: o navegador pergunta; saindo, a entrega vai por `fetch keepalive`.
  - Sem sinal do aluno por 10 min (`IdleAfter`), o servidor entrega (aba fechada, celular bloqueado, sem bateria).
    A página manda presença a cada minuto enquanto está visível. Quem só abriu a página, sem digitar, não entrega nada.
  - A entrega ao sair não exige as 20 palavras. Vazia fica "entregue sem texto", sem versão e sem IA.
  - O professor vê a marca "entregue ao sair". O fim do tempo do simulado usa a mesma entrega.
- **Rotas:** `POST /v1/literacy/writing/submissions/{id}/leave` e `.../presence`; rotina `RunIdleDrafts` a cada minuto
  (consulta entre escolas marcada com `CrossTenant`, índice parcial em `status`+`updated_at`).
- **Consequências:** rascunhos digitados que já existiam e estavam parados são entregues na primeira rodada da rotina.
  Quem digita, troca para "Enviar foto" e demora mais de 10 min para enviar as fotos tem o texto digitado entregue.

## D-18 · A correção por IA é ação do professor (11/12/2026)

- **Contexto:** pedido do produto: o envio do aluno não pode disparar a IA.
- **Decisão:**
  - Enviar (digitado ou foto) só entrega: situação `submitted`, "Entregue · aguardando o professor".
  - O professor pede "Corrigir com IA" na atividade, por aluno ou em lote (`POST /v1/literacy/writing/submissions/correct`).
    Manuscrito começa pela leitura das fotos e segue para a correção na mesma fila. O crédito continua saindo do
    professor dono da atividade.
  - A leitura das fotos com baixa confiança é conferida sempre pelo professor (antes, do 6º ano em diante era o aluno, D-06).
  - A lista do professor mostra "Na fila de correção" logo depois do pedido.
- **Consequências:** o aluno não confere mais transcrição; a tela "Confira a transcrição" saiu do lado do aluno.
- **Onde o professor corrige (11/12/2026):** só em "Correções pendentes", com o número na aba. A aba é uma fila em etapas
  (Pedir correção → Conferir leitura → Revisar e publicar), mais "sendo corrigidas pela IA" (atualiza a cada 8 s) e as
  falhas, com filtro por atividade (`GET /v1/literacy/writing/submissions/waiting`). A página da atividade só informa e
  leva à fila filtrada. Na revisão, "Publicar e abrir a próxima" (mesma atividade primeiro).

## D-19 · O professor corrige com a IA ou manualmente (11/12/2026)

- **Contexto:** pedido do produto: em "Correções pendentes", a lista de alunos com "Corrigir"; ao clicar, o professor
  escolhe entre corrigir com a IA (ela corrige, ele aprova ou ajusta) e corrigir manualmente. Se a IA não conseguir
  corrigir, o sistema pede que o professor corrija.
- **Decisão:**
  - "Corrigir" abre sempre a escolha. As opções dependem da situação: entregue (IA ou manual), a IA já corrigiu
    (ver a correção da IA ou corrigir manualmente, descartando a sugestão), foto difícil de ler (conferir a leitura e
    seguir com a IA, ou manual), a IA falhou ou sem crédito (manual primeiro).
  - Com a IA, a tela espera a correção e abre o resultado sozinha; o professor aprova ("Aprovar e publicar",
    "Aprovar e corrigir a próxima") ou ajusta.
  - Correção manual: a mesma rubrica versionada da atividade, nota calculada no servidor, sem evidências obrigatórias,
    marcada `manual`, fora da concordância professor × IA, registrada na auditoria com origem "app".
  - Uma correção por versão: corrigir à mão depois da IA troca a final pela do professor e guarda a resposta da IA.
    Redação por foto não lida ganha uma versão sem texto (`photo`); o professor corrige olhando a foto.
  - IA falhou: aviso ao professor ("corrija manualmente"), crédito devolvido. Sem crédito: a linha diz isso, não
    "corrigindo".
  - Sem crédito para esta correção (saldo da escola ou o restante do professor abaixo do custo: correção do Letramento,
    mais a leitura das fotos se ainda não foi feita), "Corrigir" abre direto a correção manual, com o aviso. A
    correção que a IA já fez continua com a escolha (ver não gasta crédito).
- **Rotas:** `GET`/`POST /v1/literacy/writing/submissions/{id}/manual`. Mock local da IA em `cmd/mock-anthropic`
  (`emitir_correcao` e `emitir_transcricao`; as outras ferramentas recebem erro).

## D-20 · Tudo do ENEM na seção Redação ENEM (11/12/2026)

- **Contexto:** pedido do produto: as correções do ENEM (e tudo o que é do ENEM) ficam na seção Redação ENEM.
- **Decisão:**
  - Redação ENEM ganha a aba "Correções pendentes" (primeira para quem corrige, com o número), só com as redações da
    matriz ENEM; a da Produção Textual fica só com as outras. A lista de "esperando você" diz se a atividade é ENEM
    (`enem`, pela rubrica); na correção pronta, vale `enem_total`.
  - Propostas, atividades e telas de correção do ENEM têm endereço na seção (`/letramento/redacao-enem/propostas/:id`,
    `/atividades/:id`, `/correcoes/...`), para professor e aluno. Endereço antigo de algo do ENEM troca sozinho para o
    da seção (a regra de "sair entrega a redação" não conta essa troca como saída).
  - Propostas e atividades ENEM saem das listas da Produção Textual; "Redações e simulados" mostra também as
    propostas ENEM ainda não aplicadas.
  - Correção ENEM (manual e revisão da IA): cada nível mostra os pontos ("Nível 3 · 120 pontos") e o total muda na hora
    (0 a 1.000, "estimativa DIDAX, não é a nota oficial do Inep"). A nota que vale continua sendo a do servidor.

## D-21 · Visão geral da coordenação e da direção (11/12/2026)

- **Contexto:** a coordenação e a direção entravam no Letramento pelas telas do professor, só de leitura, e
  precisavam abrir turma por turma para achar problema. O PRD (Área 4) pede a visão da escola.
- **Decisão:**
  - Seção "Visão geral", a primeira do Letramento para coordenação e direção (`/coordenador|diretor/letramento/visao-geral`,
    onde o índice do Letramento cai para a gestão). Professor e aluno não a veem.
  - "Precisa de atenção agora", com quatro listas e prazos fixos: alunos sinalizados sem intervenção aberta (planejada
    ou em andamento); redações sem correção há mais de 7 dias (inclui a correção da IA ainda não publicada), agrupadas
    por atividade, não por professor; intervenções paradas há mais de 21 dias; turmas sem atividade aplicada (escrita
    ou leitura) há mais de 30 dias.
  - "Como estão aprendendo": uma linha por turma com os indicadores da Evolução (mesma conta, `classIndicators`),
    com link para a Evolução da turma (`?turma=`). "Dificuldades que se repetem": por série, os dois critérios de
    escrita mais fracos e a competência ENEM mais fraca.
  - Filtro por série no navegador. Rota `GET /v1/literacy/management`, só para quem vê a escola inteira
    (`ScopeOf(View) == Tenant`); professor recebe 403.
- **Por quê:** o que a coordenação faz com o painel é agir (cobrar correção, abrir intervenção, falar com o
  professor da turma parada); por isso a atenção vem antes dos indicadores, e a redação parada aparece por atividade,
  para não virar ranking de professor.
- **Alternativas descartadas:** cartões de KPI no topo (média da escola) — não dizem o que fazer; ranking de
  professores — fora do PRD e de efeito ruim na escola.
- **Consequências:** a tabela usa o último resultado de cada aluno, venha da turma que vier (como a Evolução), e a
  "turma sem atividade" conta só as atividades aplicadas nela; um aluno em duas turmas pode ter avaliação numa turma
  "sem atividade aplicada". Coordenação com recorte por turmas (`Scope`) recebe 403 até o recorte existir (ver tasks).
- **Revisão (11/12/2026), visão mais estratégica:** a página abre com "Como a escola está", em gráficos:
  - nível de escrita por turma, em barras 100% empilhadas (escala de um tom, tokens `--chart-level-1..4`), com
    "% adequado ou acima" e quantos alunos entraram na conta. Turma com menos de 5 alunos avaliados não vira barra:
    vai para "Poucos dados", com o número;
  - competências ENEM por série (0 a 200), cor única, a mais fraca escrita, não colorida. A média da série passou a
    ser por aluno (antes era média das médias das turmas).
  Depois vêm a atenção e as dificuldades na escrita; a tabela por turma fica recolhida em "Números por turma"
  (é também a versão em texto dos gráficos). API: `levels` e `enem_students` por turma, `enem_students` por série.
- **Revisão (11/12/2026), só a Visão geral:** coordenação e direção veem no Letramento apenas a Visão geral, sem a
  barra de seções (Produção Textual, Fluência Leitora, Redação ENEM e Evolução saem para elas; substitui a parte de
  navegação da LF-12). Os links do painel (turma → Evolução da turma, aluno sinalizado → perfil, redação parada →
  atividade) continuam abrindo, só leitura, com "← Visão geral" no topo. As rotas não foram bloqueadas: endereço
  antigo ou notificação ainda abre a tela.
- **Revisão (11/12/2026), experiência da gestão:** a página abre com três números, no padrão da Gestão (`rp-kpi`):
  alunos com avaliação (em destaque quando abaixo de 50%, porque aí os números falam de poucos alunos), escrita
  adequada ou acima e média ENEM. Abaixo de 5 alunos, o número vira "—" com "poucos dados". Depois vem a atenção
  (só os cartões com algo a fazer; o que está em dia vira uma linha; turmas paradas em lista curta, sem repetir o
  motivo), depois os gráficos. Competências ENEM em abas por série (abre na que tem mais alunos corrigidos). O
  filtro de série passou a ser o `FilterSelect` da Gestão.
- **Revisão (11/12/2026), gráfico de fluência:** a Visão geral ganhou "Fluência leitora · 1º ao 5º ano": cada turma
  comparada com ela mesma (média de palavras corretas por minuto na primeira e na última leitura do ano), **sem faixa
  de referência**. Só o 2º ano tem corte nacional (D-04, D-05) e o PRD §5.5 proíbe usar a velocidade sozinha para
  definir a competência leitora; uma faixa inventada viraria cobrança sem base. Do 6º ano em diante a leitura oral é
  sob demanda (D-05) e aparece só a contagem de alunos em acompanhamento. API: `reading` (meses com leitura) e
  `readers` por turma.
- **Revisão (11/12/2026), abas:** a Visão geral passou a ter abas (Precisa de atenção, com o número de pendências;
  Fluência leitora; Produção textual, com as dificuldades na escrita; Redação ENEM; Por turma). O filtro de série e os
  três números ficam fora das abas, sempre visíveis. A aba fica no endereço (`?aba=`). Nas dificuldades por série,
  só conta a turma que tem avaliação.

## D-22 · Intervenções: atalho na correção, grupo de alunos e lista única (11/12/2026)

- **Contexto:** o professor só cadastrava intervenção do Letramento no perfil do aluno (Evolução → turma → aluno), uma
  por aluno, e o item "Intervenções" do menu mostrava só as do Diagnóstico.
- **Decisão:**
  - **Atalho:** "Criar intervenção" na correção publicada e na leitura (medida ou publicada). Vem preenchida pela
    própria avaliação: o critério de nível mais baixo, com o trecho citado (`SuggestFromResult`), ou a precisão e a
    expressividade da leitura (`SuggestFromReading`; a velocidade sozinha nunca decide). A atividade sai do mesmo
    catálogo das recomendações, então a recomendação equivalente some do perfil. Tudo editável; nada é criado sem o
    professor confirmar (RN-019).
  - **Grupo:** a intervenção do Letramento passa a ter `StudentIDs` (um aluno ou um grupo da mesma turma). Grupo com
    alunos de turmas diferentes é recusado. Registro antigo (`student_id`) continua lido.
  - **Lista única:** a tela Intervenções junta as do Diagnóstico e as do Letramento, com a origem no cartão e filtro
    por origem; aparece com o Engajamento **ou** o Letramento. A do Letramento abre o perfil do aluno (um aluno) ou a
    Evolução da turma (grupo). Rota nova `GET /v1/literacy/interventions?status=`.
- **Por que não fundir os modelos:** o do Diagnóstico mede habilidade BNCC com foto antes/depois (baseline/final); o do
  Letramento mede critério de rubrica. Fundir quebraria o antes/depois.
- **Consequências:** o e2e de módulos passou a esperar "Intervenções" no menu da escola sem Engajamento e com
  Letramento. Situações continuam diferentes por origem (ativa/concluída/cancelada × planejada/em andamento/...).
- **Revisão (11/12/2026), página da intervenção:** o cartão do Letramento em Intervenções abre a página da própria
  intervenção (`/intervencoes/letramento/:id`), só com o que fazer: a atividade e o objetivo, com quem, e a ação
  seguinte (Começar, Concluir, Cancelar). O porquê e o histórico ficam recolhidos; a evolução do aluno não aparece.
  Direção só lê. Rota nova `GET /v1/literacy/interventions/{id}` (quem acompanha a turma ou a gestão).

## D-23 · Intervenção ligada às atividades, com conclusão proposta por aluno (11/12/2026)

- **Contexto:** o professor queria aplicar redações aos alunos em intervenção e ver a intervenção andar sozinha:
  em andamento ao liberar a redação, concluída quando a nota melhorar.
- **Decisão:**
  - **Antes:** ao criar a intervenção, grava-se o nível de cada aluno no critério que a motivou (`Baseline`; na
    leitura, a precisão ou a expressividade). Aluno sem avaliação fica sem "antes".
  - **Vínculo:** "Aplicar redação/simulado/leitura" na página da intervenção (turma fixa, proposta ou texto da série)
    ou o campo "Vincular a uma intervenção" ao publicar uma proposta ou criar uma leitura. A redação vai só para os
    alunos ainda em acompanhamento; a leitura vai para a turma. O vínculo fica na intervenção (`ActivityIDs`).
  - **Em andamento:** automático ao publicar a atividade vinculada (passo pequeno e reversível).
  - **Depois:** a última avaliação do critério vinda de uma atividade vinculada. Avançou = subiu de nível em relação
    ao antes (leitura: +5 pontos de precisão ou chegou a 90%); sem antes, vale chegar ao adequado.
  - **Conclusão proposta, o professor confirma:** a página mostra quem avançou e "Concluir para …". Conclui só para
    quem avançou (`Concluded`); quem não avançou segue em acompanhamento. Todos concluídos → intervenção concluída.
    "Concluir para todos" fica no menu, como decisão do professor.
- **Por que não concluir sozinho:** uma nota melhor numa redação não prova que a dificuldade passou (outra proposta,
  outro gênero); e nada no Letramento acontece sem o professor decidir (RN-019). Comparar o critério-alvo, não a
  nota geral, evita concluir por melhora em outro critério.
- **Consequências:** o painel da coordenação considera só os alunos ainda em acompanhamento. Rotas: `intervention_id`
  na criação de redação e de leitura; `POST /v1/literacy/interventions/{id}/conclude`.

## D-24 · Tema ENEM gerado por IA, revisado no formulário do tema da escola (11/12/2026)

- **Contexto:** a Produção Textual tinha "Gerar com IA" e a Redação ENEM não: o banco de temas só aceitava tema
  digitado à mão. O §6.2 do PRD prevê criação com IA, e a spec da fase 2 (§1.5) exige que os textos de apoio dos temas
  não tragam dados, notícias ou citações inventados.
- **Decisão:**
  - "Gerar com IA" no Banco de temas abre o mesmo formulário do "Novo tema da escola", com o pedido à IA no topo
    (assunto opcional, mais área, séries e dificuldade do formulário). A IA **preenche** o formulário; nada é salvo até
    o professor revisar e clicar em Salvar, que usa a rota de criação de sempre. Daí em diante vale o "Aplicar tema".
  - Rota `POST /v1/literacy/enem/topics/generate`: devolve o rascunho, sem salvar. Cobra como a proposta gerada
    (`letramento_proposta`): mesmo peso, mesma linha no extrato e no painel do backoffice.
  - Prompt próprio (`letramento-enem-tema`, Sonnet): frase-tema no formato do ENEM; de 1 a 3 textos motivadores sem
    número, data, lei, notícia, citação ou nome de pessoa ou instituição real. Fonte dos textos: "Texto escrito com IA
    no DIDAX", que o professor pode trocar.
  - Séries e dificuldade pedidas prevalecem sobre a resposta da IA; série fora do 9º ano ao 3º EM é recusada antes da
    chamada.
  - O formulário do tema passou a aceitar vários textos motivadores (até 4, o limite do domínio), porque a IA devolve
    até 3.
- **Por que não gerar direto a proposta ENEM:** o tema é o catálogo da escola (spec §1.5); gerado como tema, fica
  reutilizável por outras turmas e professores e segue o mesmo caminho de revisão dos temas DIDAX.
- **Por que não pedir dados reais:** a IA não tem fonte verificável; texto motivador com número inventado é pior que
  sem número. O professor que quiser um dado o inclui com a fonte.
- **Consequências:** novo método `GenerateEnemTopic` na porta de IA do Letramento; sem funcionalidade nova na tabela
  de preços.
