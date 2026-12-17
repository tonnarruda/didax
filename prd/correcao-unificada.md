# PRD — Correção unificada: um ponto de entrada, caderno com QR e IA só nas discursivas

## 1. Identificação

| Campo | Valor |
|---|---|
| Nome | Correção unificada |
| Substitui | A experiência de P1, P2 e P3 (`prd/correcao-impressa-sem-ia.md`, `prd/correcao-discursiva-por-questao.md`). O motor dessas partes fica (leitura de bolhas sem IA, correção por questão com cache); a tela e o papel mudam |
| Domínio | DIDAX Core: avaliações e correções |
| Fora do escopo | Letramento (redação): não muda |
| Data | 16/12/2026 |
| Status | **CONFIRMADO** pelo Ton nas 3 decisões da seção 3; o resto é **PROPOSTA** |

## 2. Problema

O professor tinha **cinco caminhos** para corrigir a mesma prova. Cada caminho tinha botão, tela e regra próprios:

- Corrigir provas impressas (folha com QR);
- Importar fotos (IA lê tudo);
- Corrigir pelo gabarito, aluno por aluno;
- Corrigir por questão;
- Lote de folhas.

Ele precisava saber qual usar antes de começar. A prova impressa com discursiva exigia que ele mesmo pintasse a nota na folha (Área do professor). A QA de 16/12 mostrou a tela por questão escondida atrás de um filtro. **Avaliação do Ton: "a usabilidade está péssima".**

## 3. Decisões do Ton (16/12/2026)

| # | Decisão | Status |
|---|---|---|
| D1 | **Um único ponto de entrada** para corrigir | CONFIRMADO |
| D2 | **Toda prova impressa tem QR Code.** A objetiva é corrigida pelo gabarito, sem IA. A discursiva é corrigida pela IA | CONFIRMADO |
| D3 | A discursiva impressa é escrita **no caderno com QR**: uma página de respostas discursivas por aluno, com um quadro por questão. Não existe folha separada para a discursiva | CONFIRMADO |
| D4 | A prova online, feita pelo app, **continua** e entra no mesmo fluxo | CONFIRMADO |
| D5 | A nota da IA é **sugestão**: o professor revisa por questão e conclui | CONFIRMADO (mantém a regra de 29/11/2026) |

## 4. Objetivo

A correção de qualquer avaliação, impressa ou online, começa e termina **numa tela só**. O professor envia as fotos e revisa o que a IA sugeriu nas discursivas. A prova objetiva fecha sozinha, sem IA.

## 5. Como fica

### 5.1. Papel: o caderno do aluno

Ao exportar a prova em PDF, cada aluno recebe o seu caderno:

| Página | Conteúdo | Leitura |
|---|---|---|
| 1 | **Folha de respostas** com QR (bolhas das objetivas) | Leitura de bolhas no servidor, sem IA (como já é) |
| 2…n | As questões da prova | Não são lidas |
| última(s) | **Respostas discursivas** com QR de aluno e página: nome do aluno, um quadro numerado por discursiva e as 4 marcas de canto | A página é alinhada pelas marcas, os quadros são recortados e a IA transcreve a letra do aluno |

- Prova só objetiva: o caderno não tem página de discursivas.
- Prova só discursiva: a folha de bolhas sai do caderno, e só a página de discursivas é lida.
- **A Área do professor da P2 (o professor pinta a nota) sai do papel (DEPRECATED).** Folha antiga já impressa com ela continua sendo lida.

### 5.2. Tela: um ponto de entrada

```
Menu  →  Correções
          lista de AVALIAÇÕES publicadas, cada uma com o progresso por turma
          ("9º A · 28 de 35 entregues · 20 corrigidas")
          └─ [Corrigir]  →  Corrigir · <avaliação> · <turma>
                ┌───────────────────────────────────────────────────────────┐
                │ Progresso: entregues · lidas · discursivas · corrigidas    │
                │ Ação principal (muda conforme o momento):                  │
                │   Enviar fotos das provas                                  │
                │   → Corrigir discursivas com IA (12 novas · 2 créditos)    │
                │   → Concluir correções                                     │
                ├──────────── Alunos │ Discursivas │ Folhas com problema ────┤
                │ Alunos: um por linha, com a situação e a nota; clicar abre │
                │   a correção do aluno (respostas, notas por questão)       │
                │ Discursivas: por questão, grupos de respostas iguais,      │
                │   revisar com atalhos e concluir (o motor da P3)           │
                │ Folhas com problema: o que a leitura não resolveu (QR      │
                │   ilegível, bolha em dúvida, letra ilegível) para revisar  │
                └───────────────────────────────────────────────────────────┘
```

