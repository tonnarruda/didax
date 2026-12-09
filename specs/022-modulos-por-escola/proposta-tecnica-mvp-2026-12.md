# Didax: proposta técnica do MVP comercial

Data: 2026-12-08 · Responsável pela execução: Ton · Base: reunião estratégica de dezembro/2026 e leitura do código (`main`, commit `c4d8739`)

## 1. Resumo para decisão

O MVP acordado na reunião (plano de aula, correção de provas com banco de questões e painel de coordenação) **já está quase todo pronto**. Esta proposta trata só do que falta e separa esse trabalho em duas entregas:

| Entrega | Para quê | Esforço (dias de desenvolvimento) | 
|---|---|---|
| **A · Piloto em escola** | Rodar 1 a 3 escolas pequenas com segurança e cobrar por módulo | 
| **B · Venda para prefeitura** | Atender uma rede municipal (várias escolas, SAEB) | 


Já decidido:
- **Banco de questões:** uma questão é **privada** (só o autor) ou **pública** (qualquer professor do Didax tem acesso). Ver A4.
- **Dedicação do Ton:** total.
- **Módulos pagos:** portal dos responsáveis, notificações, frequência, quiz ao vivo e fluência leitora ficam fora do pacote básico. Ver A6.

Uma decisão ainda trava o trabalho e não é técnica (seção 5): se a prefeitura aplica uma prova única para toda a rede.

Estimativas em dias de desenvolvimento, com faixa. O valor alto inclui testes, ajustes de tela e uma rodada de correção depois do uso real. Nada aqui inclui o tempo de espera por insumos de terceiros (matrizes, questões, contratos).

## 2. O que já existe (não entra no orçamento)

| Pedido na reunião | Situação |
|---|---|
| Gerar e editar plano de aula (com IA e BNCC) | Pronto |
| Banco de questões com gabarito e habilidade BNCC | Pronto (individual por professor) |
| Prova montada, exportada em PDF e DOCX | Pronto |
| Correção automática por folha de respostas com QR Code (scan ou PDF) | Pronto |
| Relatórios, tabulação e diagnóstico por habilidade BNCC | Pronto |
| Painel de coordenação e de direção, comparativo entre turmas | Pronto |
| Cobertura do planejamento (% de aulas dadas) | Pronto, mas inferido pelo calendário (ver item A2) |
| Perfis professor, coordenador, diretor, administrador da escola, aluno e responsável | Pronto |


## 3. Entrega A: piloto em escola

### A1 · Infraestrutura de produção no Render: 1 a 2 dias (bloqueante)

**Problema.** [Certo] Hoje a API roda no plano gratuito do Render, que **dorme após 15 minutos** sem uso: a primeira requisição leva cerca de 1 minuto (`render.yaml`). O banco está no Atlas M0, **sem backup**. Com dados de alunos menores de idade, isso não pode atender escola pagante.

**O que fazer.**
- API num plano pago do Render, sem hibernação.
- Postgres pago no Render, com **point-in-time recovery** (restauração para qualquer momento recente), e **um teste de restauração** documentado (backup sem restauração testada não conta). O Postgres gratuito do Render não serve: não tem recuperação.
- Conferir que scans e áudios vão para o Cloudflare R2 (sem as variáveis R2_*, os arquivos somem a cada deploy).
- Alerta de indisponibilidade.
- [Provável] Rever o front na Vercel: o plano gratuito (Hobby) não permite uso comercial. As opções são o Vercel Pro (US$20/mês) ou passar o front para um site estático no Render, que é gratuito. Passar para o Render custa cerca de 1 dia, porque o front hoje usa o rewrite da Vercel para chegar à API (`frontend/vercel.json`).

**Custo mensal estimado (sem IA).**

Câmbio: US$1 = R$6,00.

| Item | Mínimo para piloto (US$) | Mínimo (R$) | Recomendado (US$) | Recomendado (R$) |
|---|---|---|---|---|
| API (Render web service) | Starter, ~US$7 (512 MB de RAM) | ~R$42 | Standard, ~US$25 (2 GB), com folga para leitura de scans e geração de PDF | ~R$150 |
| Postgres (Render, 1 GB de RAM) | ~US$19 | ~R$114 | ~US$19; subir de plano quando o uso pedir | ~R$114 |
| Armazenamento do Postgres (US$0,30/GB, 10 GB) | ~US$3 | ~R$18 | ~US$3 | ~R$18 |
| Janela de recuperação (PITR) | 3 dias, workspace Hobby, US$0 | R$0 | 7 dias, workspace Pro do Render (por usuário; conferir valor) | conferir |
| Front | Site estático no Render, US$0 | R$0 | idem, ou Vercel Pro, US$20 | R$0 ou ~R$120 |
| Cloudflare R2 (scans e áudios) | ~US$0 | ~R$0 | ~US$0 | ~R$0 |
| **Total** | **~US$29/mês** | **~R$174/mês** | **~US$50 a US$90/mês** | **~R$300 a R$540/mês** |

