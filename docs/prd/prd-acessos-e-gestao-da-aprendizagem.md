# PRD · Acessos por perfil e gestão da aprendizagem

O que o Didax deve ganhar para completar o ciclo avaliação, diagnóstico e intervenção, organizado por perfil de acesso e por prioridade.

**Data:** 28/12/2026 · **Status:** proposta, aguardando as decisões da seção 7 · **Código de referência:** `main` em `643068a3`

## 1. Resumo

O Didax já corrige, diagnostica por habilidade e registra intervenções com antes e depois. Faltam duas coisas:

1. **Dizer a cada perfil o que fazer agora.** As telas iniciais mostram números, mas não apontam o aluno que ficou sem acompanhamento.
2. **Atender quem trabalha em várias escolas.** Não existe acesso de rede, e o professor só pode pertencer a uma escola.

### Prioridades

| Fase | ID | Funcionalidade | Perfis |
|---|---|---|---|
| 1 | F-02 | Alunos com dificuldade sem intervenção | Coordenação, direção, professor |
| 1 | F-03 | Próximo passo de cada turma | Professor |
| 1 | F-04 | Todo número explica o próprio critério | Todos |
| 2 | F-13 | Uma conta, várias escolas | Professor, coordenação, direção, gestor de rede, responsável |
| 2 | F-05 | Importar prova já aplicada | Professor, coordenação |
| 2 | F-06 | Efeito das intervenções | Direção, coordenação |
| 2 | F-07 | Conteúdo pronto na Biblioteca | Professor |
| 2 | F-08 | Acesso de rede, particular ou pública | Gestor de rede |
| 3* | F-09 | Descritores do SAEB | Rede pública, coordenação, professor |
| 3 | F-10 | Slides em PowerPoint | Professor |
| 3 | F-11 | Pauta da reunião pedagógica | Direção, coordenação, rede |
| 3 | F-12 | "O que estudar agora" | Aluno, responsável |

\* F-09 depende de contrato com rede pública. A F-08 não depende: grupos particulares com várias unidades também precisam dela.

## 2. De onde veio a análise

Em 28/12/2026 foram percorridas as demonstrações públicas do AutoGrade (Escola e Professor Premium), a tela inicial do perfil Rede, o site e o manual.

**Não foi avaliado:** a qualidade do conteúdo gerado por IA, a leitura de gabarito pela câmera e a conversa com a assistente, que a demonstração não libera. Aluno e responsável não têm demonstração. O que está aqui sobre esses dois perfis parte do Didax e do manual deles.

A comparação com o Didax foi feita por leitura do código. As telas não foram executadas.

### Regra de originalidade

A análise serve para entender necessidades do mercado, e não como modelo de tela.

- Não reproduzir nome de funcionalidade, texto, ordem de blocos, cores, ícones, imagens nem conteúdo do AutoGrade.
- Toda tela parte de um problema do usuário do Didax e do design system do Didax.
- Quem desenha ou implementa não usa captura de tela de concorrente como referência.
- Antes de publicar, a tela é comparada com a do concorrente. Se nome e estrutura coincidirem, ela é refeita.

## 3. O que muda em cada acesso

| Perfil | Hoje no Didax | Passa a ter |
|---|---|---|
| **Rede** (mantenedora, grupo particular ou secretaria) | Não existe | Painel das unidades, só leitura (F-08) |
| **Direção** | Indicadores da escola, só leitura | Pendências de acompanhamento e efeito das intervenções (F-02, F-06, F-11) |
| **Coordenação** | Fila de aprovação, indicadores e listas recentes | Fila de alunos sem intervenção, por turma e habilidade (F-02, F-05, F-06) |
| **Professor** | Saudação, eventos, recentes e análise da turma | O próximo passo de cada turma e conteúdo pronto (F-02, F-03, F-05, F-07, F-10), com uma só conta para todas as escolas (F-13) |
| **Aluno** | Início, atividades e boletim | Próximo passo de estudo (F-12) |
| **Responsável** | Portal com os filhos de uma só escola | Todos os filhos em um só acesso, mesmo em escolas diferentes (F-13), e o próximo passo em linguagem simples (F-12) |

Continuam valendo as permissões atuais: a direção só lê os dados pedagógicos, e o coordenador com alcance limitado vê apenas as turmas dele (`backend/internal/domain/identity/user.go`, tipo `Reach`).

## 4. Fase 1

### F-02 · Alunos com dificuldade sem intervenção

**Problema.** O Didax sabe quem está com dificuldade e sabe quais intervenções existem, mas não cruza as duas listas para as habilidades gerais. Um aluno pode ficar sinalizado sem que ninguém perceba que nada foi feito.

**O que já existe**

- Alunos em atenção por habilidade: `backend/internal/app/analytics/diagnosis.go:383`.
- Intervenções com alunos, habilidades e situação: `backend/internal/domain/intervention/intervention.go`.
- O Letramento já mostra "Alunos sinalizados sem intervenção" (`frontend/src/pages/LiteracyManagementPage.jsx:50`). Esta funcionalidade leva a mesma ideia para o restante.

**Regras**

