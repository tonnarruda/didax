# SPEC-002 — Plano de Aula

- **Fonte:** [prd/plano-aula.md](../../prd/plano-aula.md) (PRD-002 v1.0)
- **Módulo:** Portal do Professor / Plano de Aula
- **Escopo desta spec:** backend (Go + MongoDB)
- **Status:** Approved for implementation

Cada requisito tem um ID estável. Código e testes referenciam esses IDs; a
cobertura está em [traceability.md](traceability.md).

---

## 1. Glossário

| Termo | Definição |
|---|---|
| **Plano** | Documento de planejamento de uma aula (agregado raiz deste módulo). |
| **Versão** | Snapshot imutável do plano após cada alteração (PRD §11). |
| **Ator** | Usuário autenticado: `professor`, `coordenador` ou `administrador`. |
| **Tenant** | Escola. Todo plano pertence a exatamente um tenant. |
| **Lixeira** | Estado `trashed`; o plano é purgado 30 dias depois (PRD §18). |
| **Wizard** | Formulário de coleta de contexto para geração por IA (PRD §7). |

---

## 2. Estados do plano

```
                    ┌──────────► archived ──────────┐
                    │  (arquivar)  │  (desarquivar)  │
                    │              ▼                 ▼
  (criar) ──► draft ┼──────────► published ──────────┤
                    │  (publicar)                    │
                    ▼                                ▼
                 trashed ◄───────────────────────────┘
                (excluir)
                    │
                    │ restaurar ──► volta ao estado anterior
                    │
                    └─ 30 dias ──► purgado (plano removido, versões preservadas)
```

| ID | Regra de transição |
|---|---|
| **ST-01** | Todo plano nasce em `draft`. |
| **ST-02** | `draft → published` via aprovação da coordenação ou publicação direta do administrador (PM-09). `published → draft` não é permitido. |
| **ST-03** | `draft` e `published` podem ir para `archived` e voltar ao estado de origem. |
| **ST-04** | Qualquer estado pode ir para `trashed`. Restaurar devolve ao estado de origem. |
| **ST-05** | Um plano `trashed` não é editável, publicável, duplicável nem exportável. É o único estado a partir do qual a exclusão definitiva é permitida (FR-37). |
| **ST-06** | Um plano `archived` é somente leitura: aceita desarquivar, duplicar, exportar e excluir; rejeita edição, publicação e ações de IA. |

---

## 3. Requisitos funcionais

### 3.1 Criação

| ID | Requisito | Origem |
|---|---|---|
| **FR-01** | Criar plano manualmente, com editor vazio ou parcialmente preenchido. Apenas o título é obrigatório. | §6 Fluxo 2 |
| **FR-02** | Gerar plano por IA a partir do wizard. A IA devolve a estrutura completa (§8); o plano é criado em `draft` com `origin=ai`. | §6 Fluxo 1 |
| **FR-03** | Duplicar plano existente: copia informações e conteúdo, zera versionamento, define `origin=duplicate` e `source_plan_id`, e atribui o ator como dono. | §6 Fluxo 3 |
| **FR-04** | O wizard aceita: disciplina, ano/série, assunto (tema), habilidades BNCC (opcional), objetos de conhecimento, objetivos de aprendizagem, duração, metodologia, idioma do material, anexos (metadados) e flag de busca na web. Disciplina, série e assunto são obrigatórios. | §7 |

### 3.2 Estrutura do plano

| ID | Requisito | Origem |
|---|---|---|
| **FR-05** | Informações gerais: título, disciplina, série, professor (dono), turmas, tempo previsto em minutos. | §8 |
| **FR-06** | Objetivos: lista de objetivos de aprendizagem. | §8 |
| **FR-07** | Competências BNCC: lista de pares `{código, descrição}`. | §8 |
| **FR-08** | Habilidades BNCC: lista de pares `{código, descrição}`. | §8 |
| **FR-09** | Conteúdo programático, metodologia, observações: texto livre. | §8 |
| **FR-10** | Desenvolvimento da aula: etapas ordenadas com nome, duração e descrição. O nome da etapa é livre (ex.: Introdução, Desenvolvimento, Prática, Discussão, Encerramento). | §8 |
| **FR-11** | Recursos: lista. Avaliação: lista de critérios. Atividades: lista com título, descrição e duração. | §8 |
| **FR-12** | Tarefa de casa: texto opcional. | §8 |

