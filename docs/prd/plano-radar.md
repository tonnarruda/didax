# Plano de implementação · DIDAX Radar

Junta Diagnóstico e Intervenções em um módulo único e implementa o [PRD do Radar](prd-diagnostico-intervencao.md).

**Data:** 30/12/2026 · **Status:** código implementado na branch `radar`, ainda não publicado · **Base:** `main` (7576f4a5)

**Falta para usar com uma escola:**

- Aprovar os pré-requisitos (2.3). Há 87 ligações em rascunho, e nenhuma vale até uma pessoa da pedagogia aprovar no backoffice, em **Pré-requisitos BNCC**.
- Validar com a pedagogia os números da regra (seção 5).
- Criar o acesso dos alunos. Quem não tem conta não recebe investigação.
- Rodar os testes de ponta a ponta, que já estão escritos.

## 1. Viabilidade

**É viável, com três condições.** A maior parte do ciclo já existe. A investigação adaptativa, que é o diferencial, ainda não tem nada pronto e depende de conteúdo pedagógico, não só de código.

| Situação | RFs | Quais |
|---|---|---|
| Já existe | 6 de 31 | 007, 021, 023, 025, 026, 028 |
| Existe em parte | 14 de 31 | 001, 003, 004, 005, 006, 008, 009, 010, 012, 022, 024, 027, 029, 031 |
| Não existe | 11 de 31 | 002, 011, 013 a 019, 020, 030 |

**Condições:**

1. **Um responsável pedagógico com nome.** A BNCC não traz pré-requisitos, e o catálogo do Didax também não. Alguém precisa aprovar essas ligações. É a mesma pendência da D-7 do [PRD de gestão da aprendizagem](prd-acessos-e-gestao-da-aprendizagem.md).
2. **Questões suficientes por habilidade.** O banco é de cada escola e começa vazio. Uma investigação precisa de 9 a 15 questões revisadas (seção 5).
3. **Aluno com conta e aparelho.** A próxima questão depende da resposta anterior, então não funciona no papel.

### O que já dá para reaproveitar

| Capacidade do PRD | O que existe | Onde |
|---|---|---|
| Evidence Hub | Fato por aluno, questão e habilidade, lido da correção | `backend/internal/domain/correction/skill_fact.go` |
| Learning Profile e Gap Detection | Quatro situações, confiança, critérios por escola, histórico por período | `backend/internal/domain/diagnosis/diagnosis.go`, `backend/internal/app/analytics/diagnosis.go` |
| Intervention Engine | Registro, responsável, atividade de recuperação com IA | `backend/internal/app/interventions/service.go`, `backend/internal/app/recovery/service.go` |
| Progress Tracking | Comparação antes e depois, com "melhora isolada" e "sem evidência" | `backend/internal/domain/diagnosis/compare.go` |
| Radar Analytics | Alunos sem intervenção, próximo passo, painel da gestão | `backend/internal/app/interventions/pending.go`, `nextsteps.go`; `backend/internal/app/analytics/management.go` |

## 2. Onde o plano se afasta do PRD

| PRD | Proposta | Motivo |
|---|---|---|
| 14 coleções novas (§7.1) | **2 novas:** `skill_prerequisites` e `investigations` | Evidência e perfil saem da correção a cada leitura e nunca ficam desatualizados. O comentário do código registra 25 ms no p95 para uma turma, em escola de 1.020 alunos. Gravar cópias cria sincronização sem ganho. |
| 11 eventos internos (§9.1) | Nenhum na primeira versão | Sem perfil gravado, não há o que propagar. |
| Gerar questão com IA durante a investigação (RF-015) | Gerar **antes**, com revisão do professor | Evita criança esperando a IA ou recebendo questão ambígua. A RN-011 já proíbe esse tipo de questão no cálculo. |
| Resposta adaptativa atualiza a estimativa (RF-016) | A investigação gera uma **conclusão própria**, que não soma no percentual | Ver o quadro abaixo. |
| Aprovação de toda intervenção (RF-022) | Salvar a sugestão editada **é** a aprovação do professor, com autor e data | Um segundo aprovador cria fila e atrasa a ação. |
| Várias matrizes curriculares (RF-001) | Só BNCC, com a versão registrada | Nenhuma escola pediu outra matriz. |
| Educação Infantil e Ensino Médio | Fora da primeira versão | A Infantil não é avaliada por questões. No Médio, o código da BNCC não indica o ano, e a ordem entre habilidades fica frágil. |
| Visão da rede (RF-030) | Fica na F-08 | Depende de contrato e acesso de rede (blocos 10 a 12 de [task.md](task.md)). |