| # | Regra |
|---|---|
| F02-1 | A unidade é o par **aluno + habilidade**, dentro da turma. |
| F02-2 | O par está pendente quando há "dificuldade identificada" e nenhuma intervenção **em andamento** que tenha esse aluno e essa habilidade. |
| F02-3 | "Hipótese de dificuldade" aparece separada e nunca entra no número principal. |
| F02-4 | Intervenção cancelada não conta como acompanhamento. |
| F02-5 | Intervenção concluída não devolve o par à lista na hora: ele fica em **"aguardando nova avaliação"**, fora do número principal, até haver uma correção dessa habilidade depois da conclusão. Se a dificuldade continuar, volta à lista com a marca "já teve intervenção". Regravar a correção de uma prova antiga também conta como correção posterior. |
| F02-6 | O número principal conta **alunos**, uma vez cada. A lista mostra as habilidades de cada um. |
| F02-7 | Cada perfil vê o seu alcance: o professor, suas turmas; a coordenação, as turmas que acompanha; a direção, a escola. |
| F02-8 | Usa os critérios de diagnóstico da escola, sem criar um corte novo. |
| F02-9 | A lista exige o recurso `intervencoes` (que já depende de `diagnostico`). Sem ele, mas com `paineis`, a coordenação e a direção veem **só o total de alunos**, sem nome, turma nem habilidade (D-2, decidida em 29/12/2026). Sem os dois, o bloco não aparece. |
| F02-10 | O período é sempre o ano letivo atual, sem filtro de bimestre: a pendência é sobre o que fazer agora. |
| F02-11 | Entram só os alunos matriculados hoje em turma ativa. Quem saiu, turma encerrada e aluno anonimizado ficam fora da lista e dos totais. |
| F02-12 | Vale a intervenção de qualquer professor da turma, mesmo de outra disciplina, se tiver o aluno e a habilidade. |
| F02-13 | "Sem dados suficientes" é quando nenhum aluno do recorte tem evidência para concluir. A resposta sempre traz a base: quantos alunos têm evidência suficiente, de quantos matriculados. Com parte da base sem evidência, a tela mostra essa proporção junto da mensagem "sem pendências". |

**Telas**

- **Coordenação e direção:** bloco no alto da tela inicial, com o total de alunos e as três turmas e habilidades com mais pendências.
- **Professor:** a pendência aparece como o próximo passo da turma (F-03).
- **Ao abrir:** lista por habilidade, com turma, alunos e percentual de acerto. O professor e a coordenação têm o botão "Criar intervenção", com alunos e habilidade já escolhidos. A direção só consulta.
- **Aguardando nova avaliação:** grupo próprio na lista, com a data da conclusão. O bloco mostra quantos são. O mesmo aluno pode estar pendente em outra habilidade, então os dois números não se somam.
- **Sem pendências:** "Todos os alunos com dificuldade identificada têm acompanhamento". Se ainda há alguém aguardando avaliação, a frase é outra.
- **Sem dados suficientes:** a tela diz isso. Falta de evidência não pode parecer boa notícia.

**Critérios de aceite**

```gherkin
Cenário: aluno sem acompanhamento
  Dado que a Ana tem dificuldade identificada em EF05MA03
  E não há intervenção em andamento com a Ana nessa habilidade
  Quando a coordenação abre a tela inicial
  Então a Ana é contada entre os alunos sem intervenção

Cenário: intervenção em outra habilidade
  Dado que a Ana tem dificuldade em EF05MA03
  E está em uma intervenção só de EF05MA07
  Então a Ana continua pendente em EF05MA03

Cenário: criar a partir da lista
  Quando o professor escolhe "Criar intervenção" em EF05MA03
  Então o formulário abre com a habilidade e os alunos preenchidos
  E, depois de salvar, eles saem da lista

Cenário: intervenção concluída, sem avaliação depois
  Dado que a intervenção da Ana em EF05MA03 foi concluída
  E não há correção dessa habilidade depois da conclusão
  Então a Ana aparece em "aguardando nova avaliação"
  E não entra no número principal

Cenário: a nova avaliação mostra que a dificuldade continua
  Quando uma avaliação com EF05MA03 é corrigida e a Ana segue em dificuldade
  Então ela volta à lista com a marca "já teve intervenção"

Cenário: escola só com o Core
  Então a coordenação vê o total de alunos
  E não vê nome, turma, habilidade nem o link da lista

Cenário: escola sem evidência
  Dado que nenhuma turma tem correções suficientes
  Então a tela informa que ainda não há dados
  E não afirma que todos estão acompanhados
```

### F-03 · Próximo passo de cada turma

**Problema.** O professor tem várias turmas, e cada uma está em um ponto diferente: uma espera correção, outra tem alunos com dificuldade, outra terminou uma intervenção. Hoje ele precisa abrir várias telas para descobrir isso.

**A ideia.** A tela inicial mostra uma linha por turma e disciplina, com a etapa em que ela está no ciclo **avaliação → diagnóstico → intervenção** e uma única ação recomendada. O Didax já tem os dados das três etapas. Falta reuni-los por turma.

**O que já existe.** Tela atual em `frontend/src/pages/HomePage.jsx`, correções, diagnóstico por habilidade e intervenções com atividades e resultado (`backend/internal/app/interventions/service.go`).

**Como o próximo passo é escolhido.** Vale a primeira situação verdadeira:

