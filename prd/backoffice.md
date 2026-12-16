# PRD · Backoffice do Didax (operação da plataforma)

## 1. Identificação

| Campo | Valor |
|---|---|
| Documento | PRD do backoffice: onboarding da escola, contrato e cobrança, liberação de IA e extrato de uso |
| Versão | 1.2 (decisões P-01 a P-09 do Ton incorporadas em 2026-12-15) |
| Data | 2026-12-15 |
| Responsável | Ton (produto e implementação) |
| Status | **PROPOSTA** com todas as decisões de escopo tomadas; pronta para virar spec |
| Base | Reimplementação em andamento (branch `reestruturacao-didax`): identidade, escola, vagas, assinatura e carteira de IA já existem no backend |

Legenda usada em todo o documento: **CONFIRMADO** (decidido pelo Ton), **PROPOSTA** (recomendação deste PRD), **PENDENTE** (falta decisão), **DEPRECATED** (não usar mais).

## 2. Contexto e problema

O Didax vai a piloto com 1 a 3 escolas pequenas (10 a 15 professores cada). Hoje não existe um jeito seguro e repetível de:

1. **Colocar uma escola no ar**: cadastrar, definir quantos professores ela contratou, convidar a direção e acompanhar se ela de fato começou a usar.
2. **Registrar o que foi vendido**: plano, vagas, valor, vigência e se a escola está em dia. Sem isso, suspender uma escola inadimplente vira decisão no improviso.
3. **Controlar o custo da IA**: a IA é o maior custo variável. Sem teto por escola e sem extrato, uma escola pode consumir mais do que paga e ninguém percebe até a fatura do provedor chegar.
4. **Explicar o consumo**: quando a direção perguntar "por que a IA parou?", a operação precisa mostrar o que foi gasto, por quem e em quê.

A operação é feita por uma pessoa (o próprio Ton). O backoffice precisa resolver isso com **pouco código novo e pouca rotina manual**.

## 3. Objetivo

Permitir que **uma pessoa da operação coloque uma escola no ar em menos de 15 minutos**, registre o contrato, controle a IA dela e responda qualquer pergunta sobre consumo, **sem tocar no banco de dados**.

## 4. Justificativa de negócio

- **Piloto depende disso**: sem onboarding pelo backoffice, cada escola nova exige script no banco, com risco de erro em dados de cliente.
- **Margem depende disso**: o preço citado na estratégia (R$ 240 por professor, ou R$ 3.700 por escola; periodicidade **PENDENTE**) só fecha conta se o custo de IA por escola tiver teto e for visível.
- **Cobrança sem surpresa**: a diretriz do produto proíbe cobrança automática inesperada; a expansão de capacidade é sempre autorizada por alguém.

## 5. Personas envolvidas

| Persona | Papel no backoffice |
|---|---|
| **Operação Didax** (`PLATFORM_ADMIN`) | Único usuário do backoffice. Cadastra escolas, registra contratos, libera IA, lê extratos. Hoje é o Ton. |
| **Direção da escola** (`SCHOOL_ADMIN`) | Não acessa o backoffice. Recebe o convite e passa a gerir a própria escola no app. É afetada por suspensão, vagas e teto de IA. |
| **Coordenação** (`COORDINATOR`) | Não acessa o backoffice. Vê o saldo e o extrato da escola no app (já existe no backend). |
| **Professor** (`TEACHER`) | Não acessa o backoffice. É quem consome a IA e quem sente o teto. |

## 6. Escopo

Organizado em quatro blocos, na ordem de entrega recomendada.

**Bloco A · Onboarding da escola**
- Cadastro da escola (nome, CNPJ, contato).
- Convite da direção (e, opcionalmente, coordenação e professores) com link copiável.
- Situação do onboarding: convite aceito, ano letivo aberto, turmas criadas, primeiro plano gerado.
- Lista de escolas com busca e filtro por situação.

