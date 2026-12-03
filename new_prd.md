# PRD — DIDAX
## Evolução do produto: plataforma de inteligência pedagógica para escolas particulares

**Produto:** DIDAX  
**Tipo:** SaaS B2B EdTech  
**Mercado inicial:** Escolas particulares brasileiras  
**Público prioritário:** Escolas de pequeno e médio porte, com aproximadamente 300 a 1.500 alunos  
**Versão:** 1.0  
**Status:** Proposta para validação e execução  
**Horizonte do roadmap:** 12 meses

---

# 1. Visão do produto

O DIDAX é uma plataforma de inteligência pedagógica que utiliza inteligência artificial para apoiar professores, alunos, coordenadores e gestores escolares em todo o processo de ensino e aprendizagem.

A plataforma deve permitir que a escola planeje suas atividades, acompanhe avaliações, identifique dificuldades de aprendizagem e tome decisões pedagógicas com base em dados.

O objetivo não é apenas automatizar tarefas dos professores, mas fornecer à instituição uma visão estruturada sobre a aprendizagem dos alunos.

## 1.1. Problema

Escolas particulares enfrentam dificuldades para:

- Acompanhar individualmente o desempenho dos alunos.
- Identificar dificuldades de aprendizagem com antecedência.
- Consolidar informações de avaliações e atividades.
- Acompanhar a evolução das turmas e disciplinas.
- Padronizar o planejamento pedagógico.
- Reduzir o trabalho operacional dos professores.
- Transformar resultados de avaliações em ações pedagógicas.

Muitas ferramentas resolvem apenas partes desse problema, como geração de provas ou correção automática.

O DIDAX deve conectar essas atividades em um único fluxo.

## 1.2. Proposta de valor

**Para o professor:** reduzir o trabalho operacional e ajudar a planejar, avaliar e acompanhar a aprendizagem.

**Para o coordenador:** identificar dificuldades, acompanhar turmas e orientar intervenções pedagógicas.

**Para o diretor:** visualizar indicadores da instituição e acompanhar resultados.

**Para o aluno:** acessar atividades, avaliações e acompanhar sua aprendizagem.

## 1.3. Objetivo estratégico

Construir uma plataforma que seja utilizada diariamente pelos professores e que gere valor institucional para coordenadores e diretores.

A evolução do produto deverá seguir três objetivos:

1. Aumentar a produtividade dos professores.
2. Melhorar a capacidade de diagnóstico e intervenção pedagógica.
3. Tornar os dados de aprendizagem úteis para a gestão escolar.

---

# 2. Estado atual do produto

O planejamento considera as seguintes funcionalidades já existentes:

| Funcionalidade | Situação |
|---|---|
| Cadastro e acesso de professores | Existente |
| Acesso dos alunos | Existente |
| Dashboard | Básico |
| Correção automática | Existente |
| Funcionalidades de IA para professores | Existentes no produto atual |

As funcionalidades existentes deverão ser preservadas durante a evolução.

Antes de iniciar cada fase, deverá ser feito um levantamento técnico e funcional para identificar o que já está implementado, o que precisa ser aprimorado e o que realmente será desenvolvido do zero.

Não considerar como existente nenhuma funcionalidade adicional sem validação no produto.

---

# 3. Perfis de usuários e permissões

## 3.1. Administrador da escola

Responsável pela administração institucional.

Principais responsabilidades:

- Gerenciar usuários.
- Gerenciar professores.
- Gerenciar turmas.
- Gerenciar disciplinas.
- Configurar a instituição.
- Consultar indicadores gerais.
- Administrar permissões.

## 3.2. Diretor

Responsável pela visão estratégica da instituição.

Principais responsabilidades:

- Consultar indicadores gerais.
- Acompanhar desempenho institucional.
- Comparar resultados entre períodos.
- Identificar áreas que necessitam de atenção.
- Acompanhar indicadores de aprendizagem.

## 3.3. Coordenador pedagógico

Responsável pelo acompanhamento pedagógico.