| Ordem | Situação da turma | Texto | Ação |
|---|---|---|---|
| 1 | Há entregas sem correção | "12 provas para corrigir" | Corrigir |
| 2 | Há alunos com dificuldade sem intervenção (F-02) | "7 alunos com dificuldade em EF05MA03" | Criar intervenção |
| 3 | Intervenção com atividade corrigida, ainda não concluída | "Já dá para ver se funcionou" | Conferir resultado |
| 4 | Intervenção sem atividade | "Intervenção sem atividade" | Criar atividade |
| 5 | Nenhuma avaliação corrigida no período | "Ainda sem diagnóstico neste bimestre" | Criar avaliação; com prova publicada e sem entrega, Enviar fotos das provas |
| 6 | Nada pendente | "Em dia" | Ver diagnóstico |

**O que muda na tela**

- As turmas entram logo abaixo da saudação, no lugar da análise de uma turma só, que passa a ficar em Relatórios.
- Saudação, atalhos, eventos e conteúdos recentes continuam como são hoje.
- Plano devolvido pela coordenação aparece como aviso acima das turmas, porque pertence ao plano, e não à turma.

**Regras**

| # | Regra |
|---|---|
| F03-1 | Cada turma e disciplina mostra **um** passo. As demais pendências ficam em "mais 2 pendências". |
| F03-2 | A escolha segue a tabela, sem IA. Ao tocar em "por quê?", o professor vê os números usados. |
| F03-3 | Turmas com pendência vêm primeiro, pela ordem da tabela. Turmas em dia ficam recolhidas. |
| F03-4 | Situação de recurso não contratado é ignorada, e vale a seguinte. |
| F03-5 | O professor pode adiar um passo por sete dias. Correção pendente não pode ser adiada. |
| F03-6 | A ação abre já com turma, disciplina, habilidade e alunos preenchidos. |
| F03-7 | No celular, as três primeiras turmas aparecem sem rolagem lateral. |

**Critérios de aceite**

```gherkin
Cenário: turma com mais de uma pendência
  Dado que o 5º A tem provas para corrigir e alunos sem intervenção
  Quando abro o Didax
  Então o próximo passo do 5º A é "Corrigir"
  E vejo que há mais uma pendência

Cenário: o passo avança
  Dado que terminei as correções do 5º A
  Quando volto à tela inicial
  Então o próximo passo passa a ser "Criar intervenção"

Cenário: recurso não contratado
  Dado que a escola não contratou intervenções
  Então nenhuma turma mostra passo de intervenção

Cenário: tudo em dia
  Dado que nenhuma turma tem pendência
  Então a tela informa isso
  E não cria uma tarefa só para preencher o espaço
```

### F-04 · Todo número explica o próprio critério

**Problema.** Na demonstração do AutoGrade, uma tela diz que 11 alunos precisam de apoio e outra diz 9, sem explicar a diferença. O Didax corre o mesmo risco: há "em atenção" pela média da nota e "dificuldade" por habilidade.

**Regras**

| # | Regra |
|---|---|
| F04-1 | Os termos são fixos e ficam em `frontend/src/lib/indicatorTerms.js`. **Abaixo da média mínima** é nota; em coluna de tabela, aparece com o corte da escola ("Abaixo de 6,0"). **Dificuldade identificada** e **hipótese** são habilidade. **Turmas com alerta** (PDF) são as de nota ou queda; **Turmas com alerta ou dificuldade** (tela da Gestão) somam as de habilidade. **Sem intervenção** é acompanhamento. Não usar "abaixo da média" sozinho: ao lado do cartão "Média", parece a média da escola. |
| F04-2 | "Em atenção" e "precisa de apoio" não aparecem como nome de indicador. Exceção: Letramento e Fluência Leitora, onde a expressão comenta o texto ou a leitura do aluno. |
| F04-3 | Todo indicador traz a base ("9 de 36 alunos"), o período e a explicação ao tocar ou passar o mouse. |
| F04-4 | O mesmo indicador, com o mesmo filtro, dá o mesmo valor em todas as telas e no PDF. |
| F04-5 | Grupo pequeno é marcado como amostra pequena, com o corte que a gestão já usa (`SmallSample`, em `backend/internal/app/analytics/management.go`). |

**Critério de aceite.** Um teste automatizado compara tela inicial, Diagnóstico, Gestão e PDF com a mesma base e o mesmo filtro. Ele falha se algum valor divergir.

## 5. Fase 2

### F-13 · Uma conta, várias escolas

**Problema.** Um professor pode dar aula em três escolas da mesma rede, ou em escolas sem relação entre si. Hoje ele precisaria de três e-mails e três senhas.

**O que acontece hoje**

- Cada usuário pertence a uma escola e tem um papel (`backend/internal/domain/identity/user.go`).
- O e-mail é único no sistema inteiro (`backend/internal/adapters/mongo/identity.go`, índice `email_unique`).
- O convite da segunda escola é recusado com "este login já pertence a outra escola do Didax" (`backend/internal/app/backoffice/adduser.go:147`).

**Modelo.** Separar duas coisas que hoje são uma só:

| | O que guarda |
|---|---|
| **Conta** | A pessoa: e-mail, usuário, senha e situação do acesso |
| **Vínculo** | A pessoa naquela escola: papel, turmas, alcance e situação |

