# Plano de reconstrução do Didax

**Status:** aprovado, com correção do admin  
**Data:** 18/12/2026  
**Pedido:** refazer o sistema do zero, com as mesmas funcionalidades, frontend e usabilidade melhores, e acesso separado por escola e pela equipe Didax.

A referência de comportamento é o código e as rotas do sistema atual. O PRD v1 está atrás do produto e não define o inventário.

## Premissas

- `http://nomedaescola.127.0.0.1:5173` não resolve. Subdomínio de IP não existe no DNS. No local, o endereço é `http://nomedaescola.localhost:5173` e `http://admin.localhost:5173`. Em produção, `https://nomedaescola.<domínio>`.
- Hoje o isolamento já existe pelo login (`tenant_id`). O endereço da escola passa a mandar nesse isolamento: quem entra em `escola-a.localhost` só vê a escola A.
- `admin.localhost:5173` é a visão de suporte da equipe Didax. Depois de escolher a escola, a equipe vê juntas as telas de professor, coordenador e diretor daquela escola, para analisar um problema relatado.
- O backoffice é outro produto. Permanece como está, no endereço e no código atuais (`backoffice/`, porta 5174 no local). Esta reconstrução não o substitui.
- Professor não vê crédito.
- Coordenação e direção veem consumo.
- Direção continua só leitura na gestão de crédito até haver decisão nova.

## Três acessos

| Acesso | Endereço local | Quem entra | O que vê |
|---|---|---|---|
| Escola | `http://{slug}.localhost:5173` | Usuários daquela escola | Só a própria escola, no papel de cada um |
| Admin de suporte | `http://admin.localhost:5173` | Equipe Didax | Todas as escolas, uma por vez; na escola escolhida, a visão de professor, coordenador e diretor juntas |
| Backoffice | `http://backoffice.127.0.0.1:5174` | Equipe Didax | Operação atual: escolas, contratos, financeiro, IA, suporte técnico. Sem mudança neste plano |

## Como o plano está organizado

Cada fase só começa quando a anterior passa no critério de pronto. Backend em Go, teste antes da implementação. Frontend novo, com navegação mais curta, celular em 375px e uma ação principal por tela.

O sistema atual da escola permanece no repositório como referência até a fase correspondente do sistema novo cobrir o mesmo comportamento. A troca é por fase. O backoffice não entra nessa troca.

**Pronto de uma funcionalidade:** regra coberta por teste; tela conferida em 375, 768 e 1440; perfil sem permissão recebe recusa; dado de outra escola não aparece.

**Pendente:** no admin de suporte, ainda não está dito se a equipe só consulta ou também altera dado da escola. Até essa decisão, o plano trata o admin como visão de análise.

---

## Fase 0 — Fundação

| # | Funcionalidade | O que entra |
|---|---|---|
| 0.1 | Repositório novo | `backend/` em Go hexagonal, `app/` da escola e do admin de suporte, Mongo local. `backoffice/` permanece |
| 0.2 | Host da escola | `{slug}.localhost:5173` resolve a escola pelo slug. Host desconhecido não abre login |
| 0.3 | Host do admin de suporte | `admin.localhost:5173` é só da equipe Didax. Token de escola é recusado aqui |
| 0.4 | Isolamento | Toda leitura e escrita da escola leva o tenant do host. No admin, o tenant é o da escola escolhida. Consulta sem tenant falha |
| 0.5 | Sessão | Login, refresh, logout, `/me`. Cookie ou token preso ao host |
| 0.6 | Papéis | Professor, coordenador, diretor, administrador da escola, aluno, responsável, equipe Didax no admin de suporte |
| 0.7 | Módulos | Essencial sempre ligado. Gestão e Letramento ligam por escola |
| 0.8 | Design system | Tokens, tipografia, botão, campo, lista, vazio, erro, carregando. Base de todas as telas |
| 0.9 | Casca da escola | Menu por papel, busca, notificações, sair. Sem chip de crédito para professor |
| 0.10 | Casca do admin de suporte | Seletor de escola sempre visível. Depois de escolher, a equipe vê uma escola por vez, com as áreas de professor, coordenador e diretor juntas |

---

## Fase 1 — Acesso

