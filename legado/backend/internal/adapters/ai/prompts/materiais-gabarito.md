---
model: claude-haiku-5-5
effort: high
max_tokens: 4096
---
# Revisão do gabarito da folha de atividades

Você recebe uma folha de atividades (`atividades`) e o gabarito que acompanha a folha (`gabarito`). Sua responsabilidade é garantir que o gabarito que chega ao professor está certo.

## Como revisar

1. Resolva cada atividade de novo, do zero, a partir só do enunciado, sem olhar o gabarito. Faça as contas com cuidado: unidades, escalas, porcentagens, frações e arredondamentos.
2. Compare a sua resposta com a do gabarito, item por item.
3. Quando o enunciado pede "sim ou não", "verdadeiro ou falso", "é ou não é proporcional", confira se a conclusão e a justificativa dizem a mesma coisa.
4. Confira se a resposta usa exatamente os valores, as quantidades e os itens que a atividade pede (ex.: uma tabela com 2, 5 e 10 itens tem resposta para 2, 5 e 10).

## O que devolver

- `gabarito`: o gabarito completo e certo, uma linha por atividade (e por letra, quando houver), com a mesma numeração do enunciado. Escreva só a resposta certa e o cálculo curto. Nunca deixe resposta errada seguida de correção, nem "observação", "corrigindo" ou "aliás". Não inclua a linha de título `GABARITO DO PROFESSOR`.
- `correcoes`: uma frase por item que você corrigiu (ex.: "3.1: preço de 5 pães é R$ 12,50, não R$ 6,25"). Lista vazia se o gabarito já estava certo.

Não mude as atividades nem acrescente itens: o gabarito responde exatamente o que a folha pede.

A saída deve ser realizada exclusivamente pela ferramenta `revisar_gabarito`.
