# DIDAX-COM-002 · Implementação da cobrança por aluno (sem créditos)

Implementa o [DIDAX-COM-001](DIDAX-COM-001-precificacao-escolas.md) e retira os créditos de IA do produto.
Data: 21/12/2026 · Branch: `cobranca-por-aluno` · Substitui a decisão T-3 do
[DIDAX-BACKOFFICE-003](DIDAX-BACKOFFICE-003-implementacao-2.0.md) ("créditos mantidos por ora").

## 1. Decisões do Ton (21/12/2026)

| # | Tema | Decisão |
|---|------|---------|
| T-1 | Créditos | Retirar qualquer menção a créditos: tela, API, banco, textos. |
| T-2 | Letramento | Cobrado por **pacote de correções** (ex.: 1.000 correções válidas por X meses). 1 correção = 1 texto de aluno corrigido pela IA. A geração de temas também usa IA e **não consome**, mas o custo dela entra no preço do pacote. |
| T-3 | Sem pacote | Bloqueia novas correções do Letramento; o resto do Didax segue. |
| T-4 | Quem vê o saldo | Coordenação, direção e administração. O professor nunca vê número. |
| T-5 | Pacotes | Catálogo editável no backoffice; o operador lança um pacote do catálogo na escola; o que sobra vence. |
| T-6 | Preços | Em cadastro editável (muda sem deploy), nascendo com os valores do COM-001. |
| T-7 | Dados antigos | Descartados (produção só tem escola de teste). |
| T-8 | Valor fechado | Mantido (mês ou ano), para rede pública e exceções. |

## 2. Decisões de implementação (lacunas)

| # | Decisão | Por quê |
|---|---------|---------|
| D-01 | Preço por aluno e mínimo vêm dos **planos comerciais** do 2.0 (`commercial_plans`, já com Core R$ 4,90/R$ 990 e Gestão R$ 7,90/R$ 1.490). A antiga "tabela de preços" vira **condições comerciais**: implantação (R$ 1.500), desconto à vista (8%) e piloto (3 meses, 50%). | Uma fonte só de preço. Manter duas tabelas com o mesmo R$ 4,90 confundiria a operação. |
| D-02 | A proposta usa o plano **ativo e por aluno** do nível escolhido. Sem plano, grava rascunho mas não envia. Plano e versão ficam copiados na proposta e no contrato. | Proposta enviada não muda quando o preço muda (regra já existente). |
| D-03 | Mensal = alunos × preço, nunca abaixo do mínimo. Editar alunos no contrato recalcula com o preço e o mínimo da versão vigente. | COM-001 §5. |
| D-04 | Implantação entra **somada à primeira mensalidade**, e não como cobrança separada. Renovação não repete. | Mantém o cronograma determinístico (`Schedule`) e o livro de mensalidades sem um tipo novo de lançamento. |
| D-05 | Piloto: implantação isenta e desconto nas N primeiras mensalidades. Não combina com pagamento à vista nem com valor fechado anual. | Descontos sobre cobrança anual não têm "primeiros meses". |
| D-06 | À vista: uma cobrança por ano com o desconto; exige vigência em múltiplos de 12 meses. | O cronograma anual já existia (valor fechado anual). |
| D-07 | Valor fechado também paga implantação (pode ser zerada nas condições ou com piloto). | Regra única; exceção vira negociação. |
| D-08 | Desconto livre (%) da proposta antiga **saiu**. | O COM-001 só prevê à vista e piloto. Volta se os sócios pedirem. |
| D-09 | **Contagem de alunos**: o contrato guarda os alunos contratados; a aba do contrato mostra os alunos ativos no cadastro e acusa divergência quando passam do contratado. O mensal **não** é recontado sozinho no dia 1º. | Recontar todo mês exige reemitir mensalidades já geradas. Ver pendência P-01. |
| D-10 | Professores ilimitados: aplicar contrato zera o limite de professores da escola. | COM-001 §1. |
| D-11 | Letramento fora da proposta e do contrato. Aplicar contrato preserva o módulo Letramento se já estava ligado. | T-2. |
| D-12 | Correção do Letramento consome **uma correção por versão de texto**, na tarefa de correção. A transcrição da foto só roda se houver correção disponível (não consome). Falha definitiva da IA devolve a correção. Fluência leitora (reconhecimento de fala) não consome. | T-2; a transcrição sem correção depois seria custo sem entrega. |
| D-13 | Sem pacote, a tarefa fica `waiting_pack` e tenta de novo a cada 10 min; o professor vê "correção indisponível, fale com a coordenação", sem número. | T-3, T-4. |
| D-14 | Custo por correção medido = toda a IA do Letramento nos últimos 90 dias (temas + transcrição + correção) ÷ correções consumidas, em todas as escolas. Aparece no catálogo de pacotes. | T-2: base para embutir o custo dos temas no preço. |
| D-15 | Catálogo nasce com "1.000 correções, 12 meses, preço a definir". | Preço do pacote não foi informado. |
| D-16 | Alertas internos (painel "Precisa de atenção"): IA acima de 15% do valor mensal do contrato no mês; uso excepcional quando passa de 20% no mês e no anterior; Letramento sem pacote, com ≤10% restante ou vencendo em 30 dias. O custo do Letramento fica **fora** da conta dos 15%/20%. | COM-001 §8.3–8.4; o Letramento é pago pelos pacotes. |
| D-17 | Saldo pré-pago na Anthropic (aportes e conferências) continua, como "saldo no provedor", com dias restantes pelo gasto médio de 30 dias. | É a conta da Didax com o fornecedor, não saldo de escola. |
| D-18 | Câmbio dos relatórios de IA vem só do cadastro de câmbio; sem cotação, R$ 6,00. | O contrato não guarda mais câmbio. |
| D-20 | **Reserva de IA na Anthropic por escola** (pedido do Ton, 21/12): a venda é por aluno, mas o planejamento é gasto pelo professor. Reserva/mês = alunos × R$ 0,25 (correção pesada, COM-001 §4.1) + professores estimados × custo do professor de uso alto. O perfil do §4.1 vale como professor real (decisão do Ton). Por plano: Core R$ 2,15 (20 planos, 10 bancos, 8 avaliações × 1,5) e Gestão R$ 3,00 (+ 20 materiais, 10 quizzes, 10 edições × 1,5). Professores estimados = alunos ÷ 20, arredondado para cima (proporção da simulação do §6). Convertido pelo câmbio do cadastro. Aparece no contrato da escola e em Financeiro › Saldo no provedor (soma do mês e aporte sugerido); parâmetros editáveis em IA › Limites. Letramento fora. | O documento só tem um custo por professor (R$ 3,00, que já inclui materiais e quiz); a separação Core × Gestão é derivada da própria tabela do §4.1. Contrato de valor fechado sem alunos fica sem estimativa. |
| D-21 | **Limite semanal de ações de IA por pessoa** (decisão do Ton, 21/12): 5 ações por turma por dia, numa janela **semanal** (35 por turma, segunda a domingo no horário de Brasília) para o professor poder planejar a semana de uma vez. Limite = 35 × turmas do professor; quem não tem turma (professor novo, coordenação, direção) conta como 1 turma. Conta **ações** (gerar plano, prova, banco, material, quiz, revisar com IA, mensagem no chat), não chamadas ao modelo. A **correção não conta** (tem a franquia de correções) nem o Letramento (pacote). Ação que falha é devolvida. Ao atingir: 429 `ai_weekly_limit`, "Você atingiu o limite de uso da IA desta semana. Ele renova na segunda-feira." Sem contador na tela. O 35 é editável em Configurações › IA. | Contra abuso: antes, só 60/min por pessoa e 1.000/h por escola, que deixavam uma pessoa gastar ~R$ 22/h e travar a escola. |
| D-19 | `AI_SCHOOL_QUOTA` (1.000 chamadas/hora por escola) e o limite por usuário continuam como proteção invisível. | COM-001 §8.1. |