| # | Funcionalidade | Quem usa |
|---|---|---|
| 1.1 | Login da escola no host da escola | Todos os papéis da escola |
| 1.2 | Recusar login de usuário de outra escola | Sistema |
| 1.3 | Convite: inspecionar e aceitar | Convidado |
| 1.4 | Escola suspensa: login e sessão caem com o motivo | Sistema |
| 1.5 | Login da equipe Didax no host do admin de suporte | Equipe Didax |
| 1.6 | Login do backoffice permanece no backoffice atual | Equipe Didax |

---

## Fase 2 — Estrutura da escola

| # | Funcionalidade | Quem usa |
|---|---|---|
| 2.1 | Escola com slug do endereço | Backoffice atual cadastra; o sistema novo lê |
| 2.2 | Turmas: criar, editar, encerrar, listar | Admin da escola, coordenação |
| 2.3 | Turma pertence à escola; professor entra por vínculo e disciplina | Sistema |
| 2.4 | Alunos: cadastro, ficha, matrícula, transferência, encerramento | Admin, coordenação |
| 2.5 | Acesso do aluno: convite individual e da turma | Admin, coordenação |
| 2.6 | Professores: convite, reenvio, vínculo com turma e disciplina | Admin, coordenação |
| 2.7 | Coordenador com recorte de turmas | Admin |
| 2.8 | Virada de ano: prévia e execução | Admin, coordenação |
| 2.9 | Período letivo | Admin, coordenação |
| 2.10 | Frequência | Professor, coordenação |
| 2.11 | Diário de notas: abrir, fechar, reabrir | Professor, coordenação |
| 2.12 | Observações do aluno | Professor, coordenação |

Diretor consulta turmas, alunos e diário. Não cria.

---

## Fase 3 — Home por perfil

| # | Funcionalidade | Quem usa |
|---|---|---|
| 3.1 | Home do professor: o que corrigir e o que falta preparar | Professor |
| 3.2 | Home da coordenação | Coordenador |
| 3.3 | Home da direção | Diretor |
| 3.4 | Home do aluno: o que fazer e quando | Aluno |
| 3.5 | Notificações e marcar como lida | Todos da escola |
| 3.6 | Dica do dia | Professor, coordenação |
| 3.7 | Busca de planos, avaliações e materiais | Professor, coordenação |

---

## Fase 4 — Planos de aula

| # | Funcionalidade | Quem usa |
|---|---|---|
| 4.1 | Listar, filtrar, buscar | Professor, coordenação, diretor (leitura) |
| 4.2 | Criar e editar plano | Professor, coordenação |
| 4.3 | Wizard com IA: perguntas de esclarecimento e geração | Professor, coordenação |
| 4.4 | BNCC: buscar habilidade | Professor, coordenação |
| 4.5 | Publicar, enviar para aprovação, aprovar, devolver | Professor envia; coordenação aprova |
| 4.6 | Duplicar, arquivar, lixeira, restaurar, apagar de vez | Professor, coordenação |
| 4.7 | Favorito e compartilhar com a escola | Professor, coordenação |
| 4.8 | Versões: listar, ver, comparar, restaurar | Professor, coordenação |
| 4.9 | Aula dada: agendar, registrar, desmarcar | Professor |
| 4.10 | Adaptação, sequência e completar aula com IA | Professor, coordenação |
| 4.11 | Ações de IA no plano | Professor, coordenação |
| 4.12 | Exportar | Professor, coordenação, diretor |
| 4.13 | Onboarding do primeiro acesso | Professor |

---

## Fase 5 — Banco de questões

| # | Funcionalidade | Quem usa |
|---|---|---|
| 5.1 | Criar, editar, listar, apagar | Professor, coordenação |
| 5.2 | Tipos: múltipla escolha, discursiva, verdadeiro ou falso | Professor, coordenação |
| 5.3 | Gerar questões com IA | Professor, coordenação |
| 5.4 | Habilidade BNCC na questão | Professor, coordenação |

---

## Fase 6 — Avaliações

