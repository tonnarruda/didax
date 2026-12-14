# App do professor (Android e iOS, celular e tablet)

Dez/2026. Primeira versão do Didax nas lojas, só para o professor.

## Decisões

- **Capacitor sobre o React atual.** O app é o mesmo front da web, empacotado,
  com câmera e armazenamento seguro nativos. Não há segunda interface para
  manter. React Native e PWA foram descartados: o primeiro duplica as telas; o
  segundo, no iOS, limita câmera e notificações e não entra na loja.
- **Celular e tablet**, Android e iOS. No iPad, as quatro orientações de tela
  (exigência da Apple para a tela dividida).
- **Só o professor.** Outros papéis que entrarem no app são orientados a usar o
  navegador.

## Escopo da primeira versão

| Área | No app |
|---|---|
| Plano de aula | Completo: criar, consultar, editar, enviar para aprovação, baixar o relatório (PDF) |
| Prova e avaliação | Gerar com IA e consultar; ajustes simples. Sem o editor completo de questões |
| Banco de questões | Consultar e usar na geração da prova *(confirmar)* |
| Correção | Só por foto: câmera ou galeria, direto no envio das folhas |

Fora da primeira versão: turmas, relatórios da escola, diagnóstico,
intervenções, materiais, quiz ao vivo, Letramento, configurações além do
perfil.

## Fases

### Fase 1: fundação (feita na branch `feat/app-mobile-professor`)

- API: CORS só para as origens do app (`capacitor://localhost`,
  `https://localhost`; `APP_ORIGINS` troca a lista), sem credenciais.
- API: com `X-Didax-Client: app`, login, refresh e aceite de convite devolvem
  o refresh token no corpo. O navegador continua só com o cookie HttpOnly.
- Front: no app, o refresh fica no Keychain (iOS) e no Keystore (Android); as
  chamadas vão sem cookie (`FETCH_CREDENTIALS`).
- Build `npm run build:app` (`.env.app`, pasta `dist-app`) com CSP liberando a
  API do Render. Projetos nativos `frontend/android` e `frontend/ios`.
- Permissões de câmera e galeria com os textos para o professor (iOS).

### Fase 2: telas do app (feita, falta testar em aparelho)

- Navegação própria do app: barra inferior no celular (Início, Planos, Provas,
  Correção) e lateral no tablet; só as rotas do escopo.
- Papel diferente de professor: tela explicando que o app é do professor.
- Correção: botão "Fotografar folhas" com a câmera nativa, várias fotos em
  sequência, enviadas para o lote de correção existente.
- Prova: geração e consulta; esconder o editor completo.
- Ajustes de layout no celular das telas do escopo (planos, prova, correção).

Conferido no navegador em 390×844 (celular) e 1024×1366 (tablet): Início,
Planos, editor de plano, Provas, Questões e Correção, sem rolagem lateral; link
para tela fora do escopo volta ao Início. A câmera nativa só aparece no
aparelho e ainda não foi testada nele.

### Fase 3: lojas

- Ícone, splash, nome e textos das lojas; política de privacidade publicada.
- Builds assinados; TestFlight e teste interno do Google Play com 1 ou 2
  professores do piloto antes de publicar.

## Como testar sem loja

1. API local: `make run` em `backend/` (porta 8080; outra porta via
   `VITE_API_TARGET`).
2. `npm run app:dev -- android` (ou `ios`) em `frontend/`. Escolha o
   emulador ou o aparelho na lista; `npx cap run android --list` mostra os ids
   para `--target`. Aparelho e Mac no mesmo Wi-Fi.
3. O app carrega as telas do Vite do Mac e recarrega a cada mudança. As
   chamadas vão pelo proxy do Vite para a API local: prod não é tocado.
4. Ctrl+C encerra e devolve ao original o `capacitor.config.json` e os arquivos
   nativos que o modo dev altera (HTTP liberado nunca vai para o app da loja).
   Antes de um build de verdade: `npm run app:sync`.

Sem conta paga: emulador Android e simulador iOS (sem câmera; galeria sim),
Android pelo cabo (depuração USB) e iPhone pelo Xcode com Apple ID comum (o app
para de abrir em 7 dias). Para outros professores: `.apk` direto no Android;
no iOS só com TestFlight (conta paga).

## O que depende do Ton

- **Ferramentas no Mac:** Xcode completo (App Store) com CocoaPods, Android
  Studio (traz o Android SDK e o Java). Sem eles o código fica pronto, mas não
  sai o `.apk` nem o build de iOS.
- **Contas:** Apple Developer (US$ 99/ano) e Google Play Console (US$ 25 uma
  vez), no nome da empresa que vai aparecer na loja.
- **Prioridade:** a migração para Postgres e o backup do banco continuam
  bloqueando a venda pública; o app não destrava venda sozinho.

## Riscos

- **Revisão da Apple (4.2, funcionalidade mínima):** app que só embrulha um
  site é recusado. Câmera nativa, sessão no Keychain e navegação própria são o
  que diferencia; a Fase 2 precisa entregar isso antes do envio.
- **API no plano free do Render dorme após 15 min:** o primeiro acesso do dia
  no app demora. Afeta a primeira impressão na revisão e no piloto.
