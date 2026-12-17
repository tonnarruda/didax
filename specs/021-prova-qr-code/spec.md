# SPEC-021 — Folha de respostas com QR Code (DIDAX Scan)

- **Contexto:** o professor imprime uma folha de respostas por aluno, identificada por QR Code,
  aplica a prova em papel, fotografa as folhas (ou envia um PDF do scanner) e o Didax identifica
  cada aluno, lê as bolhas marcadas e corrige pelo gabarito. O ponto de partida é o PRD
  [prd.md](prd.md); esta spec registra o que foi decidido implementar.
- **O que já existia e não muda:** avaliação com itens, gabarito e pontos (`domain/assessment`),
  correção unificada pelo gabarito (`correction.ScoreItems`), origem da submissão
  (`online`/`import`) e a importação de scans corrigida por IA com o aluno escolhido à mão
  (`POST /v1/corrections/import`, SPEC-009). A importação por IA continua valendo para provas
  sem folha de respostas.
- **Decisões de produto (07/12/2026):**
  - **Leitura das bolhas por OMR determinístico em Go**, sem IA e sem custo de crédito. Sem
    serviço Python, OpenCV, Redis nem Asynq: a folha é do Didax (marcas de canto e bolhas em
    posições fixas), então bastam QR (`gozxing`, porte do ZXing em Go puro), homografia pelas
    4 marcas e medida de preenchimento. A fila é uma coleção do Mongo com um worker na própria
    API.
  - **Armazenamento em Cloudflare R2** (API S3), com os arquivos cifrados antes do envio
    (mesma chave `BLOB_ENCRYPTION_KEY`). Sem R2 configurado, cai no disco local (efêmero no
    Render), como hoje.
  - **Fora desta spec:** tipo `multiple_choice` e a modalidade híbrida por questão (ver seção 6).
- **Status:** Implementado (F0 a F3) e verificado com folhas sintéticas. Falta medir a leitura com folhas reais impressas e fotografadas (F4) e configurar o R2 no Render.

## 1. Princípios

1. **Na dúvida, não marca.** Uma bolha nunca é escolhida sozinha quando a leitura é duvidosa:
   a questão vai para revisão do professor (PRD 4.5).
2. **O QR não carrega dado pessoal.** Só a versão e um token aleatório; o servidor resolve
   escola, avaliação, turma e aluno pelo hash do token.
3. **Uma nota por aluno.** Folha repetida, foto repetida ou reprocessamento nunca geram segunda
   submissão nem trocam uma nota já lançada.
4. **A correção é a mesma.** A leitura vira `correction.Answer` e passa pelo mesmo
   `ScoreItems` da prova digital; o leitor não calcula nota.
5. **Imagem de menor é dado sensível.** Cifrada no armazenamento, servida só a quem corrige a
   prova, e apagada quando a página é descartada.

## 2. Requisitos

### Folha de respostas