Principais responsabilidades:

- Acompanhar professores e turmas.
- Consultar resultados de avaliações.
- Identificar dificuldades de aprendizagem.
- Acompanhar habilidades da BNCC.
- Planejar ações de recuperação.
- Acompanhar resultados das intervenções.

## 3.4. Professor

Responsável pelo planejamento e execução das atividades pedagógicas.

Principais responsabilidades:

- Criar atividades.
- Criar avaliações.
- Utilizar recursos de IA.
- Corrigir avaliações.
- Consultar desempenho dos alunos.
- Identificar dificuldades.
- Aplicar atividades de recuperação.

## 3.5. Aluno

Responsável pela realização das atividades propostas.

Principais responsabilidades:

- Acessar atividades.
- Responder avaliações.
- Consultar resultados disponibilizados.
- Acompanhar sua evolução, conforme as permissões da escola.

---

# 4. Arquitetura funcional do produto

A plataforma será organizada em módulos funcionais.

| Módulo | Responsabilidade |
|---|---|
| Gestão institucional | Escolas, usuários, professores, turmas e disciplinas |
| Planejamento pedagógico | Planejamento de aulas e atividades |
| Avaliações | Criação, aplicação e correção |
| Inteligência pedagógica | Diagnóstico de aprendizagem |
| Recuperação | Intervenções e reavaliações |
| Dashboard | Indicadores e acompanhamento |
| Biblioteca institucional | Materiais e documentos da escola |
| Comunicação | Notificações e informações aos responsáveis |
| Integrações | Comunicação com sistemas externos |

A arquitetura deverá respeitar isolamento de dados entre instituições.

Cada escola deverá visualizar exclusivamente seus próprios dados, respeitando também as permissões de cada perfil.

---

# 5. Roadmap de desenvolvimento

| Fase | Período | Objetivo |
|---|---|---|
| Fase 1 | 0–60 dias | Gestão e visibilidade pedagógica |
| Fase 2 | 60–120 dias | Diagnóstico e recuperação da aprendizagem |
| Fase 3 | 4–6 meses | Personalização institucional |
| Fase 4 | 6–12 meses | Comunicação, integrações e inteligência avançada |

A execução deverá ser orientada por entregas funcionais. Os períodos são estimativas e dependem do levantamento técnico, capacidade da equipe e validação com escolas piloto.

---

# FASE 1 — Gestão e visibilidade pedagógica

**Prazo estimado:** 0 a 60 dias  
**Prioridade:** P0 — Fundamental

## 6. Objetivo

Evoluir o dashboard básico para uma visão de gestão pedagógica.

O coordenador e o diretor precisam conseguir entender o que está acontecendo na escola sem depender de planilhas ou da consolidação manual de informações dos professores.

## 6.1. Gestão de turmas

Permitir o gerenciamento da estrutura acadêmica da instituição.

### Funcionalidades

- Cadastro e edição de turmas.
- Associação de professores às turmas.
- Associação de disciplinas às turmas.
- Associação de alunos às turmas.
- Visualização dos alunos por turma.
- Consulta ao histórico de avaliações.
- Controle de situação da turma.

### Critérios de aceite

- O administrador consegue cadastrar, editar e consultar turmas.
- Uma turma pode possuir diferentes disciplinas e professores.
- Um professor só visualiza as turmas às quais possui acesso.
- O coordenador consegue consultar todas as turmas autorizadas da instituição.
- O sistema impede associações duplicadas indevidas.
- Os dados de uma escola não podem ser acessados por outra.

## 6.2. Dashboard pedagógico

Criar dashboards específicos para professor, coordenador e diretor.

### Dashboard do professor

Indicadores:

- Total de alunos.
- Total de atividades.
- Total de avaliações.
- Avaliações corrigidas.
- Desempenho médio das turmas.
- Alunos que precisam de atenção.

### Dashboard do coordenador

Indicadores:

- Quantidade de turmas.
- Quantidade de professores.
- Quantidade de alunos.
- Desempenho por turma.
- Desempenho por disciplina.
- Resultados das avaliações.
- Distribuição de desempenho.
- Alunos com resultados abaixo dos critérios definidos.

### Dashboard do diretor

Indicadores:

- Visão geral da instituição.
- Evolução dos resultados.
- Desempenho por série.
- Desempenho por disciplina.
- Comparação entre turmas.
- Indicadores gerais de aprendizagem.

### Critérios de aceite

- Os dados devem ser calculados a partir de avaliações e atividades efetivamente registradas.
- Cada indicador deve possuir definição e fórmula documentadas.
- O usuário deve conseguir filtrar os resultados por período, turma e disciplina, conforme sua permissão.
- Os dashboards devem apresentar estados vazios quando não existirem dados suficientes.
- O sistema deve identificar a data de atualização dos indicadores.
- A média institucional não pode ser calculada sem considerar a quantidade de avaliações e alunos válidos.
- O usuário deve conseguir acessar os registros que originaram os indicadores, quando aplicável.

## 6.3. Relatórios pedagógicos

Disponibilizar relatórios que possam ser consultados e exportados.

### Relatórios iniciais

1. Desempenho por turma.
2. Desempenho por disciplina.
3. Desempenho individual do aluno.
4. Resultado de avaliações.
5. Desempenho por professor.
6. Evolução por período.

### Critérios de aceite

- O usuário pode selecionar os filtros disponíveis.
- Os resultados apresentados correspondem aos filtros aplicados.
- O relatório pode ser exportado em PDF.
- Os relatórios respeitam as permissões do usuário.
- Os dados exportados devem corresponder aos dados apresentados na tela.

## 6.4. Associação com a BNCC

Permitir associar questões, atividades e avaliações às habilidades da BNCC.

### Funcionalidades

- Selecionar etapa de ensino.
- Selecionar componente curricular.
- Consultar habilidades.
- Associar habilidades às questões.
- Consultar resultados por habilidade.

### Critérios de aceite

- O sistema disponibiliza uma base estruturada de habilidades da BNCC.
- Cada habilidade possui código, descrição, etapa e componente curricular.
- Uma questão pode estar associada a uma ou mais habilidades.
- Uma avaliação pode apresentar resultados agrupados por habilidade.
- O sistema permite identificar questões sem habilidade associada.
- A associação feita por IA deve ser apresentada como sugestão, permitindo revisão humana.

## 6.5. Resultado esperado da Fase 1

Ao final desta fase, a escola deverá conseguir:

- Organizar sua estrutura acadêmica.
- Acompanhar o desempenho das turmas.
- Consultar resultados por disciplina.
- Identificar alunos que precisam de atenção.
- Acompanhar indicadores pedagógicos.
- Exportar relatórios.

**Entrega principal:** transformar o DIDAX em uma ferramenta útil também para a coordenação e a direção.

---

# FASE 2 — Diagnóstico e recuperação da aprendizagem

**Prazo estimado:** 60 a 120 dias  
**Prioridade:** P0 — Principal diferencial estratégico

## 7. Objetivo

Transformar os resultados das avaliações em informações que ajudem a identificar dificuldades e orientar intervenções pedagógicas.

O DIDAX deverá deixar de apresentar apenas notas e médias para começar a apresentar evidências sobre o que os alunos estão aprendendo ou apresentando dificuldade para aprender.

## 7.1. Diagnóstico por habilidade

Analisar o desempenho dos alunos considerando as habilidades associadas às questões.

### Funcionalidades

- Consolidar resultados por habilidade da BNCC.
- Identificar habilidades com baixo desempenho.
- Identificar alunos com dificuldades recorrentes.
- Identificar turmas com dificuldades semelhantes.
- Apresentar histórico de desempenho por habilidade.
- Apresentar nível de confiança do diagnóstico.

### Regras de negócio

