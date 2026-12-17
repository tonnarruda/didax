# PRD — Correção de prova impressa sem IA (folha junto da prova e nota do professor na folha)

> **Experiência substituída em 16/12/2026 por `prd/correcao-unificada.md`** (um ponto de entrada, caderno com QR, IA só nas discursivas). O motor descrito aqui segue valendo onde aquele documento diz; a Área do professor (nota pintada na folha) é DEPRECATED.


## 1. Identificação

| Campo | Valor |
|---|---|
| Nome | Correção de prova impressa sem IA |
| Partes | **P1:** a folha de respostas sai junto da prova e vira o caminho padrão. **P2:** a folha ganha um campo para o professor marcar a nota de cada questão discursiva |
| Domínio | DIDAX Core: avaliações e correções |
| Base | SPEC-021 (folha de respostas com QR), SPEC-009 (correções), `prd/modelo-cobranca-assento.md` |
| Data | 16/12/2026 |
| Status | **Implementado** na branch `feat/correcao-impressa-sem-ia` (16/12/2026), com QA local. Decisões de implementação na seção 19 |

Classificação usada: **CONFIRMADO** (lido no código ou já decidido), **PROPOSTA** (recomendação deste
documento) e **PENDENTE** (decisão necessária).

## 2. Contexto e problema

Prova impressa pode ser corrigida de dois jeitos:

| Caminho | Como funciona | IA | Custo por turma de 35 |
|---|---|---|---|
| Folha com QR | O professor imprime uma folha por aluno. O Didax reconhece o aluno pelo QR e lê as bolhas sem IA (SPEC-021) | nenhuma | R$ 0 |
| Importar provas | O professor fotografa a prova, escolhe o aluno de cada foto, e o Sonnet lê a folha e corrige as discursivas | Sonnet, 2 chamadas por folha | R$ 3,47 |

Hoje a tela empurra o professor para o caminho caro (todos os itens são CONFIRMADO):

1. Em Correções, **"Importar provas"** é o botão principal. "Ler folhas com QR" é o secundário
   (`frontend/src/pages/CorrectionsPage.jsx:292-297`).
2. A folha com QR é baixada **separada** da prova: a prova sai em "Exportar prova" (DOCX ou PDF) e a
   folha em "Folhas de resposta" (`AssessmentEditorPage.jsx`, SPEC-021 seção 5). Se o professor
   esquece a folha antes de imprimir, só sobra a foto com IA.
3. A folha só lê questões objetivas. As discursivas aparecem apenas como números no rodapé
   (`backend/internal/domain/answersheet/answersheet.go:78`). A nota delas é digitada depois, aluno por
   aluno. Por isso a prova com discursiva acaba indo para a foto com IA.
4. Mesmo na foto com IA, a nota da discursiva é só sugestão: a submissão fica pendente até o
   professor revisar e salvar (decisão de 29/11/2026, `corrections/import.go:213`). O professor já é
   quem decide a nota. A IA só poupa a digitação.

**O problema:** o caminho de custo zero, que também é o mais rápido (reconhece o aluno sozinho), fica
escondido e não serve para prova com discursiva. O professor paga Sonnet por um trabalho que ele
mesmo confere depois.

## 3. Objetivo

A prova impressa, com ou sem discursivas, vai do papel à nota lançada **sem chamada de IA** e com
menos trabalho que hoje.

- Custo de IA da correção de prova impressa: de R$ 3,47 para **R$ 0** por turma.
- O professor não escolhe aluno por foto e não digita a nota das discursivas.

## 4. Justificativa de negócio

- **Margem:** a correção por foto é a maior fonte de custo de IA por professor (R$ 0,099 por folha,
  `prd/calibracao-creditos-ia.md`). Tirá-la do caminho padrão mantém o assento lucrativo mesmo com o
  professor usando tudo o que pode (ver o pior caso em `prd/modelo-cobranca-assento.md`).
- **Cota simples:** com a prova impressa fora da IA, a cota de correção só precisa cobrir a foto sem
  folha, a discursiva online e a redação.
- **Venda:** troca "a IA corrige sua prova" (custo variável, nota que o professor revisa) por "as notas
  da turma lançadas em 2 minutos, com a sua correção" (custo zero, nota do professor).

## 5. Personas envolvidas