**Bloco B · Contrato e cobrança (registro manual)**
- Contrato da escola: vagas de professor, valor, periodicidade, início e fim da vigência.
- Situação financeira marcada à mão: em dia, em atraso, suspensa.
- Suspender e reativar a escola (corte suave, já definido).

**Bloco C · Liberação de IA**
- Cota mensal de IA da escola.
- Extra pontual autorizado, com motivo.
- Bloqueio e desbloqueio da IA da escola.

**Bloco D · Extrato de uso**
- Extrato da escola: cotas, extras e cada uso, com data, pessoa e ação.
- Resumo do mês por professor e por ação.
- Custo real estimado do provedor por escola (margem).
- Exportação em CSV.

**Bloco E · Distribuição de créditos na escola (app da escola, não backoffice)**
- A escola recebe o pacote de créditos do contrato e a direção ou a coordenação distribui entre os professores.
- Cada professor tem o próprio saldo do mês e o vê no app.
- Créditos não distribuídos ficam na reserva da escola.

## 7. Fora de escopo

| Item | Por quê |
|---|---|
| Gateway de pagamento, boleto, Pix, nota fiscal automática | Caro de integrar e manter para 1 a 3 escolas. A cobrança fica fora do sistema (boleto/NF emitidos à mão); o backoffice só **registra**. Volta quando houver mais de ~10 escolas. |
| Autocadastro da escola (self-service) | **CONFIRMADO**: escola só é cadastrada pelo backoffice. |
| Período de teste (trial) | **CONFIRMADO**: sem trial. |
| Edição do catálogo (séries, disciplinas, matriz, BNCC) | **CONFIRMADO (D-43)**: só leitura; o seed cobre o catálogo. |
| Vários operadores com papéis diferentes, trilha de auditoria completa | Uma pessoa opera hoje. O backend já grava quem fez cada concessão de IA; auditoria geral fica para depois. |
| Plano de aula escrito à mão | **CONFIRMADO (P-06)**: não existirá; todo plano nasce da IA. Os tipos de plano que já existem permanecem (por aula e anual, com divisão em bimestre, trimestre e semestre). |
| Módulos pagos por escola (letramento, quiz, frequência, notificações) | **CONFIRMADO**: são módulos posteriores; o liga/desliga por escola entra junto com o primeiro módulo pago. |
| Relatórios pedagógicos e painéis da escola | São do app da escola, não do backoffice. |

## 8. Regras de negócio

### 8.1 Escola e onboarding

| # | Regra | Status |
|---|---|---|
| RN-01 | Escola só é criada pelo backoffice. | CONFIRMADO |
| RN-02 | CNPJ é conferido (dígitos verificadores) e não pode repetir entre escolas. | CONFIRMADO (já no backend) |
| RN-03 | O backoffice convida `SCHOOL_ADMIN`, `COORDINATOR` e `TEACHER`. Direção e coordenação convidam só `TEACHER`. | CONFIRMADO |
| RN-04 | Convite vale por um link de uso único; gerar um novo link invalida o anterior. | CONFIRMADO |
| RN-05 | Toda escola nasce com pelo menos um convite de direção. Escola sem direção ativa ou convidada aparece como "onboarding incompleto". | PROPOSTA |
| RN-06 | A situação do onboarding é calculada, não digitada: convite da direção aceito → ano letivo ativo → ao menos uma turma com disciplina e professor → primeiro plano gerado. | PROPOSTA |

### 8.2 Contrato, vagas e cobrança

