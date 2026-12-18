# DIDAX — Plano de Estabilização Técnica

**Documento:** DIDAX-PL-001  
**Versão:** 0.3  
**Data:** 18/12/2026  
**Status:** Proposta revisada — contexto comercial corrigido e suíte backend executada  
**Referência:** DIDAX-BL-001  
**Estratégia:** Estabilização incremental com controle de custos

---

## 1. Objetivo

Estabelecer um plano de estabilização técnica compatível com o estágio atual do DIDAX.

O sistema ainda não possui clientes utilizando a plataforma. A produção contém apenas escolas de teste. Há negociações em andamento com redes públicas de ensino (secretarias), sem data prevista de assinatura.

Esse contexto define a estratégia do plano:

- Não há dados reais a proteger hoje. Perder dados de teste não gera impacto.
- Uma contratação pública, quando ocorrer, exigirá em prazo possivelmente curto: backup comprovado, disponibilidade, conformidade com a LGPD para dados de menores e isolamento entre escolas.
- O período sem data definida deve ser usado para preparar, sem custo, tudo o que uma contratação pública exigirá.

Portanto, o plano deve priorizar:

1. Segurança e isolamento dos dados entre escolas.
2. Preparação documental e técnica para contratação pública.
3. Capacidade de identificar e corrigir problemas.
4. Controle rigoroso dos custos operacionais até a assinatura.
5. Proteção dos dados assim que houver o primeiro cliente real.

Não é objetivo antecipar uma infraestrutura de grande escala, contratar serviços desnecessários ou realizar uma reconstrução tecnológica.

A prioridade é deixar o sistema existente pronto para ser contratado, de maneira confiável e sustentável.

## 2. Contexto operacional e decisões

As seguintes condições são premissas deste plano:

| Item | Situação atual | Decisão |
|---|---|---|
| Estágio do produto | Sem clientes; produção só com escolas de teste | Preparar para contratação |
| Comercial | Redes públicas em negociação, sem data | Preparar exigências de contratação pública |
| Banco de dados | MongoDB plano gratuito | Manter plano atual até a assinatura |
| CI/CD | Workflows com execução manual | Não ativar automação por enquanto |
| Backend | Go | Preservar tecnologia |
| Frontend | React e Vite | Preservar tecnologia |
| Armazenamento de arquivos | Local ou Cloudflare R2 | Validar configuração real |
| Provedor de IA | Anthropic | Preservar integração atual |
| Arquitetura | Hexagonal | Evoluir incrementalmente |

### 2.1 Política de custos

Até a assinatura do primeiro contrato:

- Não contratar planos pagos sem necessidade comprovada.
- Não aumentar a capacidade do MongoDB antecipadamente.
- Não ativar CI/CD automático enquanto isso representar custo adicional relevante.
- Priorizar ferramentas gratuitas e recursos já contratados.
- Não introduzir serviços gerenciados adicionais sem justificativa.
- Avaliar qualquer novo custo considerando o número de clientes e o uso real.

Uma necessidade técnica não deve ser ignorada por causa do custo. Entretanto, antes de contratar um serviço, devemos avaliar alternativas de menor custo e o risco real de não contratá-lo.

### 2.2 Investimentos condicionados à assinatura

Os upgrades que uma contratação pública exigirá (hospedagem sem suspensão por inatividade, banco com backup e disponibilidade adequados) não serão contratados antes da assinatura. Eles deverão estar:

- Orçados, com custo mensal conhecido.
- Incluídos no preço da proposta comercial.
- Documentados passo a passo, para que a migração possa ser executada em até um dia após a assinatura.

## 3. Diagnóstico técnico inicial

A análise estática do repositório e a execução parcial de testes identificaram:

| Área | Evidência inicial | Situação |
|---|---|---|
| Backend | Go 1.24.0 e arquitetura hexagonal | Estrutura identificada |
| Frontend | React 18, Vite e JavaScript | Estrutura identificada |
| Banco de dados | MongoDB | Plano gratuito informado |
| Testes frontend | 543 testes aprovados em 49 suítes | Validado no ambiente analisado |
| Testes backend | 2.093 testes aprovados, 0 falhas, 133 pulados (132 por falta de `MONGO_URI`); `-race`, `go vet` e `gofmt` sem apontamentos | Validado sem MongoDB (18/12/2026, Go 1.27.1, commit `459449a`) |
| E2E | Playwright com API simulada | Estrutura identificada |
| CI/CD | 3 workflows com execução manual | Decisão de manter assim |
| Armazenamento | Implementações local e R2 | Configuração de produção pendente |
| Segurança | JWT, permissões e isolamento por escola | Auditoria pendente |
| IA | Integração Anthropic | Estrutura identificada |
| Redes de ensino | Nenhuma entidade de rede ou secretaria no domínio do backend | Necessária para contratação pública |