### 3.3 Edição e versionamento

| ID | Requisito | Origem |
|---|---|---|
| **FR-13** | Editar plano por atualização parcial: campos ausentes no payload permanecem inalterados. | §9 |
| **FR-14** | Toda alteração que muda informações ou conteúdo cria uma nova versão numerada sequencialmente a partir de 1. | §11 |
| **FR-15** | Listar versões de um plano e recuperar uma versão específica pelo número. | §11 |
| **FR-16** | Restaurar uma versão: o conteúdo restaurado passa a ser o atual **e gera uma nova versão** (a restauração é ela mesma uma alteração). | §11 |
| **FR-17** | Comparar duas versões, devolvendo os campos que diferem com valores antes/depois. | §11 |
| **FR-18** | Edição concorrente é detectada por número de versão esperado: se o cliente enviar um `expected_version` desatualizado, a escrita é rejeitada. | §22 (edição em tempo real) |

### 3.4 Organização, busca e ciclo de vida

| ID | Requisito | Origem |
|---|---|---|
| **FR-19** | Listar planos com filtros combináveis: disciplina, série, turma, ano, favoritos, compartilhados comigo, status, origem. | §12 |
| **FR-20** | Buscar por texto livre em título, conteúdo programático, tema, objetivos, e por código de competência/habilidade BNCC. | §13 |
| **FR-21** | Listagem paginada e ordenada por última atualização (mais recente primeiro). | §12 |
| **FR-22** | Marcar/desmarcar plano como favorito. | §12 |
| **FR-23** | Arquivar e desarquivar plano. | §18 |
| **FR-24** | Excluir plano envia para a lixeira; restaurar da lixeira devolve ao estado anterior. | §18 |
| **FR-25** | Planos na lixeira há mais de 30 dias são purgados; as versões são preservadas. | §18 |
| **FR-26** | Indicar se o professor está no primeiro acesso ao módulo (nenhum plano próprio, incluindo lixeira) para disparar o onboarding. | §17 |
| **FR-37** | Excluir em definitivo um plano que está na lixeira, apagando o documento **e** todo o seu histórico de versões, sem esperar os 30 dias. Também é possível esvaziar a lixeira de uma vez. | Pedido do produto |

### 3.5 Compartilhamento e exportação

| ID | Requisito | Origem |
|---|---|---|
| **FR-27** | Compartilhar plano com outro professor, com uma turma ou com a escola, em modo `view` ou `edit`. | §15 |
| **FR-28** | Revogar um compartilhamento. | §15 |
| **FR-29** | Um plano compartilhado em modo `edit` é editável pelo destinatário; em modo `view`, apenas legível. | §15, §19 |
| **FR-30** | Exportar plano em `json`, `markdown` e `html`. | §14 |

### 3.6 Funcionalidades de IA

| ID | Requisito | Origem |
|---|---|---|
| **FR-31** | Aplicar ação de IA sobre o plano (ou sobre uma seção específica), gerando nova versão. Ações que reescrevem: `rewrite`, `simplify`, `harden`, `adapt_adhd`, `adapt_asd`, `adapt_low_literacy`, `shorten`, `lengthen`. | §10 |
| **FR-32** | Ações de IA que inserem conteúdo: `insert_dynamic`, `insert_practical_activity`, `insert_group_activity`, `generate_exercises`, `generate_rubric`, `generate_materials_list`, `generate_homework`. | §10 |
| **FR-33** | `generate_slides` e `generate_assessment` produzem artefatos de outros módulos. O plano não é alterado; a resposta devolve um *handoff* com o payload-semente para o módulo de destino. | §10, §24 |
| **FR-34** | Falha ou timeout da IA devolve erro marcado como retentável, sem alterar o plano. | §17 |

### 3.6.1 Plano anual e plano a partir de livro

