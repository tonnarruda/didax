# SPEC-017 — Boletim do aluno

- **Contexto:** o boletim é o diagnóstico final do aluno: média por disciplina e
  período, frequência e situação. O Didax é a fonte da nota (ainda não há escola com
  sistema de gestão próprio para conciliar). Base: tipo de avaliação e "conta para a
  média" (`assessment.Kind`, `CountsForGrade`), já implementados.
- **Escopo:** períodos da escola, período da avaliação, recuperação, fechamento,
  reabertura e a tela do aluno.
- **Status:** Em implementação — pronto: BL-01, BL-02, BL-03, BL-04 (sem "faltou sem justificativa"), BL-06, BL-07, BL-08 (sem notificação ao professor), BL-09, BL-10, BL-11, BL-12. Falta: BL-05 (recuperação), "faltou" do BL-04 e a notificação do BL-08.

## 1. Princípios

1. **Só o que conta entra na média.** Simulado fica fora, salvo escolha do professor.
   A mesma regra vale para o boletim e para a "Análise das turmas" (SPEC-010).
2. **Nota fechada não muda em silêncio.** Depois do fechamento, nada que altere a média
   daquele período é aceito. Só a coordenação reabre, e a reabertura fica registrada.
3. **O aluno só vê o que está fechado.** Período aberto aparece como "em andamento",
   sem média parcial: média que ainda vai mudar não serve de diagnóstico.
4. **O professor decide a recuperação** da sua turma, entre regras fixas e explicadas
   na tela.
5. **O sistema não reprova.** A situação final aponta o que a regra mostra; conselho de
   classe e recuperação final ficam fora do sistema nesta versão.

## 2. Requisitos

| ID | Requisito |
|---|---|
| **BL-01** | **Períodos da escola.** A coordenação define o ano letivo e seus períodos (padrão: 4 bimestres, com datas de início e fim sem sobreposição). Escola sem configuração usa o padrão: 1º bimestre 01/02–15/04, 2º 16/04–30/06, 3º 01/07–30/09, 4º 01/10–20/12, contínuos para toda data cair num período (antes do 1º, vale o 1º; depois do último, o último). Até 6 períodos; o ID é ano + posição (`2026-2`). Reduzir o número de períodos quando já há avaliação num período que deixaria de existir é recusado (409). Mudar datas de um período fechado é recusado (2ª entrega). |
| **BL-02** | **Média mínima e frequência mínima** por escola, editáveis pela coordenação. Padrão: média 6,0 e frequência 75% (LDB, art. 24, VI). |
| **BL-03** | **Período da avaliação.** Toda avaliação ganha `period_id`. Na criação, o padrão é o período da data atual; o professor pode trocar. Avaliações anteriores a este requisito caem no período da data de criação. Trocar o período de uma avaliação é recusado se o período de origem ou de destino estiver fechado. |
| **BL-04** | **Média do período** (por aluno, turma e período): média ponderada pelos pontos das avaliações que contam para a média, sobre as notas corrigidas. Envio pendente de correção bloqueia o fechamento (BL-07); prova sem envio do aluno conta como 0 só se o professor marcar "faltou sem justificativa" na correção, senão fica fora da média. |
| **BL-05** | **Recuperação.** Novo tipo de avaliação `recuperacao`, que nunca entra na média comum. O professor escolhe a regra por turma e período: **substitui** (a nota da recuperação vira a média), **média** (média entre as duas) ou **maior** (fica a maior). A regra só se aplica a quem fez a recuperação. A tela mostra o efeito da regra com um exemplo antes de salvar. |
| **BL-06** | **Frequência do período:** presenças ÷ aulas com chamada registrada na turma dentro das datas do período. Turma sem nenhuma chamada no período mostra "sem chamada", não 100%. |
| **BL-07** | **Fechamento pelo professor**, por turma e período. Pré-requisitos, listados na tela quando faltam: nenhuma correção pendente nas avaliações do período e regra de recuperação escolhida (se houver recuperação). Ao fechar, a média e a frequência de cada aluno são gravadas como foto (`period_results`), com quem fechou e quando. Depois de fechado, corrigir nota, mudar tipo/"conta para a média"/período de avaliação do período e lançar chamada no período são recusados (409) com mensagem que aponta a coordenação. |
| **BL-08** | **Reabertura pela coordenação**, com motivo obrigatório. Registra quem, quando e por quê. Ao fechar de novo, a nova foto substitui a anterior, e o histórico das fotos fica guardado. O professor é notificado da reabertura (SPEC-014). |
| **BL-09** | **Boletim do aluno** (`/aluno/boletim`): uma linha por disciplina, uma coluna por período com média e frequência, e a coluna **Resultado**. Período não fechado mostra "em andamento". Ao abrir uma célula, o aluno vê as avaliações que compõem a média (título, tipo, nota, pontos) e, separadas, as que não contam (simulados), para ele entender a nota. |
| **BL-10** | **Resultado anual** por disciplina, só com todos os períodos fechados: média anual = média simples das médias dos períodos. Situação: **Aprovado** (média ≥ mínima e frequência ≥ mínima), **Abaixo da média**, **Frequência insuficiente** ou ambos. Antes disso: "em andamento". |
| **BL-11** | **Quem vê.** O aluno vê só o próprio boletim. O professor vê o boletim das suas turmas; a coordenação, o da escola. Não há acesso de responsável nesta versão. A API do aluno nunca recebe o `student_id` pela requisição: vem da sessão. |
| **BL-12** | **Tela do professor**: por turma e período, a tabela de alunos com média, frequência e situação calculadas ao vivo (antes de fechar), as pendências que impedem o fechamento e o botão **Fechar período** com confirmação que diz o que deixa de ser editável. |

## 3. Dados novos

| Coleção / campo | Conteúdo |
|---|---|
| `school_terms` | escola, ano letivo, períodos (id, nome, início, fim), média mínima, frequência mínima |
| `assessments.period_id` | período da avaliação (BL-03) |
| `assessments.kind = recuperacao` | novo valor do tipo (BL-05) |
| `period_closures` | turma, período, status (`open`/`closed`), regra de recuperação, quem/quando fechou, histórico de reaberturas (quem, quando, motivo) |
| `period_results` | foto do fechamento: aluno, turma, período, média, frequência, versão |
| `submissions.absent` | "faltou sem justificativa" marcado na correção (BL-04) |

## 4. Fora do escopo

- Acesso de responsável (perfil e vínculo com aluno).
- Recuperação final, conselho de classe e decisão de aprovação/reprovação.
- Pesos diferentes por período na média anual.
- Conceito (A/B/C) ou nota por competência, no lugar de nota numérica.
- PDF/impressão do boletim e assinatura da escola.
- Integração com sistema de gestão escolar.

## 5. Decisões

| Decisão | Escolha | Por quê |
|---|---|---|
| Quem fecha | Professor, por turma; coordenação reabre | O professor sabe quando terminou de lançar; a reabertura precisa de alguém de fora para ter controle. |
| Regra de recuperação | Professor escolhe por turma e período | Escolha do produto; as três regras cobrem as práticas mais comuns. |
| Quem vê | Só o aluno (e professor/coordenação) | Não há perfil de responsável. |
| Média parcial ao aluno | Não mostrar | Média que ainda muda vira cobrança e não é diagnóstico (princípio 3). |
