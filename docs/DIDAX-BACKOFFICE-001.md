# DIDAX — Especificação do Novo Backoffice

**ID:** DIDAX-BACKOFFICE-001  
**Versão:** 1.0  
**Data:** 18/12/2026  
**Tipo:** Especificação funcional e técnica  
**Status:** Proposta para aprovação  
**Estratégia:** Reconstrução integral do backoffice

---

# 1. Visão geral

## 1.1. Objetivo

Construir um novo backoffice administrativo para o DIDAX, desenvolvido do zero, com arquitetura organizada, interface moderna, segurança adequada e capacidade de acompanhar o crescimento da plataforma.

O backoffice será o ambiente central de administração e operação do negócio DIDAX.

Deverá permitir que administradores internos gerenciem escolas, usuários, contratos, provedores de IA, custos, configurações e indicadores operacionais.

## 1.2. Princípios

1. **Separação:** o backoffice não deve compartilhar componentes de interface com o produto utilizado por professores e escolas.
2. **Segurança:** acesso exclusivo a usuários internos autorizados.
3. **Rastreabilidade:** operações administrativas relevantes devem gerar registros de auditoria.
4. **Simplicidade:** implementar somente funcionalidades necessárias para a operação atual.
5. **Evolução:** permitir inclusão de novos módulos sem reescrever a aplicação.
6. **Integração:** utilizar os serviços e dados existentes no backend do DIDAX sempre que possível.
7. **Consistência:** não duplicar regras de negócio já existentes no produto.

## 1.3. Premissa de escopo

Este documento trata do backoffice interno da DIDAX.

Não contempla um novo painel administrativo para diretores, coordenadores ou secretarias de educação. Esses perfis pertencem ao produto principal.

---

# 2. Arquitetura de navegação

A estrutura inicial será organizada em módulos.

```text
BACKOFFICE DIDAX
│
├── Dashboard
│
├── Operação
│   ├── Escolas
│   ├── Usuários
│   └── Atividade da plataforma
│
├── Comercial
│   ├── Contratos
│   └── Planos e preços
│
├── Inteligência Artificial
│   ├── Provedores
│   ├── Modelos
│   ├── Preços dos modelos
│   └── Configuração de funcionalidades
│
├── Financeiro e Custos
│   ├── Visão geral
│   ├── Câmbio
│   ├── Consumo de IA
│   ├── Custos por funcionalidade
│   ├── Custos por escola
│   └── Rentabilidade
│
├── Administração
│   ├── Administradores
│   ├── Permissões
│   ├── Auditoria
│   └── Configurações
│
└── Suporte e Diagnóstico
    ├── Erros
    ├── Integrações
    └── Saúde dos serviços
```

A estrutura poderá ser ajustada durante a implementação, desde que os módulos mantenham suas responsabilidades separadas.

---

# 3. Módulos funcionais

## 3.1. Dashboard

### Objetivo

Apresentar uma visão resumida da operação e da saúde do negócio DIDAX.

### Indicadores

**Comercial**
- Total de escolas cadastradas.
- Escolas em piloto.
- Escolas ativas.
- Escolas com contrato vigente.
- Novas escolas no período.

**Operação**
- Total de usuários.
- Professores ativos.
- Estudantes ativos.
- Utilização das funcionalidades.
- Atividade recente.

**Financeiro**
- Receita contratada no mês.
- Custo de IA no mês.
- Custo variável por escola.
- Margem de contribuição estimada.
- Escolas com maior custo de IA.

**Tecnologia**
- Status dos provedores de IA.
- Erros recentes.
- Falhas de integração.
- Situação dos serviços monitorados.

### Requisitos

- Filtros por período.
- Indicadores com data de atualização.
- Navegação dos indicadores para os módulos correspondentes.
- Não apresentar dados financeiros estimados como valores efetivamente recebidos.

---

## 3.2. Escolas

### Objetivo

Centralizar a administração das organizações que utilizam o DIDAX.

### Funcionalidades