| ID | Requisito |
|---|---|
| **SC-01** | **Gerar folhas:** `GET /v1/assessments/{id}/answer-sheets.pdf?class_id=` baixa um PDF com uma folha por aluno da turma que recebe a avaliação (respeita a atividade direcionada, F2-06), em ordem alfabética. Só o dono da avaliação. A avaliação precisa ter ao menos uma questão objetiva (`mcq` ou `true_false`). |
| **SC-02** | **Uma folha por aluno e avaliação:** a primeira geração cria o registro da folha (`answer_sheets`); baixar de novo reaproveita a mesma folha e o mesmo QR, para reimprimir uma folha perdida sem invalidar as já impressas. |
| **SC-03** | **Token:** 128 bits derivados por HMAC-SHA256 de `sheet_id` + `nonce` aleatório, com a chave das folhas: gerada na primeira subida da API e guardada no banco (`app_secrets`, decisão de 07/12/2026, para não exigir configuração no Render); `SHEET_TOKEN_KEY`, se definida, tem precedência. O banco guarda só o `token_hash` (SHA-256, índice único); o token é refeito a cada download pelo HMAC, sem ficar gravado. Não é sequencial nem previsível sem a chave. QR = `DX1.<token base64url>`. Token desconhecido, de outra escola ou com versão desconhecida = página inválida. |
| **SC-04** | **Layout v2 (A4 retrato, único desde 08/12/2026):** 4 quadrados pretos de 4 mm nos cantos (marcas de referência; eram 8 mm, reduzidas a pedido em 08/12/2026), QR de 30 mm no alto à esquerda e, ao lado, o cabeçalho: título da prova, escola, aluno (impresso, não no QR), turma, ano, disciplina e instruções. Abaixo, até 3 colunas com moldura e as letras das alternativas no topo, até 30 questões por coluna; só aparecem as colunas usadas (a 1ª enche até 30, depois a 2ª e a 3ª), e a moldura de cada uma vai até o rodapé mesmo com menos questões (6,6 mm por linha, bolhas de 4,4 mm), uma linha por questão objetiva com o número dela na prova; `mcq` com uma bolha por alternativa (A–E), `true_false` com V e F (dentro da bolha quando a coluna mistura tipos). Questões discursivas não entram na folha (o rodapé lista os números). Até 90 questões objetivas e 5 alternativas; acima disso, 422 com o motivo. A v1 (QR à direita, 25 linhas por coluna) saiu: folha v1 impressa é recusada (`old_sheet_version`) e baixar de novo gera a v2, com QR novo. |
| **SC-05** | **Folha presa à versão da prova:** a folha guarda a lista de questões que imprimiu (índice, tipo, número de alternativas), na ordem impressa, e a lista das discursivas das páginas de respostas discursivas (`disc_items`). Com a prova embaralhada (SPEC-007, 17/12/2026), é a ordem do aluno: cada linha guarda o índice original da questão, e ligar ou desligar o embaralhamento muda a lista (folha antiga vira `layout_changed`; baixar de novo troca o QR). Folha sem `disc_items` (anterior a 17/12/2026) vale a ordem original. Se a prova mudar depois da impressão a ponto de a lista não bater, a página lida vira `layout_changed` e não pontua; baixar de novo gera folha nova com o layout atual (novo `nonce`), e as folhas antigas passam a ser recusadas. |

### Envio e leitura

| ID | Requisito |
|---|---|
| **SC-10** | **Lote:** `POST /v1/assessments/{id}/scan-batches` abre um lote; cada foto (JPEG, PNG) ou PDF vai numa requisição própria, `POST /v1/scan-batches/{id}/files` (multipart, campo `file`), para o envio grande não passar inteiro pelo proxy da Vercel e a tela mostrar o progresso por arquivo. Foto até 15 MB; PDF até 40 MB e 80 páginas; lote até 300 páginas. HEIC é recusado com orientação ("no iPhone, Ajustes > Câmera > Formatos > Mais compatível"). Só o dono da avaliação. |
| **SC-11** | **Páginas:** cada foto é uma página; cada página do PDF vira uma página, renderizada pelo PDFium a 175 DPI com anotações e campos de formulário. Isso cobre o PDF do scanner e o PDF vetorial preenchido num editor (decisão de 08/12/2026, depois de um "Prova Respondida.pdf" em produção ficar sem aluno identificado). Se a renderização falhar, vale a imagem que o scanner embutiu na página. A ordem das páginas não importa. |
| **SC-12** | **Fila:** a página nasce `queued` com o arquivo original no armazenamento. Um worker na API pega uma página por vez (lease de 5 min; página presa em `processing` volta à fila; 3 tentativas), lê e grava o resultado. O envio responde na hora (202) e a tela acompanha o lote. |
| **SC-13** | **Identificação:** lê o QR, valida versão e token, confere que a folha é desta avaliação e desta escola e que o aluno ainda está na turma e recebe a avaliação. Falhas: `invalid_qr` (não achou ou não reconheceu), `wrong_assessment`, `student_removed`. |
| **SC-14** | **Alinhamento:** acha as 4 marcas de canto, decide a orientação pela posição do QR (foto de cabeça para baixo ou deitada é aceita) e corrige perspectiva por homografia. Sem as 4 marcas: `no_markers`. |
| **SC-15** | **Leitura por questão:** mede o preenchimento de cada bolha (escuro relativo ao papel e à marca de canto). Estados: `recognized` (uma marcada, as outras vazias), `blank` (nenhuma), `multiple` (duas ou mais marcadas), `ambiguous` (alguma bolha no meio-termo, como um X leve ou rasura) e `unreadable` (bolha fora da imagem). Cada questão grava os preenchimentos medidos e a confiança, para auditoria. |
| **SC-16** | **Qualidade:** a nitidez (variância do laplaciano na folha alinhada) fica gravada; foto borrada abaixo do limite manda a página inteira para revisão. |
| **SC-17** | **Imagem normalizada:** depois de alinhar, a página guarda a folha retificada em tons de cinza (JPEG ~150 KB) e apaga o original. É a imagem que o professor vê na revisão. Página que falhou antes de alinhar guarda o original, para o professor ver o que houve. |

