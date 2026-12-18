# DIDAX — Baseline Técnico e de Produto

**Documento:** DIDAX-BL-001  
**Versão:** 0.1  
**Data:** 18/12/2026  
**Status:** Draft — baseline inicial pendente de validação técnica  
**Estratégia:** Refatoração orientada ao produto  
**Repositório:** https://github.com/tonnarruda/didax

---

## 1. Objetivo

Estabelecer a linha de base técnica e de produto do DIDAX, documentando:

- O estado conhecido do sistema existente.
- A visão de produto que orientará sua evolução.
- Os princípios arquiteturais que devem ser preservados.
- Os riscos técnicos e funcionais identificados.
- As lacunas entre o sistema atual e o produto desejado.
- As prioridades da refatoração.
- Os critérios para aprovação das próximas mudanças.

Este documento é a referência inicial para os futuros PRDs técnicos e funcionais.

## 2. Direcionamento estratégico

O DIDAX evoluirá por meio de uma **refatoração orientada ao produto**.

Não será realizada uma reconstrução integral do sistema.

A evolução deverá aproveitar as funcionalidades, regras de negócio, dados e componentes que já entregam valor.

Toda mudança deverá possuir pelo menos uma justificativa:

1. Necessidade de negócio ou produto.
2. Redução de risco técnico ou operacional.
3. Melhoria de segurança ou privacidade.
4. Melhoria de qualidade, manutenção ou desempenho.
5. Preparação necessária para uma evolução estratégica aprovada.

Não serão realizadas substituições tecnológicas apenas por preferência ou tendência.

## 3. Visão de produto

O DIDAX é uma plataforma de inteligência artificial e inteligência pedagógica que transforma atividades e dados educacionais em apoio à aprendizagem e melhores decisões.

A plataforma deverá atender três níveis de utilização.

### 3.1 Professor

Objetivo: aumentar a produtividade e oferecer apoio pedagógico.

Principais capacidades:

- Planejamento de aulas.
- Criação de atividades e materiais.
- Criação de questões e avaliações.
- Correção de atividades.
- Correção e análise de redações.
- Adaptação de conteúdos.
- Apoio à avaliação da aprendizagem.
- Recomendações pedagógicas.

### 3.2 Escola

Público: coordenação pedagógica e direção.

Objetivo: acompanhar a evolução dos estudantes e apoiar decisões pedagógicas.

Principais capacidades:

- Acompanhamento por aluno.
- Análise por turma, disciplina e habilidade.
- Identificação de dificuldades de aprendizagem.
- Acompanhamento de resultados.
- Planejamento de intervenções.
- Monitoramento das intervenções.
- Análise da evolução dos estudantes.

### 3.3 Rede de ensino

Público: secretarias municipais e estaduais de educação e mantenedoras.

Objetivo: oferecer inteligência para apoiar decisões educacionais em escala.

Principais capacidades:

- Indicadores consolidados da rede.
- Acompanhamento de escolas.
- Análise de resultados por unidade, etapa e disciplina.
- Identificação de necessidades prioritárias.
- Acompanhamento de metas educacionais.
- Análise de desigualdades e padrões.
- Recomendações estratégicas apoiadas por evidências.
- Monitoramento das ações implementadas.

A inteligência artificial deverá apoiar a análise e a tomada de decisão humana. Não deverá tomar decisões administrativas ou pedagógicas de alto impacto de maneira autônoma.

## 4. Arquitetura atual — AS-IS

A arquitetura abaixo representa o estado identificado na análise estática anterior. Os detalhes deverão ser reconfirmados na próxima validação do repositório.

### 4.1 Backend

- Linguagem: Go.
- Organização: arquitetura hexagonal.
- Separação em domínio, aplicação, portas, adaptadores e HTTP.
- API HTTP.
- Persistência MongoDB.
- Integração com provedores de inteligência artificial.

Estrutura identificada:

- `cmd`
- `internal/domain`
- `internal/app`
- `internal/ports`
- `internal/adapters`
- `internal/httpapi`
- `internal/config`
- `internal/arch`

**Decisão:** preservar Go e a arquitetura hexagonal.

### 4.2 Frontend

- React 18.
- Vite.
- JavaScript.
- Aplicação web com estrutura de páginas e componentes.
- Integração com a API backend.

**Decisão:** preservar React e Vite. Refatorar componentes e responsabilidades de forma incremental. Avaliar adoção progressiva de TypeScript, sem migração integral obrigatória.

### 4.3 Banco de dados

- MongoDB.
- Persistência organizada por coleções.
- Identificação de escola por `TenantID`.
- Índices específicos para consultas e isolamento.

**Decisão:** preservar MongoDB neste momento. Não iniciar migração para PostgreSQL sem diagnóstico que demonstre necessidade técnica ou de negócio.

### 4.4 Inteligência artificial

- Integração existente com Anthropic.
- Adaptadores e serviços de IA.
- Prompts e respostas estruturadas.
- Registro de consumo e custos.

