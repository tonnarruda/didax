# PRD — BACKOFFICE DIDAX
**Product Requirements Document**

| Campo | Definição |
|---|---|
| Produto | DIDAX |
| Feature | Backoffice Administrativo |
| Documento | DIDAX-PRD-BO-001 |
| Versão | 1.0 |
| Status | Proposta para implementação |
| Tipo | Evolução do sistema existente |
| Público | Administradores internos DIDAX |

---

# 1. Visão do produto

## 1.1. Objetivo

Evoluir o backoffice existente do DIDAX, atualmente utilizado principalmente para onboarding de escolas, transformando-o em um ambiente centralizado de administração, gestão comercial, monitoramento operacional, controle financeiro e governança da plataforma.

O backoffice deverá permitir que a equipe DIDAX administre toda a operação sem precisar acessar diretamente o banco de dados ou executar intervenções manuais na aplicação.

## 1.2. Problema que queremos resolver

À medida que o DIDAX conquistar novas escolas, será necessário administrar:

- Organizações e escolas.
- Contratos e planos comerciais.
- Usuários e permissões.
- Consumo e custos de inteligência artificial.
- Utilização da plataforma.
- Indicadores financeiros.
- Suporte e problemas operacionais.
- Segurança e rastreabilidade.

Sem um ambiente centralizado, essas atividades dependerão de consultas técnicas, planilhas e intervenções manuais.

## 1.3. Objetivos de negócio

1. Centralizar a administração de toda a plataforma.
2. Reduzir intervenções técnicas na operação comercial.
3. Acompanhar a saúde financeira do DIDAX.
4. Controlar a rentabilidade das funcionalidades de IA.
5. Identificar escolas com baixa utilização.
6. Melhorar a retenção e o acompanhamento dos clientes.
7. Garantir segurança e rastreabilidade das operações administrativas.

## 1.4. Indicadores de sucesso

| Indicador | Objetivo |
|---|---|
| Escolas administráveis | 100% pelo backoffice |
| Usuários administráveis | 100% pelo backoffice |
| Consumo de IA rastreável | 100% das operações elegíveis |
| Contratos consultáveis | 100% dos contratos cadastrados |
| Auditoria | 100% das operações administrativas críticas |
| Indicadores financeiros | Consulta centralizada |
| Dependência de acesso ao banco | Redução significativa |

---

# 2. Arquitetura funcional

O DIDAX deverá possuir três ambientes distintos.

### 2.1. Backoffice DIDAX

Ambiente exclusivo da equipe interna DIDAX.

Responsabilidades:
- Administração global.
- Gestão comercial.
- Gestão financeira.
- Controle de IA.
- Monitoramento.
- Segurança.

### 2.2. Painel da escola

Ambiente utilizado por diretores e coordenadores.

Responsabilidades:
- Gestão pedagógica.
- Acompanhamento dos professores.
- Acompanhamento dos alunos.
- Indicadores de aprendizagem.
- Administração da organização dentro das permissões disponíveis.

### 2.3. Ambiente do professor

Ambiente de produtividade pedagógica.

Responsabilidades:
- Planejamento de aulas.
- Criação de avaliações.
- Correção.
- Produção e adaptação de atividades.
- Acompanhamento das turmas e alunos.

**Regra:** o backoffice possui visão global da plataforma. Os demais ambientes possuem acesso restrito à respectiva organização e às permissões dos seus usuários.

---

# 3. Perfis e permissões

## 3.1. Perfis administrativos

### Super Admin

Administrador principal do DIDAX.

Permissões:
- Acesso completo.
- Gerenciamento de administradores.
- Gerenciamento de organizações e escolas.
- Gerenciamento de contratos.
- Gerenciamento de IA.
- Configurações globais.
- Auditoria.
- Ativação e suspensão de organizações.
- Acesso a informações financeiras.

### Admin Operacional

Responsável pela operação cotidiana.

Permissões:
- Gestão de organizações.
- Gestão de escolas.
- Gestão de usuários.
- Onboarding.
- Consulta de contratos.
- Consulta de indicadores.
- Atendimento e suporte.

Não poderá alterar configurações críticas de segurança, provedores ou parâmetros globais sem autorização.

### Admin Financeiro

Responsável pelo acompanhamento comercial e financeiro.

Permissões:
- Consulta de contratos.
- Gestão de planos.
- Gestão de preços.
- Registro de cobranças.
- Acompanhamento de pagamentos.
- Indicadores financeiros.
- Relatórios.