| ID | Requisito | Origem |
|---|---|---|
| **FR-38** | O plano tem um **tipo**: `aula` (o de sempre) ou `anual` (plano com períodos). O tipo é escolhido no início do assistente e não muda depois. Planos anteriores, sem o campo, valem como `aula`. O assistente oferece cinco opções separadas: **Aula**, **Bimestre**, **Trimestre**, **Semestre** e **Ano**. As quatro últimas são `anual`, com o alcance em `period_number` (FR-39). | Pedido do produto |
| **FR-39** | O plano com períodos guarda a divisão do ano (`period_kind`: 4 bimestres, 3 trimestres ou 2 semestres), o **alcance** (`period_number`: 0 = o ano inteiro; n = só o n-ésimo período, ex.: plano do 2º bimestre, com um único período), aulas por semana e, em cada período, unidades (título, conteúdos, habilidades BNCC, aulas previstas, metodologia) e a avaliação do período. Objetivos, competências, recursos e observações ficam nos campos gerais do plano. O alcance nasce na geração e o editor não o altera. | Pedido do produto |
| **FR-40** | Gerar plano com períodos com IA a partir de disciplina, série, alcance e aulas por semana. No plano de um período, o professor escolhe o tipo e qual período (1º–4º bimestre, 1º–3º trimestre, 1º–2º semestre). No plano do **Ano**, o professor não escolhe a divisão: vale a do calendário da escola (4 períodos = bimestre, 3 = trimestre) e, sem calendário ou com outra quantidade de períodos, bimestre. O assunto vira foco opcional. A IA devolve todos os períodos pedidos (um só, no plano de um período) com ao menos uma unidade, e a estrutura do ano (tipo de período, aulas por semana, nomes e datas) é imposta pelo sistema, não pela IA. | Pedido do produto |
| **FR-41** | Editar, versionar, duplicar e exportar (JSON, Markdown, HTML/impressão) o plano anual. O PATCH substitui a divisão do ano inteira; plano de aula não aceita divisão anual. | Pedido do produto |
| **FR-42** | O relatório de cobertura BNCC mostra **planejado x coberto**: as habilidades que o plano anual publicado da turma prevê para o bimestre e quais já apareceram em aulas publicadas. O plano anual não conta como aula dada. Contam o plano do ano e os planos de um período. O período vale para o bimestre em que cai o meio das suas datas; o semestre, maior que o bimestre, vale nos bimestres cujo meio cai dentro dele. Sem datas, pela posição no ano: bimestre n; semestre n nos bimestres 2n-1 e 2n; trimestre sem datas não conta. | Pedido do produto |
| **FR-43** | Gerar avaliação ou slides a partir do plano anual usa o ano inteiro: habilidades de todas as unidades, roteiro "período · unidade" e os conteúdos. | Pedido do produto |
| **FR-44** | Os períodos do plano usam os nomes e as datas do calendário escolar (SPEC-017) quando a divisão bate com a da escola; senão, nomes padrão e sem datas. **Semestre** não existe no calendário: as datas são derivadas dele. Com número par de períodos, cada semestre junta uma metade, respeitando as bordas da escola; com número ímpar, o ano letivo é partido ao meio pelas datas. Calendário indisponível não impede a geração. | Pedido do produto |
| **FR-45** | Gerar plano (de aula ou anual) a partir de um **resumo de livro**: texto colado (até 60 mil caracteres) e/ou PDF (até 12 MB, conferido pelos bytes). O PDF vai à IA como documento e **não é guardado**; só o nome fica no plano. O conteúdo do livro é tratado como referência, nunca como instrução. | Pedido do produto |
| **FR-46** | Filtrar a lista de planos por tipo (`?kind=aula|anual`). O filtro `anual` traz os planos do ano e de período. O card mostra o selo do alcance ("Anual", "Bimestre", "Trimestre" ou "Semestre") e a organização ("4 bimestres" ou "2º semestre") no lugar da duração. | Pedido do produto |
| **FR-47** | No plano anual, as ações de IA ficam restritas a reescrever, simplificar, aprofundar, encurtar, ampliar e às adaptações (TDAH, TEA, baixa alfabetização), aplicadas ao ano inteiro, sem mudar a estrutura do ano. As demais (inserir dinâmica, atividade, exercícios, rubrica, tarefa) são recusadas. | Pedido do produto |

### 3.7 Eventos analíticos

| ID | Requisito | Origem |
|---|---|---|
| **FR-35** | Emitir os eventos: `lesson.created`, `lesson.generated_ai`, `lesson.saved`, `lesson.updated`, `lesson.deleted`, `lesson.exported`, `lesson.shared`, `lesson.duplicated`, `lesson.restored`, `lesson.version_restored`. | §20 |
| **FR-36** | Falha na emissão de evento analítico nunca falha a operação de negócio. | §20 |