**Decisão:** preservar a integração existente e evoluir a arquitetura para permitir múltiplos provedores, seleção de modelos por funcionalidade e avaliação sistemática de qualidade.

### 4.5 Infraestrutura

Componentes identificados:

- Render para backend.
- Vercel para frontend.
- MongoDB externo.
- Cloudflare R2 como opção de armazenamento.

**Decisão:** preservar os componentes quando adequados, corrigindo configurações que representem riscos operacionais. Armazenamento persistente deverá ser obrigatório em produção.

### 4.6 Qualidade

Componentes identificados:

- Testes unitários em Go.
- Testes frontend.
- Playwright para E2E.
- Workflows de CI.

A execução dos testes backend e E2E ainda depende de validação em ambiente compatível.

**Decisão:** restabelecer validação automatizada contínua e estabelecer critérios mínimos para integração e publicação.

## 5. Mapa funcional atual

As seguintes áreas foram identificadas no sistema:

| Domínio | Funcionalidades |
|---|---|
| Planejamento | Planos de aula e calendário |
| Conteúdo | Questões, avaliações e materiais |
| Avaliação | Correções e avaliações digitais |
| Leitura e escrita | Letramento e fluência leitora |
| Aprendizagem | Boletim, relatórios e diagnóstico |
| Intervenção | Observações e intervenções pedagógicas |
| Interação | Quiz, notificações e chat com IA |
| Gestão escolar | Alunos, professores, turmas e matrículas |
| Plataforma | Identidade, auditoria, privacidade e créditos |
| Administração | Backoffice e configurações |

A presença de uma funcionalidade no repositório não significa que ela esteja pronta, completa ou sendo utilizada em produção.

Cada módulo deverá passar por uma avaliação funcional própria antes de qualquer decisão de remoção, substituição ou ampliação.

## 6. Arquitetura desejada — TO-BE

A arquitetura futura deverá evoluir a partir da estrutura existente.

### 6.1 Princípios

1. Preservar a arquitetura hexagonal.
2. Manter o isolamento de dados por escola.
3. Separar regras de negócio de infraestrutura.
4. Evitar dependência de um único fornecedor de IA.
5. Padronizar contratos entre frontend e backend.
6. Garantir rastreabilidade das operações importantes.
7. Priorizar testes de domínio, aplicação e integração.
8. Preparar o modelo organizacional para redes de ensino.
9. Construir inteligência educacional baseada em evidências.
10. Evoluir por mudanças pequenas e reversíveis.

### 6.2 Organização institucional desejada

O modelo deverá permitir:

- Escola independente.
- Rede de ensino.
- Escolas vinculadas a uma rede.
- Usuários com permissões delimitadas por contexto.
- Gestores de rede com acesso às unidades autorizadas.

A escola continuará sendo uma fronteira de isolamento de dados.

A rede será uma camada organizacional superior, não uma substituição da escola como unidade de isolamento.

### 6.3 Inteligência pedagógica desejada

O produto deverá consolidar um ciclo contínuo:

1. Planejamento.
2. Ensino e atividades.
3. Avaliação.
4. Registro de evidências.
5. Análise da aprendizagem.
6. Intervenção pedagógica.
7. Acompanhamento.
8. Reavaliação.

As conclusões produzidas por IA deverão apresentar evidências, critérios, período analisado, limitações e justificativa.

## 7. Diagnóstico e riscos

Os itens abaixo são hipóteses de risco ou pontos de atenção derivados da análise inicial. Não representam vulnerabilidades confirmadas em produção.

| ID | Área | Risco ou lacuna | Prioridade |
|---|---|---|---|
| RSK-001 | CI/CD | Workflows identificados como execução manual | Alta |
| RSK-002 | Infraestrutura | Configuração de hospedagem gratuita e suspensão por inatividade | Alta |
| RSK-003 | Arquivos | Possibilidade de armazenamento local efêmero | Crítica |
| RSK-004 | Segurança | Necessidade de auditoria completa de permissões | Crítica |
| RSK-005 | Privacidade | Necessidade de revisar dados de menores e fluxo de IA | Crítica |
| RSK-006 | Banco de dados | Necessidade de validar integridade e consistência entre coleções | Alta |
| RSK-007 | Backend | Concentração de responsabilidades em arquivos extensos | Média |
| RSK-008 | Frontend | Componentes com elevada concentração de responsabilidades | Média |
| RSK-009 | IA | Dependência operacional de um fornecedor | Média |
| RSK-010 | Produto | Falta de integração completa do ciclo pedagógico | Alta |
| RSK-011 | Redes | Ausência da camada organizacional de redes no código identificado | Alta |
| RSK-012 | Qualidade | Suítes backend e E2E ainda sem execução validada | Alta |

As prioridades deverão ser confirmadas após análise de impacto, probabilidade e exposição real.

## 8. Decisões técnicas iniciais