Os resultados de testes e a análise estrutural são referentes ao código inspecionado. Não representam validação integral do ambiente de produção.

### 3.1 Limitações da análise

- A suíte Go foi executada sem MongoDB. Os 132 testes de integração que exigem `MONGO_URI` não foram executados.
- Não houve acesso ao MongoDB de produção.
- Não foram verificadas as configurações reais do Render, Vercel ou Cloudflare.
- Os testes E2E não foram executados contra o backend real.
- Não houve auditoria de segurança completa.
- Não houve teste de restauração de backup.

## 4. Estratégia de execução

O plano será dividido em quatro níveis:

| Nível | Objetivo | Abordagem |
|---|---|---|
| Agora | Preparar sem custo o que a contratação exigirá | Executar já |
| Na assinatura | Ativar investimentos e proteção de dados reais | Preparado antes, executado quando o contrato for assinado |
| Depois | Melhorar arquitetura e inteligência | Conforme uso real |

A classificação considera o risco e o estágio atual do produto, não apenas a importância técnica de cada atividade. A numeração das fases abaixo agrupa os temas; a ordem de execução está na seção 13.

---

# 5. Fase 0 — Proteção dos dados e operação

**Prioridade: condição para a assinatura.** Sem clientes reais, a perda de dados de teste não gera impacto. Estes itens devem estar concluídos antes que o primeiro cliente real utilize a plataforma.

## PL-001 — Validar armazenamento de arquivos

**Objetivo:** garantir que arquivos de clientes não sejam perdidos em reinicializações ou deploys.

O código possui armazenamento local e integração com Cloudflare R2. A utilização do armazenamento local em uma infraestrutura com disco efêmero pode provocar perda de arquivos.

### Atividades

- Identificar qual mecanismo está efetivamente ativo em produção.
- Verificar se R2 está configurado.
- Confirmar se uploads estão sendo persistidos corretamente.
- Testar leitura e recuperação de arquivos.
- Verificar comportamento após reinicialização.
- Verificar persistência da chave de criptografia.
- Identificar arquivos existentes que dependem de armazenamento local.
- Documentar o procedimento de recuperação.

### Critérios de aceite

- Todos os arquivos de clientes possuem armazenamento persistente.
- Nenhum arquivo importante depende exclusivamente de disco efêmero.
- Arquivos podem ser recuperados após reinicialização.
- Chaves necessárias à descriptografia possuem armazenamento persistente e protegido.
- Existe procedimento documentado para recuperação.

### Restrição de custos

Não contratar armazenamento adicional antes de verificar a configuração atual e o volume real de arquivos.

Se o R2 já estiver disponível dentro das condições comerciais atuais, priorizar sua utilização.

## PL-002 — Validar backup e restauração do MongoDB

**Objetivo:** garantir que os dados de clientes possam ser recuperados sem necessidade de contratar um plano pago antes da assinatura.

A exportação independente (por exemplo, `mongodump` agendado com destino no R2) pode ser preparada e testada agora, sem custo, contra os dados de teste.

### Premissas

- O MongoDB permanece no plano gratuito.
- Não será realizado upgrade preventivo.
- A estratégia de proteção dos dados deverá considerar as limitações do plano atual.
- A disponibilidade de recursos nativos de backup precisa ser confirmada, não presumida.

### Atividades

- Identificar os recursos de backup disponíveis no plano atual.
- Verificar os limites de armazenamento.
- Avaliar exportação independente dos dados.
- Definir frequência de exportação compatível com o volume e a importância dos dados.
- Armazenar os arquivos de backup em local protegido, separado do banco original.
- Testar restauração em ambiente isolado.
- Documentar o procedimento.
- Definir quais dados precisam ser recuperados em conjunto com os arquivos armazenados no R2.

### Critérios de aceite

- Existe uma cópia independente dos dados.
- A frequência de backup está documentada.
- Existe pelo menos um teste de restauração bem-sucedido.
- Os arquivos de backup não ficam armazenados exclusivamente no mesmo ambiente do banco.
- Existe procedimento de recuperação conhecido.

