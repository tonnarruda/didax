# Tarefas · Acessos por perfil e gestão da aprendizagem

Ordem de implementação do [PRD](prd-acessos-e-gestao-da-aprendizagem.md). As regras (F02-1, F03-2 etc.) estão lá e não são repetidas aqui.

**Criado em:** 28/12/2026 · **Andamento:** blocos 1, 2 e 4 concluídos; nos blocos 3 e 5 falta só o leitor de tela (3.7 e 5.7) e, no 5, a comparação de originalidade com a tela do concorrente (5.8)

## Como usar

- Cada bloco numerado é uma entrega: uma branch e um PR.
- Só comece um bloco quando os que estão em "Depende de" estiverem na `main`.
- Marque `[x]` quando a tarefa estiver testada, e não quando o código estiver escrito.
- **Pare ao fim da fase 1.** Mostre a uma escola antes de seguir para a fase 2.

## Visão geral

| Ordem | Entrega | PRD | Depende de | Tamanho | Trava |
|---|---|---|---|---|---|
| 1 | Termos e critérios únicos | F-04 | — | M | — |
| 2 | Cálculo de alunos sem intervenção | F-02 | 1 | M | — |
| 3 | Alunos sem intervenção nas telas da gestão | F-02 | 2 | M | D-2 |
| 4 | Próximo passo: regras no servidor | F-03 | 2 | G | — |
| 5 | Próximo passo: tela do professor | F-03 | 4 | M | — |
| — | **Parada: validar com uma escola** | | 3 e 5 | | |
| 6 | Uma conta, várias escolas | F-13 | parada | G | — |
| 7 | Importar prova por planilha | F-05 | parada | G | Formato da planilha |
| 8 | Efeito das intervenções | F-06 | 2 | M | — |
| 9 | Conteúdo pronto na Biblioteca | F-07 | 3 | G | D-7 |
| 10 | Rede: contrato da mantenedora | F-08 | parada | G | D-11, D-12 |
| 11 | Rede: gestor e acesso | F-08 | 6, 10 | G | D-5 |
| 12 | Rede: painel | F-08 | 1, 2, 11 | G | — |
| 13 | Fase 3 | F-09 a F-12 | conforme o item | — | Ver fase 3 |

Tamanho é relativo: M cabe em um PR revisável; G provavelmente precisa ser dividido.

**Se aparecer uma rede interessada,** 10, 11 e 12 passam para antes do 7.

**O bloco 6 precisa entrar antes da primeira escola real em produção.** Se o contrato sair antes da parada, ele passa para o começo da fila.

---

## Fase 1

### 1. Termos e critérios únicos (F-04)

"Em atenção" e "precisa de apoio" aparecem hoje em pelo menos 20 arquivos, ora pela nota, ora pela habilidade.

- [x] 1.1 Listar cada uso de "em atenção" e "precisa de apoio" e classificar: nota, habilidade ou Letramento.
- [x] 1.2 Aprovar com o Ton a lista de termos antes de trocar qualquer texto.
- [x] 1.3 Criar em `frontend/src/lib/` um ponto único com nome, explicação e base de cada indicador, com teste.
- [x] 1.4 Trocar os textos do servidor: `analytics/management.go`, `report.go`, `compare.go` e `reports/service.go`, em `backend/internal/app/`.
- [x] 1.5 Trocar os textos das telas: `IndicatorsDashboard`, `ReportsPage`, `DiagnosisPage`, `ManagementPage` e `HomeDirectorPage`.
- [x] 1.6 Mostrar base, período e explicação em cada indicador (F04-3).
- [x] 1.7 Conferir que a marca de amostra pequena aparece em todas essas telas (F04-5).
- [x] 1.8 Criar o teste que compara tela inicial, Diagnóstico, Gestão e PDF com os mesmos dados (F04-4).

**Pronto quando:** o teste 1.8 falha se um dos cálculos for alterado de propósito, e nenhum "em atenção" aparece sem critério.