| Persona | Papel aqui |
|---|---|
| Professor | Imprime a prova, corrige no papel, marca as notas na folha, fotografa e confere |
| Aluno | Responde na prova e marca as objetivas na folha. Não mexe na área do professor |
| Coordenação e gestão | Veem as notas lançadas nos relatórios, como hoje. Nada muda para elas |

## 6. Escopo

**P1: a folha junto da prova**
- "Exportar prova" em PDF ganha a opção de incluir a folha com QR de cada aluno da turma.
- Correções: a leitura por folha com QR vira o botão principal. A foto com IA vira a opção secundária,
  para prova aplicada sem folha.
- Aviso no editor da avaliação, ao exportar em DOCX, de que a folha se baixa à parte.

**P2: nota do professor na folha**
- Layout novo da folha (v3), com uma "Área do professor": uma linha de bolhas de nota para cada
  discursiva.
- Leitura dessas bolhas pelo mesmo leitor de marcações, com revisão quando houver dúvida.
- Lançamento automático da nota completa (objetivas e discursivas) quando a leitura não tiver
  pendência.

## 7. Fora de escopo

- Correção de discursiva **online** (aluno respondendo no app): é a P3, em outro PRD.
- Redação (Letramento): continua com IA.
- Prova exportada em DOCX com folha embutida: o DOCX é editável e a folha precisa ficar fixa. A folha
  continua sendo baixada em PDF à parte.
- Leitura do texto escrito pelo aluno na discursiva: o Didax lê só a nota que o professor marcou.
- Remover a importação por foto com IA: ela continua para prova aplicada sem folha.
- Mudanças na cota ou na cobrança: este PRD só tira volume da IA. A regra da cota fica em
  `prd/modelo-cobranca-assento.md`.

## 8. Regras de negócio

### P1

| ID | Regra | Status |
|---|---|---|
| RN-P1-01 | A exportação em PDF com folha exige uma turma. Avaliação com mais de uma turma pede a turma, como "Folhas de resposta" já faz (SC-01) | PROPOSTA |
| RN-P1-02 | O PDF com folha traz, para cada aluno da turma que recebe a avaliação (respeitando a atividade direcionada, F2-06), em ordem alfabética: **a folha de respostas primeiro e depois as páginas da prova**. Com a folha na frente, o professor recolhe e fotografa as folhas sem separá-las da prova | PROPOSTA |
| RN-P1-03 | A folha do PDF combinado é a mesma da SC-02: mesmo registro e mesmo QR. Baixar de novo não invalida as folhas já impressas | CONFIRMADO (reaproveita SC-02) |
| RN-P1-04 | A opção de incluir a folha vem **marcada por padrão** quando a avaliação tem ao menos uma questão objetiva ou, depois da P2, ao menos uma discursiva | PROPOSTA |
| RN-P1-05 | Avaliação que a folha não comporta (mais de 90 objetivas, mais de 5 alternativas, ou acima do limite de discursivas da P2) exporta a prova sem folha e explica o motivo antes do download. O download não é bloqueado | PROPOSTA |
| RN-P1-06 | Em Correções, o botão principal é "Corrigir provas impressas", que abre a leitura por folha com QR. "Prova aplicada sem folha? Importar fotos" fica como link secundário, com o selo de custo de IA que já existe (`AICost`) | PROPOSTA |
| RN-P1-07 | A leitura por folha com QR não debita créditos nem entra em cota de IA | CONFIRMADO (SPEC-021: "sem custo de crédito") |

### P2