- Uma resposta incorreta isolada não deve ser considerada prova de deficiência de aprendizagem.
- O diagnóstico deve considerar quantidade de questões, avaliações e tentativas disponíveis.
- O sistema deve informar quando não houver evidências suficientes.
- O resultado deve distinguir dificuldade identificada de hipótese de dificuldade.
- Questões sem associação válida com habilidades não devem ser utilizadas no diagnóstico por habilidade.
- Questões com pesos diferentes devem respeitar a ponderação definida na avaliação.

### Critérios de aceite

- O coordenador consegue consultar o desempenho por habilidade.
- O professor consegue consultar o diagnóstico de suas turmas.
- O sistema identifica habilidades abaixo do critério mínimo configurado.
- O sistema apresenta a quantidade de evidências utilizadas.
- O diagnóstico não é gerado quando os dados forem insuficientes.
- O usuário consegue consultar quais avaliações e questões contribuíram para o resultado.
- O diagnóstico pode ser atualizado após novas avaliações.

## 7.2. Identificação de alunos com dificuldades

Criar uma visão de alunos que precisam de acompanhamento.

### Funcionalidades

- Listar alunos com desempenho abaixo do esperado.
- Agrupar alunos por habilidade.
- Identificar dificuldades recorrentes.
- Consultar histórico individual.
- Filtrar por turma, disciplina e período.

### Critérios de aceite

- O sistema identifica os alunos com base em critérios configuráveis.
- O professor visualiza somente os alunos de suas turmas.
- O coordenador consegue consultar os alunos das turmas sob sua responsabilidade.
- O sistema permite acessar as evidências que justificam a sinalização.
- O usuário pode registrar uma observação pedagógica sobre o aluno.

## 7.3. Recuperação personalizada

Gerar atividades direcionadas às dificuldades identificadas.

### Funcionalidades

- Gerar atividades com base em habilidades específicas.
- Selecionar alunos ou grupos de alunos.
- Definir nível de dificuldade.
- Definir quantidade de questões.
- Definir tipo de atividade.
- Gerar atividades com apoio de IA.
- Permitir revisão do professor antes da disponibilização.

### Regras de negócio

- As atividades devem estar relacionadas às habilidades selecionadas.
- O professor deve aprovar o conteúdo antes de disponibilizar a atividade.
- O nível de dificuldade deve ser configurável.
- A atividade deve possuir identificação de habilidade.
- O sistema deve preservar o histórico da intervenção.

### Critérios de aceite

- O professor consegue gerar uma atividade a partir de um diagnóstico.
- O sistema apresenta as habilidades utilizadas como referência.
- O professor consegue editar e aprovar a atividade.
- O aluno recebe acesso somente após a publicação.
- O resultado da atividade é registrado no histórico do aluno.
- O sistema consegue relacionar a atividade ao diagnóstico que originou sua criação.

## 7.4. Reavaliação

Permitir acompanhar se a intervenção pedagógica produziu resultados.

### Funcionalidades

- Criar uma nova avaliação ou atividade de verificação.
- Associar a reavaliação às habilidades trabalhadas.
- Comparar resultados anteriores e posteriores.
- Identificar evolução individual e coletiva.
- Registrar intervenções realizadas.

### Critérios de aceite

- O professor consegue consultar o resultado anterior e posterior.
- O sistema apresenta a evolução por habilidade.
- O sistema não considera automaticamente uma melhoria isolada como domínio definitivo.
- O histórico preserva os resultados originais.
- O coordenador consegue acompanhar as intervenções realizadas.

## 7.5. Resultado esperado da Fase 2

O DIDAX deverá permitir que a escola:

- Identifique dificuldades de aprendizagem.
- Saiba quais habilidades precisam de atenção.
- Agrupe alunos com dificuldades semelhantes.
- Gere atividades de recuperação.
- Acompanhe a evolução após a intervenção.

**Entrega principal:** fechar o ciclo entre avaliação, diagnóstico, recuperação e reavaliação.

---

# FASE 3 — Personalização institucional