---

## 4. Regras de negócio

| ID | Regra | Origem |
|---|---|---|
| **BR-01** | Apenas `professor` e `administrador` podem criar planos. | §18, §19 |
| **BR-02** | `coordenador` visualiza todos os planos do seu tenant. | §18 |
| **BR-03** | A IA sempre considera a BNCC: uma geração cujo resultado não traga ao menos uma competência **e** uma habilidade é rejeitada como inválida. | §18 |
| **BR-04** | Histórico de versões nunca é apagado por **edição** nem por **exclusão para a lixeira**. Restaurar uma versão cria versão nova em vez de sobrescrever. | §18 |
| **BR-04a** | A **exclusão definitiva** apaga o histórico junto com o plano — tanto a manual (FR-37) quanto a automática após 30 dias (FR-25). Ver §10. | Pedido do produto |
| **BR-05** | Planos podem ser duplicados por qualquer ator que possa visualizá-los. | §18, §19 |
| **BR-06** | Planos podem ser arquivados apenas por quem pode editá-los. | §18 |
| **BR-07** | Exclusão envia para a lixeira, com purga após 30 dias. | §18 |
| **BR-08** | Todo plano é escopado a um tenant; nenhum ator acessa plano de outro tenant, qualquer que seja o papel. | §19 (implícito) |
| **BR-09** | Versões são imutáveis: não há edição nem exclusão de versão. | §11 |

---

## 5. Permissões

Matriz efetiva (`✓` permitido, `—` negado). "Próprio" = `owner_id` é o ator.
A matriz vale para um plano que o ator enxerga; o rascunho não enviado fica fora
da visão de coordenação e direção (PM-07). Ela está codificada em
`TestPermissionMatrix` (`domain/lessonplan/matrix_test.go`): mudou aqui, muda lá.

| Ação | Professor (próprio) | Professor (compartilhado `edit`) | Professor (compartilhado `view`) | Professor (de outro) | Coordenador | Direção | Administrador |
|---|:--:|:--:|:--:|:--:|:--:|:--:|:--:|
| Criar | ✓ | — | — | — | — | — | ✓ |
| Visualizar | ✓ | ✓ | ✓ | — | ✓¹ | ✓¹ | ✓ |
| Editar, IA, restaurar versão | ✓ | ✓ | — | — | — | — | ✓ |
| Enviar para aprovação | ✓ | ✓ | — | — | — | — | ✓ |
| Aprovar ou devolver | — | — | — | — | ✓ | — | ✓ |
| Publicar direto, sem revisão | — | — | — | — | — | — | ✓ |
| Arquivar / desarquivar | ✓ | ✓ | — | — | — | — | ✓ |
| Excluir / restaurar | ✓ | — | — | — | — | — | ✓ |
| Duplicar | ✓ | ✓ | ✓ | — | — | — | ✓ |
| Compartilhar | ✓ | — | — | — | ✓ | — | ✓ |
| Exportar | ✓ | ✓ | ✓ | — | ✓ | ✓ | ✓ |
| Favoritar | ✓ | — | — | — | — | — | —² |

¹ Exceto rascunho não enviado para aprovação (PM-07). Sobre esse plano,
coordenação e direção não têm nenhuma capacidade.
² O favorito é um campo do plano, então só o autor marca (decisão D4), inclusive
quando quem tenta é o administrador.

| ID | Requisito |
|---|---|
| **PM-01** | Criar exige papel `professor` ou `administrador`. |
| **PM-02** | Professor visualiza planos próprios e os compartilhados com ele (direto, por turma ou por escola). |
| **PM-03** | Coordenador visualiza, aprova ou devolve, compartilha e exporta os planos do tenant (ou só os dos professores das turmas dele, quando tem turmas atribuídas, F1-01b); não cria, edita, duplica, arquiva nem exclui. |
| **PM-04** | Administrador tem acesso total dentro do tenant, exceto favoritar plano de outro autor. |
| **PM-05** | Exclusão e restauração são exclusivas do dono e do administrador. |
| **PM-06** | Acesso a plano de outro tenant devolve *não encontrado* (não *proibido*), para não revelar existência. |
| **PM-07** | Coordenação e direção não enxergam rascunho que o professor ainda não enviou para aprovação (`status = draft` e `awaiting_review = false`): ele não aparece em listagem, busca, home nem relatório, e o acesso direto devolve *não encontrado*, como PM-06. Enviado, aparece como "Em aprovação". Devolvido para revisão, volta a ficar só com o autor até ser reenviado. O administrador não tem essa restrição. Ver §11. |
| **PM-08** | Direção só lê: visualiza e exporta os planos do tenant; nenhuma outra ação. |
| **PM-09** | Publicar passa pela coordenação: o professor (dono ou com compartilhamento `edit`) envia para aprovação, e a coordenação aprova (publica) ou devolve com comentário obrigatório. Publicar direto, sem revisão, é exclusivo do administrador. |