### Admin Técnico

Responsável pela operação técnica.

Permissões:
- Monitoramento.
- Gestão de provedores e modelos de IA.
- Logs técnicos.
- Consulta de falhas.
- Configurações técnicas autorizadas.
- Auditoria técnica.

## 3.2. Matriz de permissões

| Funcionalidade | Super Admin | Operacional | Financeiro | Técnico |
|---|---|---|---|---|
| Dashboard | Total | Total | Financeiro | Técnico |
| Organizações | CRUD | CRUD | Consulta | Consulta |
| Usuários | CRUD | CRUD | Consulta | Consulta |
| Contratos | CRUD | Consulta | CRUD | Consulta |
| Financeiro | Total | Consulta | CRUD | Consulta |
| Consumo IA | Total | Consulta | Consulta | Total |
| Provedores IA | Total | Consulta | Consulta | CRUD |
| Suporte | Total | CRUD | Consulta | Consulta |
| Auditoria | Total | Consulta | Consulta | Consulta |
| Configurações globais | Total | Não | Não | Restrito |

CRUD significa criar, consultar, atualizar e excluir, respeitando as regras de retenção e integridade dos registros.

As permissões deverão ser implementadas no backend, não somente por ocultação de elementos da interface.

---

# 4. Estrutura de navegação

## 4.1. Menu principal

### Operação
1. Dashboard
2. Organizações
3. Escolas e unidades
4. Usuários
5. Suporte

### Negócio
6. Planos e contratos
7. Financeiro
8. Analytics

### Tecnologia
9. IA e consumo
10. Provedores e modelos
11. Monitoramento
12. Auditoria e segurança
13. Configurações

---

# 5. Requisitos funcionais

## RF-001 — Dashboard geral

**Objetivo:** fornecer uma visão executiva e operacional de toda a plataforma.

### Indicadores principais

| Indicador | Descrição |
|---|---|
| Organizações ativas | Organizações com contrato ativo |
| Escolas ativas | Escolas habilitadas |
| Escolas em onboarding | Organizações em implantação |
| Escolas suspensas | Escolas temporariamente desativadas |
| Professores cadastrados | Total de professores |
| Professores ativos | Professores que utilizaram a plataforma no período |
| Alunos cadastrados | Total de alunos |
| Receita recorrente mensal | MRR |
| Custo de IA | Custo acumulado no período |
| Margem estimada | Receita menos custos considerados |
| Operações de IA | Quantidade de operações realizadas |

### Filtros

- Período.
- Organização.
- Escola.
- Status.
- Plano contratado.

### Gráficos

1. Evolução de organizações ativas.
2. Evolução de escolas cadastradas.
3. Evolução da receita recorrente.
4. Evolução do custo de IA.
5. Utilização das funcionalidades.
6. Comparativo de receita e custos.

### Alertas operacionais

- Escolas sem utilização recente.
- Contratos próximos do vencimento.
- Pagamentos atrasados.
- Crescimento atípico do consumo de IA.
- Falhas de integração.
- Serviços indisponíveis.

### Regras de negócio

- Os indicadores devem utilizar dados consolidados do sistema.
- Todos os indicadores devem respeitar o período selecionado.
- O dashboard não deve consultar diretamente dados de forma indiscriminada a cada abertura.
- Indicadores financeiros devem considerar somente registros válidos e não cancelados.
- Cada indicador deverá permitir navegação para sua respectiva tela detalhada, respeitando permissões.

---

## RF-002 — Gestão de organizações

**Objetivo:** administrar os clientes institucionais do DIDAX.

### Funcionalidades

- Listar organizações.
- Cadastrar organização.
- Editar organização.
- Consultar detalhes.
- Ativar organização.
- Suspender organização.
- Encerrar relacionamento comercial.
- Consultar histórico.
- Consultar escolas vinculadas.
- Consultar contrato.
- Consultar indicadores de utilização.

### Informações da organização

- Nome.
- Razão social.
- CNPJ, quando aplicável.
- E-mail institucional.
- Telefone.
- Endereço.
- Responsável comercial.
- Responsável administrativo.
- Data de cadastro.
- Status.
- Observações internas.

### Status

| Status | Significado |
|---|---|
| Prospect | Ainda não é cliente ativo |
| Onboarding | Em implantação |
| Active | Operação normal |
| Suspended | Acesso suspenso |
| Canceled | Relacionamento encerrado |