**Cuidado:** muda texto e explicação, não o cálculo. Se 1.8 revelar valores diferentes, corrija em PR separado.

### 2. Cálculo de alunos sem intervenção (F-02, servidor)

- [x] 2.1 Escrever a regra como função pura, sem banco: recebe os alunos em dificuldade e as intervenções, devolve os pares pendentes.
- [x] 2.2 Testar a regra: outra habilidade, outra turma, intervenção cancelada, concluída com dificuldade persistente ("já teve intervenção"), hipótese e aluno anonimizado.
- [x] 2.3 Montar o serviço com `Attention` (`backend/internal/app/analytics/diagnosis.go:383`) e `ListInterventions` (`backend/internal/ports/interventions.go`).
- [x] 2.4 Criar a consulta com total de alunos e lista por habilidade, exigindo o recurso `intervencoes`.
- [x] 2.5 Aplicar o alcance de cada perfil (F02-7), incluindo o coordenador que só vê as próprias turmas.
- [x] 2.6 Diferenciar "sem pendência" de "sem dados suficientes" na resposta.
- [x] 2.7 Testar a recusa: aluno, responsável, professor de outra turma, outra escola e recurso não contratado.

**Pronto quando:** os cenários da F-02 no PRD passam em teste de servidor.

**Entregue:** `GET /v1/interventions/pending`, com os filtros `class_id` e `subject`. Regra em `backend/internal/domain/intervention/pending.go`, serviço em `backend/internal/app/interventions/pending.go`. O cenário "criar a partir da lista" está testado só no servidor; o formulário preenchido é do bloco 3.

**Referência:** o Letramento já faz esse cruzamento em `backend/internal/app/literacy/management.go`. Reaproveite a ideia, mas não misture os dois resultados.

### 3. Alunos sem intervenção nas telas da gestão (F-02, tela)

**D-2 decidida em 29/12/2026:** o Core mostra só o total (F02-9). No mesmo dia, a F02-5 mudou: intervenção concluída espera uma nova avaliação antes de o aluno voltar ao número.

- [x] 3.1 Criar o bloco com total, três turmas e três habilidades com mais pendências.
- [x] 3.2 Colocar o bloco no alto da tela da coordenação e da direção.
- [x] 3.3 Criar a lista completa por habilidade, com turma, alunos e percentual.
- [x] 3.4 Abrir `InterventionDialog` com habilidade e alunos já preenchidos.
- [x] 3.5 Direção consulta, mas não vê o botão de criar.
- [x] 3.6 Fazer os estados: carregando, erro, sem dados, sem pendência e "já teve intervenção".
- [ ] 3.7 Verificar em 375, 768 e 1440 px, por teclado e com leitor de tela. Feito nas três larguras e por teclado; falta o leitor de tela.
- [x] 3.8 Escrever o teste de ponta a ponta: ver a pendência, criar a intervenção e ver o aluno sair da lista.

**Pronto quando:** 3.8 passa e o total da tela é igual ao da lista.

### 4. Próximo passo de cada turma: regras no servidor (F-03)

- [x] 4.1 Escrever a escolha do passo como função pura, na ordem da tabela do PRD.
- [x] 4.2 Testar as seis situações, turma com várias pendências e recurso não contratado.
- [x] 4.3 Reunir os dados por turma e disciplina: entregas pendentes, pares sem intervenção (bloco 2), intervenções e avaliações do período.
- [x] 4.4 Ler os dados em lote. O número de consultas ao banco não pode crescer com o número de turmas.
- [x] 4.5 Devolver o motivo, com os números usados (F03-2), e a quantidade de outras pendências.
- [x] 4.6 Criar o adiamento por sete dias, por professor e turma, recusando correção pendente (F03-5).
- [x] 4.7 Testar que o professor só recebe as próprias turmas e disciplinas.