### Restrição de custos

Manter o MongoDB no plano gratuito.

Qualquer upgrade deverá ser motivado por limite técnico atingido, necessidade de disponibilidade ou requisito de operação, e não por antecipação de crescimento.

## PL-003 — Manter CI/CD sob execução manual

**Objetivo:** manter a capacidade de validar o código sem assumir custos adicionais de automação.

### Decisão

Os workflows continuarão com execução manual por enquanto.

Não serão adicionados gatilhos automáticos de execução em push ou pull request nesta fase.

### Atividades

- Preservar os workflows existentes.
- Confirmar que a execução manual continua funcionando.
- Documentar como executar cada workflow.
- Definir quais verificações devem ser executadas antes de uma publicação.
- Garantir que a equipe consiga identificar falhas.
- Registrar resultados das execuções importantes.

### Processo manual mínimo antes de publicar

1. Executar testes do backend.
2. Executar testes do frontend.
3. Executar lint e build.
4. Executar os testes E2E aplicáveis.
5. Validar os fluxos críticos.
6. Publicar somente após a análise dos resultados.
7. Realizar smoke test após publicação.

### Critérios de aceite

- Workflows podem ser executados manualmente.
- Existe checklist de validação pré-publicação.
- Resultados das verificações são registrados.
- Existe procedimento de rollback.
- Não há dependência de CI/CD automático para publicar.

### Condição para reavaliar

A automação deverá ser reconsiderada quando:

- O volume de alterações aumentar.
- Houver mais desenvolvedores contribuindo.
- O processo manual começar a provocar erros.
- A frequência de publicação justificar a automação.
- O custo de uma falha superar o custo de automatizar.

## PL-004 — Documentar processo de publicação e rollback

**Objetivo:** reduzir o risco de publicação quando houver clientes reais.

### Atividades

- Documentar o fluxo de publicação.
- Identificar responsáveis.
- Definir verificações pré-publicação.
- Definir smoke tests pós-publicação.
- Documentar como retornar à versão anterior.
- Registrar alterações relevantes no banco de dados.
- Definir cuidados com migrações e compatibilidade de dados.

### Critérios de aceite

- Existe um procedimento reproduzível.
- Publicações possuem registro.
- Existe caminho conhecido para rollback.
- Alterações de banco são tratadas com cuidado para não comprometer dados existentes.

---

# 6. Fase 1 — Qualidade e segurança

**Prioridade: executar agora, sem custo** (PL-005, PL-007, PL-008, PL-009). O PL-006 acompanha a implementação da camada de rede.

## PL-005 — Executar e estabilizar testes do backend

**Situação em 18/12/2026:** parcialmente concluído. `go test ./...`, `go test -race ./...`, `go vet ./...` e `gofmt -l` executados sem falhas e sem apontamentos (Go 1.27.1, commit `459449a`). Pendente: os 132 testes de integração que exigem MongoDB.

### Atividades

- ~~Disponibilizar ambiente com Go 1.24 ou versão compatível com o projeto.~~ Concluído.
- ~~Executar `go test ./...`.~~ Concluído: 2.093 aprovados, 0 falhas.
- Executar testes com MongoDB local ou descartável (`MONGO_URI`), nunca contra produção.
- ~~Executar testes com detector de condições de corrida.~~ Concluído.
- ~~Executar `go vet ./...`.~~ Concluído.
- ~~Validar formatação com `gofmt`.~~ Concluído.
- Registrar falhas da execução com MongoDB.
- Corrigir regressões identificadas.

### Critérios de aceite

- Suíte backend executada.
- Falhas críticas corrigidas ou justificadas.
- Testes de integração com MongoDB executados.
- Procedimento de execução documentado.

## PL-006 — Fortalecer testes de integração

### Atividades

- Mapear fluxos críticos do professor.
- Mapear fluxos críticos da gestão escolar.
- Criar testes contra API real.
- Validar autenticação e autorização.
- Validar persistência.
- Validar erros e respostas da API.
- Preservar testes Playwright com mocks para cenários isolados.

### Critérios de aceite

- Os principais fluxos possuem testes de integração.
- Existe distinção clara entre testes simulados e testes contra serviços reais.
- Falhas de integração podem ser reproduzidas localmente.

## PL-007 — Auditar autenticação e autorização

### Atividades

- Mapear papéis existentes.
- Mapear permissões por funcionalidade.
- Revisar middleware de autenticação.
- Revisar expiração, renovação e revogação de tokens.
- Testar acesso entre escolas.
- Revisar permissões administrativas.
- Validar proteção das rotas do backoffice.

