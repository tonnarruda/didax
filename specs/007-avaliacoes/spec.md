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