| # | Funcionalidade | Quem usa |
|---|---|---|
| 6.1 | Criar, editar, listar, apagar rascunho | Professor, coordenação |
| 6.2 | Gerar avaliação com IA | Professor, coordenação |
| 6.3 | Criar a partir de um plano | Professor, coordenação |
| 6.4 | Publicar para a turma | Professor, coordenação |
| 6.5 | Aplicação digital: aluno responde, rascunho salvo | Aluno |
| 6.6 | Aplicação impressa: folha com QR | Professor |
| 6.7 | Aplicação híbrida | Professor |
| 6.8 | Exportar prova | Professor, coordenação |
| 6.9 | Resultado por habilidade | Professor, coordenação, diretor |

Diretor consulta. Aluno só vê a prova publicada da turma dele.

---

## Fase 7 — Correções

| # | Funcionalidade | Quem usa |
|---|---|---|
| 7.1 | Fila: o que falta corrigir, por avaliação e turma | Professor, coordenação |
| 7.2 | Entrega do aluno e correção manual | Professor |
| 7.3 | Correção automática de objetiva | Sistema |
| 7.4 | Discursiva: nota por item, revisão do professor | Professor |
| 7.5 | Sugestão de feedback com IA; a nota final é do professor | Professor |
| 7.6 | Correção por foto/lote: enviar folhas, revisar página ilegível, aluno não identificado, folha duplicada, reprocessar, descartar | Professor |
| 7.7 | Correção por questão | Professor |
| 7.8 | Aluno vê as próprias notas | Aluno |

---

## Fase 8 — Materiais

Módulo Gestão.

| # | Funcionalidade | Quem usa |
|---|---|---|
| 8.1 | Criar, editar, listar, apagar | Professor, coordenação |
| 8.2 | Gerar material com IA, inclusive slides | Professor, coordenação |
| 8.3 | Criar a partir de um plano | Professor, coordenação |
| 8.4 | Publicar para a turma | Professor, coordenação |
| 8.5 | Aluno abre o material publicado | Aluno |
| 8.6 | Exportar | Professor, coordenação |

---

## Fase 9 — Biblioteca, calendário e histórico

| # | Funcionalidade | Quem usa |
|---|---|---|
| 9.1 | Biblioteca: buscar o que a escola já produziu | Professor, coordenação |
| 9.2 | Calendário: criar, editar, listar, apagar evento | Conforme o papel |
| 9.3 | Histórico da escola | Admin, coordenação, diretor |

---

## Fase 10 — Relatórios, diagnóstico e intervenção

| # | Funcionalidade | Quem usa |
|---|---|---|
| 10.1 | Relatórios pedagógicos e exportação | Professor, coordenação, diretor |
| 10.2 | Cobertura BNCC | Coordenação, diretor |
| 10.3 | Painel de gestão | Admin, coordenação, diretor |
| 10.4 | Diagnóstico da turma e alunos em atenção | Professor, coordenação, diretor |
| 10.5 | Gerar recuperação a partir do diagnóstico | Professor, coordenação |
| 10.6 | Intervenção: criar, acompanhar, ligar atividade | Professor, coordenação |
| 10.7 | Boletim do aluno | Aluno; responsáveis na fase 14 |

---

## Fase 11 — Letramento

Módulo Letramento. Produção textual só com a flag da escola ligada.

| # | Funcionalidade | Quem usa |
|---|---|---|
| 11.1 | Visão geral da escola e da turma | Coordenação, diretor |
| 11.2 | Rubricas: criar, versionar, duplicar | Professor, coordenação |
| 11.3 | Proposta de redação: criar, gerar com IA, aprovar, copiar, arquivar | Professor, coordenação |
| 11.4 | Atividade: criar, publicar, encerrar | Professor, coordenação |
| 11.5 | Aluno escreve, salva rascunho, entrega, reescreve | Aluno |
| 11.6 | Envio em papel: foto, transcrição, validação | Professor, aluno |
| 11.7 | Correção com IA e correção manual; professor revisa antes de publicar | Professor |
| 11.8 | Leitura: texto, atividade, tentativa, áudio, perfil, publicação | Professor, aluno |
| 11.9 | Redação ENEM: tema, trilha, progresso do aluno e da turma | Professor, aluno |
| 11.10 | Evolução do aluno | Professor, aluno |
| 11.11 | Intervenção de letramento | Professor, coordenação |
| 11.12 | Quem na escola pode usar o Letramento | Direção, coordenação; a equipe Didax continua no backoffice atual |

---

## Fase 12 — Quiz ao vivo

Módulo Gestão.