[Provável] Os valores do Postgres (instância de US$19 com 1 GB, armazenamento a US$0,30/GB, PITR de 3 dias no Hobby e 7 dias no Pro) estão nas páginas do próprio Render. Os valores da API (US$7 e US$25) e do workspace Pro são de memória e precisam ser conferidos em render.com/pricing. Os valores em reais não incluem o IOF de 3,5% do cartão internacional.

Fontes: [Render, preços](https://render.com/pricing) · [Render, guia de custo de Postgres gerenciado 2026](https://render.com/articles/managed-postgresql-pricing-2026) · [Render, backup e restauração de Postgres](https://render.com/articles/how-to-backup-and-restore-postgresql-databases) · [Render, Postgres vs Neon](https://render.com/articles/render-postgres-vs-neon)

### A2 · Registro de aula dada pelo professor: 3 a 5 dias

**Problema.** [Certo] Hoje o sistema considera a aula dada quando a data agendada no calendário passa (`backend/internal/app/reports/coverage.go:229-242`). O coordenador vê 100% de cumprimento mesmo se a aula não aconteceu.

**O que fazer.**
- Na aula agendada, o professor marca **dada**, **não dada** ou **remarcada**, com observação opcional.
- O percentual de cumprimento passa a contar só aulas confirmadas, e a aula vencida sem confirmação aparece como "pendente".
- Lembrete na home do professor para as aulas pendentes.
- Os dados antigos continuam com a regra atual, para o histórico não mudar.

### A3 · Importação de questões por planilha: 5 a 8 dias

**Problema.** [Provável] Não existe importação. Sem ela, o conteúdo do parceiro (pai do Igor, editoras) e o acervo do professor não entram no sistema.

**O que fazer.**
- Modelo de planilha (XLSX/CSV) para download: enunciado, tipo, alternativas, gabarito, dificuldade, disciplina, série, código BNCC e, quando existir, descritor SAEB.
- Pré-visualização com erros linha a linha antes de gravar ("linha 14: gabarito E, mas só há 4 alternativas").
- Importação em lote com relatório final e detecção de duplicadas.

**Fora desta estimativa.**
- Importar DOCX ou PDF de editora com extração por IA: **+5 a 8 dias**, com custo de IA por página. Só vale se a parceria vier nesse formato.
- Questões com imagem: **+2 a 3 dias**.

**Insumo necessário.** Um lote real de 50 a 100 questões do parceiro, para validar o modelo antes de fechá-lo.

### A4 · Questão privada ou pública: 5 a 8 dias

**Decisão.** Uma questão é **privada** (só o autor tem acesso) ou **pública** (qualquer professor do Didax tem acesso, de qualquer escola).

**Problema.** [Certo] Hoje cada questão pertence ao professor que a criou e só aparece para ele e para a gestão da escola (`backend/internal/app/questions/service.go:88-97`). As buscas filtram sempre pela escola. Por isso a questão pública pede uma consulta própria, que lê entre escolas, mas só as questões marcadas como públicas.

**O que fazer.**
- Campo de visibilidade **privada / pública** na questão, na criação, na edição e na importação (A3). O padrão é privada.
- Aba "Questões públicas" no banco e no montador de prova, com os mesmos filtros (disciplina, série, habilidade BNCC/SAEB, dificuldade).
- Quem usa uma questão pública **copia** para o próprio banco. Só o autor edita o original, e a mudança não altera prova de outra pessoa.
- A questão pública não mostra nome, e-mail nem escola do autor, só o crédito que ele escolher (exemplo: "Prof. Ana").
- Botão "reportar erro" na questão pública e, no backoffice, uma fila para despublicar. Uma questão pública errada se espalha para várias escolas.
- Aceite do termo de uso e de cessão ao tornar uma questão pública (texto vem do jurídico, item C2).

**Riscos que essa decisão traz.**
- [Provável] Uma escola pagante pode não querer que o trabalho dos seus professores fique disponível para escolas concorrentes. Mitigação: uma opção por escola, gerenciada pelo administrador, que impede os professores dela de publicar.
- Propriedade intelectual: o professor pode publicar questão copiada de livro ou de outro sistema. O termo de cessão (C2) transfere essa responsabilidade, e o "reportar" permite retirar.

### A5 · Bloqueio de reuso de questão: 1 a 2 dias (opcional para o piloto)

**O que fazer.** Mostrar, no montador de prova, onde e quando a questão já foi usada (turma e data), e oferecer um filtro "não usadas nos últimos N dias". É um aviso, não uma trava. A trava rígida por regra da escola fica para depois de vermos o uso real. Jefferson vai trazer exemplos de concorrentes para orientar isso.

### A6 · Módulos pagos e faixas de plano: 3 a 5 dias

**Decisão.** Portal dos responsáveis, notificações, frequência, quiz ao vivo e fluência leitora são **módulos pagos**, fora do pacote básico (plano de aula, banco de questões, provas, correção, relatórios e painéis).

**Por que entra na Entrega A.** Hoje esses módulos aparecem para toda escola. Sem a trava, a primeira escola que pagar pelo pacote básico leva tudo de graça, e tirar o recurso depois gera atrito.

**O que fazer.**
- Cada escola (e, depois do B1, cada rede) tem a lista de módulos contratados. O servidor bloqueia as rotas do módulo não contratado, e o menu esconde o item. Esconder só no menu não basta.
- O módulo desligado não apaga dados. Ao religar, chamadas, notas de fluência e vínculos de responsáveis voltam como estavam.
- As escolas já cadastradas (demo e testes) começam com todos os módulos ligados, para nada quebrar.
- Limite de professores ativos por faixa, com aviso ao administrador perto do limite.
- Configuração pelo backoffice, na mesma tela da cota de créditos de IA, que já existe.

**O que cada módulo entrega hoje.** A versão discutida na reunião é maior do que a existente, e a venda precisa refletir o que existe:

| Módulo | Existe hoje | Não existe (citado na reunião) |
|---|---|---|
| Frequência | [Certo] Chamada manual por turma, data e disciplina (`backend/internal/domain/attendance/attendance.go`) | Catraca, biometria, alerta ao Conselho Tutelar |
| Notificações | [Provável] Avisos dentro do app | E-mail e SMS para responsáveis (não achei envio por e-mail ou SMS) |
| Portal dos responsáveis | [Certo] Atividades e notas por disciplina, várias crianças por responsável | — |
| Quiz ao vivo | [Certo] Partida em sala com telão, celular por QR Code, geração por IA | — |
| Fluência leitora | [Certo] Existe (`frontend/src/pages/FluencyTaskPage.jsx`) | — |

As extensões (catraca, SMS, Conselho Tutelar, ônibus) seguem como módulos futuros, com estimativa própria quando houver cliente pedindo.

**Depende** do modelo de preço (item C1) para os valores, mas a estrutura serve para qualquer modelo.

## 4. Entrega B: venda para prefeitura (+17 a 36 dias)

### B1 · Rede municipal (várias escolas): 12 a 20 dias

**Problema.** [Certo] A unidade do sistema é a escola. Cada usuário pertence a uma escola só (`backend/internal/domain/identity/user.go:44-57`), os perfis param no administrador da escola (`backend/internal/domain/lessonplan/enums.go:38-52`) e cerca de 40 repositórios filtram os dados por escola. Uma secretaria de educação não tem como ver as escolas da rede juntas.

**O que fazer.**
- Cadastro de **rede** no backoffice, com as escolas vinculadas.
- Novo perfil **gestor da rede**, só leitura, que enxerga todas as escolas da rede.
- Painel da rede: comparativo entre escolas, desempenho por habilidade BNCC/SAEB, cumprimento de planejamento por escola, com desdobramento até a turma.
- Exportação dos relatórios da rede (PDF e planilha), que a prefeitura costuma exigir.

**Abordagem.** Os dados de cada escola continuam isolados como hoje. O painel da rede só lê e agrega por cima deles. Isso preserva o isolamento entre escolas feito na Onda 2 e evita mexer nos cerca de 40 repositórios, mas exige testes de permissão cuidadosos (um gestor de uma rede não pode ver outra).

### B2 · Matriz SAEB: 4 a 6 dias (depois de receber os dados)

**Problema.** [Certo] Não há nada de SAEB no código. O catálogo é só BNCC (`backend/internal/adapters/bncc/catalog.go`).

**O que fazer.**
- Catálogo de descritores SAEB de Língua Portuguesa e Matemática (5º e 9º ano do EF, 3ª série do EM), ao lado do BNCC.
- Questão marcada com descritor SAEB, na tela e na importação (A3).
- Diagnóstico e relatórios por descritor SAEB, para escola e rede.
- Sugestão de descritor por IA, do mesmo jeito que já funciona para BNCC.

**Insumo necessário (Igor).** As matrizes de referência em formato estruturado. As matrizes do INEP são públicas, mas precisamos confirmar qual versão a prefeitura usa.

### B3 · Conteúdo do parceiro no banco público: 1 a 2 dias

Usa o mecanismo do A4. O backoffice importa as questões do parceiro (pai do Igor) e das editoras como públicas, com o autor "Didax" ou o nome do parceiro, e com selo de "conteúdo curado" para separá-las das questões de professores.

Se a licença de algum conteúdo limitar quem pode usá-lo (por exemplo, só uma rede contratante), entra a restrição por rede: **+2 a 3 dias**, depois do B1. Isso depende do contrato no item C3.

### B5 · Avaliação externa da rede: 0 a 8 dias (a confirmar)

[Palpite] Prefeituras costumam aplicar uma **prova única** em toda a rede para diagnóstico, montada pela secretaria e corrigida em lote. A reunião não citou isso. Se for exigido, é preciso permitir que o gestor da rede crie a prova, distribua para as escolas e consolide o resultado. O Igor deve confirmar com o pai se os projetos em andamento pedem isso (decisão D2).

## 5. Decisões

| # | Decisão | Quem decide | Bloqueia |
|---|---|---|---|
| D1 | A prefeitura vai aplicar prova única para a rede? | Igor (consulta ao pai) | B5 e a estimativa da Entrega B |
| D2 | A Entrega B começa antes de existir prefeitura com interesse concreto? Recomendo que não: começar pela A e seguir para a B com uma rede real em vista | Todos | ordem do trabalho |

## 6. Itens fora do desenvolvimento, mas bloqueantes

| # | Item | Responsável sugerido | Bloqueia |
|---|---|---|---|
| C1 | Modelo de preço: valor do pacote básico e de cada módulo pago. Os números da reunião não fecham entre si: escola privada de 15 professores a R$3.700/mês dá R$44.400/ano, mais que a prefeitura depois da comissão (R$39.000/ano). Precisa de uma planilha com custo de IA por professor/mês, infraestrutura e comissão | Ton + Igor | A6 (valores) e propostas |
| C2 | Termo de uso e de cessão das questões importadas e publicadas (o professor declara ter direito sobre o que publica e autoriza o uso por outros professores), e contrato de tratamento de dados (LGPD) para a escola ou prefeitura | Jurídico | A4 e contrato |
| C3 | Licença por escrito do conteúdo do parceiro (pai do Igor) e das editoras: o que pode ser usado, por quanto tempo e por quais clientes | Igor | A3 com dados reais e B3 |
| C4 | Confirmar o teto de dispensa de licitação vigente em 2027. [Palpite] Os R$65.000 citados ficam perto dele; se passar, vira licitação, com prazo e documentação maiores | Jefferson / Igor | proposta à prefeitura |
| C5 | Escolas-piloto: quais, data de início e métrica de sucesso (exemplo: % de professores que registram aula toda semana, provas corrigidas por mês) | Jefferson + Igor | Entrega A |

## 7. Precificação: escola de até 50 professores a R$3.700/mês, com tudo incluído

Premissas: o preço inclui IA sem limite por professor, infraestrutura e impostos. A conta é por escola, por mês. **Câmbio: US$1 = R$6,00.** No custo da IA da escola soma-se o IOF de 3,5% do cartão internacional (US$1 = R$6,21 efetivos).

### 7.1 Custo de IA por ação

[Certo] Modelo e limite de resposta de cada tarefa (`backend/internal/adapters/ai/prompts/*.md`), com os preços da tabela do sistema (`backend/internal/domain/usage/pricing.go:33-54`):

| Ação | Modelo | Custo máximo por chamada* (US$) | (R$) |
|---|---|---|---|
| Gerar plano de aula | Sonnet 5 | até US$0,10 (até US$0,19 com o "completar") | até R$0,60 (até R$1,14) |
| Plano anual | Sonnet 5 | até US$0,17 | até R$1,02 |
| Sequência de unidade | Sonnet 5 | até US$0,09 | até R$0,54 |
| Gerar questões / prova (lote de até 10) | Sonnet 5.5 | até US$0,09 por lote | até R$0,54 por lote |
| Quiz | Sonnet 5.5 | até US$0,09 | até R$0,54 |
| Revisar plano, material, perguntas do plano, feedback | Haiku 5.5 | até US$0,005 | até R$0,03 |
| Corrigir discursiva (por prova de aluno) | Haiku 5.5 | até US$0,003 | até R$0,02 |
| Corrigir scan sem QR (por arquivo) | Haiku 5.5 | até US$0,005 | até R$0,03 |
| Chat (por mensagem) | Haiku 5.5 | até US$0,01 | até R$0,06 |
| **Correção pela folha com QR** | **sem IA** | **US$0** (`specs/021-prova-qr-code/spec.md:13`) | **R$0** |

\* [Provável] O teto considera a resposta usando todo o limite de tokens. Na média, o custo real fica abaixo disso. Os valores reais por funcionalidade estão no backoffice, aba "Calibração de Pesos".

O custo se concentra nas ações com Sonnet: plano, plano anual, sequência, questões e quiz. As demais ações quase não pesam.

### 7.2 Custo de IA por professor, por mês (só o MVP)

A conta considera só as ações do MVP:
- **Plano:** gerar plano (com as perguntas iniciais), revisar e adaptar, plano anual e sequência.
- **Avaliação:** gerar questões e montar prova.
- **Correção:** discursiva e scan sem QR. A folha com QR não usa IA.

Chat, quiz, material, feedback e recuperação ficam de fora. Ver o alerta em 7.4.

| Perfil | Uso no mês | Custo (US$) | Custo (R$) |
|---|---|---|---|
| Leve | 3 planos, 1 lote de questões | ~US$0,40 | ~R$2,40 |
| Típico | 12 planos, 4 revisões, 2 sequências, 3 lotes de questões ou provas, 60 discursivas corrigidas | ~US$1,90 | ~R$11,40 |
| Pesado | 40 planos, 15 revisões, 2 planos anuais, 5 sequências, 15 lotes de questões ou provas, 300 discursivas, 100 scans sem QR | ~US$8,40 | ~R$50,40 |

De onde vem o custo do professor típico: planos ~65%, avaliação ~15%, sequências ~10% e correção ~10%. **O plano de aula é o que pesa.**

[Palpite] Os perfis de uso são suposição: ainda não há professor real usando. Para uma escola de 50 professores:

| Cenário da escola | Composição | IA (US$) | IA (R$, sem IOF) | IA (R$, com IOF) |
|---|---|---|---|---|
| Otimista | todos no perfil típico | US$95 | R$570 | R$590 |
| **Médio** | 30% leve, 50% típico, 20% pesado | **US$138** | **R$825** | **R$854** |
| Pesado | metade típico, metade pesado | US$258 | R$1.545 | R$1.599 |

### 7.3 Resultado por escola

[Palpite] Premissas além da IA:
- **IA:** valor com IOF, coluna da direita da tabela anterior.
- **Imposto:** 15,5% (pior caso do Simples, Anexo V); no Anexo III cai para 6%.
- **Infraestrutura:** cerca de R$500 (plano recomendado da seção A1).
- **Contabilidade:** cerca de R$400.
- **Taxa de cobrança:** 1,5%.

Infraestrutura e contabilidade são custos fixos da empresa: pesam inteiros na primeira escola e se diluem a partir de 5.

**Resumo total dos custos, por mês** (Didax inteiro, R$3.700 líquidos por escola):

| | 1 escola, IA média | 1 escola, IA pesada | 5 escolas, IA média | 5 escolas, IA pesada |
|---|---|---|---|---|
| **Receita** | **R$3.700** | **R$3.700** | **R$18.500** | **R$18.500** |
| Infraestrutura (Render) | R$500 | R$500 | R$500 | R$500 |
| IA (com IOF) | R$854 | R$1.599 | R$4.270 | R$7.995 |
| Impostos (Simples, 15,5%) | R$574 | R$574 | R$2.868 | R$2.868 |
| Contabilidade | R$400 | R$400 | R$400 | R$400 |
| Taxa de cobrança (1,5%) | R$55 | R$55 | R$278 | R$278 |
| **Custo total** | **R$2.383** | **R$3.128** | **R$8.316** | **R$12.041** |
| Custo sobre a receita | 64% | 85% | 45% | 65% |
| **Sobra no mês** | **R$1.317** | **R$572** | **R$10.184** | **R$6.459** |
| Sobra no ano | R$15.804 | R$6.864 | R$122.208 | R$77.508 |

[Palpite] Com 5 escolas (cerca de 250 professores), a infraestrutura de R$500 tende a continuar suficiente. Se a API ou o banco precisarem de um plano acima, somam-se ~R$150 a R$450 por mês. Com 5 escolas, a IA vira o maior custo: de 51% a 66% do total.

O que **sobra** para o Didax por escola, por mês, depois de todos os custos (não é o custo da IA):

| R$3.700/mês | Sobra com IA média (custo R$854) | Sobra com IA pesada (custo R$1.599) |
|---|---|---|
| 1ª escola | **+R$1.317** | **+R$572** |
| A partir de 5 escolas | **+R$2.037** | **+R$1.292** |

Os R$3.700 já são o valor cobrado.

**Ponto de equilíbrio da IA:**
- **Na 1ª escola:** sobram cerca de R$2.171 para a IA, o equivalente a **~US$7 (R$43) por professor por mês**.
- **A partir de 5 escolas:** sobram cerca de R$2.891, o equivalente a **~US$9,30 (R$58) por professor por mês**.

Acima desses valores, a escola dá prejuízo. O professor típico do MVP gasta ~US$1,90, e o pesado ~US$8,40. Com 5 escolas ou mais, a margem aguenta a escola inteira no perfil pesado.

**Atenção à base do imposto.** [Provável] O Simples incide sobre o valor faturado. Se o Didax faturar a escola pelo valor cheio e repassar a comissão depois, o imposto incide sobre o valor bruto, não sobre os R$3.700. Exemplo, com comissão de 40%: bruto de ~R$6.170 e imposto de 15,5% de ~R$956, contra os R$574 desta conta. A margem cai ~R$380. A conta acima só vale se quem vende cobrar a comissão por fora, ou se o Didax faturar só os R$3.700. Confirmar com o contador.

### 7.4 O que pode mudar a conta

- **Tributos sobre o pagamento à Anthropic.** [Palpite] Pagar um serviço no exterior pode gerar tributos de importação de serviço (IRRF, CIDE, PIS/COFINS-importação, ISS), além do IOF. Se o contador confirmar, o custo da IA pode subir de 20% a 40%. **Confirmar antes de fechar o preço.**
- **Câmbio.** Cada R$0,50 a mais no dólar soma cerca de R$71 por mês à IA da escola no cenário médio, e cerca de R$133 no pesado.
- **IA fora do MVP que continua ligada.** Chat, material, feedback e recuperação usam IA e não estão nesta conta. Quiz já é módulo pago (A6). Se chat e material ficarem liberados no pacote básico, o custo deles sai da margem acima. [Palpite] O chat é o maior risco: 200 mensagens por mês custam ~US$2 (R$12) por professor. Decidir se esses recursos entram em módulo pago ou ficam desligados.
- **Uso abusivo.** Sem limite, o pior caso não é o professor pesado: é o uso automatizado ou em massa. O limite atual por escola (1.000 chamadas por hora, `specs/018-creditos-ia/spec.md` CR-08) ainda permite gastar cerca de US$100 (R$600) por hora em geração de planos.
- **Preço por professor.** R$3.700 para 50 professores dá R$74 por professor. Para 15 professores, o mesmo preço dá R$247.

### 7.5 Recomendação

1. **"Ilimitado" com uso justo.** Sem bloqueio para o professor, mas com uma cláusula de uso justo no contrato e um alerta no backoffice quando um professor passar de US$15 (R$90) no mês. [Certo] O sistema já tem o modo "sombra" (`backend/internal/domain/school/school.go`, `CreditsShadow`), que registra e debita sem bloquear nunca. É exatamente o modo para o piloto.
2. **Medir antes de fechar o preço.** As 4 a 6 semanas de piloto dão o custo real por professor e confirmam se o perfil de uso está perto do típico ou do pesado.