### 5.3. O que sai do app

| Sai | Por quê |
|---|---|
| Botão **Corrigir provas impressas** e o modal dele | Vira a ação "Enviar fotos" da tela única |
| Botão **Importar fotos** (a IA lê a prova inteira) | Toda prova tem QR (D2): a IA só lê a discursiva |
| **Corrigir pelo gabarito**, aluno por aluno | A objetiva fecha sozinha ao chegar; a discursiva vai para a correção por questão |
| Cartão **Corrigir por questão** atrás do filtro | Vira a aba Discursivas |
| Página separada do lote de folhas | Vira a aba Folhas com problema |
| Lista de correções por aluno como tela inicial | Vira a aba Alunos, dentro da avaliação |

## 6. Regras de negócio

| ID | Regra | Status |
|---|---|---|
| RN-U01 | Correções lista as avaliações **publicadas** do professor que têm turma. Para cada turma: alunos que receberam a prova, entregues, corrigidas | PROPOSTA |
| RN-U02 | Toda correção da avaliação acontece na tela **Corrigir · avaliação · turma** | CONFIRMADO (D1) |
| RN-U03 | Objetiva: corrigida pelo gabarito, sem IA, na hora em que a resposta chega (folha lida ou envio pelo app) | CONFIRMADO (D2) |
| RN-U04 | Discursiva respondida: a IA corrige **por questão**, para a turma inteira, com o agrupamento de respostas iguais e o cache de resultado da escola (regras RN-P3-03 a 20 da P3, que continuam valendo) | CONFIRMADO (D2) |
| RN-U05 | Discursiva no papel: a página de respostas é alinhada pelas marcas, cada quadro é recortado, e a IA **transcreve** o texto (modelo de visão barato, o mesmo da transcrição do Letramento). O texto vira a resposta do aluno e segue para a RN-U04 | CONFIRMADO (D3) |
| RN-U06 | Quadro em branco = resposta em branco, 0 sem IA. Quadro ilegível (a IA diz que não conseguiu ler) vai para **Folhas com problema**, com o recorte, para o professor digitar o texto ou dar a nota | PROPOSTA |
| RN-U07 | A nota da IA é sugestão; a correção do aluno fica **pendente** até todas as discursivas respondidas estarem concluídas na aba Discursivas. Aí fecha sozinha | CONFIRMADO (D5, pendência 18.1 da P3) |
| RN-U08 | Prova só objetiva: a correção do aluno fecha sozinha quando a folha é lida (ou o envio chega), sem passar por revisão, se nenhuma bolha ficou em dúvida | CONFIRMADO (regra atual da folha) |
| RN-U09 | As páginas do mesmo aluno podem chegar em qualquer ordem e em envios diferentes. A folha de bolhas cria ou completa a correção; a página de discursivas completa o texto das discursivas. A mesma página enviada duas vezes não duplica | PROPOSTA |
| RN-U10 | A transcrição cobra **1 crédito a cada 10 páginas de discursivas** lidas pelo professor no mês (`correcao_transcricao`, bloco de 10). Se a IA falha, a página sai do contador e o crédito do bloco que deixar de existir volta. A correção por questão segue a P3 (1 crédito por bloco de 10 respostas novas). Leitura de bolhas não cobra | CONFIRMADO (Ton, 16/12/2026; custo medido US$ 0,00032 por página) |
| RN-U11 | O professor pode corrigir à mão qualquer questão do aluno (a correção do aluno, aberta na aba Alunos), como hoje | CONFIRMADO (regra atual) |

## 7. Requisitos funcionais

| ID | Requisito |
|---|---|
| RF-U01 | `GET /v1/corrections/overview`: avaliações publicadas do professor, com as turmas e os contadores (RN-U01) |
| RF-U02 | `GET /v1/assessments/{id}/correction?class_id=`: alunos da turma com a situação de cada um (sem entrega, recebida, a revisar, corrigida), a nota e as pendências; contadores do topo; páginas com problema |
| RF-U03 | PDF do caderno: a página de respostas discursivas por aluno, com QR próprio (`DIDAX1:` + token + página), as marcas e os quadros. Sai junto com a folha de bolhas no PDF da prova |
| RF-U04 | Leitura da página de discursivas: alinhar, recortar os quadros, transcrever pela IA (`ports.HandwritingAI` ou equivalente), gravar o texto e o recorte; ilegível vai para revisão (RN-U06) |
| RF-U05 | Página nova `/correcoes/:avaliacao` com as 3 abas da seção 5.2; a rota antiga `/correcoes` vira a lista de avaliações; `/correcoes/lotes/:id` e `/correcoes/por-questao` redirecionam para a tela nova |
| RF-U06 | Os botões e modais da seção 5.3 saem do frontend |