### Correção, revisão e lote

| ID | Requisito |
|---|---|
| **SC-20** | **Lançamento automático:** página lida sem pendência (todas as questões `recognized` ou `blank`) e com nitidez boa vira submissão na hora (`origin: import`, imagem anexada), corrigida pelo gabarito: prova só objetiva fica concluída; prova com discursiva fica pendente para o professor dar os pontos das discursivas, como no "Corrigir pelo gabarito" atual. Página com pendência fica `needs_review`. |
| **SC-21** | **Revisão:** o professor vê a folha alinhada e, para cada questão, a leitura e os preenchimentos; marca a alternativa ou "em branco" das pendentes (e pode corrigir qualquer outra) e confirma. A confirmação lança a submissão (SC-20) e grava quem revisou e o que mudou. |
| **SC-22** | **Sem nota duplicada:** se o aluno já tem submissão nesta avaliação (digital, importada ou de outra página), a página vira `duplicate` e não lança nada. A mesma folha em duas páginas do lote: a primeira lançada vale, a outra vira `duplicate`. |
| **SC-23** | **Reprocessar e descartar:** página não lançada pode ser reprocessada (volta à fila, resultado idempotente) ou descartada (apaga a imagem). Página lançada não muda por aqui: a nota se ajusta na tela de correção. |
| **SC-24** | **Lote:** `GET` do lote traz as contagens (na fila, lidas, lançadas, em revisão, duplicadas, com falha) e cada página com estado, aluno, motivo e resumo da leitura. Lista dos lotes da avaliação. |
| **SC-25** | **Histórico:** cada página guarda tentativas, erros, quem revisou e quando; a submissão lançada entra no histórico de notas da escola (F0-06) com a origem "folha de respostas". |
| **SC-26** | **Bloqueios herdados:** período fechado (SPEC-017 BL-07) impede o lançamento, e a página fica `needs_review` com o motivo, como a nota manual. |

## 3. Dados novos

| Coleção | Conteúdo |
|---|---|
| `answer_sheets` | `_id`, `tenant_id`, `owner_id`, `assessment_id`, `class_id`, `student_id`, `student_name`, `nonce`, `token_hash`, `layout` (`v2`), `items[]` {`item_index`, `type`, `choices`}, `created_at`, `updated_at`. Índices: único `tenant_id + token_hash`; único `tenant_id + assessment_id + student_id`. |
| `scan_batches` | `_id`, `tenant_id`, `owner_id`, `assessment_id`, `created_at`. |
| `scan_pages` | `_id`, `tenant_id`, `batch_id`, `assessment_id`, `owner_id`, `file_name`, `page_number`, `status` (`queued`, `processing`, `needs_review`, `committed`, `duplicate`, `failed`, `discarded`), `reason`, `image_key`, `image_type`, `sheet_id`, `student_id`, `student_name`, `class_id`, `answers[]` {`item_index`, `state`, `choice`, `fills[]`, `confidence`, `reviewed`}, `sharpness`, `attempts`, `lease_until`, `submission_id`, `reviewed_by`, `reviewed_at`, datas. Índices: `tenant_id + batch_id`; `status + lease_until` (fila, entre escolas). |

O worker busca a próxima página entre escolas (`CrossTenant`, motivo registrado); todo o resto
filtra por `tenant_id`.

## 4. API

| Método e rota | Quem | Nota |
|---|---|---|
| `GET /v1/assessments/{id}/answer-sheets.pdf?class_id=` | dono da avaliação | SC-01 a SC-05 |
| `POST /v1/assessments/{id}/scan-batches` | dono | SC-10; 201 com o lote vazio |
| `POST /v1/scan-batches/{id}/files` | dono | SC-10, multipart `file`; 202 com as páginas criadas |
| `GET /v1/assessments/{id}/scan-batches` | dono | lotes da avaliação |
| `GET /v1/scan-batches/{id}` | dono | SC-24 |
| `GET /v1/scan-pages/{id}/image` | dono | imagem (normalizada ou original) |
| `POST /v1/scan-pages/{id}/review` | dono | SC-21: `{answers: [{item_index, choice}]}` (`choice` = índice da alternativa ou `null` para em branco) |
| `POST /v1/scan-pages/{id}/reprocess` | dono | SC-23 |
| `DELETE /v1/scan-pages/{id}` | dono | SC-23 (descartar) |

## 5. Telas

