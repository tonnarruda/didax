# PRD-002 — Plano de Aula

- **Produto:** Didax
- **Módulo:** Portal do Professor
- **Funcionalidade:** Plano de Aula
- **Versão:** 1.0
- **Status:** Draft

---

# 1. Objetivo

Permitir que professores criem, editem, organizem e reutilizem planos de aula utilizando Inteligência Artificial, reduzindo significativamente o tempo de planejamento e garantindo alinhamento com a BNCC.

O módulo deve permitir desde uma criação totalmente manual até uma geração assistida por IA.

---

# 2. Problema

Criar um plano de aula de qualidade normalmente exige:

- Pesquisa de conteúdo;
- Consulta à BNCC;
- Definição de objetivos;
- Organização das etapas da aula;
- Escolha de metodologias;
- Preparação de atividades;
- Definição dos critérios de avaliação.

Esse processo pode consumir várias horas por semana.

O Didax deve reduzir esse tempo para poucos minutos.

---

# 3. Objetivos do Produto

## Objetivos do usuário

- Criar planos rapidamente.
- Reutilizar planos existentes.
- Compartilhar materiais.
- Organizar planejamento anual.
- Gerar planos alinhados à BNCC.

## Objetivos do negócio

- Tornar-se a funcionalidade mais utilizada da plataforma.
- Aumentar uso da IA.
- Melhorar retenção.
- Incentivar compartilhamento de conteúdo.
- Alimentar o marketplace futuramente.

---

# 4. Personas

## Primária

- Professor Educação Infantil
- Professor Ensino Fundamental
- Professor Ensino Médio
- Professor Particular

## Secundária

- Coordenador Pedagógico

---

# 5. Fluxo Principal

```
Dashboard

↓

Criar Plano de Aula

↓

Wizard

↓

IA gera primeira versão

↓

Professor revisa

↓

Editor

↓

Salvar

↓

Publicar / Compartilhar / Exportar
```

---

# 6. Fluxos

## Fluxo 1 — Criar com IA

Professor

↓

Informa contexto

↓

IA gera plano

↓

Professor revisa

↓

Editor

↓

Salvar

---

## Fluxo 2 — Criar Manualmente

Professor

↓

Novo Plano

↓

Editor vazio

↓

Salvar

---

## Fluxo 3 — Duplicar

Plano existente

↓

Duplicar

↓

Editar

↓

Salvar

---

## Fluxo 4 — Compartilhar

Plano

↓

Compartilhar

↓

Turma

↓

Professor

↓

Marketplace (futuro)

---

# 7. Wizard de Criação

Formulário único (não etapas numeradas). Campos:

## Obrigatórios

- **Disciplina** — ex.: Matemática, Português, História, Biologia
- **Ano escolar** — ex.: 1º ano … 9º ano, 1º–3º ano EM
- **Assunto** — tema livre da aula

## Opcionais

- **BNCC** — busca de habilidades por código/palavra-chave; permite habilidades personalizadas
- **Objetos de conhecimento** — conteúdos/tópicos a abordar na aula
- **Objetivos de aprendizagem** — resultados esperados da aula
- **Duração da aula** — 30 / 50 / 100 / 120 / 150 minutos ou personalizado (default 50)
- **Metodologia da aula** — aula expositiva, sala invertida, ABP, gamificação, ensino híbrido (vazio ⇒ a IA escolhe)
- **Idioma do material** — pt-BR (default), en, es
- **Anexar arquivo** — metadados do arquivo (nome); upload real fora desta iteração
- **Buscar na web** — flag no prompt; tool de busca real fora desta iteração

## Gerar

Botão **Gerar com IA** cria o plano em rascunho.

---

# 8. Estrutura do Plano

Cada plano possui:

## Informações Gerais

- Título
- Disciplina
- Série
- Professor
- Turma
- Tempo previsto

---

## Objetivos

Lista de objetivos de aprendizagem.

---

## Competências BNCC

Lista automática.

Cada competência deve possuir:

- Código
- Descrição

---

## Habilidades BNCC

Lista automática.

---

## Conteúdo Programático

Descrição.

---

## Metodologia

Texto.

---

## Desenvolvimento da Aula

Separado em etapas.

Exemplo

### Introdução

### Desenvolvimento

### Prática

### Discussão

### Encerramento

---

## Recursos

Lista.

---

## Avaliação

Critérios.

---

## Atividades

Lista.

---

## Tarefa de Casa

Opcional.

---

## Observações

Campo livre.

---

# 9. Editor

O editor deve permitir:

