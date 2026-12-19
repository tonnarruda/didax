# BNCC — avaliação da fonte de dados

Análise dos dois PDFs do MEC como candidatos a alimentar um catálogo de
habilidades da BNCC no banco do Didax.

Data da análise: 2026-07-29.

---

## Veredito

| PDF | Serve? |
|---|---|
| `relatorios-analiticos/BNCC-APRESENTACAO.pdf` | ❌ **Não.** É a 1ª versão, de consulta pública (2015). Taxonomia obsoleta. |
| `BNCC_EI_EF_110518_versaofinal_site.pdf` | ✅ **Sim.** É a BNCC final e completa. 1.580 itens extraídos com descrição íntegra. |

Use o segundo. O primeiro deve ser descartado.

---

## 1º PDF — descartado

`https://basenacionalcomum.mec.gov.br/images/relatorios-analiticos/BNCC-APRESENTACAO.pdf`

- 302 páginas, criado em **25/10/2015** (Adobe InDesign CC 2014).
- Marca d'água **"CONSULTA PÚBLICA"** em todas as páginas.
- Ministro da Educação na ficha técnica: **Renato Janine Ribeiro** (gestão 2015) —
  confirma que é a primeira versão submetida a consulta, não o documento
  homologado.
- Fala em **"objetivos de aprendizagem"**, não em "habilidades".
- **Zero** códigos no formato atual (`EF09MA05`, `EM13MAT101`, `EI03EF01`).
  Usa um esquema que nunca foi adotado: 1.676 códigos como `CHGE1MOA001`,
  `CNBI2MOA017`, `CHER1FOA001` — prefixados por área (LI 650, CH 462, CN 324,
  MT 241).

Semear o banco com isso produziria códigos que nenhum professor reconhece e que
não casam com material didático, sistema de avaliação ou documento curricular
nenhum. Descartado.

---

## 2º PDF — a fonte boa

`https://cdn.mec.gov.br/basenacionalcomum.mec.gov.br/images/BNCC_EI_EF_110518_versaofinal_site.pdf`

- 600 páginas, criado em **13/12/2018** (Adobe InDesign CC 14.0).
- Apesar do nome do arquivo dizer `EI_EF`, contém **as três etapas**: Educação
  Infantil, Ensino Fundamental **e Ensino Médio** (a partir da p. 490).
- Texto nativo, não digitalizado — extração direta, sem OCR.

### Detalhe técnico: o xref está corrompido

O arquivo é íntegro (`content-length` bate, `%%EOF` presente), mas o
`startxref` aponta para o meio de um objeto de conteúdo. Consequência prática:

- **`pypdf` falha** — `PdfReadError: Cannot find Root object in pdf`.
- **`pymupdf` abre normalmente** (reconstrói a tabela de referências).

Quem escrever o seeder precisa usar `pymupdf`, ou reparar o arquivo antes
(`qpdf --qdf`). Não é um download truncado — não vale a pena tentar baixar de novo.

### O que foi extraído

**1.580 itens, todos com descrição completa.** Nenhum vazio, nenhum com
cabeçalho de tabela vazado na descrição.

| Etapa | Itens | Nomenclatura |
|---|---|---|
| Educação Infantil | 93 | objetivos de aprendizagem e desenvolvimento |
| Ensino Fundamental | 1.304 | habilidades |
| Ensino Médio | 183 | habilidades |

**Ensino Fundamental, por componente:**

| Sigla | Componente | Habilidades |
|---|---|---|
| `LP` | Língua Portuguesa | 391 |
| `MA` | Matemática | 247 |
| `HI` | História | 151 |
| `GE` | Geografia | 123 |
| `CI` | Ciências | 111 |
| `LI` | Língua Inglesa | 88 |
| `EF` | Educação Física | 69 |
| `ER` | Ensino Religioso | 63 |
| `AR` | Arte | 61 |

**Ensino Médio:** `MAT` 43 · `CHS` 32 · `LGG` 28 · `CNT` 26 · `LP` 54.

**Educação Infantil**, por campo de experiência: `EF` 27 (Escuta, fala,
pensamento e imaginação) · `ET` 22 (Espaços, tempos, quantidades) · `EO` 20 (O
eu, o outro e o nós) · `CG` 15 (Corpo, gestos e movimentos) · `TS` 9 (Traços,
sons, cores e formas).