As decisões abaixo orientam o trabalho até que uma evidência concreta justifique sua revisão.

| ID | Decisão | Status |
|---|---|---|
| ADR-001 | Preservar Go | Aprovada |
| ADR-002 | Preservar React e Vite | Aprovada |
| ADR-003 | Preservar MongoDB | Aprovada |
| ADR-004 | Preservar arquitetura hexagonal | Aprovada |
| ADR-005 | Preservar isolamento por escola | Aprovada |
| ADR-006 | Não realizar reconstrução integral | Aprovada |
| ADR-007 | Evoluir integração de IA para múltiplos provedores | Diretriz aprovada |
| ADR-008 | Preparar modelo organizacional para redes | Diretriz aprovada |
| ADR-009 | Desenvolver inteligência baseada em evidências | Diretriz aprovada |
| ADR-010 | Exigir armazenamento persistente em produção | Diretriz aprovada |

## 9. Roadmap de evolução

### Fase 1 — Estabilização técnica

- Restaurar CI automático.
- Validar execução da suíte Go.
- Validar execução dos testes frontend.
- Validar execução E2E.
- Corrigir falhas encontradas.
- Revisar armazenamento persistente.
- Validar backup e restauração.
- Estabelecer critérios de qualidade para PRs.

### Fase 2 — Segurança e dados

- Auditar permissões.
- Validar isolamento entre escolas.
- Revisar acesso de responsáveis.
- Revisar dados pessoais e dados de menores.
- Revisar compartilhamento com provedores de IA.
- Revisar retenção e exclusão.
- Documentar o modelo de domínio atual.

### Fase 3 — Consolidação arquitetural

- Refatorar composição HTTP.
- Reduzir concentração de responsabilidades.
- Modularizar frontend.
- Padronizar contratos.
- Evoluir seleção de provedores de IA.
- Melhorar observabilidade.

### Fase 4 — Inteligência pedagógica

- Estruturar modelo de evidências.
- Consolidar resultados por habilidade.
- Conectar diagnósticos e intervenções.
- Criar acompanhamento de evolução.
- Desenvolver avaliação de qualidade das recomendações de IA.

### Fase 5 — Inteligência escolar

- Consolidar indicadores da escola.
- Evoluir acompanhamento por turma e disciplina.
- Criar visão de habilidades prioritárias.
- Acompanhar intervenções.
- Explicar indicadores e recomendações.

### Fase 6 — Inteligência de redes

- Criar entidade de rede.
- Criar vínculo entre redes e escolas.
- Definir papel e permissões do gestor de rede.
- Desenvolver agregação de indicadores.
- Criar visão consolidada.
- Desenvolver recomendações estratégicas.

## 10. Fora do escopo estratégico

Não fazem parte da evolução prioritária:

- Reconstrução integral do sistema.
- Substituição tecnológica sem justificativa.
- ERP escolar completo.
- Gestão financeira e folha de pagamento.
- Gestão de infraestrutura física das escolas.
- Decisões pedagógicas ou administrativas autônomas por IA.
- Rankings de escolas sem contexto e critérios adequados.
- Migração de banco de dados sem justificativa técnica comprovada.

## 11. Critérios de governança da refatoração

Toda mudança relevante deverá possuir:

- Problema claramente identificado.
- Justificativa de produto ou técnica.
- Módulos afetados.
- Impacto sobre dados existentes.
- Impacto sobre permissões e segurança.
- Estratégia de compatibilidade.
- Plano de testes.
- Critérios de aceite.
- Estratégia de rollback quando aplicável.

Mudanças que afetem contratos, persistência, autenticação ou autorização deverão ter revisão técnica específica.

Nenhum módulo deverá ser removido sem análise de uso, dependências e impacto sobre usuários existentes.

## 12. Pendências para validação do baseline

Antes de considerar este documento aprovado como retrato definitivo do sistema, deverão ser validados:

1. Versões e dependências reais do backend e frontend.
2. Estado atual dos testes Go e E2E.
3. Configurações efetivas dos ambientes de produção.
4. Persistência e política de retenção de arquivos.
5. Mapa completo de rotas e permissões.
6. Modelo atual de escolas, turmas, matrículas e alunos.
7. Consultas e agregações utilizadas nos indicadores.
8. Fluxo completo de dados enviados à IA.
9. Estado real dos módulos funcionais.
10. Dependências entre os módulos e integrações externas.

## 13. Definição de conclusão

O baseline será considerado aprovado quando:

- A arquitetura atual estiver documentada e validada.
- Os módulos existentes estiverem inventariados.
- Os riscos críticos tiverem evidências e responsáveis.
- O modelo de dados estiver documentado.
- As decisões arquiteturais iniciais estiverem aprovadas.
- As lacunas entre AS-IS e TO-BE estiverem priorizadas.
- O roadmap estiver validado.

---

**Fim do documento — DIDAX-BL-001**

**Próxima referência:** Plano de Estabilização Técnica — DIDAX-PL-001.