- Listar escolas.
- Cadastrar escola.
- Editar informações.
- Consultar detalhes.
- Ativar e desativar escola.
- Consultar usuários associados.
- Consultar atividade.
- Consultar contrato vigente.
- Consultar consumo e custos de IA.

### Informações principais

- Nome da escola.
- Razão social.
- CNPJ.
- E-mail institucional.
- Telefone.
- Endereço.
- Responsável.
- Situação cadastral.
- Data de cadastro.
- Situação comercial.

### Detalhe da escola

A página de detalhes deverá possuir abas:

1. Dados gerais.
2. Usuários.
3. Contrato.
4. Consumo de IA.
5. Financeiro.
6. Histórico de atividades.

### Regras

- Uma escola poderá possuir vários usuários.
- Os dados de uma escola não poderão ser associados a outra sem uma operação autorizada.
- Desativar uma escola não deverá excluir seus dados históricos.
- Exclusões e alterações críticas deverão respeitar as regras de retenção e auditoria.

---

## 3.3. Usuários

### Objetivo

Administrar os usuários cadastrados na plataforma.

### Funcionalidades

- Listar usuários.
- Pesquisar por nome, e-mail ou escola.
- Consultar perfil.
- Consultar escolas associadas.
- Consultar situação da conta.
- Ativar ou desativar acesso.
- Consultar último acesso.
- Consultar histórico de atividades.

### Informações

- Nome.
- E-mail.
- Tipo de usuário.
- Escola associada.
- Situação.
- Data de cadastro.
- Último acesso.

### Regras

- O backoffice não deverá permitir acesso irrestrito a senhas.
- Ações sobre contas deverão respeitar as regras de autenticação existentes.
- Não permitir que um administrador interno seja criado por um usuário comum.
- Toda ação administrativa relevante deverá ser auditável.

---

## 3.4. Comercial — Contratos e Planos

### Objetivo

Manter o controle das condições comerciais contratadas pelas escolas.

### Contratos

Informações:

- Escola.
- Plano contratado.
- Valor contratado.
- Periodicidade.
- Data de início.
- Data de encerramento.
- Situação.
- Condições comerciais.
- Histórico de alterações.

### Planos

Permitir administrar:

- Nome.
- Descrição.
- Valor.
- Periodicidade.
- Funcionalidades incluídas.
- Limites de utilização.
- Situação.

### Regras

- Alterações de planos não devem modificar contratos históricos.
- Contratos precisam preservar o valor vigente em cada período.
- Alterações contratuais precisam ter data de vigência.
- O valor contratado será a referência de receita no módulo Financeiro e Custos.
- Não confundir receita contratada com recebimento financeiro.

---

## 3.5. Inteligência Artificial

### Objetivo

Administrar as integrações de IA utilizadas pelo DIDAX.

Este módulo deverá ser compatível com a refatoração de múltiplos provedores descrita em DIDAX-RF-001.

### Provedores

Funcionalidades:

- Cadastrar provedor.
- Editar configuração.
- Ativar e desativar provedor.
- Consultar modelos disponíveis.
- Consultar status de integração.
- Configurar credenciais de forma segura.

Exemplos de provedores previstos:

- Anthropic.
- OpenAI.
- Google.
- Outros fornecedores compatíveis.

A presença de um provedor no catálogo não significa que ele já esteja integrado no backend.

### Modelos

Informações:

- Provedor.
- Identificador do modelo.
- Nome de exibição.
- Modalidades suportadas.
- Contexto máximo, quando conhecido.
- Situação.
- Data de cadastro.

### Preços dos modelos

Informações:

- Provedor.
- Modelo.
- Tipo de consumo.
- Unidade de cobrança.
- Preço.
- Moeda.
- Início da vigência.
- Fim da vigência.

Os preços deverão ser versionados.

Uma alteração de preço não poderá recalcular automaticamente os custos históricos.

### Funcionalidades de IA

Permitir visualizar as funcionalidades do DIDAX que utilizam IA.