| ID | Regra | Status |
|---|---|---|
| RN-P2-01 | A folha v3 traz a seção "Área do professor: não preencha", separada das respostas do aluno, com uma linha para cada discursiva da prova, identificada pelo número da questão na prova | PROPOSTA |
| RN-P2-02 | Cada linha tem bolhas inteiras de **0 até a parte inteira da nota máxima da questão**, mais uma bolha **"+½"**. Exemplo: questão de 2,5 pontos → bolhas 0, 1, 2 e +½ | PROPOSTA |
| RN-P2-03 | Nota lida = inteiro marcado + 0,5 se "+½" estiver marcada. Nota acima do máximo da questão vai para revisão | PROPOSTA |
| RN-P2-04 | A folha só imprime linha de nota para discursiva com nota máxima até 10 pontos e múltipla de 0,5. Fora disso, a questão sai como hoje (número no rodapé), e a nota é dada na revisão ou na tela de correção | PROPOSTA · **PENDENTE** confirmar com o Ton que questão de 1,25 ponto pode ficar fora |
| RN-P2-05 | Na dúvida, não marca (SPEC-021 princípio 1). Vão para revisão: linha **em branco** (nota esquecida **nunca vira zero**), dois ou mais inteiros marcados, bolha no meio-termo, "+½" sozinha sem inteiro, e nota acima do máximo | PROPOSTA |
| RN-P2-06 | Se toda a folha estiver legível (objetivas `recognized` ou `blank`, todas as linhas de nota `recognized`) e nítida, a submissão é lançada **concluída**, com a nota final = objetivas pelo gabarito + notas lidas das discursivas. Isso muda a SC-20, em que prova com discursiva fica pendente | PROPOSTA · **PENDENTE** aprovação do Ton (ver seção 18) |
| RN-P2-07 | A nota das discursivas lida da folha é registrada com a origem "nota do professor na folha", diferente de "IA" e de "gabarito", no histórico de notas (F0-06) | PROPOSTA |
| RN-P2-08 | A folha v2 já impressa continua sendo lida como hoje, com as discursivas pendentes. Ao contrário da troca da v1 para a v2 (SC-04), a v3 **não recusa** a v2: pode haver folha v2 impressa nas escolas | PROPOSTA |
| RN-P2-09 | Prova sem discursiva gera a folha sem a "Área do professor", com a mesma geometria da v2 | PROPOSTA |
| RN-P2-10 | Se a prova mudar depois da impressão (nota máxima de uma discursiva, inclusão ou remoção de discursiva), a regra da SC-05 continua valendo: a folha vira `layout_changed` e não pontua | CONFIRMADO (estende SC-05) |
| RN-P2-11 | A leitura por folha continua sem chamada de IA e sem crédito | CONFIRMADO (SPEC-021) |

## 9. Fluxos principais

### Fluxo A: prova impressa com objetivas e discursivas (P1 + P2)

1. O professor cria a avaliação com 10 objetivas e 2 discursivas (de 2 e de 3 pontos).
2. Em "Exportar prova", escolhe PDF e a turma 7º A. A opção "Incluir folha de respostas de cada
   aluno" já vem marcada. Ele baixa um PDF de 35 blocos: folha e prova de cada aluno.
3. Aplica a prova. O aluno marca as objetivas na folha e escreve as discursivas na prova.
4. O professor recolhe e corrige as discursivas no papel, como já faz. Em cada folha, pinta a nota de
   cada discursiva na Área do professor (exemplo: questão 11 → "1" e "+½"; questão 12 → "3").
5. Em Correções, clica em "Corrigir provas impressas", escolhe a avaliação e envia as fotos ou o PDF
   do scanner.
6. O Didax identifica cada aluno pelo QR, lê as objetivas e as notas e lança as submissões sem
   pendência como concluídas.
7. O lote mostra "33 lançadas · 2 em revisão". Na revisão, o professor vê a folha alinhada e corrige
   a leitura (por exemplo, a nota que esqueceu de pintar). Confirma e lança.

### Fluxo B: prova aplicada sem folha (exceção)

1. O professor aplicou uma prova exportada antes, ou em DOCX, sem folha.
2. Em Correções, clica em "Prova aplicada sem folha? Importar fotos", que mostra o selo de custo de IA.
3. O fluxo atual de importação por foto (SPEC-009) segue sem mudança.

### Fluxo C: só objetivas (P1)

Igual ao Fluxo A, sem a Área do professor. A nota sai final, como hoje (SC-20).

## 10. Requisitos funcionais

| ID | Requisito | Parte |
|---|---|---|
| RF-01 | A exportação em PDF aceita a opção "incluir folha de respostas" e uma turma, e gera um PDF por turma com os blocos folha + prova por aluno (RN-P1-02) | P1 |
| RF-02 | O modal "Exportar prova" mostra a opção, o seletor de turma (quando houver mais de uma) e o motivo, quando a folha não couber (RN-P1-05) | P1 |
| RF-03 | Ao baixar em DOCX, o modal avisa: "A folha de respostas com QR é baixada à parte em Folhas de resposta", com um link | P1 |
| RF-04 | A tela de Correções troca a ordem dos botões (RN-P1-06). O texto do estado vazio passa a citar primeiro "Corrigir provas impressas" | P1 |
| RF-05 | A folha v3 é gerada com a Área do professor (RN-P2-01 a P2-04, P2-09) | P2 |
| RF-06 | O leitor localiza e lê as linhas de nota pela geometria do layout v3, com os mesmos estados das objetivas (`recognized`, `blank`, `multiple`, `ambiguous`, `unreadable`) e com os preenchimentos e a confiança gravados (SC-15) | P2 |
| RF-07 | O lançamento automático segue a RN-P2-06. Com pendência, a página fica `needs_review` com o motivo `pending_items` | P2 |
| RF-08 | A revisão (SC-21) mostra as linhas de nota com botões de 0 até a nota máxima, mais "+½", e permite corrigir qualquer leitura antes de confirmar | P2 |
| RF-09 | A submissão guarda a nota de cada discursiva com a origem da RN-P2-07. A tela de correção mostra a origem em cada questão | P2 |
| RF-10 | A folha v2 continua sendo lida (RN-P2-08). Baixar de novo a folha de uma prova com discursiva gera a v3, com QR novo e um aviso de que as folhas v2 impressas continuam valendo | P2 |