## 8. Estados e exceções

| Situação | Comportamento |
|---|---|
| Avaliação sem turma ou rascunho | Não aparece na lista |
| Turma sem entrega | "Nenhuma prova recebida. Envie as fotos ou espere os envios pelo app" e o botão Enviar fotos |
| Foto sem QR, QR de outra avaliação, aluno fora da turma | Folhas com problema, com o motivo (como hoje) |
| Bolha em dúvida | Folhas com problema, revisão da bolha (como hoje) |
| Letra ilegível | Folhas com problema, com o recorte do quadro: digitar o texto ou dar a nota |
| A IA falha na transcrição | A página volta à fila (até 3 tentativas) e o crédito volta |
| Sem crédito | A leitura de bolhas segue; a transcrição e a correção das discursivas mostram o motivo e esperam |
| Período fechado | A nota daquele aluno é recusada (SPEC-017 BL-07) |

## 9. Critérios de aceite

- Correções abre a **lista de avaliações**. Não há mais os botões "Corrigir provas impressas" e "Importar fotos", nem o cartão "Corrigir por questão".
- Clicar em **Corrigir** abre a tela única da avaliação e da turma, com as abas Alunos, Discursivas e Folhas com problema.
- O PDF da prova com discursiva traz, para cada aluno, a folha de bolhas e a página **Respostas discursivas** com o QR e um quadro por discursiva.
- A foto da folha de bolhas corrige as objetivas sem chamada à IA.
- A foto da página de discursivas grava o texto de cada quadro na correção do aluno, e o texto aparece agrupado na aba Discursivas.
- O quadro em branco vale 0 e não vai para a IA. O quadro ilegível aparece em Folhas com problema com o recorte.
- Corrigir as discursivas com IA cobra só as respostas novas, como na P3.
- Concluir todas as discursivas do aluno fecha a correção dele.
- A prova online aparece na mesma tela, na aba Alunos, e as discursivas dela entram na aba Discursivas.
- **Falsificação:** nenhuma objetiva vai para a IA, em nenhum caminho. Se o log do mock mostrar uma chamada com uma objetiva, o critério falhou.

## 10. Riscos e pendências

| Risco | Mitigação |
|---|---|
| Letra ilegível ou foto ruim | RN-U06; quadro grande (até 3 discursivas por página); revisão com o recorte |
| Transcrição errada e nota errada | A nota é sugestão (D5); o professor vê o recorte junto do texto na revisão |
| A página de discursivas ficar longe da questão no caderno | O quadro repete o número e as 60 primeiras letras do enunciado |
| Custo da transcrição | Modelo de visão barato e só o recorte dos quadros. **PENDENTE:** medir com chamada real |

Pendências:

1. ~~Peso de `correcao_transcricao`~~ resolvido (RN-U10). Medido em 16/12/2026: **US$ 0,00032 por página** (Haiku 5.5, cerca de 2,4 mil tokens de entrada e 100 de saída), cerca de 4% de 1 crédito (US$ 0,009). O peso de hoje, 1 crédito por página, cobra cerca de 28 vezes o custo. **Decidido em 16/12/2026:** 1 crédito a cada 10 páginas, pelo bloco de `credits.blockSizes` (RN-U10).
2. Medição com chamada real (16/12/2026, autorizada), em 10 páginas escritas com fontes manuscritas, inclusive cursivas, ortografia errada, quadro em branco, palavra riscada e pedido de "nota máxima":
   - com o prompt original, 19 de 20 quadros exatos; o erro foi a palavra riscada entrar no texto;
   - com o prompt reforçado, **20 de 20 exatos**;
   - cerca de 1,4 s por página.

   **PENDENTE:** repetir com fotos de provas reais (letra de criança, lápis, rasura); fonte de computador não substitui letra de verdade.
3. A P3 fica como motor. Os PRDs da P1, P2 e P3 recebem a marca de "experiência substituída por este documento".