**Prazo estimado:** 4 a 6 meses  
**Prioridade:** P1 — Diferenciação competitiva

## 8. Objetivo

Permitir que o DIDAX compreenda o contexto pedagógico de cada escola.

A plataforma não deverá trabalhar apenas com comandos genéricos de IA. Deverá considerar documentos, materiais, currículo, orientações e regras institucionais.

## 8.1. Biblioteca institucional

Criar um repositório de documentos e materiais da escola.

### Tipos de documentos

- Projeto político-pedagógico.
- Planejamento pedagógico.
- Matrizes curriculares.
- Material didático.
- Orientações pedagógicas.
- Calendários.
- Modelos de avaliações.
- Documentos institucionais.

### Funcionalidades

- Upload de documentos.
- Organização por categoria.
- Busca de documentos.
- Controle de acesso.
- Atualização e exclusão.
- Associação de documentos a disciplinas e etapas.

### Critérios de aceite

- O administrador consegue enviar documentos.
- Os documentos são vinculados à instituição.
- Os usuários só acessam documentos autorizados.
- O sistema permite localizar documentos por nome e categoria.
- O sistema identifica documentos processados e documentos com falha.
- O sistema mantém controle de versão quando um documento for substituído.
- Documentos de uma instituição não podem ser utilizados para responder consultas de outra.

## 8.2. IA contextualizada à escola

Permitir que os recursos de IA utilizem documentos institucionais como contexto.

### Funcionalidades

- Gerar atividades considerando o currículo da escola.
- Criar avaliações respeitando orientações pedagógicas.
- Adaptar materiais ao planejamento institucional.
- Consultar informações dos documentos.
- Apresentar referências aos documentos utilizados.

### Regras de negócio

- A IA deve utilizar apenas documentos aos quais o usuário possui acesso.
- A resposta deve distinguir informações encontradas nos documentos de conteúdo gerado.
- Quando não encontrar informações suficientes, deve informar a limitação.
- A IA não deve inventar regras institucionais.
- O professor mantém a responsabilidade pela aprovação do conteúdo pedagógico.

### Critérios de aceite

- O professor consegue solicitar uma atividade considerando documentos da escola.
- A resposta apresenta as referências documentais utilizadas.
- O usuário consegue consultar a origem das informações.
- A ausência de informações relevantes é comunicada.
- O sistema respeita as permissões e o isolamento entre instituições.

## 8.3. Modelos e biblioteca compartilhada

Permitir que a escola construa um acervo próprio de materiais.

### Funcionalidades

- Salvar atividades como modelos.
- Compartilhar materiais entre professores.
- Organizar materiais por disciplina e etapa.
- Criar categorias institucionais.
- Duplicar e adaptar materiais.
- Definir materiais públicos para a instituição e materiais privados.

### Critérios de aceite

- O professor consegue salvar uma atividade como modelo.
- O administrador consegue disponibilizar materiais para a instituição.
- O usuário consegue pesquisar e reutilizar materiais autorizados.
- A edição de uma cópia não altera o material original.
- O sistema registra autoria e data de criação.

## 8.4. Regras pedagógicas e permissões

Permitir configurar como a IA deve operar em cada instituição.

### Configurações

- Etapas de ensino atendidas.
- Disciplinas disponíveis.
- Orientações pedagógicas.
- Modelos de avaliação.
- Critérios de dificuldade.
- Padrões de linguagem.
- Regras de utilização dos recursos de IA.

### Critérios de aceite

- O administrador consegue configurar as regras autorizadas.
- As regras são aplicadas aos recursos de IA correspondentes.
- O usuário não consegue alterar configurações institucionais sem permissão.
- Alterações ficam registradas em histórico.
- Configurações de uma escola não afetam outras instituições.

## 8.5. Resultado esperado da Fase 3

O DIDAX deverá ser capaz de trabalhar com a realidade pedagógica de cada escola.

**Entrega principal:** transformar a IA genérica em uma IA contextualizada ao projeto pedagógico institucional.

---