> **Por que a investigação não pode somar no percentual**
>
> O diagnóstico atual usa pontos obtidos ÷ pontos possíveis e ignora a dificuldade da questão. O teste adaptativo sobe a dificuldade quando o aluno acerta, então um bom aluno também erra bastante. Somar essas respostas marcaria dificuldade em quem domina a habilidade.

**Limitação aceita:** se a escola mudar os critérios, o histórico por período é recalculado com os novos, o que não atende à RN-013. As fotos de intervenções e as conclusões de investigações ficam congeladas. Guardar uma foto do perfil por período fica para depois.

## 3. Como o módulo fica

Um item de menu, **Radar**, no lugar de Gestão, Diagnóstico e Intervenções, para professor, coordenação, direção e administração.

| Aba | Conteúdo | Origem |
|---|---|---|
| Visão geral | Segue o mockup do Ton (30/12/2026): filtros de período, turma e disciplina; quatro números; "Onde agir hoje" com os gargalos de diagnóstico; habilidades mais críticas e o que mudou depois das intervenções. O padrão é o período de hoje. Tudo sai de `GET /v1/radar/overview` | Painel Gestão, reduzido |
| Evolução histórica | Segue o mockup do Ton (30/12/2026): quatro números do último período com nota, gráfico e tabela da média de cada turma, comparativo com a média mínima e o que fazer com a turma abaixo dela (`GET /v1/radar/history`). Exporta em planilha. O bloco de turmas com alerta, só da gestão, saiu | Painel Gestão |
| Diagnóstico | Segue os mockups do Ton (30/12/2026). Por habilidade: alunos em alerta, habilidades críticas, prioridade e mapa. Por aluno: cada um no seu nível (crítico, em hipótese, adequado); quem tem poucas questões fica à parte. Intervenção em grupo, por turma, com até três habilidades, ou por aluno. Exporta em planilha | `DiagnosisPage` |
| Investigações | Um cartão por habilidade e turma: em preparo, em andamento e concluídas. Os alunos e o caminho de cada um abrem num painel | Nova |
| Intervenções | Segue o mockup do Ton (30/12/2026): ativas, próxima ação e taxa de recuperação do período; cada intervenção com a etapa e a ação de agora; concluídas recentes e materiais da escola para a habilidade. Com poucas questões corrigidas, pede outra atividade em vez de mandar concluir. As do Letramento entram na mesma lista. Mais o detalhe e os alunos sem intervenção | `InterventionsPage`, `InterventionPage`, `PendingInterventionsPage` |

- O painel **Gestão** virou a Visão geral (decisão do Ton, 30/12/2026). Ela continua no Core: a escola sem o recurso `radar` vê o menu Radar só com essa aba, na coordenação e na direção.
- A administração vê só Visão geral, Diagnóstico e Evolução histórica, sem dado de aluno. A direção vê tudo e não altera nada.
- Professor, coordenação e direção têm a mesma tela em todas as seções. Muda só a ação: onde a direção não cria, há um link para ver os alunos.
- **Filtros:** uma barra só (`RadarFilters`) na linha do título, na mesma ordem e posição em todas as abas: período, turma, disciplina e exportar. O período aparece onde recorta os dados (Visão geral e Diagnóstico). Criar, buscar e ordenar ficam na linha da própria aba.
- `/gestao`, `/diagnostico` e `/intervencoes` redirecionam para o Radar, com os filtros, para não quebrar avisos e links salvos.
- As rotas atuais da API continuam. Só as novas usam `/v1/radar/`.
- O aluno não vê a palavra "Radar", nem dificuldade, nem hipótese. Vê "Atividade para você" na tela inicial e responde ali, sem menu novo.

### Recurso contratado