O registro de usuário atual passa a ser o **vínculo** e mantém o mesmo código. Assim, turmas, planos, correções e intervenções que já apontam para ele continuam válidos. A conta é um registro novo, acima dos vínculos.

**Como funciona**

1. A pessoa entra com um e-mail e uma senha.
2. Com um vínculo só, vai direto para a escola, como hoje. Com mais de um, escolhe a escola; na vez seguinte, abre a última usada.
3. Pelo endereço de uma escola, entra direto nela, se tiver vínculo.
4. O nome da escola fica sempre visível no topo, onde é possível trocar sem sair.
5. Ao receber convite de outra escola, quem já tem conta só confirma, sem criar outra senha.

**Regras**

| # | Regra |
|---|---|
| F13-1 | A sessão vale para **uma escola por vez**. Trocar de escola gera outra sessão, e o servidor confere o vínculo na troca. |
| F13-2 | Alunos, notas, diagnóstico, planos e biblioteca nunca aparecem misturados entre escolas. |
| F13-3 | O papel é do vínculo: a pessoa pode ser professora em uma escola e coordenadora em outra. |
| F13-4 | Desligar a pessoa encerra só aquele vínculo e derruba na hora a sessão aberta naquela escola. |
| F13-5 | Escola suspensa bloqueia só o vínculo dela. |
| F13-6 | A escola que convida não descobre se a pessoa já tem conta nem onde trabalha. A resposta do convite é igual nos dois casos. |
| F13-7 | O vínculo só começa depois que a própria pessoa aceita, já identificada na conta dela. |
| F13-8 | A escola não troca a senha nem o e-mail de uma conta. Isso é da pessoa. |
| F13-9 | O uso de IA conta na franquia da escola em que a pessoa está. |
| F13-10 | Com duas abas em escolas diferentes, nenhuma ação é gravada na escola errada. A aba antiga avisa e pede para recarregar. |
| F13-11 | Vaga de professor: na rede, conta uma vez, porque o contrato é da mantenedora. Em escolas sem relação, conta uma vez em cada contrato. |
| F13-12 | Conteúdo só pode ser levado entre escolas da **mesma rede**, por cópia, se a rede permitir e o autor escolher. A cópia não leva alunos, notas nem respostas. |

**Quem entra primeiro.** Professor, coordenação, direção e administração. O gestor de rede usa a mesma conta quando a F-08 chegar. O responsável entra na mesma entrega, com as regras abaixo. O aluno fica de fora.

#### Responsável: todos os filhos em um só lugar

O portal já mostra vários filhos quando são da mesma escola (`frontend/src/pages/GuardianPortalPage.jsx`). Passa a mostrar também os de outras escolas.

O responsável **não escolhe escola: escolhe o filho**. A lista traz o nome, a turma e a escola de cada um. Ao tocar em um filho, o sistema entra na escola dele sem pedir nada.

| # | Regra |
|---|---|
| F13-13 | A lista reúne todos os filhos com vínculo ativo, de qualquer escola. É a única tela que junta escolas, e traz só nome, turma e escola. |
| F13-14 | Boletim, notas e atividades são lidos um filho por vez, na escola dele. Valem as seções que aquela escola liberou. |
| F13-15 | O vínculo com cada filho continua sendo criado pela escola. O Didax nunca liga um filho por nome, sobrenome ou e-mail parecido. |
| F13-16 | Uma escola não vê que o responsável tem filhos em outra. |
| F13-17 | Encerrar o vínculo com um filho retira só ele. Os demais continuam. |
| F13-18 | Se a escola de um filho deixa de oferecer o portal ou é suspensa, ele aparece como "portal indisponível nesta escola", sem dados. Os outros funcionam normalmente. |
| F13-19 | Quem é professor e também responsável usa a mesma conta e troca entre "Trabalho" e "Meus filhos". Uma área nunca mostra dados da outra. |

#### Confirmação ao aceitar o convite

Se a escola digitar o e-mail errado, outra pessoa recebe o convite. Para ela não ver os dados de uma criança que não é dela, o responsável confirma a data de nascimento do aluno antes de o vínculo começar.

O cadastro do aluno ainda não tem esse campo (`backend/internal/domain/student`). Ele precisa ser criado.

| # | Regra |
|---|---|
| F13-20 | A confirmação é um passo a mais, depois do convite e da entrada na conta. A data de nascimento nunca serve para entrar no sistema. |
| F13-21 | Antes de confirmar, a mensagem do convite e a tela mostram só o nome da escola. Nome, turma e qualquer outro dado do aluno ficam ocultos. |
| F13-22 | São 5 tentativas por convite, contadas no servidor. Depois disso o convite é cancelado, a escola é avisada e precisa conferir o e-mail e gerar outro. |
| F13-23 | O erro diz apenas que a data não confere. Não informa se errou o dia, o mês ou o ano. |
| F13-24 | Cada filho exige a sua confirmação, mesmo para quem já tem outro filho no portal. |
| F13-25 | Sem a data de nascimento do aluno, a escola não consegue gerar o convite. A própria tela do convite permite preencher. |
| F13-26 | Só a gestão da escola vê e edita a data. Professor, outros alunos, rede e responsável não a recebem em nenhuma resposta do servidor. |
| F13-27 | A data entra na exportação e na anonimização dos dados do aluno, não vai para a IA e não aparece em registros de erro. |
| F13-28 | Vínculos já ativos continuam valendo, sem nova confirmação. |