---

## 6. Erros

Toda falha devolve `{"error": {"code", "message", "retryable", "details"?}}`.

| Código | HTTP | Quando |
|---|---:|---|
| `validation_failed` | 422 | Payload inválido; `details` lista campo e motivo. |
| `unauthenticated` | 401 | Credencial ausente ou inválida. |
| `forbidden` | 403 | Ator visível ao plano, mas sem permissão para a ação. |
| `not_found` | 404 | Plano inexistente, purgado, ou de outro tenant (PM-06). |
| `conflict` | 409 | Transição de estado inválida (ST-02..ST-06). |
| `version_conflict` | 409 | `expected_version` desatualizado (FR-18). |
| `ai_unavailable` | 503 | IA falhou ou expirou; `retryable=true` (FR-34). |
| `ai_invalid_output` | 502 | IA respondeu fora do contrato ou sem BNCC (BR-03). |
| `unsupported_export_format` | 422 | Formato de exportação não suportado. |
| `internal` | 500 | Falha não classificada. |
| `rate_limited` | 429 | Cota de IA por `sub`+tenant; `retryable=true`. |

---

## 7. Critérios de aceite

Derivados de PRD §22. Cada um é coberto por teste automatizado.

| ID | Critério | Verifica |
|---|---|---|
| **AC-01** | Professor cria plano manualmente. | FR-01, BR-01 |
| **AC-02** | Professor cria plano com IA a partir do wizard. | FR-02, FR-04 |
| **AC-03** | A geração por IA preenche automaticamente competências e habilidades da BNCC. | FR-07, FR-08, BR-03 |
| **AC-04** | Plano pode ser salvo como rascunho. | ST-01, FR-13 |
| **AC-05** | Plano pode ser publicado. | ST-02 |
| **AC-06** | Plano pode ser exportado. | FR-30 |
| **AC-07** | Plano pode ser duplicado. | FR-03 |
| **AC-08** | Histórico de versões funciona: listar, recuperar, restaurar e comparar. | FR-14..FR-17 |
| **AC-09** | Escritas concorrentes não se sobrescrevem silenciosamente. | FR-18 |
| **AC-10** | Plano é recuperável da lixeira por 30 dias e purgado depois. | FR-24, FR-25, BR-07 |

---

## 8. Casos de teste

### 8.1 Funcionais (PRD §23)

`TC-F01` criar manual · `TC-F02` criar com IA · `TC-F03` editar existente ·
`TC-F04` salvar rascunho · `TC-F05` publicar · `TC-F06` duplicar ·
`TC-F07` restaurar versão · `TC-F08` exportar markdown · `TC-F09` exportar html ·
`TC-F10` compartilhar · `TC-F11` arquivar · `TC-F12` restaurar da lixeira ·
`TC-F13` favoritar · `TC-F14` filtrar e buscar · `TC-F15` comparar versões ·
`TC-F16` ação de IA sobre seção · `TC-F17` handoff de outro módulo ·
`TC-F18` onboarding de primeiro acesso.

### 8.2 Negativos (PRD §23)

`TC-N01` falha da IA → `ai_unavailable`, plano intacto ·
`TC-N02` timeout na geração → `ai_unavailable` ·
`TC-N03` IA sem BNCC → `ai_invalid_output` ·
`TC-N04` formato de exportação inválido → `unsupported_export_format` ·
`TC-N05` usuário sem permissão → `forbidden` ·
`TC-N06` excluir plano inexistente → `not_found` ·
`TC-N07` restaurar versão inexistente → `not_found` ·
`TC-N08` compartilhar sem permissão → `forbidden` ·
`TC-N09` editar plano arquivado → `conflict` ·
`TC-N10` editar plano na lixeira → `conflict` ·
`TC-N11` `expected_version` desatualizado → `version_conflict` ·
`TC-N12` acesso cross-tenant → `not_found` ·
`TC-N13` coordenação ou direção abre rascunho não enviado → `not_found`.