1. **Editor da avaliação:** botão **Folhas de resposta** (ao lado de Baixar PDF), que pede a
   turma quando houver mais de uma e baixa o PDF.
2. **Correções:** botão **Ler folhas com QR** ao lado de "Importar provas"; modal com a
   avaliação, área para soltar fotos e PDFs e o envio. Ao enviar, abre a tela do lote.
3. **Lote** (`/correcoes/lotes/{id}`): contagens no topo, tabela de páginas (arquivo e página,
   aluno, estado, leitura resumida "18 lidas · 2 em revisão"), atualização a cada 3 s enquanto
   houver página na fila. Clicar numa página `needs_review` abre a **revisão**: imagem da folha à
   esquerda, questões à direita com botões A–E (ou V/F) e "Em branco", pendentes primeiro e
   destacadas, **Confirmar e lançar**. Ações por página: reprocessar, descartar.

## 6. Fora do escopo (decidido)

- **`multiple_choice` (mais de uma correta):** o tipo não existe no banco de questões, no editor
  nem na IA; criá-lo é uma spec à parte. A leitura já registra `multiple` como estado.
- **Modalidade híbrida por questão:** contradiz o modelo atual de uma submissão por aluno e
  avaliação; sem demanda de escola registrada.
- **HEIC:** sem decodificador em Go puro; o iPhone envia JPEG quando a foto é escolhida pelo
  navegador, e a mensagem de erro orienta o caso restante.
- **Painel de métricas do backoffice (PRD 11):** as contagens por lote e os logs estruturados
  cobrem o início; o painel fica para depois.
- **Python, OpenCV, Redis/Asynq:** ver decisões no topo.

## 7. Riscos

- **Leitura com o QR longe de uma marca (v2):** com o QR à esquerda, o leitor chegou a
  aceitar uma mancha da mesa no lugar da marca superior direita e leu a bolha vizinha com
  confiança (teste sintético, 08/12/2026). Corrigido no leitor: fica o quadrilátero de menor
  erro do QR, só manchas pretas são candidatas, e o quadrilátero precisa cobrir 8% da foto
  com marcas do tamanho que a homografia prevê. 100 folhas sintéticas (9.000 questões): 0
  erradas, 0 marcas claras perdidas.
- **Marcas de 4 mm:** do mesmo tamanho de uma bolha pintada (4,4 mm). O leitor separa pela
  forma (área ÷ maior distância do centro: ~2 no quadrado, ~3,1 no círculo), fica com os
  candidatos mais extremos de cada diagonal (as marcas cercam tudo o que é impresso), ignora as
  peças do QR e escolhe o quadrilátero pelo erro do QR somado ao desvio de tamanho das marcas.
  Sintético: 100 folhas sem erro; com desfoque de 1 a 3, 57 de 60 folhas lidas sem erro e 3
  "Não lidas" (QR ilegível ou marcas não achadas no desfoque mais forte).
- **Meta de 99% (PRD 12.3) sem massa real:** os testes automáticos usam folhas sintéticas
  (perspectiva, rotação, ruído, desfoque, marcas fracas, X, rasura). A meta só é medida com
  fotos reais de folhas preenchidas por alunos; até lá os limites de preenchimento são
  estimativa. Tarefa aberta na F4.
- **Memória do Render free (512 MB):** foto de 12 MP decodificada ocupa ~48 MB; o worker lê
  uma página por vez e reduz a imagem para no máximo 2.000 px no lado maior antes de processar.
- **Worker na API:** o Render free dorme após 15 min sem tráfego; página na fila só anda com a
  API acordada (o envio a acorda). Reinício no meio da leitura: o lease de 5 min devolve a
  página à fila.
- **Renderizador de PDF em WebAssembly:** o PDFium (BSD/Apache; o MuPDF, alternativa comum, é
  AGPL e obrigaria a abrir o código do Didax) roda via `go-pdfium` + `wazero`, em Go puro, sem
  acesso ao disco. Uma instância só, criada no primeiro uso. Medido: 76 ms por página, 30
  folhas em 2,3 s, cerca de 124 MB no processo. Com `-race` (CI), cerca de 10× mais lento.
- **Chave das folhas perdida ou trocada:** as folhas impressas param de ser reconhecidas (o
  hash não bate). Ela fica no banco (`app_secrets`): apagar o documento, restaurar um banco
  sem ele ou definir `SHEET_TOKEN_KEY` com outro valor invalida as folhas impressas. Quem lê o
  banco consegue forjar um QR, mas já vê as notas, e enviar a folha exige o login do professor
  da prova.
