# DIDAX-COM-004 · Planos montados por recurso

O backoffice monta qualquer plano ligando e desligando recursos de um catálogo fixo, inclusive as partes do Letramento. Isso permite vender "só correção ENEM", "só fluência leitora" ou o Core sem o Gestão.

**Data:** 23/12/2026 · **Branch:** `planos-por-recurso` · **Status:** em implementação.

## Decisões do Ton (23/12/2026)

| # | Decisão |
|---|---|
| R-01 | O catálogo tem uns 12 recursos (granularidade de produto), não funcionalidades finas. |
| R-02 | Uma escola pode ter um plano avulso, sem o Core (por exemplo, só Redação ENEM). |
| R-03 | O contrato congela a lista de recursos do dia da assinatura, como já faz com o preço. Mudar o plano vale só para contratos novos. |
| R-04 | O saldo de correções segue a venda. Pacote vendido para uma parte tem saldo só dela. Pacote vendido para mais de uma parte tem saldo único. |
| R-05 | Marcar um recurso marca junto, em cadeia, o que ele precisa: Correção → Questões; Diagnóstico → Correção; Intervenções → Diagnóstico. A dependência marcada fica desabilitada, com "Necessário para …", enquanto o recurso que precisa dela estiver marcado: para soltar Questões, desmarca-se antes a Correção. Não há aviso amarelo. O backend aceita qualquer lista com pelo menos um recurso. |
| R-06 | A escolha dos recursos fica na aba **Planos**, no painel que abre ao clicar no plano, com o botão "Salvar recursos". A aba "Acessos por plano" (a matriz) foi removida. |
| R-08 | A proposta (e o contrato direto) aceita vários planos. Cada plano tem um tipo, **Principal** ou **Adicional**, e a proposta leva no máximo um principal (Core e Gestão não vão juntos). Plano antigo, sem tipo, é principal. Os preços somam: o preço por aluno e o mínimo dos planos por aluno se somam, e os planos de valor fixo entram como valor fixo mensal a mais. Os recursos são a união. O contrato guarda o valor fixo, para recalcular o mensal quando os alunos mudam. |
| R-09 | A proposta tem a opção "Cobrar implantação", marcada por padrão. Desmarcada, a implantação não entra na primeira mensalidade nem no total. |
| R-10 | Plano de Produção textual e Redação ENEM pode ser "Por correção": tem um preço por correção e um mínimo de correções por mês (1.000 por padrão, editável por plano). Na proposta, cada plano por correção recebe as correções por mês contratadas, sem aceitar menos que o mínimo, e entra no mensal como correções × preço. |
| R-11 | A franquia é mensal e o que sobra acumula. O contrato vira um pacote de correções por mês da vigência; cada pacote vale do início do seu mês até o fim do contrato, com o escopo das partes do plano. A renovação lança os pacotes da nova vigência. Encerrar antes faz vencer os pacotes do contrato no dia seguinte ao encerramento. |
| R-12 | A aba "Pacotes do Letramento" saiu, porque o Letramento é vendido como plano por correção. Na aba Letramento da escola, "Lançar pacote" virou "Liberar correções extras": quantidade, preço por correção e partes digitados, sem catálogo. Valem até o fim do contrato vigente (sem contrato, 12 meses) e são cortadas se ele for encerrado. O card de custo medido por correção foi para o formulário do plano por correção, ao lado do preço. Pacotes antigos da escola continuam valendo. |
| R-07 | A tela mostra só os 12 recursos, numa lista corrida. Não há grupos (Core, Gestão, Letramento), nem "marcar todos", nem contador, e plano novo e escola nova começam sem nenhum recurso marcado. O resumo do plano lista os recursos pelo nome. A montagem fica com quem usa. |

## Catálogo

O catálogo fica no código, porque cada bloqueio é código. O backoffice só combina os recursos e define o preço.

| Grupo | Chave | Recurso | Depende de |
|---|---|---|---|
| Core | `planejamento` | Planos de aula com IA (geração, revisão, sequência, plano anual) | — |
| Core | `avaliacoes` | Banco de questões e avaliações com IA | — |
| Core | `correcao` | Correção: caderno com QR, bolhas, discursivas com IA | `avaliacoes` |
| Core | `paineis` | Painéis e relatórios da coordenação e da direção | — |
| Gestão | `diagnostico` | Diagnóstico por habilidade BNCC e alunos em atenção | `correcao` |
| Gestão | `intervencoes` | Intervenções e recuperação com IA | `diagnostico` |
| Gestão | `materiais` | Materiais (slides e fichas) com IA | — |
| Gestão | `quiz_ao_vivo` | Quiz ao vivo com telão | — |
| Gestão | `familia_boletim` | Portal dos responsáveis, frequência e boletim | — |
| Letramento | `producao_textual` | Produção textual (rubrica comum) | — |
| Letramento | `redacao_enem` | Redação ENEM (matriz ENEM) | — |
| Letramento | `fluencia_leitora` | Fluência leitora | — |

Cadastro de turmas, alunos e professores, calendário, notificações, configurações e privacidade não são recursos. Valem para qualquer escola.

## Compatibilidade