### Regras de negócio

1. Uma organização poderá possuir uma ou várias escolas.
2. Uma escola deverá pertencer a uma organização.
3. A suspensão da organização deverá impedir o acesso conforme as regras de bloqueio definidas.
4. O encerramento não deverá apagar os dados históricos.
5. Toda alteração administrativa deverá gerar registro de auditoria.
6. Não permitir exclusão física de organizações com histórico operacional ou financeiro.

---

## RF-003 — Gestão de escolas e unidades

**Objetivo:** administrar as escolas vinculadas às organizações.

### Funcionalidades

- Listagem.
- Cadastro.
- Edição.
- Consulta.
- Ativação.
- Suspensão.
- Associação à organização.
- Consulta de usuários.
- Consulta de alunos.
- Consulta de utilização.
- Consulta de contrato aplicável.

### Informações

- Nome da escola.
- Código interno.
- Organização vinculada.
- CNPJ, quando aplicável.
- Endereço.
- Contato.
- Responsável.
- Status.
- Data de ativação.

### Regras

- Uma escola não poderá estar vinculada simultaneamente a organizações diferentes sem uma operação formal de transferência.
- A transferência deverá preservar o histórico e registrar a operação.
- O acesso dos usuários deverá respeitar os vínculos institucionais.
- A desativação deverá preservar os dados históricos.

---

## RF-004 — Gestão de usuários

**Objetivo:** administrar usuários de todas as organizações.

### Funcionalidades

- Pesquisar usuários.
- Filtrar por organização.
- Filtrar por escola.
- Filtrar por perfil.
- Consultar dados.
- Ativar e desativar contas.
- Bloquear acesso.
- Reativar acesso.
- Consultar último acesso.
- Consultar histórico de atividades.
- Consultar vínculos institucionais.

### Informações

- Nome.
- E-mail.
- Perfil.
- Organização.
- Escola.
- Status.
- Data de cadastro.
- Último acesso.

### Regras

1. A administração não poderá visualizar senhas.
2. O processo de recuperação de acesso deverá utilizar o mecanismo seguro de redefinição de senha.
3. Alterações de perfil deverão ser auditadas.
4. Um usuário poderá ter múltiplos vínculos, caso o modelo de domínio permita.
5. O bloqueio deverá invalidar ou impedir novas sessões conforme a política de autenticação.
6. Não permitir que administradores operacionais se promovam a Super Admin.

---

## RF-005 — Planos e contratos

**Objetivo:** controlar o relacionamento comercial do DIDAX com as organizações.

### Gestão de planos

O sistema deverá permitir cadastrar e administrar planos comerciais.

Informações:

- Nome do plano.
- Descrição.
- Valor.
- Periodicidade.
- Limite de alunos licenciados.
- Funcionalidades incluídas.
- Funcionalidades adicionais.
- Limites de utilização.
- Status.

### Gestão de contratos

Informações:

- Organização.
- Plano contratado.
- Valor negociado.
- Quantidade de alunos licenciados.
- Data de início.
- Data de término.
- Periodicidade.
- Desconto.
- Condições comerciais.
- Status.
- Observações.

### Status do contrato

- Draft.
- Pending.
- Active.
- Expired.
- Suspended.
- Canceled.

### Regras comerciais

1. A cobrança principal será baseada na quantidade de alunos licenciados.
2. Professores serão ilimitados.
3. Usuários administrativos serão ilimitados.
4. Estudantes estarão incluídos na licença contratada.
5. O plano Core deverá contemplar as funcionalidades essenciais da plataforma.
6. Módulos adicionais poderão ser contratados separadamente.
7. A alteração de plano deverá preservar o histórico contratual.
8. Alterações de preço não deverão modificar retroativamente contratos existentes.
9. O sistema deverá permitir condições comerciais personalizadas por organização.

### Controle de licenciamento

O sistema deverá apresentar:

- Quantidade de alunos licenciados.
- Quantidade de alunos cadastrados.
- Quantidade de alunos ativos.
- Percentual de utilização da licença.
- Situação do contrato.

O sistema deverá alertar quando a quantidade cadastrada ultrapassar a licença contratada.

O comportamento de bloqueio ou cobrança adicional deverá ser configurável e definido pela política comercial.

---

## RF-006 — Financeiro

**Objetivo:** acompanhar receitas, cobranças e situação financeira dos clientes.