- Texto rico
- Listas
- Imagens
- Vídeos
- Tabelas
- Código matemático
- Upload de arquivos

---

# 10. Funcionalidades IA

O professor poderá solicitar:

## Reescrever

---

## Simplificar

---

## Tornar mais difícil

---

## Adaptar para TDAH

---

## Adaptar para TEA

---

## Adaptar para baixa alfabetização

---

## Reduzir tempo

---

## Aumentar tempo

---

## Inserir dinâmica

---

## Inserir atividade prática

---

## Inserir atividade em grupo

---

## Gerar exercícios

---

## Gerar rubrica

---

## Gerar apresentação

---

## Gerar avaliação

---

## Gerar lista de materiais

---

## Gerar dever de casa

---

# 11. Versionamento

Cada alteração gera:

Versão 1

Versão 2

Versão 3

...

Permitir:

- Restaurar versão
- Comparar versões

---

# 12. Organização

Filtros

- Disciplina
- Série
- Turma
- Ano
- Favoritos
- Compartilhados

---

# 13. Busca

Pesquisar por

- título
- conteúdo
- BNCC
- habilidade
- competência
- tema

---

# 14. Exportação

Suportar

- PDF
- Word
- Google Docs
- Impressão

---

# 15. Compartilhamento

Compartilhar com

- Outro professor
- Turma
- Escola

Futuro

Marketplace

---

# 16. Dados Necessários

- Professor
- Escola
- Turmas
- BNCC
- Calendário
- Histórico
- Biblioteca
- IA
- Modelos

---

# 17. Estados

## Primeiro plano

Onboarding.

---

## Gerando

Loading.

---

## Erro IA

Permitir tentar novamente.

---

## Sem conexão

Exibir mensagem.

---

# 18. Regras de Negócio

- Apenas professores podem criar planos.
- Coordenadores podem visualizar planos da escola.
- IA sempre considera BNCC.
- Histórico de versões nunca é apagado.
- Planos podem ser duplicados.
- Planos podem ser arquivados.
- Exclusão envia para lixeira por 30 dias.

---

# 19. Permissões

## Professor

Criar

Editar

Excluir

Compartilhar

Duplicar

Exportar

---

## Coordenador

Visualizar

Duplicar

Compartilhar

Exportar

---

## Administrador

Acesso total

---

# 20. Eventos Analíticos

- lesson.created
- lesson.generated_ai
- lesson.saved
- lesson.updated
- lesson.deleted
- lesson.exported
- lesson.shared
- lesson.duplicated
- lesson.restored
- lesson.version_restored

---

# 21. KPIs

- Planos criados por semana.
- Tempo médio para criação.
- Tempo economizado pela IA.
- Taxa de uso da IA.
- Exportações.
- Compartilhamentos.
- Reutilização de planos.
- Satisfação do professor.

---

# 22. Critérios de Aceite

- O professor pode criar um plano manualmente.
- O professor pode criar um plano utilizando IA.
- A IA deve preencher automaticamente competências e habilidades da BNCC.
- O plano pode ser salvo como rascunho.
- O plano pode ser publicado.
- O plano pode ser exportado.
- O plano pode ser duplicado.
- O histórico de versões deve funcionar corretamente.
- O editor deve suportar edição em tempo real.
- O plano deve ser recuperável da lixeira por 30 dias.

---

# 23. Casos de Teste

## Funcionais

- Criar plano manual.
- Criar plano com IA.
- Editar plano existente.
- Salvar rascunho.
- Publicar plano.
- Duplicar plano.
- Restaurar versão.
- Exportar PDF.
- Exportar Word.
- Compartilhar plano.
- Arquivar plano.
- Restaurar da lixeira.

## Negativos

- Falha na IA.
- Timeout durante geração.
- Perda de conexão.
- Exportação inválida.
- Usuário sem permissão.
- Exclusão de plano inexistente.
- Falha ao recuperar versão.
- Erro ao compartilhar.

---

# 24. Melhorias Futuras

- Coautoria em tempo real.
- Comentários por trecho.
- Aprovação do coordenador.
- Sugestões automáticas baseadas no desempenho da turma.
- Planejamento anual automático.
- Planejamento semanal automático.
- Integração com calendário escolar.
- Geração automática de slides.
- Geração automática de atividades.
- Geração automática de avaliações.
- Integração com o Banco de Questões.
- Integração com o Assistente do Aluno.
- Publicação no Marketplace Didax.
- Geração de plano multimodal (texto, vídeo, podcast e mapa mental).
- Recomendações baseadas em dados do SAEB e da BNCC.