Exemplos:

- Plano de aula.
- Geração de questões.
- Criação de avaliações.
- Correção de redações.
- Análise de desempenho.
- Reescrita e adaptação de atividades.

A associação entre funcionalidade, provedor e modelo deverá respeitar a estratégia de configuração implementada no backend.

### Limites desta versão

Não implementar:

- Roteamento inteligente.
- Seleção automática do modelo mais barato.
- Fallback automático.
- Balanceamento de chamadas.
- Comparação automática de qualidade.

---

## 3.6. Financeiro e Custos

### Objetivo

Permitir acompanhar os custos variáveis da operação e a rentabilidade por escola.

A especificação funcional e técnica detalhada deste módulo está no documento:

**DIDAX — Financeiro e Custos — Especificação Funcional e Técnica v1.1.**

Este módulo deverá respeitar integralmente as decisões já estabelecidas.

### Funcionalidades

**Visão geral**
- Receita contratada.
- Custos de IA.
- Outros custos variáveis.
- Margem de contribuição.
- Evolução mensal.

**Câmbio**
- Cadastro manual da cotação.
- Histórico.
- Vigência.
- Auditoria de alterações.

**Consumo de IA**
- Consumo por provedor.
- Consumo por modelo.
- Tokens de entrada e saída.
- Consumo de cache, quando aplicável.
- Chamadas realizadas.
- Falhas com consumo.
- Operações sem contabilização concluída.

**Custos por funcionalidade**
- Custo por operação.
- Quantidade de execuções.
- Custo médio.
- Participação no custo total.

**Custos por escola**
- Receita contratada.
- Consumo de IA.
- Outros custos variáveis.
- Custo total variável.
- Margem de contribuição.

**Exportação**
- Exportação CSV.
- Filtros por escola.
- Filtros por período.
- Filtros por provedor e funcionalidade.

### Restrições

- Acesso exclusivo a administradores DIDAX autorizados.
- Não apresentar margem de contribuição como lucro líquido.
- Preservar preços e câmbio históricos.
- Utilizar consumo efetivamente reportado pelos provedores, conforme disponibilidade dos dados.

---

## 3.7. Administração e Segurança

### Administradores

Permitir:

- Cadastrar administrador.
- Ativar e desativar administrador.
- Consultar último acesso.
- Consultar atividades administrativas.

### Permissões

A primeira versão deverá utilizar perfis simples de acesso.

**Super Admin**
- Acesso completo.
- Gerenciamento de administradores.
- Configurações críticas.
- Provedores e credenciais.
- Financeiro e custos.

**Admin Operacional**
- Escolas.
- Usuários.
- Operação.
- Suporte e diagnóstico.

**Admin Financeiro**
- Contratos.
- Planos e preços.
- Financeiro e custos.
- Relatórios financeiros.

As permissões deverão ser aplicadas no backend. Ocultar itens de menu no frontend não é controle de segurança suficiente.

### Auditoria

Registrar:

- Administrador responsável.
- Ação executada.
- Recurso afetado.
- Data e hora.
- Valores anteriores e novos, quando aplicável.
- Resultado da operação.
- Origem da ação, quando disponível.

Não registrar senhas, tokens de autenticação ou credenciais em logs.

---

## 3.8. Suporte e Diagnóstico

### Objetivo

Dar visibilidade sobre problemas técnicos sem exigir acesso direto ao banco de dados ou aos servidores.

### Funcionalidades previstas

- Consulta de erros recentes.
- Consulta de falhas em chamadas de IA.
- Identificação de integrações indisponíveis.
- Consulta de operações com contabilização pendente.
- Consulta de identificadores de requisição.
- Histórico de eventos relevantes.

### Restrições

- Não exibir conteúdo sensível de estudantes sem necessidade operacional e autorização.
- Não expor credenciais.
- Não permitir execução arbitrária de comandos.
- Não transformar o backoffice em ferramenta de administração de infraestrutura.

---