| # | Regra | Status |
|---|---|---|
| RN-10 | A venda é por **vagas de professor**. Ocupa vaga o `TEACHER` ativo ou convidado; direção e coordenação não ocupam. | CONFIRMADO |
| RN-11 | Sem limite de turmas. | CONFIRMADO |
| RN-12 | O contrato registra: vagas, valor, periodicidade (mensal, semestral ou anual), início e fim da vigência e observação livre. | PROPOSTA |
| RN-13 | Mudar as vagas do contrato muda o limite de vagas da escola na hora. Reduzir abaixo do que já está ocupado é permitido, mas bloqueia novos convites e reativações até a escola liberar vagas (nenhum professor é desligado automaticamente). | PROPOSTA |
| RN-14 | Situação financeira é marcada à mão pela operação: **em dia**, **em atraso**, **suspensa**. "Em atraso" só sinaliza; não corta nada. | PROPOSTA |
| RN-15 | Suspensão é **corte suave**: bloqueia convites, reativações e IA; o resto do app segue funcionando (a escola não perde acesso aos planos). | CONFIRMADO |
| RN-16 | Suspender e reativar pedem confirmação e motivo; o motivo fica no histórico da escola. | PROPOSTA |
| RN-17 | Fim da vigência sem renovação **não** suspende sozinho; o backoffice avisa (lista "contratos vencendo em 30 dias" e "vencidos"). | PROPOSTA |

### 8.3 IA

| # | Regra | Status |
|---|---|---|
| RN-20 | IA não é ilimitada. A escola compra créditos pelo contrato e os distribui aos professores. | CONFIRMADO (P-02) |
| RN-21 | O pacote do contrato é **200 créditos por vaga de professor por mês**; uma escola com 12 vagas recebe 2.400 por mês. O número vale para o piloto e será revisto com o consumo medido. | CONFIRMADO (P-03, P-07) |
| RN-21a | O pacote renova todo mês; o que sobra não acumula. | CONFIRMADO (P-04) |
| RN-21b | Mudar as vagas do contrato muda o pacote a partir do mês seguinte; para o mês corrente, a operação usa extra. | CONFIRMADO (P-04) |
| RN-22 | Extra pontual só por ação da operação, com motivo obrigatório; entra na **reserva da escola** e vale até o fim do mês corrente. Nunca há cobrança automática por passar do pacote. | PROPOSTA (o extra já existe no backend; reserva e validade mensal são propostas) |
| RN-23 | Acabou o saldo do professor: a IA para **para ele** até a renovação ou até a escola distribuir mais. Planos já criados continuam editáveis. | CONFIRMADO (P-02) |
| RN-24 | A operação pode bloquear a IA de uma escola sem suspendê-la (ex.: abuso, custo fora do normal). | PROPOSTA |
| RN-25 | Uma ação de IA que falha não é cobrada da cota. | CONFIRMADO (já no backend) |
| RN-26 | A unidade mostrada à escola e ao professor é **crédito**. | CONFIRMADO (P-01, "por enquanto"): decisão do Ton que contraria a diretriz geral do produto de não usar créditos como unidade comercial; revisar depois do piloto. |
| RN-27 | O custo de cada ação (quanto consome da cota) é tabela da plataforma, igual para todas as escolas, mantida pela operação. | PROPOSTA |

### 8.4 Distribuição na escola

| # | Regra | Status |
|---|---|---|
| RN-40 | O pacote do mês tem duas partes: **saldos dos professores** e **reserva da escola** (o que não foi distribuído). | PROPOSTA |
| RN-41 | Quem distribui: direção e coordenação. | CONFIRMADO (P-08) |
| RN-42 | Padrão sem esforço: cada professor ativo recebe automaticamente 200 por mês na renovação; a escola só mexe se quiser dar mais a um e menos a outro. | CONFIRMADO (P-09) |
| RN-43 | Distribuir é mover da reserva para um professor, ou de um professor para a reserva; a soma nunca passa do pacote do mês mais os extras. | PROPOSTA |
| RN-44 | O professor só gasta o próprio saldo; não usa a reserva direto. | PROPOSTA |
| RN-45 | Professor suspenso ou que sai da escola: o saldo restante volta para a reserva. | PROPOSTA |
| RN-46 | Professor que entra no meio do mês recebe, **no momento em que aceita o convite** (não ao ser convidado), até 200 créditos tirados da reserva: 200 se a reserva tiver, senão o que ela tiver. Sem cálculo proporcional aos dias. | PROPOSTA (pergunta do Ton em 2026-12-15) |
| RN-46a | Recebeu menos de 200 (reserva insuficiente, típico de substituição de quem já gastou parte do mês): a direção e a coordenação são avisadas na tela de distribuição e podem completar tirando de outro professor. | PROPOSTA |
| RN-46b | Professor reativado no meio do mês segue a mesma regra do professor novo. | PROPOSTA |
| RN-47 | O professor vê o próprio saldo e o próprio extrato; direção e coordenação veem todos. | CONFIRMADO (D-45 resolvida por P-02) |
| RN-48 | Toda distribuição fica no extrato com quem moveu, de quem para quem e quanto. | PROPOSTA |