**Limite.** A confirmação protege contra e-mail digitado errado. Não protege contra alguém próximo da família que saiba a data. Por isso a escola continua podendo encerrar o vínculo a qualquer momento.

**Fora da primeira entrega:** ver turmas de todas as escolas em uma única tela, calendário unificado e aviso de choque de horário. O "Próximo passo" (F-03) mostra uma escola por vez.

**Critérios de aceite**

```gherkin
Cenário: professor em três escolas
  Dado que a Ana tem vínculo com as escolas A, B e C
  Quando entra com o e-mail e a senha dela
  Então escolhe a escola A e vê somente turmas da escola A
  E pode trocar para a B sem sair do sistema

Cenário: segundo convite
  Dado que a Ana já tem conta pela escola A
  Quando a escola B convida o mesmo e-mail
  Então a Ana recebe o convite e entra na conta para aceitar
  E a escola B não é informada sobre a escola A

Cenário: desligamento
  Dado que a Ana está usando a escola B
  Quando a escola B encerra o vínculo
  Então a sessão na escola B deixa de funcionar
  E o acesso às escolas A e C continua normal

Cenário: tentativa de cruzar escolas
  Dado uma sessão da Ana na escola A
  Quando ela pede uma turma da escola B, onde também tem vínculo
  Então o servidor recusa até ela trocar de escola

Cenário: filhos em escolas diferentes
  Dado que o Carlos é responsável pela Bia, na escola A, e pelo Léo, na escola B
  Quando entra no portal
  Então vê a Bia e o Léo na mesma lista, cada um com a sua escola
  E abre o boletim do Léo sem entrar de novo

Cenário: um vínculo encerrado
  Dado que a escola B encerrou o vínculo do Carlos com o Léo
  Quando o Carlos abre o portal
  Então vê somente a Bia

Cenário: filho de outra pessoa
  Dado que o Carlos troca o código do aluno no endereço por um que não é filho dele
  Então o servidor recusa
  E a resposta não revela se o aluno existe

Cenário: convite enviado para a pessoa errada
  Dado que a escola digitou o e-mail de outra pessoa
  Quando ela abre o convite
  Então vê só o nome da escola e o pedido da data de nascimento
  E, depois de 5 erros, o convite é cancelado e a escola é avisada

Cenário: confirmação correta
  Dado que o Carlos recebeu o convite para o Léo
  Quando informa a data de nascimento certa
  Então o vínculo começa e o Léo aparece na lista de filhos

Cenário: aluno sem data cadastrada
  Quando a coordenação tenta convidar o responsável
  Então a tela pede a data de nascimento antes de gerar o convite

Cenário: quem já usa o Didax
  Dado um professor com uma única escola
  Quando a mudança entra em produção
  Então ele entra com a mesma senha e encontra tudo como antes
```

### F-05 · Importar prova já aplicada

**Problema.** A escola nova só vê diagnóstico depois de criar, aplicar e corrigir provas no Didax. Importar uma prova já aplicada entrega valor no primeiro dia.

**O que já existe.** A correção concluída gera a evidência por aluno e habilidade (`backend/internal/domain/correction/skill_fact.go:18`). A importação deve terminar nesse mesmo ponto, sem um diagnóstico paralelo. Não foi encontrada importação de prova no código atual.

**Fluxo.** Um único arquivo e uma única tela de conferência:

1. O professor escolhe a turma e baixa uma planilha que já traz os nomes dos alunos.
2. Preenche duas abas: **Questões** (gabarito, valor e habilidade) e **Respostas** (uma linha por aluno). Pode colar de outra planilha.
3. Ao enviar, vê a prévia do diagnóstico ao lado dos problemas encontrados: aluno desconhecido, questão sem habilidade e valor inválido.
4. Corrige ali mesmo e confirma.

**Regras**

| # | Regra |
|---|---|
| F05-1 | Sugestão de habilidade feita por IA não entra no diagnóstico sem confirmação. |
| F05-2 | A leitura de PDF usa a franquia de IA da escola e mostra isso antes de começar. A planilha não usa IA. |
| F05-3 | Questão sem habilidade conta na nota, mas não no diagnóstico. |
| F05-4 | Aluno não encontrado nunca é criado automaticamente. |
| F05-5 | Nada é gravado antes da conferência final. A gravação vale por inteiro ou não acontece. |
| F05-6 | A prova importada é identificada como tal e pode ser desfeita, retirando também as evidências dela. |
| F05-7 | Vale a data da aplicação, para cair no período certo. |
| F05-8 | Importar o mesmo arquivo na mesma turma pede confirmação. |

**Primeira entrega:** só a planilha. Preencher a aba Questões a partir do PDF da prova vem depois, porque é a parte cara e incerta.

**Critérios de aceite**