### Critérios de aceite

- Existe matriz de papéis e permissões.
- Autorizações são verificadas no backend.
- Existem testes negativos de acesso indevido.
- Operações administrativas possuem proteção adequada.

## PL-008 — Auditar isolamento por escola

### Atividades

- Mapear coleções MongoDB.
- Identificar entidades com `TenantID`.
- Revisar consultas, atualizações e exclusões.
- Revisar agregações.
- Revisar índices.
- Testar tentativas de acesso cruzado.
- Revisar relacionamentos entre estudantes, turmas e avaliações.

### Critérios de aceite

- Operações respeitam o contexto da escola autorizada.
- Leituras e escritas possuem testes de isolamento.
- Exceções de escopo global estão documentadas.
- Não há acesso cruzado não autorizado.

## PL-009 — Revisar privacidade e dados de menores

### Atividades

- Mapear dados pessoais armazenados.
- Identificar dados educacionais e sensíveis.
- Mapear informações enviadas aos provedores de IA.
- Revisar logs e arquivos temporários.
- Revisar retenção e exclusão.
- Revisar acessos administrativos.
- Documentar finalidade e necessidade dos dados.

### Critérios de aceite

- Existe inventário de dados.
- Fluxos de compartilhamento com IA estão documentados.
- Políticas de retenção estão definidas.
- Dados de estudantes não são expostos indevidamente em logs.
- Procedimentos de exclusão são verificáveis.

---

# 7. Fase 2 — Consolidação arquitetural

**Prioridade: P2 — Conforme necessidade e risco**

Estas atividades não precisam ser executadas todas imediatamente. A prioridade deverá considerar defeitos observados, dificuldade de manutenção e impacto sobre a evolução do produto.

## PL-010 — Revisar inicialização do backend

O arquivo `backend/cmd/api/main.go` possui aproximadamente 1.249 linhas na versão analisada.

### Atividades

- Identificar responsabilidades de inicialização.
- Separar composição de dependências.
- Isolar inicialização de workers.
- Isolar inicialização de adaptadores.
- Preservar contratos existentes.
- Reduzir acoplamento sem alterar regras de negócio.

### Critérios de aceite

- Inicialização organizada por responsabilidade.
- Nenhuma mudança funcional involuntária.
- Testes preservados.
- Refatoração incremental.

## PL-011 — Padronizar contratos de API

### Atividades

- Revisar especificação OpenAPI.
- Comparar rotas documentadas e reais.
- Padronizar respostas e erros.
- Revisar paginação.
- Revisar filtros e ordenação.
- Revisar compatibilidade entre frontend e backend.

### Critérios de aceite

- Documentação representa a API real.
- Mudanças incompatíveis são identificadas.
- Frontend e backend possuem contratos consistentes.

## PL-012 — Revisar organização do frontend

### Atividades

- Mapear páginas, componentes, hooks e serviços.
- Identificar componentes com responsabilidades excessivas.
- Identificar duplicação de regras de negócio.
- Centralizar responsabilidades de acesso à API.
- Revisar tratamento de erros.
- Melhorar separação entre áreas de professor, estudante, gestão e backoffice.
- Avaliar migração gradual para TypeScript somente quando houver benefício comprovado.

### Critérios de aceite

- Componentes possuem responsabilidades delimitadas.
- Regras de negócio não ficam duplicadas desnecessariamente.
- Refatorações preservam comportamento.
- Testes existentes continuam aprovados.

## PL-013 — Melhorar observabilidade

### Atividades

- Padronizar logs estruturados.
- Padronizar identificadores de requisição.
- Monitorar erros por rota.
- Monitorar falhas de integrações externas.
- Monitorar latência.
- Monitorar workers.
- Monitorar consumo de IA.
- Definir alertas para falhas relevantes.

### Critérios de aceite

- Falhas podem ser rastreadas.
- É possível identificar a origem dos erros.
- Operações críticas possuem métricas.
- Monitoramento utiliza preferencialmente recursos já disponíveis.

## PL-014 — Evoluir abstração de provedores de IA

### Atividades

- Mapear chamadas atuais à Anthropic.
- Identificar contratos compartilhados.
- Separar seleção de modelo das regras de negócio.
- Definir interface de provedor.
- Definir configuração por funcionalidade.
- Padronizar timeouts e erros.
- Criar testes de contrato para adaptadores.