### 8.5 Extrato

| # | Regra | Status |
|---|---|---|
| RN-30 | Todo movimento da cota fica registrado e não é apagado: cota do mês, extra (com quem concedeu e motivo), uso (pessoa, ação, plano), estorno de falha. | CONFIRMADO (o livro-razão existe no backend) |
| RN-31 | Apagar um plano não devolve a cota usada para gerá-lo. | CONFIRMADO |
| RN-32 | O custo real do provedor por escola é **estimado** a partir dos tokens registrados em cada chamada; a conferência com a fatura do provedor é feita à mão no console dele (não há API administrativa disponível). | CONFIRMADO (limitação atual) |

## 9. Fluxos principais

### F-1 · Colocar uma escola no ar (meta: até 15 minutos)

1. Operação abre **Escolas → Nova escola**, informa nome, CNPJ, e-mail e telefone de contato.
2. Na mesma tela informa o **contrato**: vagas de professor, valor, periodicidade, início e fim.
3. O **pacote de créditos** aparece calculado (200 × vagas, RN-21); a operação só confere.
4. Informa nome e e-mail da **direção**. Ao salvar, o sistema cria a escola, o contrato, a carteira de IA e o convite.
5. A tela final mostra o **link do convite** para copiar e mandar por WhatsApp ou e-mail (o sistema não envia e-mail nesta versão).
6. A escola aparece na lista com onboarding "aguardando direção".

### F-2 · Acompanhar o onboarding

1. A lista de escolas mostra a etapa do onboarding de cada uma (RN-06) e há quanto tempo está parada.
2. Na ficha da escola, a operação vê convites pendentes, pode gerar novo link ou cancelar.

### F-3 · Ajustar o contrato

1. Ficha da escola → **Contrato** → editar vagas, valor ou vigência.
2. Se as vagas ficarem abaixo das ocupadas, o sistema avisa o efeito (RN-13) antes de confirmar.

### F-4 · Suspender e reativar

1. Ficha da escola → **Suspender** → motivo obrigatório → confirmação que lista os efeitos (sem convites, sem reativações, sem IA).
2. Reativar desfaz os bloqueios na hora.

### F-5 · Liberar IA (backoffice)

1. Ficha da escola → **IA**: mostra o pacote do mês, quanto foi distribuído, a reserva, quanto foi usado e a projeção (no ritmo atual, os créditos acabam em X dias).
2. **Conceder extra**: quantidade e motivo; a reserva da escola sobe na hora e o extrato registra.
3. O pacote muda sozinho quando as vagas mudam (RN-21b), a partir do mês seguinte.
4. **Bloquear IA**: motivo; a escola vê "IA indisponível: fale com o Didax".

### F-8 · Distribuir créditos (app da escola, direção ou coordenação)

1. **Créditos de IA** → lista de professores com saldo do mês, usado e disponível; reserva da escola no topo.
2. "Dar mais" ou "tirar" de um professor: quantidade; o movimento sai ou entra na reserva (RN-43).
3. O professor vê o saldo novo na hora, na barra superior.

### F-6 · Responder "para onde foi a IA?"

1. Ficha da escola → **Extrato**, filtro por mês, pessoa e ação.
2. Resumo no topo: total do mês, por professor (top 5) e por ação.
3. Exportar CSV.

### F-7 · Visão da operação (painel inicial do backoffice)