```gherkin
Cenário: importar planilha
  Dado uma prova de 10 questões com habilidades confirmadas
  Quando importo as respostas de 25 alunos da turma
  Então as notas e o diagnóstico da turma são atualizados

Cenário: aluno desconhecido
  Dado que a planilha traz um nome que não está na turma
  Então a conferência aponta a linha
  E só posso concluir depois de associar ou ignorar o aluno

Cenário: desfazer
  Quando desfaço a importação
  Então o diagnóstico volta exatamente ao valor anterior
```

### F-06 · Efeito das intervenções

**Problema.** Cada intervenção já mostra o antes e o depois, mas a direção não consegue responder "o que fizemos deu resultado?".

**O que já existe.** Comparação por aluno e habilidade, com resultados que vão de "alcançou" a "sem evidência" (`backend/internal/domain/diagnosis/compare.go`). Falta somar.

**Como funciona.** Um bloco no painel de Gestão mostra, por período:

- intervenções em andamento, concluídas e **paradas** (em andamento, sem atividade há mais de 21 dias);
- das concluídas, quantos alunos alcançaram o esperado, melhoraram, ficaram iguais, pioraram ou não têm evidência suficiente;
- a mesma leitura por turma, disciplina e habilidade.

**Regras**

| # | Regra |
|---|---|
| F06-1 | Compara os mesmos alunos, nas mesmas habilidades. |
| F06-2 | "Sem evidência suficiente" aparece sempre e nunca é somado a melhora. |
| F06-3 | O texto diz "melhoraram depois da intervenção", e não "por causa da intervenção". |
| F06-4 | Intervenção concluída usa o resultado congelado na conclusão. |
| F06-5 | Não há ranking de professores. O bloco agrupa por turma e habilidade. |

**Critério de aceite.** A soma das situações é igual ao total de pares aluno + habilidade das intervenções concluídas no filtro. Cada número abre a lista que o compõe.

### F-07 · Conteúdo pronto na Biblioteca

**Problema.** O professor novo encontra a biblioteca vazia e precisa gerar tudo. Um acervo pronto dá utilidade imediata e reduz o custo de IA.

**O que já existe.** A Biblioteca reúne o conteúdo da escola (`backend/internal/app/library/service.go`). A questão pertence a uma escola e a um autor (`backend/internal/domain/question/question.go`), sem opção de conteúdo público.

**Como funciona.** O conteúdo revisado pelo Didax aparece no momento da necessidade: ao criar uma intervenção, o professor recebe até três atividades prontas para aquela habilidade e série. As mesmas atividades podem ser buscadas na Biblioteca, com o selo "Revisado pelo Didax". "Usar" cria uma cópia editável.

**Regras**

| # | Regra |
|---|---|
| F07-1 | O acervo é publicado pela equipe Didax no backoffice, com revisor e data. |
| F07-2 | Todo item tem habilidade da BNCC confirmada e origem registrada. |
| F07-3 | Só entra texto próprio, licenciado ou em domínio público no Brasil. |
| F07-4 | Usar um item não consome IA. |
| F07-5 | Retirar um item do acervo não apaga as cópias já feitas. |
| F07-6 | O professor só vê tipos de conteúdo dos recursos que a escola contratou. |

**Volume mínimo para lançar:** 60 itens revisados, concentrados em duas séries e duas disciplinas. Um acervo raso em tudo parece abandonado.

**Fora desta entrega:** questões públicas entre professores de escolas diferentes. Essa ideia já foi aprovada em dezembro, mas exige moderação e regra de autoria.

### F-08 · Acesso de rede

**Problema.** Quem responde por várias escolas não tem uma visão conjunta no Didax. Isso vale para dois tipos de cliente:

| | Rede particular | Rede pública |
|---|---|---|
| Quem usa | Mantenedora, direção geral, coordenação pedagógica do grupo | Secretaria de educação |
| Pergunta principal | As unidades seguem o mesmo padrão pedagógico? | Quais escolas precisam de apoio primeiro? |
| Nome da escola na tela | Unidade | Escola |
| SAEB (F-09) | Não faz parte | Pode ser contratado |

O painel, o papel e as regras são os mesmos. Mudam o rótulo e os recursos contratados.

**O que já existe**

- A conta com vários vínculos, se a F-13 já estiver pronta. Hoje cada usuário pertence a uma única escola.
- A organização já agrupa escolas, mas só no backoffice (`backend/internal/domain/organization/organization.go`). A decisão T-2 do DIDAX-BACKOFFICE-003 mantém o app das escolas sem conhecê-la e precisa ser revista.
- O contrato é por escola (`SchoolID`, em `backend/internal/domain/contract/contract.go:57`), por decisão D-10 do DIDAX-BACKOFFICE-003. Um contrato da mantenedora ainda não existe.
- O isolamento entre escolas é a parte mais sensível do sistema. O plano de estabilização de dezembro já pedia concluir essa proteção antes do acesso de rede.

**Papel novo: gestor de rede.** É um vínculo com a organização, e não com uma escola, na conta descrita na F-13. Entra em área própria.

**Telas**

1. **Visão da rede:** escolas ativas, alunos avaliados sobre o total, alunos sem intervenção e habilidades com mais dificuldade.
2. **Escolas:** uma linha por escola, com cobertura de avaliação, dificuldade, acompanhamento e uso.
3. **Escola:** os mesmos indicadores por série, turma e habilidade.
4. **Escolas sem acompanhamento:** sem avaliação no período, com muitas pendências ou com queda de uso.

