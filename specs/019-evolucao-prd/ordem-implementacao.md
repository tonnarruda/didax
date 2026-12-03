# Ordem de implementação

Esta é a sequência das 51 tarefas de [tasks.md](tasks.md), criada em 2026-12-03. Ela respeita as dependências entre tarefas e as decisões D1 a D5.

**Tamanho:** P (até 2 dias) · M (3 a 5 dias) · G (1 a 2 semanas), para 1 dev.

## Critérios usados para ordenar

1. **Dependência técnica primeiro.** Nenhuma tarefa entra antes do que ela precisa.
2. **O diferencial vem cedo.** O resultado por habilidade é a entrega mais barata que mostra à escola piloto o ciclo de diagnóstico (PRD §17).
3. **O dado é congelado antes de ser usado.** Cada prova corrigida antes da F0-08 vira um histórico que o diagnóstico não consegue usar com segurança.
4. **A fundação entra quando a primeira tarefa precisa dela**, e não toda de uma vez no começo. Por exemplo, a matriz de permissões entra logo antes do papel Diretor.

---

## Onda 1: dado confiável e primeiro resultado por habilidade

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 1 | **F0-08** Congelar o dado de avaliação | M | — | Base de tudo que é por habilidade. Cada semana sem ela gera histórico inutilizável. |
| 2 | **F1-15** Conferir os códigos da BNCC contra o catálogo | P | — | Impede que entrem códigos inválidos no dado que acabou de ser congelado. |
| 3 | **F1-16** Filtro "questões sem habilidade" | P | — | O professor completa as associações que faltam, o que aumenta a cobertura do resultado. |
| 4 | **F1-14** Resultado da avaliação por habilidade | M | F0-08 | **A primeira tela do diferencial**, que dá para mostrar à escola. |
| 5 | **F1-17** Sugestão de habilidade pela IA com revisão humana | M | F1-15 | Garante que só habilidades confirmadas pelo professor entram no diagnóstico (F2-01). |
| 6 | **F0-03** Modo dev bloqueado por padrão | P | — | É pequena e fecha uma brecha de segurança. Pode entrar em paralelo a qualquer momento da onda. |

**Ação fora do código, nesta onda:** começar a **F1-06 (catálogo de indicadores)** como documento e enviar para a coordenação da escola piloto. A aprovação externa demora, e ela bloqueia a F1-08 na Onda 4.

## Onda 2: fundação de acesso

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 7 | **F0-05** Matriz de permissões única | M | — | Pré-requisito do papel Diretor (F1-01), do vínculo do coordenador (F1-01b) e do responsável (F4-02). |
| 8 | **F0-04** Isolamento entre escolas garantido pela infraestrutura | G | — | Precisa existir antes das novas coleções de fatos (F1-08 e F2-01), para que elas já nasçam isoladas por escola. |
| 9 | **F0-07** Observabilidade | P | — | Sem ela, os erros da escola piloto só chegam por reclamação. |
| 10 | **F0-06** Auditoria para usuários da escola | M | — | Usada pelo histórico de configuração (F1-07) e pelas observações sobre alunos (F2-05). |

## Onda 3: estrutura acadêmica

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 11 | **F1-05** Histórico de avaliações da turma | P | — | Correção pequena na tela. |
| 12 | **F1-02** Turma com vários professores e várias disciplinas | G | — | Muda o modelo da turma. Tudo que é "por turma" ou "por disciplina" depende dela. |
| 13 | **F1-04** Cadastro de turmas pelo administrador | P | F1-02 | Só faz sentido com o novo modelo de vínculo. |
| 14 | **F1-03** Situação da turma | P | F1-02 | Turma encerrada precisa ficar fora dos indicadores. |
| 15 | **F1-01** Papel Diretor | M | F0-05, D3 | D3 já foi decidida: o diretor vê a escola inteira. |
| 16 | **F1-01b** Vínculo coordenador × turmas | M | F0-05, F1-02 | A atribuição é por turma, então depende do novo modelo de turma. |

## Onda 4: indicadores, dashboards e relatórios

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 17 | **F1-06** Catálogo de indicadores (aprovação final) | P | escola piloto | O documento começou na Onda 1. Aqui ele precisa estar aprovado. |
| 18 | **F1-07** Critério configurável de "aluno em atenção" | P | F0-06, D2 | D2 já foi decidida: média abaixo de 6,0. |
| 19 | **F1-08** Serviço de indicadores único | G | F1-06, F0-04, F1-02 | Todos os dashboards e relatórios usam esse serviço. |
| 20 | **F1-09** Dashboard do professor | M | F1-08 | |
| 21 | **F1-10** Dashboard do coordenador | M | F1-08, F1-01b | Precisa do vínculo para filtrar pelas turmas atribuídas. |
| 22 | **F1-11** Dashboard do diretor | M | F1-08, F1-01 | |
| 23 | **F1-12** Seis relatórios do PRD §6.3 | G | F1-08 | |
| 24 | **F1-13** Exportação de relatório em PDF | M | F1-12 | |