Lista curta do que pede atenção:
- escolas com onboarding parado há mais de 7 dias;
- escolas com cota acima de 80% antes do dia 20;
- contratos vencendo em 30 dias e vencidos;
- escolas em atraso;
- custo estimado do provedor no mês contra a receita do mês (margem bruta da IA).

## 10. Requisitos funcionais

| ID | Requisito | Bloco | Base no backend atual |
|---|---|---|---|
| FR-01 | Login do backoffice só para `PLATFORM_ADMIN`; o usuário da operação é criado no boot pelo seed. | — | Existe |
| FR-02 | Lista de escolas com busca por nome ou CNPJ, filtro por situação (ativa, suspensa), situação financeira e etapa do onboarding. | A | Lista e busca existem; situação financeira e onboarding são novos |
| FR-03 | Nova escola em uma tela: dados, contrato, cota de IA e direção (F-1). | A, B, C | Cadastro e convite existem; contrato é novo |
| FR-04 | Ficha da escola com abas: Visão geral, Equipe e convites, Contrato, IA, Extrato, Histórico. | A–D | Parcial |
| FR-05 | Convites: criar, gerar novo link, cancelar; link copiável. | A | Existe |
| FR-06 | Etapa do onboarding calculada (RN-06). | A | Novo (leitura de dados que já existem) |
| FR-07 | Contrato: criar e editar vagas, valor, periodicidade, vigência, observação; vagas refletem no limite da escola. | B | Vagas existem; contrato é novo |
| FR-08 | Situação financeira manual (em dia, em atraso, suspensa) com motivo. | B | Suspender/reativar existe; "em atraso" é novo |
| FR-09 | Histórico da escola: mudanças de contrato, suspensões, extras e bloqueios, com quem e quando. | B, C | Extras já registram quem concedeu; resto é novo |
| FR-10 | IA: ver cota, usado, disponível e projeção; conceder extra com motivo; mudar cota; bloquear e desbloquear. | C | Carteira, cota e extra existem; bloqueio e projeção são novos |
| FR-11 | Extrato com filtros e resumo por pessoa e por ação; exportação CSV. | D | Livro-razão existe; resumo e CSV são novos |
| FR-12 | Custo estimado do provedor por escola e no total do mês, a partir dos tokens registrados. | D | Registro de chamadas existe; cálculo é novo |
| FR-13 | Painel da operação (F-7). | A–D | Novo |
| FR-14 | Tabela de custo por ação de IA visível no backoffice (só leitura nesta versão). | C | Existe como configuração |
| FR-15 | Pacote mensal calculado como 200 × vagas do contrato; renovação mensal; mudança de vagas vale no mês seguinte. | C | Cota mensal existe; o cálculo por vaga é novo |
| FR-16 | Saldo por professor e reserva da escola; distribuição padrão automática (RN-42); débito da IA no saldo do professor. | E | **Novo no backend** (carteira por professor) |
| FR-17 | Tela de distribuição no app da escola para direção e coordenação (F-8). | E | Novo |
| FR-18 | Saldo e extrato do próprio professor no app. | E | Novo (leitura) |
| FR-19 | Remover do backend a rota de plano escrito à mão (`POST /ai/lesson-plans`). | — | Remoção (P-06) |

## 11. Requisitos não funcionais

| ID | Requisito |
|---|---|
| NF-01 | **Custo de construção mínimo**: reaproveitar o backend já feito (identidade, escola, vagas, assinatura, carteira de IA) e o kit de componentes já feito no front (tabelas, formulários, modais, avisos). Nenhuma biblioteca nova. |
| NF-02 | Backoffice é desktop primeiro (uso pela operação em computador); funciona em tablet; celular só para consulta. |
| NF-03 | Toda ação que muda dinheiro, acesso ou IA (contrato, suspensão, extra, bloqueio) pede confirmação e fica no histórico. |
| NF-04 | Nenhum dado de uma escola aparece em outra; o backoffice é a única superfície que vê várias escolas. |
| NF-05 | Exportação CSV abre corretamente no Excel em português (separador `;`, UTF-8 com BOM). |
| NF-06 | Testes automáticos só com a IA simulada; nenhum teste chama o provedor real. |
| NF-07 | O backoffice fica em endereço separado do app da escola (`backoffice.…`), com a mesma API. |