Um recurso `radar` substitui `diagnostico` e `intervencoes` no catálogo. A hora mais barata é agora, sem escola real em produção.

- **Contrato, plano e escola antigos:** ter um dos dois passa a valer `radar`. Quem tinha só Diagnóstico ganha Intervenções.
- **Cuidado:** não usar `LegacyModule` (`backend/internal/domain/school/modules.go`). Uma lista só com nomes antigos é lida como formato antigo e **ganha o Core inteiro**. É preciso um apelido separado, com teste.
- **Letramento sem Radar:** hoje essa escola vê o menu Intervenções. A lista dela passa para dentro do Letramento. Com os dois recursos, o Radar mostra as duas origens.
- **Core:** continua vendo só o total de alunos sem intervenção (F02-9).

## 4. Entregas

Cada linha é um PR. M cabe em um PR revisável; G talvez precise ser dividido.

### R0 · Preparação

| # | Entrega | Tamanho |
|---|---|---|
| ~~0.1~~ | Religar o CI: fora do plano (decisão do Ton, 30/12/2026). As suítes rodam localmente antes de cada entrega | – |
| 0.2 | Incluir Letramento e Fluência na anonimização do aluno, e Fluência na exportação. O Letramento já é exportado, mas `adapters/mongo/privacy.go` não anonimiza nenhum dos dois, e o Radar vai criar mais dados de criança | M |

### R1 · Módulo único

| # | Entrega | Tamanho |
|---|---|---|
| 1.1 | Recurso `radar` no catálogo, com leitura dos nomes antigos, backoffice, rotas, avisos e reserva de IA | G |
| 1.2 | Menu, abas e redirecionamentos; intervenções do Letramento no lugar novo | G |
| 1.3 | Visão geral por perfil | M |
| 1.4 | Marcas "evidências conflitantes" e "precisa de investigação", e a situação "não avaliada" | M |
| 1.5 | Perfil do aluno com habilidades, evidências, intervenções e observações na mesma tela | M |

**Pronto quando:** escola com contrato antigo entra sem perder acesso, links antigos abrem a tela certa e os cenários 1, 2, 4 e 6 do PRD passam em teste.

As marcas da 1.4 ficam **ao lado** das quatro situações atuais, sem virar situações novas. Assim, pendências, próximo passo e fotos já gravadas continuam valendo.

### Parada · Mostrar a uma escola

É a parada já prevista em [task.md](task.md), agora com o Radar no lugar das duas telas. Confirmar três coisas:

- A coordenação entende o Radar sem explicação?
- Os alunos têm conta e aparelho para responder na escola?
- O professor aceita revisar de 9 a 15 questões por investigação?

**Se as duas últimas respostas forem não, a R3 não deve começar.**

### R2 · Pré-requisitos e hipóteses

| # | Entrega | Tamanho |
|---|---|---|
| 2.1 | Ligações entre habilidades: tipo, justificativa, versão, revisor e data. Coleção própria, sem tocar em `bncc_skills` | M |
| 2.2 | Tela de revisão no backoffice. A IA sugere, e só ligação aprovada vale | G |
| 2.3 | Conteúdo: Matemática, 5º e 6º ano (59 habilidades), com pré-requisitos do 4º em diante | Pedagógico |
| 2.4 | Hipótese por regra: se o pré-requisito também está em dificuldade, mostrar as evidências dos dois | M |
| 2.5 | Prioridade das lacunas: habilidades que dependem dela, recorrência, acerto e confiança | M |

**Pronto quando:** o cenário 3 do PRD (divisão e multiplicação) passa, e toda hipótese mostra de onde veio.

### R3 · Investigação adaptativa

| # | Entrega | Tamanho |
|---|---|---|
| 3.1 | Regra da próxima questão, do encerramento e da conclusão, como função pura | M |
| 3.2 | Coleção `investigations`, com cópia das questões, respostas, motivo do fim e versão da regra; exportação e anonimização na mesma entrega | G |
| 3.3 | Preparo pelo professor: separar do banco, gerar o que falta, revisar e liberar | G |
| 3.4 | Tela do aluno: uma questão por vez, retomada, celular e teclado | G |
| 3.5 | Conclusão no diagnóstico, por uma função única usada em todas as telas | M |
| 3.6 | Investigação como reavaliação de uma intervenção | M |