**Pronto quando:** um professor com dez turmas recebe um passo por turma e disciplina, sem consulta por turma.

### 5. Próximo passo de cada turma: tela do professor (F-03)

- [x] 5.1 Criar a lista de turmas com passo, ação, "por quê?" e "mais N pendências".
- [x] 5.2 Recolher as turmas em dia.
- [x] 5.3 Fazer cada ação abrir a tela de destino com turma, disciplina, habilidade e alunos preenchidos.
- [x] 5.4 Em `HomePage.jsx`, pôr a lista abaixo da saudação e mover `ClassAnalysis` para Relatórios.
- [x] 5.5 Mostrar plano devolvido pela coordenação como aviso acima da lista.
- [x] 5.6 Fazer os estados: professor sem turma, tudo em dia, erro e adiado.
- [ ] 5.7 Verificar em 375, 768 e 1440 px, por teclado e com leitor de tela. Feito nas três larguras e por teclado; falta o leitor de tela.
- [ ] 5.8 Fazer a revisão de originalidade (seção 2 do PRD). Textos e nomes são os do PRD e os componentes são do Didax; falta comparar lado a lado com a tela do concorrente, que não está no repositório.
- [x] 5.9 Escrever o teste de ponta a ponta: corrigir a última prova e ver o passo mudar.

**Decisões na implementação (30/12/2026), a confirmar com o Ton:**

- "Mais N pendências" conta situações, e não alunos nem provas.
- Intervenção cuja única atividade está em rascunho conta como sem atividade, e a ação é "Publicar atividade".
- Só vira "para corrigir" o que o professor consegue corrigir: prova publicada e dele. Arquivada e de professor anterior ficam fora.
- Prova ou simulado publicado no período e sem nenhuma entrega: a ação é "Enviar fotos das provas", na correção dela, e não "Criar avaliação" (decidido pelo Ton em 30/12/2026).
- Turma sem disciplina informada não aparece.

**Pronto quando:** 5.9 passa e a pessoa chega à ação com um toque.

### Parada: validar com uma escola

- [ ] Mostrar a uma coordenação e a dois professores, com dados de uma turma real ou da escola de demonstração.
- [ ] Observar se eles entendem "dificuldade", "hipótese" e "sem intervenção" sem explicação.
- [ ] Confirmar se a ordem dos passos faz sentido na rotina.
- [ ] Decidir o que vem primeiro: prova importada (7) ou rede (10 a 12). O bloco 6 vem antes das duas.

---

## Fase 2

### 6. Uma conta, várias escolas (F-13)

Mexe em login, sessão e convite. Dividir em cinco PRs: proteção (6.1 e 6.2), servidor (6.3 a 6.12), telas (6.13 a 6.17), confirmação do convite (6.18 a 6.23) e todos os filhos (6.24 a 6.30).

**Proteção**

- [ ] 6.1 Testar o isolamento entre escolas em todas as rotas atuais. **Nada mais deste bloco entra antes disso.**
- [ ] 6.2 Fazer uma rota nova sem regra de acesso quebrar o teste.

**Servidor**

- [ ] 6.3 Criar a conta (e-mail, usuário, senha e situação) e ligar o usuário atual a ela, como vínculo e com o mesmo código.
- [ ] 6.4 Passar a unicidade do e-mail para a conta e permitir um só vínculo por conta, escola e papel.
- [ ] 6.5 Criar a migração: uma conta para cada usuário existente, com a mesma senha. Deve poder rodar duas vezes e ser desfeita. Testar em cópia do banco.
- [ ] 6.6 Mudar o login para a conta e devolver as escolas disponíveis, sem as suspensas e as encerradas.
- [ ] 6.7 Criar a troca de escola, conferindo o vínculo e gerando nova sessão. Manter a renovação de sessão na escola certa.
- [ ] 6.8 Mudar o convite: quem já tem conta aceita identificado. A resposta para a escola é igual nos dois casos.
- [ ] 6.9 Passar a troca de senha e de e-mail para a conta.
- [ ] 6.10 Encerrar o vínculo derruba só a sessão daquela escola.
- [ ] 6.11 Ajustar a contagem de vagas (`backend/internal/app/backoffice/teachers.go`). Neste bloco, conta por escola; a vaga única por rede chega no bloco 11.
- [ ] 6.12 Conferir o acesso do operador, o backoffice, o aluno e o responsável, que não podem mudar neste PR.