**Regras**

| # | Regra |
|---|---|
| F08-1 | O acesso é somente leitura. |
| F08-2 | O gestor vê escola, série e turma. **Nome de aluno não aparece.** |
| F08-3 | As consultas são próprias da rede e devolvem dados já somados. O gestor não usa as rotas da escola. |
| F08-4 | O alcance é recalculado a cada consulta. Escola retirada da organização some na hora. |
| F08-5 | Escolas não são ordenadas por desempenho quando aplicaram provas diferentes. A ordem padrão é alfabética, e a tela explica o motivo. |
| F08-6 | Os indicadores comparados usam um critério único da rede, visível na tela. O critério de cada escola não muda. |
| F08-7 | Grupos com menos de 10 alunos avaliados aparecem como "poucos dados". |
| F08-8 | Convites, acessos e exportações ficam registrados. |
| F08-9 | O backoffice cadastra e desativa gestores de rede. |
| F08-10 | A direção de cada escola consegue ver que a rede tem acesso e a quais informações. |
| F08-11 | A organização tem um tipo, particular ou pública, que define o rótulo "Unidade" ou "Escola". O tipo não muda permissões. |
| F08-12 | Uma rede pode ter unidades com planos diferentes. Indicador de recurso não contratado aparece como "não contratado", e nunca como zero. |
| F08-13 | O contrato é da mantenedora e cobre várias escolas. Na rede pública, quem assina é a secretaria ou o município. |
| F08-14 | A cobrança é uma só, para a mantenedora, com o detalhe por escola. A escola não recebe cobrança. |
| F08-15 | Cada escola continua com os próprios recursos, alunos contados e franquia de IA. |
| F08-16 | Incluir ou retirar uma escola altera o contrato da rede a partir da mensalidade seguinte, com registro. |

**Fora da primeira entrega:** aplicar a mesma avaliação em várias escolas, ranking, IDEB, mapa e envio de tarefas às escolas. A avaliação comum é o próximo passo natural, porque é ela que torna a comparação justa.

**Critérios de aceite**

```gherkin
Cenário: visão consolidada
  Dado que sou gestor de uma rede com três escolas
  Quando abro a visão da rede
  Então vejo os totais das três e de nenhuma outra

Cenário: escola retirada
  Dado que uma escola saiu da organização
  Quando atualizo a página
  Então ela não aparece nem entra nos totais

Cenário: tentativa de furar o alcance
  Dado uma sessão de gestor de rede válida
  Quando peço uma escola de outra organização, ou uma rota que traz alunos
  Então o servidor recusa
  E a resposta não revela se o registro existe
```

## 6. Fase 3

### F-09 · Descritores do SAEB

**Só começa com contrato de rede pública em andamento.** Para a escola particular, a BNCC já responde a pergunta principal.

- Incluir a matriz oficial do Inep para Língua Portuguesa e Matemática, com a fonte e a versão gravadas.
- Permitir marcar o descritor na questão e filtrar Diagnóstico e banco de questões por ele.
- Não supor correspondência automática entre BNCC e SAEB. Toda relação passa por revisão pedagógica.
- **Não estimar proficiência nem projetar IDEB.** Percentual de acerto em prova interna não é proficiência, e prometer isso expõe a escola e o Didax.
- A base da BNCC não é alterada. Os descritores ficam em base separada.

**Critério de aceite.** Nenhuma tela ou PDF usa "proficiência", "nota SAEB" ou "IDEB previsto" para resultado interno.

### F-10 · Slides em PowerPoint

Os materiais saem hoje em HTML e PDF (`backend/internal/httpapi/materials.go:260`). Incluir `.pptx` com texto editável, e não imagem dos slides.

**Critério de aceite.** O arquivo abre sem aviso de erro no PowerPoint e no Google Apresentações, com a mesma quantidade de slides, acentos corretos e texto editável.

### F-11 · Pauta da reunião pedagógica

**Problema.** A reunião pedagógica olha os números, combina ações e perde o registro. Na reunião seguinte ninguém sabe o que foi feito.

A partir do painel de Gestão, a coordenação gera uma pauta com turmas em risco, alunos sem intervenção e intervenções concluídas. Durante a reunião, registra os combinados, cada um com responsável e prazo.

- A pauta seguinte começa pelos combinados da anterior: feito, em andamento ou não feito.
- Os números ficam congelados na data da reunião.
- **Nome de aluno fica oculto por padrão.** Mostrar exige uma ação explícita.
- Sai em PDF, aproveitando o relatório executivo que já existe.

**Critério de aceite.** Um combinado não concluído aparece na pauta seguinte até ser concluído ou cancelado com motivo.

### F-12 · "O que estudar agora"

- **Aluno:** até três habilidades para reforçar, com a atividade liberada pelo professor. Se não houver atividade, mostra só a habilidade em linguagem simples.
- **Responsável:** o mesmo conteúdo, se a escola liberar essa seção no portal, com uma frase sobre como ajudar em casa.
- Nunca usa "defasagem", "crítico", comparação com colegas ou posição na turma.
- Hipótese de dificuldade não aparece para aluno nem família.
- O acesso do responsável continua por convite e conta. **Não adotar CPF e data de nascimento como senha**, como descreve o manual do AutoGrade: são dados que terceiros conseguem. A data é usada só para confirmar o convite (F13-20).