| # | Funcionalidade | Quem usa |
|---|---|---|
| 12.1 | Criar, editar, gerar com IA, duplicar, lixeira | Professor, coordenação |
| 12.2 | Importar questões e imagem | Professor |
| 12.3 | Abrir partida, telão, comandos | Professor |
| 12.4 | Aluno entra pelo código, responde, acompanha | Aluno, visitante do QR |
| 12.5 | Relatório da partida e CSV | Professor, coordenação |
| 12.6 | Exportar PDF | Professor |

---

## Fase 13 — Créditos de IA

| # | Funcionalidade | Quem usa |
|---|---|---|
| 13.1 | Franquia da escola, modo sombra ou ativo, pesos | Backoffice atual |
| 13.2 | Teto por professor, liberação, transferência | Coordenação, admin da escola |
| 13.3 | Consumo da escola e por professor | Coordenação, direção, admin da escola |
| 13.4 | Bloqueio quando o saldo ou o teto acaba, no modo ativo | Sistema |
| 13.5 | Professor não vê saldo, custo nem token | Professor |
| 13.6 | Direção vê consumo; gestão de crédito da direção continua pendente | Diretor |

---

## Fase 14 — Família, privacidade e conta

| # | Funcionalidade | Quem usa |
|---|---|---|
| 14.1 | Responsável: vínculo, convite, revogação | Admin, coordenação |
| 14.2 | Portal: boletim, atividades, notas | Responsável |
| 14.3 | Privacidade: catálogo, exportar, anonimizar, apagar aluno | Admin da escola |
| 14.4 | Configurações, avatar, preferências | Cada usuário |
| 14.5 | Chat do Tuco permanece no backend, fora do menu, como está hoje | — |

---

## Fase 15 — Admin de suporte

Host `admin.localhost:5173`. Serve para a equipe Didax analisar o problema de uma escola, vendo o mesmo que professor, coordenador e diretor veem.

| # | Funcionalidade | Quem usa |
|---|---|---|
| 15.1 | Login da equipe Didax | Equipe Didax |
| 15.2 | Listar escolas e escolher uma | Equipe Didax |
| 15.3 | Trocar de escola; a sessão passa a mostrar só a escola escolhida | Equipe Didax |
| 15.4 | Ver a home e as telas do professor da escola escolhida | Equipe Didax |
| 15.5 | Ver a home e as telas do coordenador da escola escolhida | Equipe Didax |
| 15.6 | Ver a home e as telas do diretor da escola escolhida | Equipe Didax |
| 15.7 | As três visões ficam no mesmo acesso, sem novo login | Equipe Didax |
| 15.8 | Usuário de escola não entra neste host | Sistema |
| 15.9 | Sem escola escolhida, nenhum dado pedagógico aparece | Sistema |

O backoffice não é refeito nesta fase. Cadastro de escola, contrato, financeiro, catálogo de IA, operadores e auditoria continuam no backoffice atual.

---

## Fase 16 — Corte

| # | Funcionalidade |
|---|---|
| 16.1 | Sobem juntos: uma escola demo em `{slug}.localhost:5173`, o admin em `admin.localhost:5173` e o backoffice atual na porta 5174 |
| 16.2 | Roteiro por perfil: professor, coordenador, diretor, aluno, responsável, equipe Didax no admin de suporte |
| 16.3 | Prova de isolamento: usuário da escola A no host da escola B não entra |
| 16.4 | No admin, a equipe escolhe a escola A e vê as telas de professor, coordenador e diretor dessa escola |
| 16.5 | O app antigo da escola sai do ar só depois desse roteiro. O backoffice permanece |

---

## Ordem de construção

1. Fundação e acesso por host
2. Estrutura da escola
3. Home
4. Plano, questão, avaliação, correção
5. Material, calendário, biblioteca
6. Relatório, diagnóstico, intervenção
7. Letramento
8. Quiz
9. Crédito
10. Família e privacidade
11. Admin de suporte
12. Corte

O núcleo pedagógico (fases 0 a 7) é o primeiro sistema utilizável por uma escola. Gestão, Letramento, Quiz e o admin de suporte entram em seguida, cada um fechado antes do próximo. O backoffice segue em paralelo, sem reconstrução.

A fase 0 começa pelo host da escola, pelo host do admin de suporte e pelo isolamento.