### Critérios de aceite

- Casos de uso não dependem diretamente de um fornecedor.
- A troca de provedor não exige reescrita dos módulos.
- Qualidade das respostas pode ser comparada.
- Anthropic permanece como provedor atual até decisão fundamentada.

---

# 8. Fase 3 — Preparação da inteligência pedagógica

**Prioridade: P2 — Estratégica**

A evolução da inteligência pedagógica deverá aproveitar os dados e funcionalidades existentes, evitando duplicação de estruturas.

## PL-015 — Inventariar evidências de aprendizagem

### Atividades

- Mapear avaliações.
- Mapear respostas.
- Mapear habilidades BNCC.
- Mapear resultados de correção.
- Mapear registros de aprendizagem.
- Mapear diagnósticos.
- Mapear intervenções.
- Identificar lacunas.

### Critérios de aceite

- Existe mapa das evidências disponíveis.
- Cada evidência possui origem e contexto.
- Lacunas de dados estão documentadas.

## PL-016 — Definir modelo de evidências pedagógicas

### Atividades

- Definir conceito de evidência.
- Definir relação entre estudante, habilidade e avaliação.
- Definir critérios de confiabilidade.
- Definir período de análise.
- Definir origem e versionamento.
- Definir rastreabilidade até o registro original.

### Critérios de aceite

- O modelo não confunde nota com domínio de habilidade.
- Conclusões podem ser rastreadas até evidências.
- O modelo suporta análises individuais e agregadas.

## PL-017 — Conectar diagnóstico e intervenção

### Atividades

- Mapear diagnósticos atuais.
- Mapear intervenções existentes.
- Relacionar dificuldades identificadas a ações pedagógicas.
- Registrar responsável e objetivo.
- Registrar período e acompanhamento.
- Registrar reavaliação.

### Critérios de aceite

- Dificuldades podem gerar intervenções acompanháveis.
- Intervenções possuem histórico.
- Evolução pode ser comparada com evidências posteriores.

---

# 9. Fase 4 — Preparação para redes de ensino

**Prioridade: necessária para contratação pública.** Há redes públicas em negociação. O PL-018 é modelado agora e implementado quando a negociação avançar; o PL-019 é evoluído conforme o uso real.

A camada de rede altera o modelo de tenant, a parte mais sensível do sistema. Por isso, o PL-008 (isolamento por escola) deve ser concluído antes da implementação do PL-018.

## PL-018 — Modelar organização institucional

**Escopo mínimo para a primeira contratação:**

1. Entidade rede e vínculo com escolas.
2. Papel de gestor de rede com acesso somente leitura às escolas vinculadas.
3. Painel consolidado agregando indicadores já existentes por escola (diagnóstico BNCC, resultados por habilidade).

**Decisão pendente:** quem assina o contrato — a secretaria (uma conta, várias escolas) ou cada escola. A resposta define se a rede é a entidade central do modelo ou uma camada de leitura agregada.

### Atividades

- Definir entidade de rede.
- Definir relacionamento entre rede e escola.
- Permitir escolas independentes.
- Definir vínculo de usuários com contextos organizacionais.
- Definir papéis de gestores de rede.
- Definir permissões por unidade.
- Preservar a escola como fronteira de isolamento.

### Critérios de aceite

- Uma escola pode existir sem rede.
- Uma rede pode possuir múltiplas escolas.
- Usuários acessam somente unidades autorizadas.
- A camada de rede não permite acesso irrestrito aos dados escolares.

## PL-019 — Preparar agregações e inteligência de rede

### Atividades

- Definir indicadores consolidados.
- Definir regras de agregação.
- Definir filtros por etapa, disciplina e habilidade.
- Definir comparações temporais.
- Definir limites de interpretação.
- Definir explicabilidade das recomendações.

### Critérios de aceite

- Indicadores possuem origem e período.
- Agregações respeitam permissões.
- Recomendações apresentam evidências e limitações.
- Decisões permanecem sob responsabilidade humana.

---

# 10. Critérios para aumentar investimento

A evolução de infraestrutura deverá ser orientada por gatilhos objetivos.

| Investimento | Gatilho para reavaliação |
|---|---|
| MongoDB pago | Limite de capacidade, disponibilidade ou desempenho atingido |
| CI/CD automático | Aumento da frequência de publicação ou risco operacional |
| Armazenamento pago | Crescimento do volume ou necessidade de retenção |
| Monitoramento pago | Limitação dos recursos gratuitos ou necessidade operacional |
| Infraestrutura adicional | Gargalo comprovado de desempenho ou disponibilidade |
| Novos provedores de IA | Custo, qualidade ou disponibilidade justificarem a mudança |