**Telas**

- [ ] 6.13 Criar a escolha de escola depois do login. Quem tem uma só não vê essa tela.
- [ ] 6.14 Mostrar a escola no topo, com a troca, inclusive no celular.
- [ ] 6.15 Tratar o endereço próprio da escola (`frontend/src/lib/schoolAddress.js`), que hoje manda a pessoa para a escola única dela.
- [ ] 6.16 Avisar a aba antiga quando a escola mudar em outra aba e impedir a gravação.
- [ ] 6.17 Escrever os testes de ponta a ponta dos cenários de equipe da F-13.

**Responsável: confirmação do convite**

Não depende da conta única. Pode ir antes, se o portal for usado por uma escola real.

- [ ] 6.18 Criar a data de nascimento no cadastro do aluno, opcional, com validação de data futura e idade impossível.
- [ ] 6.19 Mostrar e editar a data só para a gestão, e testar que nenhuma outra resposta do servidor a contém.
- [ ] 6.20 Exigir a data ao gerar o convite, com preenchimento na própria tela.
- [ ] 6.21 Criar a confirmação ao aceitar, com 5 tentativas contadas no servidor, cancelamento e aviso à escola.
- [ ] 6.22 Retirar o nome do aluno da mensagem e da tela do convite até a confirmação.
- [ ] 6.23 Incluir a data na exportação e na anonimização. Testar também que ela não vai para a IA nem para os registros.

**Responsável: todos os filhos**

- [ ] 6.24 Permitir que uma escola crie vínculo para um responsável que já tem conta (`backend/internal/app/guardians/service.go`).
- [ ] 6.25 Criar a lista de filhos da conta, só com nome, turma e escola, a partir dos vínculos ativos.
- [ ] 6.26 Fazer a escolha do filho entrar na escola dele, conferindo o vínculo no servidor.
- [ ] 6.27 Mostrar a escola de cada filho e o estado "portal indisponível nesta escola".
- [ ] 6.28 Separar "Trabalho" e "Meus filhos" para quem tem os dois papéis.
- [ ] 6.29 Testar a recusa: filho de outra pessoa, vínculo encerrado, escola suspensa, convite não confirmado e tentativa de ver a turma como professor.
- [ ] 6.30 Escrever os testes de ponta a ponta dos cenários de responsável, inclusive em 375 px.

**Pronto quando:** 6.1, 6.17, 6.19, 6.21, 6.29 e 6.30 passam, e um usuário atual entra com a mesma senha depois da migração.

**Cuidado:** fazer cópia de segurança do banco de produção antes da migração e pedir a confirmação do Ton para rodá-la.

**Fica para depois:** copiar conteúdo entre escolas da mesma rede (precisa do bloco 11) e visão única das turmas do professor.

### 7. Importar prova por planilha (F-05)

**Antes de começar:** o projeto não tem biblioteca para ler Excel. Escolher entre adotar uma, o que permite um arquivo com duas abas, ou usar dois arquivos CSV. Recomendação: Excel, porque a escola já trabalha assim.