### Funcionalidades

- Consultar faturamento.
- Registrar cobrança.
- Consultar pagamentos.
- Registrar pagamentos recebidos.
- Consultar inadimplência.
- Consultar contratos vencidos.
- Consultar vencimentos futuros.
- Consultar histórico financeiro.

### Informações financeiras

- Organização.
- Contrato.
- Competência.
- Valor bruto.
- Desconto.
- Valor líquido.
- Data de vencimento.
- Data de pagamento.
- Status.
- Meio de pagamento.
- Identificador externo, quando houver.

### Status financeiros

- Pending.
- Paid.
- Overdue.
- Canceled.
- Refunded.

### Indicadores

**MRR — Monthly Recurring Revenue**

Receita recorrente mensal normalizada dos contratos ativos.

**ARR — Annual Recurring Revenue**

MRR multiplicado por 12.

**Inadimplência**

Valor de cobranças vencidas e não pagas.

**Ticket médio**

Receita recorrente dividida pela quantidade de organizações pagantes.

**Churn de receita**

Receita recorrente perdida por cancelamentos ou reduções de contratos, conforme metodologia definida.

### Regras

1. O financeiro deverá manter histórico de cobranças.
2. Pagamentos não poderão ser registrados como recebidos sem identificação da origem.
3. Cancelamentos deverão preservar o histórico.
4. O MRR não deverá considerar cobranças pontuais como receita recorrente.
5. Valores deverão ser armazenados com precisão decimal adequada.
6. O sistema deverá permitir integração futura com gateway de pagamentos.

**Fora do escopo inicial:** processamento automático de pagamentos e emissão fiscal, até que seja definida a integração financeira.

---

## RF-007 — Gestão de IA e consumo

**Objetivo:** controlar utilização, custos e rentabilidade da inteligência artificial.

Este é um dos módulos estratégicos do backoffice.

### Registro de operações

Cada operação elegível deverá gerar um registro individual.

Informações mínimas:

- Identificador da operação.
- Organização.
- Escola.
- Usuário.
- Funcionalidade.
- Provedor.
- Modelo.
- Data e horário.
- Status.
- Quantidade de tokens de entrada.
- Quantidade de tokens de saída.
- Custo estimado.
- Custo efetivo, quando disponível.
- Moeda.
- Tempo de execução.
- Identificador de rastreamento.

Não armazenar conteúdo pedagógico sensível ou redações completas desnecessariamente nesse registro de telemetria.

### Funcionalidades monitoradas

- Geração de questões.
- Criação de avaliações.
- Planos de aula.
- Correção objetiva.
- Correção de redações.
- Análise de desempenho.
- Reescrita e adaptação de atividades.

### Visões de consumo

**Visão por organização**
- Quantidade de operações.
- Custo total.
- Custo médio por operação.
- Evolução mensal.

**Visão por escola**
- Consumo individual.
- Funcionalidades utilizadas.
- Custos.

**Visão por professor**
- Quantidade de operações.
- Funcionalidades utilizadas.
- Custo individual.
- Histórico de utilização.

**Visão por provedor**
- Modelo utilizado.
- Quantidade de requisições.
- Tokens.
- Custo.
- Taxa de sucesso.
- Latência.

### Gestão de limites

O backoffice deverá permitir:

- Configurar limites por funcionalidade.
- Configurar limites por plano.
- Configurar limites por organização.
- Consultar utilização acumulada.
- Configurar alertas de consumo.
- Ativar e desativar funcionalidades.
- Configurar regras de fallback.

### Política de utilização

A política de utilização deverá ser configurável, sem depender de alterações no código.

Os limites deverão ser definidos por plano e funcionalidade.

A utilização de IA deverá ser controlada sem expor necessariamente créditos técnicos aos professores.

A escola deverá ter transparência sobre seu consumo e utilização, sem precisar conhecer os custos internos dos provedores.

### Regras de negócio

1. Toda operação de IA elegível deverá possuir rastreabilidade.
2. Falhas deverão ser registradas.
3. Retentativas não poderão gerar dupla contabilização indevida.
4. O custo deverá considerar o modelo efetivamente utilizado.
5. Operações com fallback deverão registrar os modelos envolvidos.
6. O custo em moeda estrangeira deverá possuir registro da taxa de conversão utilizada.
7. A alteração de limites deverá gerar auditoria.
8. O sistema deverá diferenciar consumo, custo e limite comercial.
9. O custo de IA não deverá ser confundido com faturamento.

