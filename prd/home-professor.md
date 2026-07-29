# PRD-001 — Home do Professor

- **Produto:** Didax
- **Módulo:** Portal do Professor
- **Tela:** Dashboard / Home
- **Versão:** 1.0
- **Status:** Draft

---

# 1. Objetivo

A Home do Professor é o ponto central da plataforma Didax.

Seu objetivo é oferecer uma visão rápida do dia do professor, permitindo que ele:

- Continue exatamente de onde parou.
- Descubra rapidamente o que precisa fazer.
- Crie novos materiais em poucos cliques.
- Receba recomendações inteligentes da IA (Tuco).
- Visualize informações relevantes sobre suas turmas.
- Economize tempo desde o primeiro acesso.

A tela deve funcionar como um **Centro de Comando Inteligente**.

---

# 2. Problema

Atualmente professores perdem muito tempo navegando entre menus para:

- Criar planos de aula;
- Gerar avaliações;
- Encontrar materiais antigos;
- Consultar calendário;
- Acompanhar desempenho das turmas.

O objetivo da Home é reduzir drasticamente essa navegação, trazendo todas as informações importantes para uma única tela.

---

# 3. Objetivos do Produto

## Objetivos do usuário

- Saber rapidamente o que fazer hoje.
- Continuar trabalhos iniciados.
- Encontrar materiais facilmente.
- Criar conteúdos rapidamente.
- Receber ajuda da IA.

## Objetivos do negócio

- Aumentar retenção.
- Aumentar uso diário.
- Reduzir tempo até a primeira ação.
- Incentivar utilização da IA.
- Aumentar geração de conteúdo.

---

# 4. Personas

## Principal

- Professor da Educação Infantil
- Professor do Ensino Fundamental
- Professor do Ensino Médio
- Professor Particular

## Secundária

- Coordenador (quando acessa como Professor)

---

# 5. Layout Geral

```
┌──────────────────────────────────────────────────────────────┐
│ Header                                                       │
├──────────────┬───────────────────────────────────────────────┤
│              │ Saudação                                      │
│              ├───────────────────────────────────────────────┤
│              │ Continue de onde parou                        │
│ Menu         ├───────────────────────────────────────────────┤
│ Lateral      │ Ações rápidas                                 │
│              ├───────────────────────────────────────────────┤
│              │ Conteúdo recente                              │
│              ├───────────────────────────────────────────────┤
│              │ Próximos eventos                              │
│              ├───────────────────────────────────────────────┤
│              │ Analytics                                     │
│              ├───────────────────────────────────────────────┤
│              │ Dica do Tuco                                  │
└──────────────┴───────────────────────────────────────────────┘
```

---

# 6. Componentes

## 6.1 Header

### Componentes

- Logo Didax
- Campo de busca
- Notificações
- Perfil
- Configurações

### Critérios

- Sempre fixo.
- Busca disponível em qualquer tela.

---

## 6.2 Menu Lateral

Itens:

- Início
- IA Didax
- Planos de Aula
- Avaliações
- Banco de Questões
- Materiais
- Turmas
- Correções
- Relatórios
- Biblioteca
- Calendário

### Critérios

- Item atual destacado.
- Menu recolhível.
- Ícones sempre visíveis.

---

## 6.3 Saudação

Exemplo

> Olá, Professor João 👋

Subtexto

> Pronto para transformar sua aula de hoje?

### Regras

Saudação varia conforme horário.

Exemplo

- Bom dia
- Boa tarde
- Boa noite

---

## 6.4 Continue de onde parou ⭐

### Objetivo

Permitir continuar qualquer trabalho iniciado.

### Exemplo

- Plano de Aula — Revolução Francesa
- Slides — Sistema Solar
- Avaliação — Frações
- Sequência Didática — Ecossistemas

Cada card apresenta

- título
- disciplina
- progresso
- última edição
- botão Continuar

### Critério

Ordenação:

Última edição primeiro.

---

## 6.5 Ações rápidas

Cards

- Criar Plano de Aula
- Gerar Avaliação
- Criar Slides
- Explorar Conteúdos

### Objetivo

Permitir iniciar qualquer fluxo em apenas um clique.

---

## 6.6 Conteúdo Recente

Lista contendo

- Planos
- Avaliações
- Slides
- Materiais

Cada item possui