**Marco: Fase 1 concluída.** A coordenação e a direção piloto validam o resultado (PRD §15).

## Onda 5: diagnóstico e recuperação (o diferencial completo)

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 25 | **F2-01** Fato de desempenho por habilidade | G | F0-08, F1-17, F0-04 | Generaliza o cálculo que o F1-14 faz para uma avaliação só. |
| 26 | **F2-02** Motor de diagnóstico | G | F2-01, D2 | **Precisa da validação pedagógica com a escola piloto antes de ir para produção.** |
| 27 | **F2-03** Telas de diagnóstico | G | F2-02 | |
| 28 | **F2-04** Lista de alunos em atenção por habilidade | M | F2-02 | |
| 29 | **F4-03** Direitos do titular (LGPD) | M | — | **Antecipada da Fase 4.** A F2-05 cria dados sensíveis de menores, então exportar e excluir dados de um titular precisa existir antes. |
| 30 | **F2-05** Observação pedagógica sobre o aluno | M | F0-06, F4-03 | |
| 31 | **F2-06** Atividade direcionada a alunos ou grupos | M | — | Pode ser feita em paralelo a partir da tarefa 25. |
| 32 | **F2-07** Recuperação gerada a partir do diagnóstico | M | F2-02, F2-06 | |
| 33 | **F2-08** Entidade Intervenção | M | F2-07 | |
| 34 | **F2-09** Reavaliação e comparação antes/depois | G | F2-08 | Fecha o ciclo avaliação → diagnóstico → recuperação → reavaliação. |
| 35 | **F2-10** Indicadores de qualidade da IA | M | F2-07 | |

**Marco: Fase 2 concluída.** Professores e coordenação piloto validam que o diagnóstico faz sentido pedagogicamente.

## Onda 6: personalização institucional

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 36 | **F0-01** Guardar digitalizações e áudios em object storage | M | — | **Prazo final:** a biblioteca (F3-02) não funciona sem armazenamento persistente. Ver a seção "Tarefas adiadas". |
| 37 | **F0-02** Backup e teste de restauração do Mongo | P | D4 | **Prazo final:** antes da busca vetorial (F3-04). |
| 38 | **F3-01** Fila de jobs assíncronos | M | — | |
| 39 | **F3-05** Compartilhamento e modelos para todo conteúdo | G | F0-05 | Não depende de arquivos e pode começar junto com a F3-01. |
| 40 | **F3-06** Configurações institucionais da IA | M | F0-06 | |
| 41 | **F3-02** Biblioteca de documentos da escola | G | F0-01 | |
| 42 | **F3-03** Processamento de documentos | G | F3-01, F3-02 | |
| 43 | **F3-04** IA com documentos da escola (RAG) | G | F3-03, D4 | |

## Onda 7: comunicação e integrações

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 44 | **F4-04** Comparativos temporais | M | F1-08 | Pode ser antecipada, porque só depende da Fase 1. |
| 45 | **F4-01** Notificações persistidas e por e-mail | G | F2-02 | Os alertas novos (dificuldade recorrente, intervenção concluída) vêm do diagnóstico. |
| 46 | **F4-05** Inteligência de gestão | G | F2-02, F4-04 | |
| 47 | **F4-02** Portal dos responsáveis | G | F0-05, F4-03 | |
| 48 | **F4-06** API pública e integrações | G | levantamento de demanda | Só começa depois de as escolas clientes pedirem. |

## Onda 8: ano letivo

| # | Task | Tam. | Depende de | Por que aqui |
|---|---|---|---|---|
| 49 | **F1-18** Ano letivo da turma e virada do ano | G | F1-02, F1-01b | Separada da F1-01b em 2026-12-03 (a turma não tem ano letivo hoje). O prazo real é a primeira virada de ano da escola piloto: precisa estar pronta antes de criar as turmas de 2027. |

## Contínuas (sem posição fixa)

| # | Task | Como entra |
|---|---|---|
| 50 | **F0-09** Contrato da API e tipos gerados no frontend | Cada tarefa que mexe num módulo documenta as rotas dele no OpenAPI. |
| 51 | **F0-10** Redução de duplicação | Cada tarefa que mexe num módulo troca o teste com `memrepo` por teste com Mongo real. Não existe tarefa só de refatoração. |

---

## Tarefas adiadas

**F0-01 e F0-02** ficaram na Onda 6 porque você decidiu não fazê-las agora. Mantenho a recomendação de antecipar: as digitalizações e os áudios da escola piloto se perdem a cada deploy desde já, e o Mongo segue sem backup. A posição delas na Onda 6 é o **prazo final técnico**, não a posição ideal.

## Paralelização (se houver mais de 1 dev)

- **Dev A, cuidando do diferencial:** Ondas 1 e 5.
- **Dev B, cuidando da gestão:** Ondas 2, 3 e 4.
- **O ponto em que os dois se encontram é a F2-01.** Ela precisa da F0-04 (Dev B) e da F1-17 (Dev A).