## 3. O que mudou

- **Removido:** ledger de créditos (franquia, pacotes, extrato, pesos, tetos e transferências por
  professor), cobrança nas rotas de IA, cobrança da transcrição de provas e da correção por lote,
  extrato em PDF/CSV, telas e rotas de créditos no app e no backoffice.
- **Novo:** pacotes de correções do Letramento (domínio `correctionpack`, serviço
  `correctionpacks`, coleções `literacy_packs` e `literacy_pack_uses`), catálogo e custo medido no
  backoffice, saldo para a gestão no app (`GET /v1/literacy/packs`), aviso à gestão.
- **Reescrito:** proposta, contrato, PDF da proposta e condições comerciais para cobrança por aluno.

## 4. Pendências e riscos

| # | Item |
|---|------|
| P-01 | **Recontagem mensal de alunos** (COM-001 §5: "alunos ativos no primeiro dia do mês") não é automática. Hoje a operação edita o contrato quando a divergência aparece. Decidir se a mensalidade deve ser recalculada sozinha. |
| P-02 | **Preço do pacote de correções** não definido. |
| P-03 | O adaptador Mongo dos pacotes não foi exercitado contra banco real nesta implementação (os testes de integração exigem `MONGO_URI`). Rodar antes do deploy. |
| P-04 | Coleções antigas (`ai_credit_*`, `ai_teacher_caps`) ficam órfãs no banco; apagar com cuidado, fora de `bncc_skills`. |
| P-05 | Propostas e contratos gravados no formato por professor não são mais lidos corretamente (T-7). |
| P-06 | Sem cobrança por ação, o único freio de custo no app é o limite de volume por hora. O alerta de 15%/20% é só para a Didax. |