# FASE 4 — Comunicação, integrações e inteligência avançada

**Prazo estimado:** 6 a 12 meses  
**Prioridade:** P2 — Expansão do produto

## 9. Objetivo

Expandir a capacidade do DIDAX de acompanhar a aprendizagem e conectar escola, responsáveis e sistemas externos.

## 9.1. Portal dos responsáveis

Disponibilizar informações pedagógicas relevantes aos responsáveis pelos alunos.

### Funcionalidades

- Consulta de desempenho.
- Consulta de atividades.
- Visualização de resultados publicados.
- Acompanhamento da evolução.
- Notificações sobre atividades e avaliações.
- Comunicação institucional autorizada.

### Critérios de aceite

- Cada responsável acessa somente os alunos vinculados à sua conta.
- A escola controla quais informações serão disponibilizadas.
- O sistema permite revogar ou atualizar vínculos.
- As informações apresentadas respeitam as permissões institucionais.
- O acesso deve possuir mecanismos seguros de autenticação.

## 9.2. Notificações e alertas

Criar notificações para situações importantes.

### Exemplos

- Aluno com dificuldade recorrente.
- Atividade pendente.
- Avaliação corrigida.
- Intervenção pedagógica concluída.
- Evolução após recuperação.
- Turma com desempenho abaixo do esperado.

### Critérios de aceite

- Os alertas devem respeitar regras configuradas.
- O usuário consegue consultar alertas recebidos.
- Alertas não devem ser enviados repetidamente sem necessidade.
- O sistema registra data e motivo da notificação.
- O usuário pode configurar preferências de notificação, conforme seu perfil.

## 9.3. Comparativos temporais

Permitir analisar a evolução da aprendizagem ao longo do tempo.

### Funcionalidades

- Comparação entre bimestres.
- Comparação entre semestres.
- Evolução por turma.
- Evolução por disciplina.
- Evolução por habilidade.
- Evolução individual dos alunos.

### Critérios de aceite

- Os períodos comparados devem estar claramente identificados.
- O sistema considera somente dados válidos e comparáveis.
- O sistema sinaliza quando os períodos possuem quantidades diferentes de avaliações.
- Os resultados históricos não podem ser sobrescritos por novas avaliações.

## 9.4. Integrações externas

Preparar o DIDAX para integração com sistemas utilizados pelas escolas.

### Integrações candidatas

- Sistemas de gestão escolar.
- Sistemas acadêmicos.
- Plataformas de aprendizagem.
- Ferramentas de comunicação.
- Serviços de autenticação.
- Sistemas de armazenamento.

### Requisitos

- Disponibilizar API documentada.
- Implementar autenticação segura.
- Definir contratos de integração.
- Implementar controle de erros.
- Registrar eventos de integração.
- Prevenir duplicidade de registros.
- Implementar mecanismos de sincronização.

As integrações específicas deverão ser priorizadas após levantamento da demanda das escolas clientes.

## 9.5. Inteligência para gestão escolar

Evoluir os indicadores para fornecer informações acionáveis à gestão.

### Funcionalidades

- Identificação de tendências de desempenho.
- Identificação de habilidades críticas.
- Comparação de resultados históricos.
- Alertas de risco pedagógico.
- Sugestões de acompanhamento.
- Relatórios executivos.

### Critérios de aceite

- Cada recomendação deve possuir evidências associadas.
- O sistema deve apresentar os dados que justificam a recomendação.
- A IA não deve apresentar hipóteses como fatos.
- O gestor consegue consultar os registros que originaram os indicadores.
- As recomendações não substituem a decisão do profissional da escola.

## 9.6. Resultado esperado da Fase 4

O DIDAX deverá oferecer uma visão mais completa da jornada de aprendizagem e ampliar sua integração com a operação escolar.

**Entrega principal:** transformar dados pedagógicos em acompanhamento contínuo e comunicação institucional.

---

# 10. Requisitos não funcionais

Os requisitos abaixo são transversais a todas as fases.