## 12. Permissões e acessos

| Ação | Operação (`PLATFORM_ADMIN`) | Direção | Coordenação | Professor |
|---|---|---|---|---|
| Entrar no backoffice | Sim | Não | Não | Não |
| Criar escola, contrato, convite de direção | Sim | Não | Não | Não |
| Convidar professor | Sim | Sim (no app) | Sim (no app) | Não |
| Suspender e reativar escola | Sim | Não | Não | Não |
| Conceder extra, mudar cota, bloquear IA | Sim | Não | Não | Não |
| Distribuir créditos entre professores | Não (só concede extra à escola) | Sim (no app) | Sim (no app) | Não |
| Ver extrato da escola | Sim (todas) | Sim (só a sua, no app) | Sim (só a sua, no app) | Só o próprio |
| Ver o próprio saldo | — | Sim | Sim | Sim |

## 13. Estados e exceções

| Situação | Comportamento esperado |
|---|---|
| CNPJ inválido ou já cadastrado | Bloqueia o cadastro com a mensagem no campo; nada é criado. |
| Falha no meio do cadastro (ex.: o convite não foi criado) | Nada fica pela metade: ou cria escola, contrato, carteira e convite, ou não cria nada. |
| Convite vencido ou já usado | A ficha mostra a situação e oferece "gerar novo link". |
| Vagas reduzidas abaixo das ocupadas | Aviso antes de confirmar (RN-13); depois, a ficha mostra "acima do contratado". |
| Escola suspensa tenta usar IA ou convidar | O app da escola mostra a mensagem de assinatura; o backoffice mostra a escola como suspensa no topo da ficha. |
| Saldo do professor esgotado | O professor vê que os créditos dele acabaram, quando renovam e que pode pedir mais à coordenação; a direção vê o professor em destaque na distribuição. |
| Reserva da escola zerada e professor pede mais | A escola só pode tirar de outro professor; o painel da operação lista a escola como "pacote esgotado". |
| Professor novo sem reserva | Entra com saldo zero e a escola recebe o aviso (RN-46). |
| Extra com motivo vazio ou quantidade fora do limite | Bloqueia com a mensagem no campo. |
| Provedor de IA fora do ar | Nada é descontado (RN-25); o extrato não registra uso. |
| Contrato vencido | Selo "vencido" na lista e no painel; nenhum bloqueio automático (RN-17). |
| Escola sem nenhum uso de IA no mês | Extrato vazio com a mensagem "Nenhum uso neste mês". |

## 14. Integrações e dependências

| Dependência | Situação |
|---|---|
| Identidade, sessões, convites (SPEC-002) | Pronto no backend |
| Escola, vagas, assinatura, turmas (SPEC-003) | Pronto no backend |
| Carteira de IA, extras, livro-razão, registro de chamadas (SPEC-004) | Pronto no backend |
| Contrato, situação financeira, histórico da escola | **Novo no backend** (pequeno: um documento por escola + eventos) |
| Bloqueio de IA por escola | **Novo no backend** (uma marca na carteira conferida antes de cada ação) |
| Carteira por professor, reserva, distribuição | **Novo no backend**: era a SPEC-008 proposta na D-45; é a maior parte do custo novo deste PRD |
| Resumo do extrato, CSV, custo estimado | **Novo no backend** (consultas sobre dados que já existem) |
| Provedor de IA (Anthropic) | Sem API administrativa de saldo; conferência manual no console (RN-32) |
| Envio de e-mail | Não existe; convite é por link copiado |
| Gateway de pagamento | Fora de escopo |

## 15. Critérios de aceite