---

## RF-008 — Analytics e utilização

**Objetivo:** medir a adoção do DIDAX pelas escolas.

### Indicadores gerais

- Professores cadastrados.
- Professores ativos.
- Alunos cadastrados.
- Avaliações criadas.
- Questões geradas.
- Planos de aula criados.
- Redações corrigidas.
- Atividades adaptadas.
- Operações de IA realizadas.

### Indicadores por escola

- Professores ativos no período.
- Frequência de utilização.
- Funcionalidades mais utilizadas.
- Evolução de utilização.
- Quantidade de operações.
- Comparativo com períodos anteriores.

### Health Score da escola

Criar um indicador de saúde operacional da escola.

O cálculo deverá considerar:

| Dimensão | Peso inicial proposto |
|---|---:|
| Professores ativos | 35% |
| Frequência de utilização | 30% |
| Diversidade de funcionalidades | 20% |
| Evolução da utilização | 15% |

Classificação inicial:

- 80 a 100: Excelente.
- 60 a 79: Saudável.
- 40 a 59: Atenção.
- 0 a 39: Crítico.

Os pesos deverão ser configuráveis.

### Regras

- O indicador deverá considerar o tamanho da escola.
- Escolas recém-implantadas deverão ter tratamento diferenciado.
- Ausência de dados não deverá ser interpretada automaticamente como nota zero.
- O Health Score não deverá ser confundido com desempenho de aprendizagem dos alunos.
- O indicador deverá permitir consultar os fatores que influenciaram a pontuação.

---

## RF-009 — Suporte e atendimento

**Objetivo:** centralizar o atendimento operacional das escolas.

### Funcionalidades

- Criar chamado.
- Consultar chamados.
- Associar chamado a organização.
- Associar chamado a escola.
- Associar chamado a usuário.
- Definir prioridade.
- Registrar observações internas.
- Alterar status.
- Consultar histórico.

### Status

- Open.
- In Progress.
- Waiting Customer.
- Resolved.
- Closed.

### Prioridades

- Low.
- Medium.
- High.
- Critical.

### Informações

- Título.
- Descrição.
- Categoria.
- Organização.
- Escola.
- Usuário.
- Responsável.
- Prioridade.
- Status.
- Data de abertura.
- Data de resolução.

---

## RF-010 — Monitoramento técnico

**Objetivo:** oferecer visibilidade sobre a saúde operacional da plataforma.

### Indicadores

- Disponibilidade dos serviços.
- Erros por serviço.
- Erros por funcionalidade.
- Latência das APIs.
- Falhas em operações de IA.
- Falhas de integração.
- Tempo médio de resposta.
- Taxa de sucesso das operações.

### Funcionalidades

- Consultar incidentes.
- Filtrar por período.
- Filtrar por serviço.
- Consultar detalhes técnicos.
- Consultar identificador de rastreamento.
- Identificar falhas recorrentes.

### Regras

- Não expor tokens, senhas ou segredos.
- Não disponibilizar dados pessoais desnecessários nos logs.
- Não permitir edição de logs.
- Permitir integração com ferramentas externas de observabilidade.

---

## RF-011 — Auditoria e segurança

**Objetivo:** garantir rastreabilidade das operações administrativas.

### Eventos auditáveis

- Login administrativo.
- Logout.
- Tentativas de acesso negadas.
- Criação de organização.
- Alteração de organização.
- Suspensão de escola.
- Alteração de usuários.
- Alteração de permissões.
- Alteração de contrato.
- Alteração de preço.
- Alteração de limites de IA.
- Alteração de provedor.
- Alteração de configurações globais.

### Informações do log

- Identificador.
- Usuário responsável.
- Ação.
- Recurso afetado.
- Data e horário.
- Valores anteriores e posteriores, quando aplicável.
- Resultado da operação.
- Identificador de rastreamento.

### Regras

1. Logs de auditoria não poderão ser alterados pelo usuário administrativo.
2. Toda operação crítica deverá gerar evento.
3. Acesso à auditoria deverá respeitar permissões.
4. Dados sensíveis deverão ser mascarados.
5. Deverá existir política de retenção.
6. Alterações críticas deverão ser rastreáveis mesmo quando executadas por integrações.

---

## RF-012 — Configurações globais

**Objetivo:** permitir a administração de parâmetros globais da plataforma.