## 10.1. Segurança

- Isolamento de dados entre instituições.
- Controle de acesso baseado em papéis e permissões.
- Autenticação segura.
- Proteção de informações pessoais.
- Registro de operações relevantes.
- Proteção de dados em trânsito e em repouso.
- Controle de acesso a documentos e relatórios.

## 10.2. LGPD

O produto deverá atender à Lei Geral de Proteção de Dados.

Requisitos:

- Definir papéis de controlador e operador conforme cada tratamento.
- Documentar finalidades e bases legais.
- Minimizar coleta e exposição de dados.
- Implementar políticas de retenção e descarte.
- Permitir atendimento aos direitos dos titulares.
- Controlar acesso a dados de crianças e adolescentes.
- Avaliar riscos de tratamento de dados pessoais.
- Formalizar regras de utilização de dados por fornecedores de IA.

## 10.3. Performance

Metas iniciais propostas:

- Páginas e consultas comuns: resposta em até 2 segundos no percentil 95, em condições normais de carga.
- Dashboards: carregamento em até 3 segundos no percentil 95, para o volume de dados definido nos testes.
- Processamentos de IA: execução assíncrona quando necessário.
- Operações demoradas devem apresentar status de processamento.
- O sistema deve evitar consultas repetitivas e desnecessárias ao banco.

## 10.4. Disponibilidade e confiabilidade

- Monitoramento de erros.
- Registro estruturado de logs.
- Monitoramento de serviços.
- Tratamento de falhas externas.
- Estratégia de backup e recuperação.
- Rastreabilidade das operações.
- Monitoramento de consumo e custos de IA.

## 10.5. Auditoria

Registrar, quando aplicável:

- Usuário responsável.
- Instituição.
- Operação realizada.
- Data e horário.
- Dados alterados.
- Origem da alteração.

---

# 11. Requisitos de inteligência artificial

A IA deverá ser utilizada como apoio à atividade pedagógica, e não como substituta da decisão do professor ou coordenador.

## Regras gerais

- Toda geração de conteúdo deve permitir revisão humana.
- Resultados de diagnóstico devem apresentar evidências.
- A IA deve respeitar o contexto da instituição.
- Respostas devem evitar afirmações sem fundamentação.
- O sistema deve registrar informações necessárias para auditoria.
- O sistema deve controlar consumo de créditos.
- O produto deve monitorar custo por funcionalidade.
- Dados de instituições diferentes não podem ser misturados.

## Indicadores de qualidade da IA

- Taxa de aprovação de conteúdos gerados.
- Taxa de edição antes da publicação.
- Taxa de erro identificada pelos professores.
- Custo médio por operação.
- Tempo médio de geração.
- Taxa de falha.
- Taxa de atividades efetivamente utilizadas.

---

# 12. Métricas de sucesso do produto

O sucesso não deverá ser medido apenas pelo número de funcionalidades entregues.

## Métricas de adoção

- Professores ativos por mês.
- Alunos ativos por mês.
- Escolas ativas por mês.
- Atividades geradas.
- Avaliações aplicadas.
- Taxa de utilização dos dashboards.

## Métricas de valor pedagógico

- Alunos com diagnóstico registrado.
- Habilidades acompanhadas.
- Intervenções pedagógicas realizadas.
- Reavaliações realizadas.
- Evolução após intervenção.
- Professores que utilizam os diagnósticos.

## Métricas de negócio

- Escolas pagantes.
- Receita recorrente mensal.
- Receita média por escola.
- Cancelamento de escolas.
- Custo de IA por escola.
- Margem de contribuição por escola.
- Custo de aquisição de clientes.

## Metas iniciais sugeridas

As metas abaixo são hipóteses para validação, não resultados já comprovados:

| Indicador | Meta inicial |
|---|---:|
| Escolas pagantes | 20 em 6 meses |
| Professores ativos | 70% dos licenciados |
| Escolas com dashboard utilizado | 80% |
| Avaliações com habilidades associadas | 70% |
| Intervenções acompanhadas por reavaliação | 50% |
| Disponibilidade mensal | 99,5% |