- [ ] 7.1 Gerar a planilha modelo da turma, com os alunos preenchidos e identificados por código.
- [ ] 7.2 Ler e validar o arquivo, com limite de tamanho e de linhas e sem executar fórmulas.
- [ ] 7.3 Devolver a conferência com os problemas por linha, sem gravar nada.
- [ ] 7.4 Mostrar a prévia do diagnóstico e permitir a correção na própria tela.
- [ ] 7.5 Gravar tudo de uma vez pelo caminho atual de correção, para gerar as mesmas evidências.
- [ ] 7.6 Marcar a prova como importada, com a data da aplicação.
- [ ] 7.7 Permitir desfazer, retirando também as evidências.
- [ ] 7.8 Avisar quando o mesmo arquivo já foi importado na turma.
- [ ] 7.9 Testar a falha no meio da gravação: não pode sobrar dado parcial.

**Pronto quando:** importar e desfazer deixa o diagnóstico idêntico ao anterior.

**Fica para depois:** preencher as questões a partir do PDF com IA.

### 8. Efeito das intervenções (F-06)

- [x] 8.1 Somar os resultados de `diagnosis.Compare`, usando o resultado congelado das concluídas.
- [x] 8.2 Identificar intervenções sem atividade há mais de 21 dias. O Letramento já usa esse prazo.
- [x] 8.3 Incluir a quebra por turma, disciplina e habilidade, sem ranking de professor.
- [x] 8.4 Criar o bloco na Visão geral do Radar (antes, painel de Gestão) e no PDF.
- [x] 8.5 Fazer cada número abrir a lista que o compõe.
- [x] 8.6 Testar que a soma das situações é igual ao total de pares.

**Feito em 30/12/2026** junto com o [Radar](plano-radar.md), que reúne Gestão, Diagnóstico e Intervenções. Os blocos 3 e 5 agora abrem dentro dele.

**Pronto quando:** 8.6 passa e "sem evidência suficiente" está visível.

### 9. Conteúdo pronto na Biblioteca (F-07)

**Antes de começar:** definir o responsável pedagógico (D-7). A produção dos 60 itens pode começar antes do código e tende a ser a parte mais demorada.

- [ ] 9.1 Escolher as duas séries e as duas disciplinas iniciais.
- [ ] 9.2 Criar o conteúdo Didax separado do conteúdo das escolas, com habilidade, origem, revisor e data.
- [ ] 9.3 Criar no backoffice: cadastrar, revisar, publicar e retirar.
- [ ] 9.4 Sugerir até três atividades ao criar uma intervenção.
- [ ] 9.5 Incluir a busca na Biblioteca, com o selo "Revisado pelo Didax".
- [ ] 9.6 Fazer "Usar" criar uma cópia editável, sem consumir IA.
- [ ] 9.7 Testar que retirar um item não afeta as cópias.
- [ ] 9.8 Publicar os 60 itens revisados.

**Pronto quando:** há 60 itens publicados, todos com origem registrada. Sem eles, não lançar.

### 10. Rede: contrato da mantenedora (F-08)

Hoje o contrato e as mensalidades são de uma escola. Este bloco mexe em cobrança e fica todo no backoffice.

**Antes de começar:** D-12 (mínimo por rede ou por escola) e D-11 (escola que sai da rede).

- [ ] 10.1 Registrar a mudança da decisão D-10 do DIDAX-BACKOFFICE-003, que mantinha o contrato por escola.
- [ ] 10.2 Criar o contrato da rede, assinado pela organização, com a lista de escolas e os recursos de cada uma.
- [ ] 10.3 Manter o contrato por escola para quem não é de rede, sem mudança de comportamento.
- [ ] 10.4 Gerar uma mensalidade única para a mantenedora, com o detalhe por escola.
- [ ] 10.5 Impedir cobrança dupla: escola coberta pela rede não gera mensalidade própria.
- [ ] 10.6 Incluir e retirar escola a partir da mensalidade seguinte, com registro.
- [ ] 10.7 Definir o que acontece por atraso: aviso para a mantenedora, e suspensão da rede só por decisão do operador.
- [ ] 10.8 Fazer a proposta aceitar uma organização como cliente.
- [ ] 10.9 Ajustar receita e relatórios do backoffice, sem contar a rede e as escolas em dobro.
- [ ] 10.10 Testar rede com três escolas e planos diferentes, entrada no meio do contrato e saída de uma escola.