## 11. Requisitos não funcionais

- **Custo:** nenhuma chamada de IA nos fluxos A e C. Isso é verificável na tabela `ai_calls`, que não
  deve registrar nada para a avaliação.
- **Desempenho:** o PDF combinado de 40 alunos com uma prova de 4 páginas sai em menos de 15 s no
  Render free. **[Palpite]** O número é estimado; o PDFium mediu 76 ms por página na leitura, mas a
  geração ainda não foi medida.
- **Memória:** a geração do PDF combinado não pode passar de 512 MB no Render free. Se passar, gerar em
  partes.
- **Precisão da leitura:** a mesma meta da SPEC-021 (99% de questões lidas sem erro, PRD 12.3) vale
  para as linhas de nota. Leitura errada com confiança alta tem tolerância zero: na dúvida, vai para
  revisão.
- **Impressão:** a folha v3 continua legível em impressora a laser monocromática e em cópia
  xerografada.

## 12. Permissões e acessos

| Ação | Quem |
|---|---|
| Exportar a prova com folha | Dono da avaliação, como hoje em "Folhas de resposta" (SC-01) |
| Enviar e revisar lote | Dono da avaliação (SPEC-021 seção 4) |
| Ver a origem da nota | Quem já vê a correção: professor dono, coordenação e gestão, conforme as permissões atuais |
| Aluno | Vê a nota final e a devolutiva, como hoje. Não vê a origem técnica da nota |

Nenhuma permissão nova é criada.

## 13. Estados e exceções

| Situação | Comportamento |
|---|---|
| Linha de nota em branco | `needs_review`, com a questão destacada. Não vira zero (RN-P2-05) |
| Aluno pintou bolha na Área do professor | Se ficar uma marca válida e o professor não perceber, a leitura aceita. **Risco aceito**, com mitigação na seção 18. Duas marcas na mesma linha (aluno e professor) vão para revisão |
| Nota acima do máximo | `needs_review` |
| A prova mudou depois da impressão | `layout_changed`, sem pontuar (SC-05) |
| Folha v2 de prova com discursiva | Lida como hoje: objetivas lançadas, discursivas pendentes |
| O aluno já tem submissão | `duplicate` (SC-22) |
| Período fechado | `needs_review`, com o motivo (SC-26) |
| A folha não comporta a prova | Exporta sem folha e explica (RN-P1-05) |
| Foto borrada | Página inteira em revisão (SC-16) |

## 14. Integrações e dependências

| Dependência | Situação |
|---|---|
| Leitor de marcações em Go (SPEC-021) | CONFIRMADO: existe. A P2 acrescenta uma região ao layout |
| Exportação da prova em PDF (`GET /v1/assessments/{id}/export`) | CONFIRMADO: existe. A P1 a junta com as folhas (SC-01) |
| **F4 da SPEC-021: medir a leitura com folhas reais** | **PENDENTE.** A leitura só foi validada com folhas sintéticas. A P2 põe a nota final na leitura, então a F4 precisa ser feita antes da P2 entrar em produção |
| Armazenamento R2 em produção | PENDENTE na SPEC-021 ("configurar o R2 no Render"). **[Não verificado]** se já está configurado |
| Histórico de notas (F0-06) | CONFIRMADO: existe. Ganha uma origem nova |

## 15. Critérios de aceite

**P1**
- O PDF exportado com folha para uma turma de N alunos tem N blocos em ordem alfabética, cada um com a
  folha do aluno seguida das páginas da prova.