# 4. Experiência e interface

## 4.1. Diretrizes visuais

O novo backoffice deverá utilizar a identidade visual oficial do DIDAX.

Diretrizes:

- Interface limpa e profissional.
- Navegação lateral.
- Cabeçalho com identificação do usuário.
- Layout responsivo.
- Tabelas com filtros e paginação.
- Formulários consistentes.
- Estados de carregamento.
- Mensagens claras de sucesso e erro.
- Confirmação para operações críticas.

## 4.2. Componentes reutilizáveis

Criar uma biblioteca interna de componentes:

- DataTable.
- SearchInput.
- FilterBar.
- DateRangePicker.
- StatusBadge.
- ConfirmDialog.
- FormField.
- EmptyState.
- LoadingState.
- ErrorState.
- MetricCard.
- PageHeader.
- Tabs.
- Pagination.

Os componentes deverão ser independentes dos módulos de negócio.

## 4.3. Responsividade

O backoffice será prioritariamente desenvolvido para desktop, mas deverá permitir utilização em tablets e telas menores.

Não é necessário otimizar toda a experiência para smartphones na primeira versão.

---

# 5. Arquitetura técnica

## 5.1. Princípios

O novo frontend deverá ser uma aplicação independente da interface principal do DIDAX.

Deverá consumir as APIs do backend existente, sem acessar diretamente o banco de dados.

### Frontend

Stack de referência:

- React.
- TypeScript.
- Vite.
- Biblioteca de componentes compartilhada internamente.
- Gerenciamento centralizado de autenticação e permissões.
- Cliente HTTP centralizado.

A escolha de bibliotecas adicionais deverá priorizar simplicidade e manutenção.

### Backend

Stack atual:

- Go.
- MongoDB.

O novo backoffice deverá reutilizar os serviços existentes sempre que possível.

Não criar uma segunda implementação das regras de negócio apenas para atender ao novo frontend.

### Integração

```text
BACKOFFICE FRONTEND
        |
        v
API HTTP
        |
        v
BACKEND DIDAX
        |
        +------ Escolas
        |
        +------ Usuários
        |
        +------ Contratos
        |
        +------ Provedores IA
        |
        +------ Financeiro
        |
        +------ Auditoria
        |
        v
MONGODB
```

## 5.2. Organização do frontend

Estrutura de referência:

```text
backoffice/
├── src/
│   ├── app/
│   │   ├── router/
│   │   ├── providers/
│   │   └── layouts/
│   │
│   ├── modules/
│   │   ├── dashboard/
│   │   ├── schools/
│   │   ├── users/
│   │   ├── commercial/
│   │   ├── ai/
│   │   ├── finance/
│   │   ├── administration/
│   │   └── support/
│   │
│   ├── components/
│   ├── services/
│   ├── hooks/
│   ├── auth/
│   ├── permissions/
│   ├── types/
│   ├── utils/
│   └── styles/
│
├── public/
└── package.json
```

Essa estrutura é uma referência inicial e poderá ser adaptada ao repositório.

## 5.3. Organização dos módulos

Cada módulo deverá separar:

- Páginas.
- Componentes específicos.
- Hooks.
- Serviços de API.
- Tipos.
- Validações.
- Testes.

Evitar componentes gigantes e dependências circulares entre módulos.

## 5.4. API

As APIs deverão:

- Ter autenticação obrigatória.
- Validar permissões no backend.
- Padronizar respostas.
- Padronizar erros.
- Validar entradas.
- Utilizar paginação nas listagens.
- Registrar operações administrativas.
- Evitar retornos desnecessários de dados sensíveis.

Os endpoints deverão ser definidos após o inventário das APIs atuais. Este documento não pressupõe que os endpoints sugeridos já existam.

---

# 6. Segurança

Requisitos obrigatórios:

1. Acesso exclusivo a administradores autorizados.
2. Autenticação independente ou devidamente segregada dos usuários comuns.
3. Autorização validada no backend.
4. Proteção contra acesso indevido entre escolas.
5. Proteção de credenciais de provedores.
6. Auditoria das operações críticas.
7. Sessões com expiração adequada.
8. Proteção contra tentativas excessivas de autenticação.
9. Validação de entradas.
10. Controle de exposição de dados pessoais.

O backoffice não deverá permitir que uma sessão comum de professor ou estudante acesse rotas administrativas.

---

# 7. Requisitos não funcionais

| Categoria | Requisito |
|---|---|
| Manutenção | Código modular e tipado |
| Segurança | Autorização no backend |
| Performance | Paginação nas listagens |
| Disponibilidade | Não comprometer o produto principal |
| Auditoria | Registro de ações administrativas |
| Compatibilidade | Integração com APIs existentes |
| Responsividade | Desktop e tablet |
| Testabilidade | Testes unitários e de integração |
| Custos | Reutilizar infraestrutura existente inicialmente |

---

# 8. Estratégia de reconstrução

A reconstrução deverá ser incremental e controlada.

O novo backoffice não deverá substituir o atual antes de possuir as funcionalidades críticas e passar pelos testes necessários.

## Fase 0 — Diagnóstico técnico

Antes de desenvolver:

- Inventariar as APIs existentes.
- Identificar autenticação e autorização.
- Mapear entidades existentes.
- Identificar funcionalidades administrativas atuais.
- Identificar integrações.
- Mapear regras de negócio que não podem ser perdidas.
- Identificar dependências entre frontend e backend.
- Mapear permissões e operações críticas.

**Entrega:** inventário técnico e matriz de funcionalidades existentes versus novo backoffice.

## Fase 1 — Fundação

Implementar:

- Estrutura da aplicação.
- Layout administrativo.
- Navegação.
- Autenticação.
- Controle de permissões.
- Componentes básicos.
- Cliente de API.
- Tratamento global de erros.
- Testes básicos.

**Critério de saída:** aplicação navegável, protegida e integrada ao backend.

## Fase 2 — Operação

Implementar:

- Dashboard inicial.
- Escolas.
- Usuários.
- Consulta de atividade.

**Critério de saída:** equipe consegue consultar e administrar a operação básica.

## Fase 3 — Comercial

Implementar:

- Contratos.
- Planos.
- Preços.
- Histórico de alterações.

**Critério de saída:** informações comerciais podem ser administradas e consultadas.

## Fase 4 — Inteligência Artificial

Implementar:

- Provedores.
- Modelos.
- Preços versionados.
- Configuração das funcionalidades.
- Status das integrações.

Deverá respeitar a arquitetura definida em DIDAX-RF-001.

**Critério de saída:** administração centralizada das configurações de IA.

## Fase 5 — Financeiro e Custos

Implementar integralmente a especificação Financeiro e Custos v1.1.

**Critério de saída:** custos e receita contratada podem ser analisados por escola e funcionalidade.

## Fase 6 — Administração e suporte

Implementar:

- Gestão de administradores.
- Permissões.
- Auditoria.
- Diagnóstico.
- Monitoramento de erros.

**Critério de saída:** operação administrativa com controles e rastreabilidade.

## Fase 7 — Migração e substituição

- Validar paridade funcional necessária.
- Executar testes de regressão.
- Validar permissões.
- Validar dados e integrações.
- Realizar homologação.
- Publicar o novo backoffice.
- Manter procedimento de retorno à versão anterior.

A substituição do backoffice atual deverá ocorrer somente após aprovação da homologação.

---

# 9. Estratégia de testes

## Testes de frontend

- Renderização de páginas.
- Navegação.
- Formulários.
- Validações.
- Filtros.
- Paginação.
- Controle de permissões.
- Estados de carregamento e erro.

## Testes de backend

- Autenticação.
- Autorização.
- Isolamento de dados.
- Operações administrativas.
- Validação de entradas.
- Auditoria.
- Integrações.

## Testes ponta a ponta

Fluxos prioritários:

