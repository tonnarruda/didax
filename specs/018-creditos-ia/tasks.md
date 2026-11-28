# TASKS — Créditos de IA por escola

## F1 · Domínio e extrato (modo sombra)
- [x] `domain/credits`: tabela de pesos + `WeightsVersion`, `Period(t)` em BRT, pacote, linha do extrato (CR-01, CR-02, CR-05)
- [x] Teste de cobertura: toda funcionalidade de `usage.Features()` tem peso; `desconhecida` não tem (CR-01)
- [x] Cobertura no nível das rotas: `mustWeight` derruba a montagem do roteador se uma rota de IA usar funcionalidade sem peso
- [x] `domain/school`: `CreditsPerTeacher`, `CreditsMode` com validação e padrão `sombra`/100; registro antigo recebe os padrões (CR-03)
- [x] Portas `CreditStore` e `TeacherDirectory`
- [x] memrepo e Mongo: `ai_credit_periods`, `ai_credit_grants`, `ai_credit_ledger`, índices (seção 3)
- [x] `anthropic_topups` (CR-14)
- [x] Franquia pelo conjunto de professores ativos do mês, unido a cada consulta (CR-04)
- [x] `app/credits`: Reserve/Refund idempotentes, Grant, Balance, Entries; modo `sombra` registrando `overage`; débito desfeito se o extrato falha
- [x] Erro `ai_quota_exhausted` → 402 no mapeamento HTTP (CR-08)

## F2 · Rotas, bloqueio e devolução
- [x] `limitAI`, `limitAIChat`, handoff de slides: reserva depois de papel e limite por usuário; reserva no contexto (CR-06)
- [x] Plano: cobra no handler, com `plano_anual` (5) quando o corpo pede plano anual (CR-01)
- [x] Importação de correções: reserva `5 × arquivos`, devolve por item de `errors` (CR-06, CR-07)
- [x] `writeError`/`sseError`: toda resposta de erro devolve (CR-07)
- [x] Disjuntor por escola com teto 1.000/h, `AI_SCHOOL_QUOTA` padrão 1.000 (CR-08)
- [x] Chat fechado para aluno (POST e GET), `studentLimiter` removido (CR-16)
- [x] Aviso 80%/100% sintetizado no sino da coordenação/administração (CR-09)
- [x] `GET /v1/ai/credits` por papel (CR-11) + `openapi.yaml` (rota, 402, esquema)
- [x] `main.go`: serviço de créditos ligado às rotas e às notificações

## F3 · Backoffice
- [x] Config da escola, liberação (P/M/G ou livre), ajuste, extrato: rotas `/v1/backoffice/schools/{id}/credits*` com auditoria (CR-03, CR-10, CR-13)
- [x] Aba "Créditos de IA" em `SchoolPage.jsx` com `Confirm.jsx` (CR-13)
- [x] Página "Créditos de IA" no menu: saldo da Anthropic e aportes, uso por escola com destaque acima de 80% (CR-09, CR-14)
- [x] Relatório de calibração por mês e funcionalidade (CR-15)
- [x] Verificação no navegador (1366 e 375px): liberar, ajustar, aportar; sem rolagem horizontal

## F4 · App da escola
- [x] Cartão "Créditos de IA" em Configurações para coordenação e administração (CR-12)
- [x] Uso por professor no cartão: todos os professores ativos (inclusive quem não usou), mês atual × anterior, detalhe por funcionalidade ao abrir a linha, filtro "Não usaram"; coordenação e administração em lista separada (CR-11)
- [x] `client.js`: 402 `ai_quota_exhausted` com mensagem própria e evento central no `ApiError` (CR-12)
- [x] `AICreditsProvider` no `AppShell`: saldo ao entrar, a cada 5 min e ao voltar à aba; um 402 bloqueia na hora (CR-12)
- [x] Aviso no topo do app quando bloqueado; botões de IA desativados: assistente de plano, editor do plano (trilho, sugestões, completar), sequência, Tuco, banco de questões, avaliação, material, correção por foto e feedback (CR-12)
- [x] Verificação no navegador: professora bloqueada, coordenação vê o cartão, pacote liberado reabre, 402 inesperado bloqueia na hora, aluna sem aviso, 375px sem rolagem

## F5 · Teto por professor (CR-18)
- [x] Domínio `TeacherCaps` (padrão + exceções), erro `ai_teacher_limit_reached` 402
- [x] `TeacherCapStore` em memrepo e Mongo: `ai_teacher_caps`, `ai_credit_user_periods` com débito atômico
- [x] Reserva: contador do professor antes da franquia; desfaz se a escola não tem saldo; devolução desconta dos dois
- [x] `PUT /v1/ai/credits/default-cap` e `PUT /v1/ai/credits/teachers/{id}/cap` (só coordenação/administração)
- [x] Tela: teto padrão e coluna "Teto mensal" editável; aviso e botões travados com mensagem própria para o professor
- [x] Testes: teto em sombra, devolução, escola sem saldo, regras de padrão/exceção, concorrência (memrepo e Mongo), HTTP, navegador

## Testes obrigatórios
- [x] 50 goroutines no limite da franquia: excesso ≤ 1 ação (memrepo e Mongo)
- [x] Virada de período às 03:00 UTC do dia 1
- [x] Pacote vencido ignorado; ordem por vencimento
- [x] Devolução repetida não devolve em dobro
- [x] Correção: 10 arquivos, 3 falhas → 35 créditos líquidos (serviço e rota)
- [x] Modo `sombra` nunca bloqueia (serviço e rota)
- [x] SSE: erro depois do 200 devolve o crédito
- [x] Aluno: 403 no chat; coordenação: 403 nas rotas de geração (sem débito)
- [x] 402 sem chamar a IA; pacote liberado reabre; resto do app segue funcionando
- [x] Falha ao gravar o extrato → débito desfeito e erro `ai_unavailable` (503), no serviço
- [x] Ponta a ponta no navegador (script local, não versionado): escola `ativo` com franquia esgotada → aviso e botões travados; operador libera pacote → IA volta
- [ ] E2E versionado em `e2e/` (Playwright) para o mesmo fluxo

## Antes de ligar alguma escola em `ativo`
- [ ] Backup ou exportação periódica do extrato (Atlas M0 sem backup)
- [ ] 30 dias de `sombra` e revisão dos pesos pelo relatório de calibração (nova `WeightsVersion` se mudar)