A contratação de um serviço deverá considerar custo total, risco operacional e benefício esperado.

## 11. Fora do escopo

- Reconstrução integral do DIDAX.
- Migração de MongoDB para PostgreSQL.
- Upgrade preventivo do MongoDB.
- Ativação de CI/CD automático nesta fase.
- Substituição imediata da Anthropic.
- Reescrita integral do frontend em TypeScript.
- Implementação de ERP escolar.
- Desenvolvimento imediato de todos os módulos de inteligência de rede.
- Contratação antecipada de infraestrutura para escala.

## 12. Entregáveis

| ID | Entregável |
|---|---|
| PL-001 | Relatório de armazenamento e persistência |
| PL-002 | Procedimento de backup e restauração |
| PL-003 | Workflows manuais e checklist de publicação |
| PL-004 | Procedimento de publicação e rollback |
| PL-005 | Relatório de execução do backend |
| PL-006 | Estratégia de testes de integração |
| PL-007 | Matriz de permissões |
| PL-008 | Relatório de isolamento por escola |
| PL-009 | Inventário de dados e privacidade |
| PL-010 | Plano de organização da inicialização |
| PL-011 | Contratos de API revisados |
| PL-012 | Mapa arquitetural do frontend |
| PL-013 | Plano de observabilidade |
| PL-014 | Arquitetura de provedores de IA |
| PL-015 | Inventário de evidências pedagógicas |
| PL-016 | Modelo de evidências |
| PL-017 | Fluxo de diagnóstico e intervenção |
| PL-018 | Modelo organizacional de redes |
| PL-019 | Modelo de inteligência de rede |

## 13. Ordem recomendada de execução

A ordem é definida pelo calendário da negociação com redes públicas, e não por datas fixas. Como não há data de assinatura, o período atual deve ser usado para concluir tudo o que não gera custo.

### Agora — preparação sem custo

1. PL-005 — Concluir testes do backend com MongoDB local (suíte sem MongoDB já validada).
2. PL-007 — Autenticação e autorização.
3. PL-008 — Isolamento por escola.
4. PL-009 — Inventário de dados, fluxo de envio à IA e retenção, em formato apresentável ao jurídico de uma secretaria.
5. PL-002 — Preparar e testar exportação independente do MongoDB contra os dados de teste.
6. PL-018 — Modelar a organização institucional (sem implementar).
7. Orçar e documentar os upgrades de infraestrutura (seção 2.2).

### Quando a negociação avançar

8. PL-018 — Implementar o escopo mínimo de rede.
9. PL-006 — Testes de integração dos fluxos da rede e da escola.

### Na assinatura — antes do primeiro cliente real

10. Executar os upgrades de infraestrutura orçados.
11. PL-001 — Validar armazenamento persistente em produção.
12. PL-002 — Ativar backup agendado e repetir o teste de restauração.
13. PL-004 — Documentar publicação e rollback com dados reais.

### Depois — conforme uso real

14. PL-019 — Inteligência de rede.
15. PL-010 a PL-014 — Consolidação arquitetural.
16. PL-015 a PL-017 — Inteligência pedagógica.

O PL-003 permanece em execução manual e não representa bloqueio para a continuidade do plano.

## 14. Governança

Toda alteração deverá:

- Ter problema e justificativa documentados.
- Preservar compatibilidade com dados existentes.
- Possuir testes adequados.
- Respeitar isolamento por escola.
- Considerar privacidade dos estudantes.
- Evitar dependência desnecessária de fornecedores.
- Possuir critérios de aceite objetivos.
- Ter estratégia de rollback quando aplicável.
- Ser validada manualmente antes da publicação.

Nenhuma atividade deste plano autoriza automaticamente alterações de código ou contratação de serviços.

## 15. Próximo documento

Após a aprovação deste plano, o próximo documento será:

**DIDAX-ARQ-001 — Diagnóstico Arquitetural Detalhado**

O diagnóstico deverá identificar módulos, dependências, rotas, entidades, fluxos críticos e pontos de acoplamento do sistema existente.

A intenção é estabelecer uma visão técnica verificável do DIDAX antes de definir qualquer refatoração.

---

**Fim do documento — DIDAX-PL-001**