**Pronto quando:** a soma do detalhe por escola é igual à mensalidade da rede, e nenhum contrato atual muda de valor.

### 11. Rede: gestor e acesso (F-08)

**Antes de começar:** D-5 (nome de aluno). A D-6 foi resolvida pelo bloco 6.

- [ ] 11.1 Registrar a mudança da decisão T-2 do DIDAX-BACKOFFICE-003: o app passa a conhecer a organização.
- [ ] 11.2 Incluir o tipo da organização: particular ou pública.
- [ ] 11.3 Criar o gestor de rede como vínculo da conta com a organização.
- [ ] 11.4 Criar sessão própria, que não funciona nas rotas da escola.
- [ ] 11.5 Criar convite e desativação no backoffice, com registro.
- [ ] 11.6 Testar a recusa: rota de escola, outra organização, escola retirada e gestor desativado.
- [ ] 11.7 Contar uma vaga por professor na rede (F13-11).
- [ ] 11.8 Permitir copiar conteúdo entre escolas da rede, com autorização da rede e do autor (F13-12).

**Pronto quando:** 11.6 passa e a mesma pessoa consegue ser diretora de uma escola e gestora da rede.

### 12. Rede: painel (F-08)

- [ ] 12.1 Definir o critério único da rede para comparar escolas (F08-6).
- [ ] 12.2 Criar as consultas somadas, sem nome nem código de aluno na resposta.
- [ ] 12.3 Aplicar "poucos dados" a grupos com menos de 10 alunos, sem permitir descobrir o valor por subtração.
- [ ] 12.4 Mostrar "não contratado" em vez de zero.
- [ ] 12.5 Criar as telas: visão da rede, escolas, escola e escolas sem acompanhamento.
- [ ] 12.6 Usar "Unidade" ou "Escola" conforme o tipo.
- [ ] 12.7 Mostrar à direção de cada escola o que a rede consegue ver.
- [ ] 12.8 Medir o tempo de resposta com 30 escolas fictícias.
- [ ] 12.9 Fazer a revisão de originalidade e a verificação de tela.

**Pronto quando:** os cenários da F-08 passam e nenhuma resposta da rede traz dado de aluno.

---

## Fase 3

Detalhar só quando o item for escolhido.

| Ordem | Entrega | Começa quando |
|---|---|---|
| 13.1 | Pauta da reunião pedagógica (F-11) | Os blocos 3 e 8 estiverem em uso |
| 13.2 | "O que estudar agora" (F-12) | A escola confirmar que quer mostrar isso à família |
| 13.3 | Slides em PowerPoint (F-10) | Mais de uma escola pedir |
| 13.4 | Descritores do SAEB (F-09) | Houver contrato de rede pública e responsável pedagógico |

## Decisões que travam

| Decisão | Trava | Prazo |
|---|---|---|
| D-2 · Core mostra o total de alunos sem intervenção? | Bloco 3 | Antes do bloco 3 |
| Excel ou CSV | Bloco 7 | Na parada |
| D-7 · Responsável pedagógico | Bloco 9 e SAEB | Na parada |
| D-12 e D-11 · Mensalidade mínima da rede e escola que sai | Bloco 10 | Quando houver rede interessada |
| D-5 · Gestor de rede vê nome de aluno? | Bloco 11 | Quando houver rede interessada |

## Vale para todo bloco

- [ ] Permissão e recurso contratado bloqueados no servidor, com teste de recusa.
- [ ] `make test` e `make test-integration` em `backend/`; `npm test`, `npm run lint` e `npm run build` em `frontend/`.
- [ ] Testes de IA só contra o serviço simulado.
- [ ] A base da BNCC não é alterada nem apagada.
- [ ] Tela nova verificada contra o design system e em 375, 768 e 1440 px.