1. Administrador realiza login.
2. Administrador consulta escolas.
3. Administrador consulta usuários.
4. Administrador consulta contratos.
5. Administrador consulta configurações de IA.
6. Administrador consulta custos por escola.
7. Administrador altera uma configuração autorizada.
8. Sistema registra a operação na auditoria.
9. Usuário sem permissão tenta acessar uma rota administrativa e tem o acesso negado.

Os testes deverão utilizar dados controlados e não depender de consumo real de IA desnecessariamente.

---

# 10. Fora do escopo inicial

Não desenvolver nesta reconstrução:

- ERP financeiro das escolas.
- Contas a pagar e receber das escolas.
- Gestão de mensalidades de estudantes.
- Gestão pedagógica das escolas.
- Gestão de turmas e matrículas.
- Aplicativo mobile administrativo.
- CRM avançado.
- Automação comercial.
- Orquestração inteligente de IA.
- Data warehouse.
- Infraestrutura adicional sem justificativa técnica.

Essas funcionalidades poderão ser avaliadas em documentos próprios.

---

# 11. Critérios gerais de aceite

O novo backoffice será considerado pronto quando:

- [ ] A aplicação estiver independente do frontend principal.
- [ ] A autenticação administrativa estiver implementada.
- [ ] As permissões forem validadas no backend.
- [ ] Os módulos estiverem organizados e funcionais.
- [ ] As funcionalidades administrativas necessárias tiverem sido migradas.
- [ ] O módulo de IA estiver compatível com múltiplos provedores.
- [ ] O módulo Financeiro e Custos estiver integrado.
- [ ] As operações críticas possuírem auditoria.
- [ ] Os testes de regressão estiverem aprovados.
- [ ] A homologação estiver concluída.
- [ ] Existir procedimento de publicação e retorno.
- [ ] O novo backoffice não comprometer o funcionamento do produto principal.

---

# 12. Decisões técnicas pendentes

As decisões abaixo deverão ser fechadas antes da implementação.

1. O novo backoffice ficará no mesmo repositório do produto principal ou terá repositório independente?
2. Utilizará o mesmo domínio ou um subdomínio exclusivo?
3. A autenticação administrativa será independente ou utilizará a estrutura atual com segregação de perfis?
4. Quais módulos existentes deverão ser preservados integralmente?
5. Quais funcionalidades atuais poderão ser descartadas?
6. Quais administradores e permissões existirão na primeira versão?
7. Quais APIs atuais poderão ser reutilizadas e quais precisarão ser criadas?

### Decisões fechadas em 18/12/2026

| # | Decisão |
|---|---|
| 1 | Mesmo repositório (pasta `backoffice/`). O novo backoffice **substitui** o atual. |
| 2 | Mantém o domínio próprio que o backoffice já usa hoje (projeto Vercel `didax-backoffice`). |
| 3 | Autenticação atual: conta de operador (coleção `operators`, token com audiência `didax-backoffice`), com perfis de acesso. Só pessoas da DIDAX têm acesso; escolas nunca acessam o backoffice. |
| 4 | Nenhum módulo precisa ser preservado integralmente: a interface é refeita do zero. |
| 5 | Todas as telas atuais podem ser descartadas. |
| 6 | `ops@didax.com.br` é Super Admin. Perfis da primeira versão: Super Admin, Admin Operacional, Admin Financeiro. |
| 7 | Reutilizar as APIs `/v1/backoffice/*` existentes e criar só o que falta. Detalhe em [DIDAX-BACKOFFICE-002](DIDAX-BACKOFFICE-002-inventario.md). |

---

# 13. Diretriz final

O novo backoffice deverá ser uma aplicação administrativa independente, simples de manter e preparada para acompanhar o crescimento do DIDAX.

A reconstrução não deverá ser uma oportunidade para reescrever o backend inteiro ou alterar regras de negócio do produto principal.

**A prioridade é construir uma boa experiência administrativa, centralizar a operação e preservar a integridade dos dados e serviços existentes.**