### Como o texto se apresenta no PDF

Cada habilidade é um bloco de texto próprio, no formato `(CÓDIGO) descrição`:

```
(EF15LP14) Construir o sentido de histórias em quadrinhos e tirinhas,
relacionando imagens e palavras e interpretando recursos gráficos (tipos de
balões, de letras, onomatopeias).
```

Extrair por **blocos** (`page.get_text('blocks')`), não pelo texto corrido da
página. Extraindo do texto corrido, 75 descrições absorvem a prosa introdutória
diagramada ao lado da tabela — o bloco delimita corretamente.

Duas correções necessárias no texto bruto:

1. **Hifenização de justificação** — `socie-\ndade` → `sociedade`.
   Regex: `(\w)-\s*\n\s*(\w)` → `\1\2`.
2. **Cabeçalho/rodapé recorrente** — `BASE NACIONAL COMUM CURRICULAR` e o número
   da página. Extraindo por blocos, saem em blocos separados e são ignorados
   naturalmente.

### Validação da extração

| Checagem | Resultado |
|---|---|
| Itens sem descrição | 0 |
| Descrições com cabeçalho de tabela vazado | 0 |
| Tamanho da descrição | mín 29 · mediana 166 · máx 1.500 caracteres |
| Descrições sem pontuação final | 2 (`EF67LP27`, `EF69LP28`) — conferidas manualmente, é assim no documento |

As duas menores são legítimas: `EF67LP33` "Pontuar textos adequadamente." e
`EF05MA04` "Identificar frações equivalentes."

A maior (`EF69LP06`, 1.119 caracteres) também é legítima — é uma das habilidades
de Língua Portuguesa do 6º ao 9º ano, notoriamente longas.

---

## O que **não** sai deste PDF

O código carrega etapa, ano e componente, então esses três campos vêm de graça.
Mas a estrutura curricular acima da habilidade **não** é recuperável por regex:

- **Unidade temática** (Matemática) / **prática de linguagem** (Português) /
  **unidade de conhecimento**
- **Objeto de conhecimento**
- **Competência específica** do componente

Motivo: nas tabelas da BNCC essas colunas ficam na **página esquerda do
espelho** e as habilidades na direita. Ligar uma habilidade ao seu objeto de
conhecimento exige correlacionar a posição vertical dos blocos entre duas
páginas — dá para fazer com as coordenadas que o `pymupdf` devolve, mas é
trabalho de verdade e frágil.

**Recomendação:** semear sem esses campos numa primeira versão. Etapa, ano,
componente, código e descrição já cobrem os quatro usos pretendidos:

1. validar os códigos que a IA devolve na geração do plano (BR-03);
2. alimentar o prompt com códigos candidatos ao ano e componente da aula;
3. autocompletar código no editor;
4. buscar plano por descrição de habilidade, não só pelo código.

O objeto de conhecimento é bom para o item 2 (dá contexto ao prompt), mas não é
pré-requisito.

---

## Licença

BNCC é documento oficial do MEC, publicado sob **Creative Commons
Atribuição-NãoComercial-CompartilhaIgual 4.0**. Redistribuir o texto das
habilidades dentro do produto exige atribuição ao MEC. A cláusula **NãoComercial**
merece atenção: o Didax é produto comercial. Antes de embutir a base no banco de
produção, vale confirmar com o jurídico — na prática todo sistema de gestão
escolar do país faz isso, e o MEC estimula o uso, mas a cláusula existe.

---

## Artefatos gerados nesta análise

Ficaram no scratchpad da sessão, não no repositório:

| Arquivo | Conteúdo |
|---|---|
| `bncc-todas.json` | 1.580 itens — `{código: {desc, page}}`, 402 KB |
| `bncc-ef.json` | só os 1.304 do Fundamental |
| `bncc-ei.json` | só os 93 da Infantil |

Diretório: `/private/tmp/claude-503/-Users-georgem-arruda-workspace-didax/eaba331e-ea66-4c94-9f41-3383d74c9966/scratchpad/`

Se for seguir com o catálogo, o próximo passo é um comando
`backend/cmd/seed-bncc` que lê o PDF (ou um JSON versionado no repo, melhor —
não depender do CDN do MEC em build) e popula uma coleção `bncc_skills`.