### Configurações

- Parâmetros gerais.
- Funcionalidades habilitadas.
- Feature flags.
- Configurações de integração.
- Parâmetros de IA.
- Políticas de utilização.
- Configurações de notificação.

### Regras

- Configurações críticas deverão exigir permissão específica.
- Alterações deverão ser auditadas.
- Segredos deverão ser armazenados em mecanismo seguro.
- Feature flags deverão permitir ativação controlada por organização, quando aplicável.
- A alteração de configuração não deverá modificar retroativamente registros históricos.

---

# 6. Requisitos não funcionais

## RNF-001 — Segurança

- Autenticação obrigatória.
- Controle de acesso baseado em permissões.
- Proteção contra acesso indevido entre organizações.
- Sessões seguras.
- Proteção contra ataques comuns de aplicações web.
- Proteção de dados pessoais.
- Gestão segura de segredos.
- Auditoria de ações administrativas.

## RNF-002 — LGPD

- Minimização de dados pessoais.
- Controle de acesso.
- Rastreabilidade.
- Política de retenção.
- Possibilidade de atender solicitações de titulares.
- Proteção de dados de menores.
- Separação entre dados operacionais e telemetria.
- Tratamento adequado de dados pedagógicos.

## RNF-003 — Performance

- Paginação em listagens.
- Filtros executados no backend.
- Consultas agregadas para dashboards.
- Evitar consultas excessivas.
- Processamentos pesados executados de maneira assíncrona quando necessário.

## RNF-004 — Disponibilidade

- O backoffice deverá utilizar a infraestrutura existente.
- Falhas em relatórios não deverão comprometer as funcionalidades principais.
- Falhas em provedores de IA não deverão impedir a administração das escolas.
- Operações administrativas críticas deverão possuir tratamento de falhas.

## RNF-005 — Usabilidade

- Interface responsiva.
- Navegação consistente.
- Indicadores objetivos.
- Filtros reutilizáveis.
- Mensagens claras de erro e sucesso.
- Confirmação para operações críticas.
- Exportação de relatórios quando autorizada.

---

# 7. Regras gerais de negócio

1. O backoffice é exclusivo da equipe interna DIDAX.
2. O acesso global não elimina a necessidade de controle de permissões.
3. Organizações e escolas devem possuir relacionamento consistente.
4. Contratos devem manter histórico.
5. Professores e administradores escolares não possuem limite de quantidade por licença.
6. O licenciamento comercial considera a quantidade de alunos.
7. O consumo de IA deve ser rastreado individualmente.
8. Os custos internos de IA não devem ser expostos aos usuários da escola.
9. Suspensões não devem apagar dados.
10. Operações administrativas críticas devem gerar auditoria.
11. A plataforma deverá preservar o histórico financeiro e operacional.
12. A administração global não poderá comprometer o isolamento de dados entre organizações.

---

# 8. Modelo de dados conceitual

O modelo abaixo representa as principais entidades necessárias. Não determina a criação de novas tabelas sem antes avaliar o modelo existente.

| Entidade | Responsabilidade |
|---|---|
| Organization | Organização cliente |
| School | Escola vinculada |
| User | Usuário da plataforma |
| UserOrganization | Vínculo com organização |
| UserSchool | Vínculo com escola |
| AdminUser | Administrador interno |
| AdminRole | Perfil administrativo |
| AdminPermission | Permissões |
| Plan | Plano comercial |
| Contract | Contrato |
| ContractModule | Módulos contratados |
| Invoice | Cobrança |
| Payment | Pagamento |
| AIUsage | Registro de operação de IA |
| AIProvider | Provedor |
| AIModel | Modelo |
| AIUsagePolicy | Política de utilização |
| SupportTicket | Chamado |
| AuditLog | Registro de auditoria |
| FeatureFlag | Controle de funcionalidades |

### Diretrizes de modelagem

- Reutilizar entidades existentes sempre que possível.
- Evitar duplicidade de cadastros.
- Preservar os relacionamentos atuais.
- Considerar histórico de alterações.
- Utilizar identificadores consistentes.
- Garantir isolamento por organização.
- Utilizar precisão decimal para valores monetários.

---

# 9. Relatórios e exportações

O backoffice deverá permitir exportar relatórios, conforme as permissões do administrador.

### Relatórios iniciais

1. Organizações cadastradas.
2. Escolas ativas.
3. Usuários cadastrados.
4. Contratos