---

## 10. Mudança de regra: BR-04 e a exclusão definitiva

A versão 1.0 desta spec dizia, seguindo o PRD §18, que **"histórico de versões
nunca é apagado"** — sem qualificação. Ao implementar FR-37 (excluir de vez os
dados dos planos na lixeira), a regra como escrita entrou em conflito com o
pedido: se o histórico sobrevive, o conteúdo continua no banco e a exclusão não
é exclusão.

A regra foi então dividida:

| | Apaga histórico? | Por quê |
|---|:--:|---|
| Editar um plano | não | BR-04 existe para proteger contra perda por edição. Restaurar versão cria versão nova. |
| Excluir para a lixeira (FR-24) | não | É reversível por 30 dias; apagar o histórico aqui destruiria a restauração. |
| Excluir em definitivo (FR-37) | **sim** | É um pedido explícito e irreversível de apagar os dados. Manter o histórico faria a operação mentir. |
| Purga automática após 30 dias (FR-25) | **sim** | Mesma semântica da manual. Ter dois significados de "purgar" no mesmo módulo seria uma armadilha — e o caminho automático guardaria conteúdo para sempre, que é justamente o problema que FR-37 resolve. |

Consequência prática: depois de FR-37, `lesson_plan_versions` deixa de ser
estritamente append-only. `DeleteVersions` é a única operação que apaga versão, e
existe só para servir a purga.

---

## 11. Mudança de regra: rascunho é do professor (PM-07)

Até dezembro de 2026, PM-03 dava à coordenação a visão de qualquer plano do
tenant, inclusive rascunhos em elaboração. A direção herdava a mesma visão. Na
prática, o coordenador via o trabalho do professor pela metade e podia aprovar
um rascunho que o professor nunca tinha enviado.

Regra nova: o rascunho só sai do professor quando ele o envia para aprovação.

| Situação do plano | Professor (dono) | Coordenação e direção |
|---|:--:|:--:|
| Rascunho não enviado | vê | **não vê** |
| Em aprovação (`awaiting_review`) | vê | vê; a coordenação aprova ou devolve |
| Devolvido para revisão | vê, com a devolutiva | **não vê** até o reenvio |
| Publicado, arquivado, na lixeira | vê | vê |

Consequências:

- **Aprovação:** a coordenação não aprova mais rascunho não enviado. O fluxo é
  sempre enviar → aprovar ou devolver.
- **Devolver:** depois de devolver, o plano some para o coordenador; a tela
  volta para a lista em vez de recarregar o plano.
- **Onde a regra vive:** em dois lugares que precisam concordar:
  `Plan.Can` (`domain/lessonplan/permissions.go`) e o filtro de listagem do
  Mongo (`listFilter` em `adapters/mongo/repo.go`). Fundir os dois exigiria
  paginar em memória. O teste `TestCoordinationDraftVisibilityMatchesCan`
  confere, para cada combinação de status e envio, que os dois e o memrepo dão
  a mesma resposta.
- **Telas:** para coordenação e direção, a lista de planos tem só as abas
  Todos, Em aprovação e Publicados.

---

## 9. Fora de escopo (declarado)

Itens do PRD deliberadamente **não** implementados nesta iteração, com motivo:

| Item | Motivo |
|---|---|
| Exportação PDF / Word / Google Docs (§14) | Exige serviço de renderização (headless browser ou LibreOffice) e credenciais Google. A exportação entrega `json`, `markdown` e `html` — o HTML é a entrada do renderizador quando ele existir. |
| Upload de arquivos, imagens e vídeos do editor (§9) | Requer decisão de storage (S3/GCS) e política de mídia, ainda não definida. O backend persiste referências em texto/blocos. |
| Coautoria em tempo real (§24) | Melhoria futura. FR-18 entrega a detecção de conflito que é pré-requisito dela. |
| Marketplace (§15, §24) | Melhoria futura. |
| Catálogo BNCC autoritativo | A IA devolve código + descrição; não há validação contra uma base BNCC porque essa base ainda não existe no produto. BR-03 valida presença, não veracidade. |
