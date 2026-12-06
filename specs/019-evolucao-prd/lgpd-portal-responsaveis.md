# Revisão de LGPD: portal dos responsáveis (F4-02)

> **Rascunho técnico (05/12/2026), pendente de revisão jurídica ou do encarregado (DPO) da escola.** Feito pela engenharia para cumprir o pré-requisito da F4-02 ("exige uma revisão da LGPD sobre dados de menores antes de começar"). Não é parecer jurídico. Na versão de 05/12/2026 o portal vinha **desligado por padrão**, com cada seção ligada à parte.
>
> **Decisão de produto de 06/12/2026:** o portal não tem chave de liga e desliga nem seções a escolher. O único controle é o vínculo: nenhum dado de aluno sai para um responsável até a gestão da escola criar o vínculo e o responsável aceitar o convite. A engenharia registrou o risco no R4, e a decisão continua pendente da revisão jurídica.

## Papéis

- **Escola: controladora.** Decide se o portal existe, o que ele mostra e quem é responsável por qual aluno.
- **Didax: operadora.** Executa o que a escola configurou.
- **Responsável legal:** é quem exerce os direitos do titular menor de idade (art. 14 e art. 18 da LGPD). O portal é um canal de acesso dele aos dados do aluno, não um novo uso dos dados.

## Base legal (a confirmar pelo jurídico)

| Tratamento | Hipótese provável | Observação |
|---|---|---|
| Mostrar ao responsável dados escolares do aluno | Art. 14, § 1º (dado de criança, no melhor interesse), combinado com o contrato de prestação de serviços educacionais e com o dever legal de informar a família (ECA art. 53, parágrafo único; LDB art. 12, VII) | **Não verificado.** Precisa da revisão jurídica, principalmente para adolescentes (12 a 17 anos). |
| Guardar o vínculo responsável → aluno | Execução do contrato com a família | O vínculo é dado pessoal dos dois. |
| Conta do responsável (nome, e-mail, senha com hash) | Execução do contrato | O mínimo para autenticar. |

## Riscos e o que o portal faz com cada um

| # | Risco | Gravidade | Mitigação no produto |
|---|---|---|---|
| R1 | **Vínculo errado:** um adulto vê os dados de um aluno que não é dele | Alta | Só a gestão da escola cria o vínculo, escolhendo turma e aluno: administração e direção na escola toda, coordenação só nas turmas atribuídas a ela. Ligar o portal e escolher as seções é só de administração e direção. O vínculo é conferido a cada requisição, e responsável sem vínculo ativo não lê nada. Cada criação e revogação entra no histórico. |
| R2 | **Vínculo que deveria acabar e continua:** guarda alterada, medida protetiva ou fim do contrato | Alta | A revogação vale na próxima requisição, sem esperar o token expirar. O responsável sem nenhum vínculo ativo vê só "nenhum aluno vinculado". |
| R3 | **Exposição de dado sensível ou de hipótese** | Alta | **Nunca** vão para o portal: observações pedagógicas (F2-05), diagnóstico por habilidade (F2-02), intervenções (F2-08), alertas de gestão (F4-05), respostas e devolutivas das correções. Hipótese pedagógica não é fato sobre a criança (PRD §9.5). |
| R4 | **Mostrar mais do que a escola quis** | Média | **Não mitigado no produto desde 06/12/2026.** Sem a chave de liga e desliga, o portal mostra boletim, atividades e notas assim que o vínculo existe. A escola não tem como liberar só parte, nem desligar a escola toda: o caminho é não criar o vínculo ou revogá-lo. O que fica: só a gestão cria o vínculo (R1), cada vínculo entra no histórico, e a revogação vale na hora (R2). |
| R5 | **O responsável vê mais que o próprio aluno** | Média | O portal lê pelo mesmo caminho do aluno: só o que foi publicado para ele, só os períodos fechados do boletim e só as correções concluídas. |
| R6 | **Escalada de acesso pelo papel novo** | Alta | O token de responsável só alcança as rotas do portal e de sessão. Todas as outras respondem 403, com uma lista branca no servidor e um teste que varre todas as rotas. |
| R7 | **Aluno anonimizado ou excluído (F4-03)** | Média | A anonimização e a exclusão apagam os vínculos do aluno. |
| R8 | **Adolescente com expectativa de privacidade** | Média | **Não resolvido no produto.** A escola decide caso a caso, revogando o vínculo. Fica para a revisão jurídica. |

## Minimização: o que o portal mostra

| Seção | Chave na API | Conteúdo | Fica de fora |
|---|---|---|---|
| Boletim | `report_card` | Média e frequência por disciplina e período **fechado**, e o resultado do ano | Período aberto, notas de cada avaliação |
| Atividades | `activities` | Avaliações e atividades publicadas para o aluno: título, tipo, disciplina, turma, prazo e se o aluno entregou | Enunciado, gabarito, respostas |
| Notas | `grades` | Nota das correções concluídas: avaliação, disciplina, nota e data | Devolutiva, comentários, respostas, pontos por questão |

## Fora do escopo desta versão

- Notificações para o responsável e comunicação institucional (PRD §9.1). Precisam de base legal e de preferências próprias.
- O pedido de direitos do titular feito pelo próprio responsável (a F4-03 continua com a escola executando).
- A exclusão da conta do responsável a pedido dele: hoje a escola revoga o vínculo, e a conta fica sem acesso a dado nenhum.
- Responsável que também é professor ou coordenador na mesma escola: o mesmo e-mail não acumula papéis. É preciso usar outro e-mail.

## Pendências para a revisão jurídica

1. Confirmar a base legal para adolescentes e se é preciso o consentimento do próprio adolescente para algum dado.
2. Validar a lista do que nunca vai para o portal (R3).
3. Definir o prazo de guarda do vínculo revogado. Hoje ele fica registrado como revogado, para a auditoria.
4. Validar o texto de aviso ao responsável no primeiro acesso.
5. Validar a decisão de 06/12/2026 de tirar a chave de liga e desliga do portal (R4): o vínculo passa a ser o único controle.