**Onboarding**
- Cadastrar uma escola com dados válidos, contrato, cota e direção gera, numa única confirmação, a escola, o contrato, a carteira com a cota e um link de convite copiável.
- Cadastrar com CNPJ já usado mostra o erro no campo e não cria escola, contrato nem convite.
- A direção que abre o link define a senha e entra no app já na escola nova.
- A lista de escolas mostra a etapa do onboarding correta para uma escola em cada etapa (RN-06).
- Gerar novo link invalida o anterior: o link antigo mostra "convite não vale mais".

**Contrato e cobrança**
- Mudar as vagas de 10 para 12 permite convidar mais 2 professores no app sem outra ação.
- Reduzir as vagas abaixo das ocupadas mostra o aviso antes de confirmar; depois disso, o app recusa novos convites e reativações de professor, e nenhum professor ativo é desligado.
- Suspender com motivo bloqueia na hora convites, reativações e IA da escola; planos, turmas e equipe continuam acessíveis no app.
- Suspender sem motivo é recusado.
- Marcar "em atraso" não bloqueia nada no app e aparece no painel da operação.

**IA**
- Uma escola com 12 vagas recebe pacote de 2.400 no mês; cada professor ativo começa com 200.
- Conceder um extra de 100 deixa a reserva da escola 100 maior na hora; o extrato mostra o extra com quem concedeu e o motivo.
- Com o saldo dele esgotado, o professor recebe a mensagem de créditos esgotados e consegue editar e apagar planos existentes; outro professor da mesma escola com saldo continua usando a IA.

**Distribuição**
- A coordenação dá 50 da reserva a um professor: o saldo dele sobe 50, a reserva desce 50 e o extrato registra quem moveu.
- Tentar distribuir mais do que a reserva tem é recusado com a mensagem do saldo disponível.
- Suspender um professor com 80 de saldo devolve os 80 à reserva.
- Escola com 12 vagas e 11 professores: o 12º aceita o convite no dia 20 e começa com 200; a reserva desce 200.
- Professor que gastou 150 é suspenso (50 voltam à reserva) e o substituto aceita o convite: o substituto recebe 50 e a tela de distribuição avisa que ele começou com menos de 200.
- Professor apenas convidado (não aceitou) não recebe crédito e não tira nada da reserva.
- O professor vê só o próprio saldo e extrato; ao chamar a API de distribuição, é recusado.
- Bloquear a IA de uma escola com cota sobrando impede o uso de IA nela; desbloquear volta ao normal; as duas ações aparecem no histórico.
- Uma ação de IA que falha não altera o disponível nem gera linha de uso no extrato.

**Extrato**
- O resumo do mês soma exatamente as linhas do extrato do mesmo período.
- O CSV exportado tem as mesmas linhas que a tela com os mesmos filtros e abre no Excel com acentos corretos.
- O custo estimado do mês por escola é a soma dos tokens das chamadas dela vezes o preço vigente do modelo.

**Acesso**
- Um usuário de escola (qualquer papel) que tenta abrir o backoffice recebe "sem permissão" e não vê nenhum dado.
- Chamar diretamente a API de contrato, extra ou suspensão com um usuário de escola é recusado pelo backend (falsificação: esconder o botão não basta).

## 16. Cenários de validação

| # | Cenário | Como validar |
|---|---|---|
| V-1 | Onboarding completo de uma escola fictícia, cronometrado | Operação faz F-1 sem ajuda; meta ≤ 15 min até o link na mão |
| V-2 | Direção aceita o convite, abre ano letivo, cria turma e um professor gera plano | A etapa do onboarding avança sozinha em cada passo |
| V-3 | Escola esgota a cota com IA simulada | App bloqueia; painel lista a escola; extra libera na hora |
| V-4 | Suspensão e reativação | Efeitos de RN-15 no app antes e depois |
| V-5 | Redução de vagas abaixo do ocupado | RN-13 no app e no backoffice |
| V-6 | Conferência do custo | Custo estimado do mês comparado à fatura do console do provedor; diferença registrada |
| V-7 | Falsificação de acesso | Chamada direta à API com token de escola recusada |

