# Avaliações

Professores criam avaliações manuais, geradas a partir de um briefing ou iniciadas por handoff de um plano de aula.

Os estados são `draft`, `published`, `archived` e `trashed`; as origens são `manual`, `ai` e `duplicate`. Uma avaliação em rascunho com itens pode ser publicada. Cada item contém enunciado, tipo, alternativas, resposta e pontuação positiva.

## Prova a partir de planos de aula (10/12/2026)

No briefing da geração com IA, o professor pode escolher até 10 planos de aula como base da prova (`plan_ids` em `POST /v1/assessments/generate`): os dele e os compartilhados com ele, da disciplina e da série do briefing, com busca pelo título. Plano que ele não vê, ou que não existe mais, recusa o pedido (422) sem chamar a IA.

- A IA recebe um resumo de cada plano (título, até 6 objetivos, conteúdo programático até 1.200 caracteres, até 8 etapas do roteiro e as habilidades BNCC), nunca o plano inteiro: o pedido não cresce com o tamanho dos planos.
- A prova cobre todos os planos, com ao menos uma questão de cada quando a quantidade permite; o restante é proporcional ao conteúdo. Com mais planos que questões, a tela avisa antes de gerar. Na geração em lotes paralelos, os planos são repartidos entre os lotes.
- Com planos, o assunto é opcional: a IA recebe os títulos como assunto e a prova se chama "<primeiro plano> e mais N planos", renomeável no editor.
- Escolher planos não preenche a lista de habilidades BNCC do briefing (que tornaria as habilidades obrigatórias em toda questão); as habilidades de cada plano seguem no resumo e a IA as prefere.
- Só na avaliação: o Banco de Questões usa o mesmo formulário sem os planos.

## Embaralhar a ordem das questões (17/12/2026)

Opção por avaliação, `shuffle_items` (bool, padrão falso) no `POST` e no `PATCH` de `/v1/assessments` e na resposta da avaliação. Pode ser ligada ou desligada em qualquer status, como os outros campos editáveis; persistida em `shuffle_items` (ausente = falso).

- **O que embaralha:** só a ordem das questões. Cada aluno recebe as mesmas questões numa ordem própria. As alternativas de cada questão não mudam de ordem.
- **Estável:** a ordem é determinística por (avaliação, aluno): reimprimir o caderno ou reabrir a prova digital dá a mesma ordem. A semente é o FNV-64a de `"<id da avaliação>|<id do aluno>"` num gerador PCG (`math/rand/v2`), com o Fisher-Yates feito no próprio código (sem `rand.Shuffle`), para a ordem não mudar com a versão do Go. Nunca depende do relógio. Uma ordem de referência fica fixada em teste: mudar o gerador seria uma versão nova da ordem e invalidaria as folhas impressas.
- **Correção:** as respostas continuam indexadas pelo índice original da questão na prova (`item_index`); só a numeração mostrada ao aluno muda. A correção, o gabarito, o resultado por habilidade e o boletim não mudam.
- **Prova digital:** o aluno que lê a avaliação (`GET /v1/assessments/{id}`) com a opção ligada recebe `item_order` (lista de índices: `item_order[posição]` é o índice em `items`); `items` continua na ordem original. Sem a opção, o campo não vem. O professor nunca recebe `item_order`.
- **Caderno com QR (SPEC-021):** a folha de bolhas sai na ordem do aluno, com o número que ele vê em cada linha (a posição dele, não o número original); o rodapé lista os números dele das discursivas; as páginas de respostas discursivas trazem os quadros na ordem dele, com o mesmo número. A revisão da página escaneada mostra, em cada resposta, `number` (o número que o aluno viu) ao lado de `item_index`.
- **Sem aluno:** a impressão sem folha (prova exportada sem caderno, visão do professor) sai na ordem original.
- **Reimpressão depois de ligar ou desligar:** mudar a ordem (ligar, desligar ou trocar as questões) muda a folha do aluno; baixar de novo gera QR novo, e a folha impressa antes passa a ser recusada (`layout_changed` enquanto o QR antigo ainda é o da folha; depois de baixar de novo, QR inválido). Ligar a opção com o caderno já impresso exige reimprimir.
