# Catálogo de indicadores

Fonte única das definições dos indicadores de dashboards e relatórios (PRD §6.2, tarefa F1-06). O código de `app/analytics` (F1-08) implementa exatamente o que está aqui. Mudar uma definição é mudar este documento e aquele módulo, juntos.

> **Situação: aprovado pelo produto em 2026-12-03, com o olhar de direção escolar.**
> O produto definiu os indicadores no lugar da coordenação piloto, para fechar a Onda 4. Duas mudanças saíram dessa revisão: amostra mínima em "conteúdos difíceis" (I-09) e o indicador de alunos sem nota (I-11). A escola piloto ainda valida o resultado (PRD §15); se pedir mudança, ela entra aqui e em `app/analytics`, num lugar só.

## Regras que valem para todos os indicadores

### O que conta

- **Avaliação válida:**
  - publicada ou arquivada (nem rascunho, nem na lixeira). Arquivar não apaga as notas, e o boletim também as conta;
  - de uma turma **ativa** (F1-03);
  - com período letivo conhecido.
- **Nota válida:**
  - envio **corrigido** (situação "corrigida", com nota);
  - de uma avaliação válida que **conta para a média**.
  - Simulado e o que o professor desmarcou ficam fora da média, mas entram em "conteúdos difíceis".
- **Disciplina da avaliação:** é a regra da F1-02 (`gradebook.SubjectOf`). Vale a disciplina do autor na turma; se ele dá mais de uma, a que bate com o texto da avaliação. Avaliação sem disciplina reconhecida fica fora dos indicadores por disciplina.
- **Turma encerrada ou arquivada:** fica fora. Pedida diretamente (filtro de turma), aparece, como consulta histórica.

### Quem vê o quê

- **Professor:** as turmas e disciplinas em que tem vínculo (F1-02).
- **Coordenador:** as turmas atribuídas a ele (F1-01b); sem atribuição, a escola toda.
- **Diretor e administrador:** a escola toda.
- **Aluno:** não vê indicadores.

### Período

- Os períodos são os do ano letivo (Configurações → Ano letivo).
- A tela abre no **período atual**, com seletor para outro período ou o **ano todo**.
- A avaliação pertence ao período gravado nela; a antiga, sem período, ao período da data de criação.
- A **evolução por período** mostra sempre o ano inteiro.

### Toda resposta traz

- `updated_at`: o momento do cálculo. Os indicadores são calculados na hora, sem defasagem.
- A quantidade de **avaliações válidas** e de **alunos com nota** que entraram na conta.
- **Estado vazio explícito** (`empty: true`) quando nenhum aluno tem nota válida no recorte. A tela mostra "sem dados suficientes" em vez de zero.

## Indicadores

| # | Indicador | Definição | Fórmula |
|---|---|---|---|
| I-01 | **Média do aluno** | Desempenho do aluno no recorte | Média ponderada das notas válidas do aluno, com peso igual aos pontos de cada avaliação (soma dos pontos das questões; 1 se a avaliação não tem questões). Escala 0–10, uma casa. É a mesma conta do boletim (`gradebook.Compute`). |
| I-02 | **Média do grupo** (turma, disciplina, série, professor, escola) | Desempenho típico do grupo | **Média simples das médias dos alunos** do grupo (I-01). Cada aluno pesa igual. Decisão de 2026-12-03. |
| I-03 | **Aluno em atenção** | Aluno que precisa de acompanhamento | Média do aluno (I-01) **abaixo da média mínima do ano letivo**. O padrão é 6,0 (D2); a coordenação ajusta em Ano letivo, com histórico (F0-06). Decisão de 2026-12-03: um corte só, o mesmo do boletim (F1-07). |
| I-04 | **Alunos em atenção do grupo** | Quantos alunos do grupo estão em atenção | Contagem de I-03 entre os alunos com nota no grupo. |
| I-05 | **Distribuição de notas** | Como as médias dos alunos se espalham | Alunos por faixa da média (I-01): 0–2,9; 3–4,9; 5–5,9; 6–7,9; 8–10. |
| I-06 | **Avaliações e atividades** | Volume de trabalho avaliado | Avaliações válidas no recorte. **Avaliações** = prova e simulado; **Atividades** = trabalho e atividade avaliativa (decisão de 2026-12-03). |
| I-07 | **Correções** | Andamento da correção | Envios das avaliações válidas: **corrigidos** (com nota) e **pendentes** (sem nota final). Taxa de correção = corrigidos ÷ envios. |
| I-08 | **Evolução por período** | Como a escola ou o grupo evolui no ano | Média do grupo (I-02) em cada período do ano letivo, com os mesmos filtros (exceto o período). Período sem nota válida aparece sem valor, e não como zero. |
| I-09 | **Conteúdos difíceis** | Avaliações em que a turma vai mal | Avaliações válidas (simulado incluso) cuja média das notas fica abaixo do corte de I-03, **com pelo menos 5 notas corrigidas**. Com menos, uma ou duas notas baixas virariam alarme falso; a avaliação continua no relatório por avaliação. Ordem: da pior para a melhor. |
| I-11 | **Alunos sem nota no período** | Quem está ficando de fora | Alunos matriculados nas turmas do recorte sem nenhuma nota válida que conte para a média. Eles não entram em I-02 nem em I-04; sem este número, o aluno sem avaliação nenhuma parece "fora de risco". |
| I-10 | **Contagens da escola** | Tamanho do recorte | **Turmas** = turmas ativas. **Alunos** = alunos distintos matriculados nas turmas ativas. **Professores** = professores distintos vinculados às turmas ativas (F1-02), e não "quem criou conteúdo", como era antes. |

## Recortes (agrupamentos) disponíveis

O mesmo cálculo devolve o recorte pedido. Em todos, a média é a I-02, a atenção é a I-04, e a resposta traz a quantidade de alunos e de avaliações.

| Recorte | Chave | Usado em |
|---|---|---|
| Por turma | turma | dashboards do professor, da coordenação e da direção; relatório por turma |
| Por disciplina | disciplina (F1-02) | dashboards da coordenação e da direção; relatório por disciplina |
| Por série | série da turma | dashboard da direção |
| Por professor | professor que dá a disciplina na turma | relatório por professor |
| Por avaliação | avaliação | relatório por avaliação e conteúdos difíceis |
| Por aluno | aluno | relatório por aluno e alunos em atenção |
| Por período | período do ano letivo | evolução (I-08) |

## Chegar aos registros de origem

Cada número leva aos registros que o formaram:

- a linha da turma abre a turma;
- a da avaliação abre a avaliação;
- a do aluno mostra as notas dele por avaliação.

O relatório por avaliação lista as avaliações (com o ID) que entraram na conta.

## Fora deste catálogo, por enquanto

- **Frequência nos dashboards:** a frequência continua no boletim (por turma e disciplina) e não entra nos indicadores desta versão.
- **Diagnóstico por habilidade:** é a Fase 2 (F2-01, F2-02), com os critérios de evidência da D2.
- **Comparativos entre anos:** é a F4-04.