## 17. Métricas de sucesso

| Métrica | Meta no piloto |
|---|---|
| Tempo para colocar uma escola no ar | ≤ 15 min |
| Escolas que chegam ao primeiro plano gerado em até 7 dias | 100% das escolas piloto |
| Intervenções diretas no banco para operar escolas | Zero |
| Custo de IA por escola no mês / receita da escola no mês | Visível todo mês; meta de teto **PENDENTE** (P-03) |
| Perguntas de consumo respondidas só com o extrato | 100% |

## 18. Riscos e pendências

### Decisões do Ton (2026-12-15)

| # | Decisão |
|---|---|
| P-01 | A unidade continua sendo **crédito**, por enquanto (RN-26). |
| P-02 | A escola compra os créditos e **distribui aos professores** (bloco E). Resolve a D-45. |
| P-03 | Pacote de **200 créditos por professor** no contrato; o número será medido no piloto. |
| P-04 | Pacote renova todo mês; mudança vale no mês seguinte; para o mês corrente, extra. |
| P-05 | Valor e periodicidade do contrato são registrados livres no contrato. |
| P-06 | **Não existirá plano de aula manual.** Os tipos de plano existentes permanecem (por aula e anual, com divisão em bimestre, trimestre e semestre). A rota manual do backend sai (FR-19). |

### Decisões complementares (2026-12-15)

| # | Decisão |
|---|---|
| P-07 | Os 200 créditos por professor são **por mês** (RN-21). |
| P-08 | Distribuem **direção e coordenação** (RN-41). |
| P-09 | Distribuição padrão **automática** (RN-42); professor que entra no meio do mês segue RN-46. |

### Riscos

| Risco | Efeito | Mitigação |
|---|---|---|
| Cobrança fora do sistema esquecida | Escola usa sem pagar | Situação financeira manual + painel com "em atraso" e "contratos vencendo" |
| Custo de IA acima da receita | Margem negativa no piloto | Cota mensal por escola, bloqueio manual, custo estimado no painel (RN-24, FR-12) |
| Estimativa de custo diverge da fatura do provedor | Decisão de preço errada | Conferência mensal manual (V-6) até haver API administrativa |
| Uma pessoa só opera | Gargalo e erro humano | Fluxo de onboarding numa tela, confirmações e histórico (NF-03) |
| Unidade "crédito" contraria a diretriz geral do produto | Escolas se acostumam e a troca depois do piloto confunde | Decisão registrada como provisória (P-01); revisar antes de vender fora do piloto |
| Distribuição por professor é a parte mais cara do PRD | Atrasa o piloto | Entregar a distribuição padrão automática primeiro (RN-42) e a tela de redistribuição depois |

## Anexo · Ordem de entrega e custo relativo

| Ordem | Entrega | Custo relativo | Por que nessa ordem |
|---|---|---|---|
| 1 | Bloco A (onboarding) + FR-01, FR-02, FR-05 | Baixo: backend pronto, só telas | Sem ele não há piloto |
| 2 | Bloco C (IA) sem bloqueio | Baixo: backend pronto | Protege a margem desde o primeiro dia |
| 2b | Bloco E: carteira por professor com distribuição padrão automática; saldo do professor na barra | **Alto**: carteira nova no backend | Decisão P-02; sem ela o saldo é da escola inteira |
| 2c | Bloco E: tela de redistribuição para direção e coordenação | Médio | Só depois do padrão automático funcionar |
| 3 | Bloco B (contrato e situação financeira) | Médio: documento novo no backend | Necessário antes da primeira fatura |
| 4 | Bloco D (extrato, resumo, CSV, custo estimado) | Médio: consultas novas | Necessário no fechamento do primeiro mês |
| 5 | Painel da operação (FR-13), bloqueio de IA (RN-24), histórico (FR-09) | Médio | Quando houver mais de uma escola ativa |