**Pronto quando:** dois alunos com respostas diferentes recebem questões diferentes, nenhuma resposta da API ao aluno traz gabarito ou dificuldade, e queda de conexão não perde nem duplica resposta.

Na 3.6, a comparação atual só lê as atividades ligadas à intervenção (`after`, em `interventions/service.go`). A investigação precisa entrar ali.

### R4 · Recomendação e efeito

| # | Entrega | Tamanho |
|---|---|---|
| 4.1 | Sugestão de intervenção com IA: objetivo, estratégias, atividades e critério de sucesso, editável | M |
| 4.2 | Registro do que foi sugerido, editado, aceito ou descartado | M |
| 4.3 | Efeito das intervenções (F-06, bloco 8 de [task.md](task.md)) | M |

**Pronto quando:** nada sugerido pela IA vale sem o professor salvar, e o cenário 5 do PRD passa. Toda chamada de IA desconta da franquia da escola.

## 5. Regra inicial da investigação

Os números são ponto de partida e precisam de aprovação pedagógica.

- **Só múltipla escolha.** Verdadeiro ou falso tem 50% de acerto no chute, e discursiva depende de correção.
- **Começo:** dificuldade média na habilidade investigada. Acertou, sobe; errou, desce.
- **Dois erros em questão fácil:** passa para o pré-requisito aprovado.
- **Limite:** 8 questões, sendo até 5 da habilidade e 3 de pré-requisito.
- **Estoque mínimo:** 3 questões de cada dificuldade na habilidade e 3 para cada um de até dois pré-requisitos, total de 9 a 15. Serve à turma toda.

| Conclusão | Quando |
|---|---|
| Dificuldade confirmada | Pelo menos 3 questões da habilidade, com 2 erros em fáceis |
| Possível causa no pré-requisito | Dificuldade confirmada e pelo menos 2 erros no pré-requisito |
| Dificuldade não confirmada | Pelo menos 3 questões da habilidade, com 2 acertos em médias ou difíceis e nenhum erro em fácil |
| Inconclusiva | Qualquer outro caso, inclusive interrupção |

A dificuldade de cada questão é declarada pelo professor ou pela IA, sem calibração. Por isso a tela mostra as respostas junto da conclusão. BKT e TRI ficam fora até haver volume de respostas.

## 6. Decisões

| # | Pergunta | Recomendação | Trava |
|---|---|---|---|
| RD-1 | Um recurso `radar` ou manter os dois no contrato? | Um só, antes da primeira escola real | R1 |
| RD-2 | A investigação entra no `radar` ou é vendida à parte? | Dentro. É o que diferencia o módulo | R3 |
| RD-3 | Quem aprova pré-requisitos e regras? | Uma pessoa com nome | R2 |
| RD-4 | Por qual disciplina e ano começar? | Matemática, 5º e 6º ano. Trocar se a escola piloto pedir | R2 |
| RD-5 | Quem inicia a investigação? | Só o professor. O sistema sugere e não dispara sozinho | R3 |

## 7. Riscos

| Risco | Como reduzir |
|---|---|
| Construir a R3 sem escola usando | Parada depois da R1 |
| Professor não revisa as questões | Um estoque por habilidade, reaproveitado entre turmas; medir a desistência no preparo |
| Pré-requisito errado leva a uma causa errada | Só ligação aprovada vale, sempre apresentada como hipótese |
| Números diferentes entre telas | Ampliar o teste de consistência (`consistency_test.go`) a cada entrega |
| Aluno se sentir rotulado | Texto neutro e nenhuma conclusão visível para aluno ou família |

## 8. Ordem em relação ao que já estava planejado

1. R0 e R1.
2. Parada com a escola. O bloco 6 (uma conta, várias escolas) continua obrigatório antes da primeira escola real em produção.
3. R2, assim que houver responsável pedagógico.
4. R4.3, que não depende da investigação e pode ser adiantada.
5. R3 e o restante da R4.

Importar prova por planilha (bloco 7) disputa espaço com a R3. Sem provas corrigidas não há diagnóstico; se a escola piloto chegar sem dados no Didax, o bloco 7 vem antes.