- Ícone
- Disciplina
- Série
- Data
- Botão Abrir

---

## 6.7 Próximos Eventos

Exibir

- Aulas
- Avaliações
- Entregas
- Reuniões

Botão

Ver calendário

### Regra

Mostrar apenas próximos sete dias.

---

## 6.8 Analytics

Cards

- Desempenho médio
- Alunos em risco
- Conteúdos mais difíceis
- Evolução da turma

Cada card abre relatório detalhado.

---

## 6.9 Dica do Tuco

### Objetivo

Ser um assistente proativo.

Exemplos

"Você tem uma prova amanhã."

"Posso criar um plano de revisão."

"Sua turma apresentou dificuldade em frações."

"Quer gerar atividades de recuperação?"

Botão

Criar agora

### Regra

Nunca aparecer sem uma recomendação útil.

---

# 7. Fluxos

## Criar Plano

Professor

↓

Home

↓

Criar Plano

↓

Wizard

↓

IA

↓

Editor

---

## Criar Avaliação

Professor

↓

Home

↓

Gerar Avaliação

↓

Wizard

↓

IA

↓

Editor

---

## Continuar trabalho

Professor

↓

Continue de onde parou

↓

Seleciona documento

↓

Editor

---

# 8. Dados necessários

- Professor
- Turmas
- Disciplinas
- Calendário
- Eventos
- Analytics
- Materiais recentes
- Histórico
- Sugestões IA
- Notificações

---

# 9. Estados

## Primeiro acesso

Mostrar onboarding.

Tuco apresenta a plataforma.

Botão

Criar primeira aula.

---

## Sem conteúdo

Mensagem

"Ainda não existem materiais."

Botão

Criar primeiro plano.

---

## Offline

Mensagem

"Sem conexão."

Botão

Tentar novamente.

---

## Erro IA

Mensagem

"A IA está temporariamente indisponível."

Botão

Tentar novamente.

---

# 10. Regras de Negócio

- Ações rápidas são personalizadas conforme histórico do professor.
- Analytics utiliza apenas turmas ativas.
- Sugestões do Tuco são atualizadas diariamente.
- Eventos exibem apenas próximos sete dias.
- Continue de onde parou mostra até cinco itens.

---

# 11. Permissões

## Professor

Visualiza apenas seus dados.

## Coordenador

Visualiza dashboard agregado.

## Administrador

Pode visualizar qualquer dashboard.

---

# 12. Eventos Analíticos

- dashboard.opened
- dashboard.quick_action_clicked
- dashboard.recent_opened
- dashboard.resume_clicked
- dashboard.analytics_clicked
- dashboard.notification_clicked
- dashboard.tip_clicked

---

# 13. KPIs

- Tempo até primeira ação
- Sessões por semana
- Planos criados
- Avaliações criadas
- Uso das ações rápidas
- Cliques nas dicas do Tuco
- Retenção D1
- Retenção D7
- Retenção D30

---

# 14. Critérios de Aceite

- Dashboard deve carregar em menos de 2 segundos (sem considerar IA).
- Todos os componentes devem ser responsivos.
- Todas as ações rápidas devem funcionar com um clique.
- Continue de onde parou deve exibir corretamente os últimos documentos.
- Analytics deve refletir dados atualizados.
- Tuco deve exibir apenas recomendações relevantes.
- Funcionar corretamente em Desktop e Tablet.

---

# 15. Casos de Teste

## Funcionais

- Primeiro acesso.
- Professor sem turmas.
- Professor com uma turma.
- Professor com múltiplas turmas.
- Professor sem eventos.
- Professor sem materiais.
- Professor com histórico.
- Sugestão correta do Tuco.
- Analytics correto.
- Navegação pelas ações rápidas.

## Negativos

- Falha na API de Analytics.
- Falha na API de Calendário.
- Timeout da IA.
- Falha ao carregar materiais.
- Usuário sem permissão.

---

# 16. Melhorias Futuras

- Dashboard totalmente personalizável.
- Widgets configuráveis.
- Atalhos favoritos.
- Drag and Drop de componentes.
- Dashboard baseado em IA.
- Resumo diário automático.
- Insights semanais do Tuco.
- Gamificação para professores.
- Recomendações baseadas em SAEB e BNCC.
- Agenda inteligente com planejamento automático.