## 7. Decisões pendentes

| # | Pergunta | Recomendação |
|---|---|---|
| D-2 | A F-02 entra também no plano Core? | **Decidida em 29/12/2026:** sim, só o total. A lista continua no Gestão (F02-9). |
| D-5 | O gestor de rede pode ver nome de aluno? | Não, nos dois tipos. A rede particular pode pedir isso, porque a mantenedora costuma ser a própria responsável pelos dados. Reavaliar com pedido formal e avaliação jurídica. |
| D-6 | Uma pessoa pode ser diretora e gestora de rede com o mesmo e-mail? | **Resolvida pela F-13:** sim, com dois vínculos na mesma conta. |
| D-7 | Quem revisa o acervo e a matriz do SAEB? | Precisa de um responsável pedagógico com nome antes da F-07 e da F-09. |
| D-12 | A mensalidade mínima vale para a rede inteira ou para cada escola? | Uma por rede, sobre a soma dos alunos. Cobrar o mínimo em cada escola pequena encarece justamente a rede que se quer atrair. Conferir a margem antes. |
| D-11 | Escola que sai da rede mantém os dados? | Sim, a escola e o histórico continuam. O acesso segue por um prazo definido em contrato, até ela assinar o próprio. Precisa de avaliação jurídica. |

**Decididas em 28/12/2026**

| # | Decisão |
|---|---|
| D-8 | O conteúdo do professor só passa entre escolas da mesma rede, por cópia e com autorização. Entre escolas sem relação, não passa (F13-12). |
| D-9 | O professor ocupa uma vaga por rede. Em escolas sem relação, uma por contrato (F13-11). |
| D-4 | Quem assina o contrato da rede é a mantenedora, e não cada escola (F08-13 a F08-16). |
| D-13 | O responsável vê todos os filhos em um só acesso, mesmo em escolas diferentes (F13-13 a F13-19). |
| D-14 | Ao aceitar o convite, o responsável confirma a data de nascimento do aluno (F13-20 a F13-28). Decidida em 29/12/2026. |

## 8. O que fica de fora

| Ideia avaliada | Por que não agora |
|---|---|
| Demonstração pública sem cadastro (antiga F-01) | Adiada por decisão do Ton em 28/12/2026. A numeração das demais foi mantida. |
| Jornada da Unidade em seis etapas | Obriga o professor a seguir um processo longo. As fases 1 e 2 entregam o mesmo ciclo sem essa carga. |
| Plano individual para professor | Outro cliente, outra venda e outro suporte. Tira o foco da escola. |
| Créditos por ação de IA | O Didax já decidiu cobrar por aluno e abandonou os créditos. |
| PEI (plano individualizado) | Tem valor, mas envolve dado de saúde de criança. Precisa de PRD próprio e avaliação jurídica. |
| Projeção de IDEB e proficiência | Promessa que uma prova interna não sustenta. |
| Fluência leitora | Já tem documento próprio: `docs/prd/prd-modulo-fluencia-leitora.md`. |

Programa de parceiros é assunto comercial e não entra neste documento.

## 9. Como saber se funcionou

As metas são propostas. Não há medição anterior para comparar.

| Funcionalidade | Medida | Meta inicial |
|---|---|---|
| F-02 | Alunos com dificuldade que recebem intervenção em até 14 dias | 60% |
| F-03 | Próximos passos concluídos em até sete dias | 50% |
| F-13 | Convites aceitos por quem já tinha conta, sem pedir suporte | 90% |
| F-05 | Escolas novas com diagnóstico na primeira semana | 70% |
| F-06 | Intervenções concluídas com evidência suficiente | 50% |
| F-07 | Professores novos que usam um item do acervo na primeira semana | 40% |
| F-08 | Gestores de rede que entram ao menos duas vezes por mês | 70% |

## 10. Requisitos comuns

- **Permissão:** toda regra de acesso é aplicada no servidor e tem teste de recusa.
- **Recurso contratado:** o que a escola não contratou some da tela e é bloqueado no servidor.
- **Estados:** toda tela nova prevê carregando, vazio, erro, sem permissão e poucos dados.
- **Telas:** verificar em 375, 768 e 1440 px, com teclado e leitor de tela. Cor nunca é a única informação.
- **IA:** sugere, mas não decide. Cálculo e diagnóstico seguem regras fixas.
- **Testes de IA:** usam apenas o serviço simulado.

## 11. Ordem de execução

Detalhamento em [task.md](task.md).

1. **F-04**, para fixar os termos antes de criar números novos.
2. **F-02**, que é o diferencial e alimenta as demais.
3. **F-03**, que usa a F-02 como um dos passos.
4. **F-13**, antes da primeira escola real em produção. Depois disso, a mudança passa a exigir migração de contas em uso.
5. **F-05**, só com planilha.
6. **F-06** e **F-07**.
7. **F-08**. Passa para antes da F-05 assim que houver uma rede interessada, particular ou pública. Depende da F-13, do contrato da mantenedora e das decisões D-5 e D-12.
8. **Fase 3**, conforme a procura.