- **Escola antiga:** se a lista gravada só tiver nomes antigos (`gestao`, `fluencia`, `engajamento`, `familia`, `vida_escolar`) ou estiver vazia, ela é lida como Core mais a expansão de cada nome antigo:
  - `gestao` vira os 5 recursos do Gestão;
  - `fluencia` vira as 3 partes do Letramento.

  A lista `nil` (escola anterior à SPEC-022) continua valendo tudo.
- **Escola nova:** precisa de pelo menos um recurso. A lista vazia é recusada, porque seria lida como "Core antigo".
- **Plano, proposta e contrato antigos:** sem lista de recursos, valem os recursos do nível (`core` ou `gestao`) mais o Letramento dos adicionais.

## Letramento por parte

- **Por rota:** `/literacy/enem/*` exige `redacao_enem`; `/literacy/reading/*`, `fluencia_leitora`. Rubricas, atividades e intervenções exigem qualquer uma das três partes.
- **Redação:** as rotas de redação (`/literacy/writing/*`) aceitam `producao_textual` ou `redacao_enem`. Dentro delas, o que decide é a rubrica: a matriz ENEM exige `redacao_enem`, e qualquer outra rubrica exige `producao_textual`.
- **Pacote de correções:** o pacote ganha um escopo (as partes que ele cobre). A correção consome só de pacote cujo escopo inclui a parte dela. Pacote sem escopo (antigo) cobre produção textual e ENEM. A fluência leitora não consome pacote (o reconhecimento de fala não é cobrado).

## Decisões de implementação (23/12/2026)

| # | Decisão | Por quê |
|---|---|---|
| I-01 | ~~Aba "Acessos por plano" com a matriz~~: substituída pela R-06. O formulário de plano mostra o seletor de recursos logo depois do nome, antes do preço. | O Ton quer escolher o que o plano tem dentro da própria aba Planos. |
| I-02 | ~~Cascata de dependências~~: substituída pela R-05 (combinação livre com aviso). | A cascata impedia combinar os recursos como o Ton queria. |
| I-03 | A proposta e o contrato direto escolhem o **plano**, não mais o nível. O plano de valor fixo também define os recursos. | O plano é a unidade de venda. Antes, o valor fechado perdia o plano na normalização. |
| I-04 | A lista de recursos se ajusta à largura disponível: 3 colunas no modal largo e 1 no painel lateral e no celular. | O painel lateral é estreito; com 3 colunas fixas, o texto ficava espremido e cortado. |
| I-05 | No app da escola, cada item de menu, rota, aba e bloco de tela inicial tem o seu recurso. A escola avulsa vê um atalho para o Letramento na tela inicial. | Sem isso, a escola "só ENEM" via planos e provas que dariam 403. |
| I-06 | A flag `literacy_writing` aparece no backoffice como "Liberar Letramento" (antes, "Produção Textual"). | Ela libera o Letramento inteiro na escola, não só a produção textual. O nome antigo induzia a erro. |
| I-07 | Na subida, a API regrava as listas no formato antigo (`[]`, `gestao`, `fluencia` e os nomes de antes) já como recursos, com uma linha de auditoria por escola. | Assim o banco fica igual ao que a API mostra. A leitura já fazia essa tradução. |

## Pendências

- Os cards de resumo da visão geral do Letramento (por exemplo, "Escrita adequada ou acima") aparecem mesmo sem a parte correspondente.
- O texto da busca do topo ("Buscar planos, avaliações, materiais…") não muda conforme os recursos.
- O cadastro de escola pelo backoffice ainda aceita `package` e `fluency` (formato antigo) além de `modules`. O backoffice novo só manda `modules`.
- Um contrato de valor fechado sem número de alunos, com recursos de IA (por exemplo, Core por valor fechado), continua sem estimativa de reserva e sem franquia automática. Isso já acontecia antes; a operação precisa definir a franquia à mão.
- A geração de temas do Letramento não desconta da franquia nem do pacote: fica limitada só pelos limites por minuto e por hora. Isso também já acontecia antes.

## Franquia de IA por recurso (23/12/2026)

| # | Decisão | Por quê |
|---|---|---|
| F-01 | A reserva de IA, que é de onde sai a franquia automática, soma o custo do professor por recurso: Planos R$ 0,66, Questões e avaliações R$ 1,49, Materiais R$ 0,24 e Quiz R$ 0,56. Os valores são do COM-001 §4.1, com 50% de folga, e ficam editáveis no backoffice. | O nível deixou de existir. Planos + Questões dão os R$ 2,15 do Core antigo; os quatro somam R$ 2,95, contra os R$ 3,00 arredondados do Gestão no documento. |
| F-02 | A correção por aluno (R$ 0,25) só entra se o plano tiver o recurso Correção. | Sem correção, a escola não gasta IA de correção. |
| F-03 | Um plano sem nenhum recurso que gaste IA da franquia (só Letramento, ou só Família e boletim) tem reserva zero e nenhuma franquia é criada. A tela do contrato diz "não se aplica" em vez do alerta de "escola sem franquia". | O Letramento é pago pelo pacote. A IA de fora do Letramento já fica bloqueada pelos recursos: as rotas exigem planejamento ou avaliações. A dica do Tuco é texto fixo, sem IA. |
| F-04 | Um registro de parâmetros salvo no formato antigo (por nível) é lido com os valores padrão por recurso. | Não dá para decompor um valor por nível editado à mão. Se alguém tinha mudado Core ou Gestão no backoffice, precisa conferir os valores por recurso depois do deploy. |