---

# 13. Fora do escopo inicial

Para preservar foco e velocidade de execução, não priorizar:

- Construção de um ERP escolar completo.
- Gestão financeira e cobrança de mensalidades.
- Controle de folha de pagamento.
- Gestão completa de matrículas.
- Aplicativo nativo para todas as plataformas.
- Rede social interna de alunos.
- Marketplace público de materiais.
- Automação de decisões pedagógicas sem aprovação humana.
- Substituição integral dos sistemas acadêmicos existentes.

Essas funcionalidades só deverão ser consideradas após validação de demanda e impacto estratégico.

---

# 14. Dependências e sequência de implementação

A execução deverá respeitar a seguinte sequência:

1. Levantar a arquitetura atual e mapear funcionalidades existentes.
2. Revisar modelo de dados de instituição, usuários, turmas, disciplinas e avaliações.
3. Garantir isolamento de dados e permissões.
4. Consolidar os dados necessários para dashboards.
5. Estruturar a base de habilidades da BNCC.
6. Implementar diagnóstico.
7. Implementar recuperação e reavaliação.
8. Construir biblioteca institucional.
9. Implementar IA contextualizada.
10. Evoluir comunicação e integrações.

Não iniciar diagnóstico por habilidade sem garantir a qualidade dos dados de avaliação e das associações com a BNCC.

---

# 15. Estratégia de validação

Cada fase deverá passar por validação com escolas reais.

## Fase 1

Validar com coordenadores e diretores:

- Os indicadores são úteis?
- Os relatórios respondem às necessidades da gestão?
- A escola consegue acompanhar resultados sem planilhas paralelas?

## Fase 2

Validar com professores e coordenadores:

- Os diagnósticos fazem sentido pedagogicamente?
- As evidências são suficientes?
- As atividades de recuperação são relevantes?
- A reavaliação ajuda a acompanhar a evolução?

## Fase 3

Validar com professores e gestores:

- Os documentos institucionais melhoram os resultados da IA?
- A biblioteca é utilizada?
- As regras institucionais são respeitadas?
- A personalização gera valor perceptível?

## Fase 4

Validar com gestores e responsáveis:

- Os alertas são úteis?
- Os responsáveis conseguem compreender as informações?
- As integrações reduzem trabalho operacional?
- Os indicadores ajudam na tomada de decisão?

---

# 16. Critérios de conclusão de cada fase

Uma fase não será considerada concluída apenas porque o desenvolvimento foi finalizado.

Será necessário:

- Requisitos funcionais implementados.
- Critérios de aceite aprovados.
- Testes funcionais executados.
- Testes de permissões e isolamento executados.
- Testes de regressão aprovados.
- Monitoramento implementado.
- Documentação atualizada.
- Validação com usuários reais.
- Indicadores de adoção e qualidade disponíveis.

---

# 17. Direcionamento estratégico final

A evolução do DIDAX deve acontecer em quatro movimentos:

**Movimento 1 — Organização e visibilidade**

A escola consegue organizar seus dados e acompanhar o desempenho.

**Movimento 2 — Inteligência pedagógica**

A escola consegue identificar dificuldades e atuar sobre elas.

**Movimento 3 — Personalização institucional**

A plataforma passa a compreender o contexto pedagógico de cada escola.

**Movimento 4 — Gestão contínua da aprendizagem**

A escola acompanha a evolução, envolve os responsáveis e utiliza dados para tomar decisões.

O principal diferencial competitivo a construir é a capacidade de conectar avaliação, diagnóstico e intervenção pedagógica.

O DIDAX não deve competir apenas pela quantidade de recursos de IA disponíveis. Deve competir pela capacidade de ajudar a escola a entender e melhorar a aprendizagem dos alunos.

**Visão de longo prazo: DIDAX — Inteligência pedagógica para transformar dados de aprendizagem em decisões e resultados.**