- Exportar de novo gera folhas com o mesmo QR. Uma folha impressa da primeira exportação continua
  sendo reconhecida.
- Avaliação com 91 objetivas: o modal informa que a folha não cabe e o PDF sai só com a prova.
- Em Correções, o botão principal abre a leitura por folha com QR. A importação por foto aparece como
  link secundário, com o selo de custo.
- A leitura de um lote de 35 folhas não registra nenhuma chamada em `ai_calls` nem débito de crédito.
- Exportar em DOCX mostra o aviso com o link para Folhas de resposta.
- Professor que não é dono da avaliação recebe 404 ao pedir o PDF com folha.

**P2**
- Prova com discursivas de 2 e de 3 pontos gera a v3 com duas linhas: "0 1 2 +½" e "0 1 2 3 +½".
- Folha com todas as objetivas marcadas e as duas notas pintadas (1 + ½ e 3) é lançada concluída, com
  as discursivas valendo 1,5 e 3,0 e a origem "nota do professor na folha".
- Linha de nota em branco deixa a página em `needs_review` e não grava zero.
- Duas bolhas inteiras na mesma linha mandam a página para revisão.
- "+½" marcada na linha de 3 pontos com o "3" marcado (3,5 > 3) manda a página para revisão.
- Discursiva de 1,25 ponto não ganha linha na folha e fica pendente, como hoje.
- Folha v2 impressa antes da mudança continua sendo lida, com as discursivas pendentes.
- Mudar a nota máxima de uma discursiva depois da impressão faz a folha ser recusada como
  `layout_changed`.
- A revisão permite trocar a nota lida, e a troca fica no histórico, com quem revisou.
- **Falsificação:** uma folha com uma linha de nota propositalmente ilegível nunca é lançada com nota
  nessa questão. Se for lançada, o critério falhou.

## 16. Cenários de validação

1. **Folhas sintéticas:** 100 folhas v3 com notas em todas as combinações, mais perspectiva,
   desfoque, X, rasura e marca fraca. Meta: 0 leituras erradas com confiança alta.
2. **Folhas reais (F4):** 2 turmas de verdade, impressas em laser e em xerox, fotografadas com
   celulares diferentes. Medir o percentual lançado sem revisão e os erros.
3. **Teste com professores:** 3 professores corrigem uma prova real com o fluxo A. Medir o tempo
   desde o envio das fotos até as notas lançadas, comparar com a importação por foto e coletar a
   percepção do professor.
4. **Regressão:** folha v2, importação por foto, prova online e "Corrigir pelo gabarito" continuam
   funcionando como hoje.
5. **Layout:** a v3 com 0, 1, 5 e o limite de discursivas, comparada com a v2 em margens, alinhamento,
   texto cortado e sobreposição.

## 17. Métricas de sucesso

| Métrica | Meta em 60 dias de piloto |
|---|---|
| Percentual das provas impressas corrigidas pela folha com QR, em vez da foto com IA | ≥ 80% |
| Custo de IA da correção de prova impressa por turma | ≤ R$ 0,35 (só as exceções) |
| Percentual de folhas v3 lançadas sem revisão | ≥ 90% |
| Leituras de nota erradas reportadas pelo professor | 0 |
| Tempo do envio das fotos até as notas lançadas, por turma de 35 | ≤ 5 min, revisão incluída |

## 18. Riscos e pendências

### Riscos

| Risco | Mitigação |
|---|---|
| **A leitura nunca foi medida com folha real (F4 pendente).** Com a P2, um erro de leitura vira nota final errada | A F4 é pré-requisito da P2. Até lá, a P2 pode entrar lançando as discursivas como pendentes, só pré-preenchidas |
| O aluno pinta a Área do professor antes de entregar | Título "não preencha" e área visualmente separada. O professor vê as bolhas já pintadas ao corrigir. Marca dupla vai para revisão. Alternativa descartada: uma folha de notas da turma à parte, sem risco de fraude, mas o professor teria que achar a linha de cada aluno |
| O professor esquece de pintar a nota | Linha em branco vai para revisão e não vira zero (RN-P2-05) |
| Perda do argumento "a IA corrige" na venda | Validar no cenário 3 com professores. O discurso passa a ser velocidade e controle |
| Folha maior empurra prova longa para fora do limite | RN-P1-05: exporta sem folha e explica. Medir quantas provas reais passam do limite |
| O professor exporta em DOCX para editar e perde a folha | Aviso do RF-03. Medir quantas exportações são DOCX |

### Pendências

1. **PENDENTE:** aprovar a RN-P2-06, em que a nota lida da folha fecha a correção sem revisão
   obrigatória. A alternativa conservadora é lançar pré-preenchida e pendente, como hoje: custa um
   clique por aluno, mas protege enquanto a F4 não termina.
2. **PENDENTE:** limite de linhas na Área do professor (proposta: até 10 discursivas) e a
   geometria. Exige um teste do layout em A4: a linha de nota (até 12 bolhas) é mais larga que uma
   coluna de objetivas, então a área ocupa a largura toda e reduz a altura das colunas.
3. **PENDENTE:** confirmar que a discursiva com nota fora de múltiplos de 0,5 fica fora da folha
   (RN-P2-04).
4. **PENDENTE:** ordem das partes no PDF combinado: folha antes da prova (proposta) ou depois.
5. Depende da cota: a importação por foto sem folha entra na cota de correção
   (`prd/modelo-cobranca-assento.md`).

### Ordem de entrega sugerida

1. **P1** (sem dependência): botões, PDF combinado e aviso no DOCX.
2. **F4 da SPEC-021**, com folhas reais.
3. **P2** com lançamento pendente pré-preenchido.
4. Liberar o lançamento concluído (RN-P2-06) se a F4 e o piloto baterem a meta.

## 19. Decisões de implementação (16/12/2026)

Tomadas na implementação para não travar a entrega. Cada uma pode ser revista.

| Pendência ou regra | Decisão | Onde |
|---|---|---|
| Pendência 1 (RN-P2-06) | Configuração `SHEET_GRADES_FINAL`, **desligada por padrão**. Desligada, a folha com todas as notas lidas lança a correção **pendente, com as notas pré-preenchidas** e origem "folha". Ligada, a correção fecha sozinha quando todas as discursivas da prova têm nota. Ligar só depois da F4 | `internal/config`, `scans.WithGradesFinal`, `corrections.CreateFromSheet` |
| Pendência 2 (limite e geometria) | Até **10 linhas**, duas por linha. A v3 tem colunas de 22 questões (até 66 objetivas). Acima disso, a folha cai na v2, sem a Área do professor, e as discursivas voltam ao rodapé. Passo das bolhas: 6,2 mm. "+½" logo depois do último inteiro. A caixa tem a altura das linhas usadas | `domain/answersheet/layout.go` |
| Pendência 3 (RN-P2-04) | Confirmado como proposto: nota máxima até 10 e múltipla de 0,5. Fora disso, a questão fica no rodapé | `answersheet.GradeRowEligible` |
| Pendência 4 (ordem no PDF) | Folha antes da prova, para cada aluno | `scans.SheetsWithExam` |
| RF-10 (v2 já impressa) | **Mudou.** Cada aluno tem um único QR por prova, então gerar a v3 invalidaria a v2 impressa. Folha **já gerada** na v2 continua v2 enquanto as objetivas não mudarem: reimprimir não troca o QR, e as discursivas ficam pendentes como antes. Folha nova sai v3 | `scans.Sheets` (`keepV2`) |
| "Corrigir pelo gabarito" em correção vinda da folha | **Bloqueado**, com o motivo na tela. Achado na QA: como o texto da discursiva está no papel, o botão zerava as notas pintadas | `corrections.sheetGradeBlock` |
| Origem da discursiva sem linha | "professor" (antes saía "ai" com 0 ponto, sem chamada de IA). O resumo da correção só cita IA quando houve IA | `corrections.CreateFromSheet`, `correction.SummaryFromItems` |
| Revisão da linha de nota | Escala de 0 à máxima, de meio em meio ponto. A API aceita até uma casa decimal. A nota em branco nunca vira zero | `scan.Page.Review`, `ScanBatchPage` |
| Lista do modal "Corrigir provas impressas" | Inclui avaliação publicada com folha possível: objetivas **ou** discursivas com linha de nota | `ScanSheetsModal` |

### O que continua pendente

- **F4 da SPEC-021:** medir a leitura com folha impressa e fotografada de verdade. A QA usou o PDF real renderizado, com tinta, rotação, perspectiva e ruído simulados. Nessa simulação, as bolhas vazias mediram 0,09 a 0,14 de preenchimento, contra o limite de 0,18 para vazio.
- Ligar `SHEET_GRADES_FINAL` depois da F4.
- Validar com 2 ou 3 professores (cenário 3).
