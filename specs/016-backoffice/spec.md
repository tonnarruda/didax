# SPEC-016 — Backoffice Didax

- **Contexto:** a Didax faz o onboarding das 10 escolas do piloto. A CLI da
  [SPEC-015](../015-onboarding-convite/spec.md) continua valendo; o backoffice é a
  mesma operação com tela, para quem não usa terminal.
- **Escopo:** login de operador, escolas, usuários, turmas, importação, convites e auditoria.
- **Status:** Implemented

## 1. Princípios

1. **Operador não é usuário de escola.** Conta, login e token são separados. Um
   token de escola não entra no backoffice, e um token de operador não entra no app.
2. **Mesmo serviço da CLI.** A tela chama `app/backoffice`, as mesmas regras e
   validações da importação (SPEC-015 §4.5).
3. **Toda ação fica auditada**, sem guardar credencial (token de convite).
4. **Fora do bundle do app.** O backoffice é outro app, com build e deploy próprios (`backoffice-didax.vercel.app`; no dev, `backoffice.localhost:5173`). O bundle da escola não tem rota nem código dele. *(Revisto em 10/12/2026; antes era um chunk sob demanda em `/backoffice` no app da escola.)*

## 2. Requisitos

| ID | Requisito |
|---|---|
| **BO-01** | Conta de operador: e-mail único, nome, status `active`/`disabled`. Criada só pela CLI (`didax-admin operator create`), com senha aleatória mostrada uma única vez. `operator disable/enable` muda o status. |
| **BO-02** | `POST /v1/backoffice/auth/login` emite um token EdDSA com audiência `didax-backoffice`, papel `operador` e validade de 30 min. A sessão cai por **inatividade**: enquanto o operador usa a tela, o front troca o token por um novo em `POST /v1/backoffice/auth/refresh` (no máximo a cada 5 min), e parado 30 min o token vence e a tela volta ao login. Teto absoluto de **12 h desde o login** (claim `auth_time`), com ou sem uso; token vencido, revogado ou de operador desativado não renova (401). *(Revisto em 10/12/2026; antes eram 30 min fixos, sem renovação.)* A resposta para senha errada, e-mail desconhecido e conta desativada é a mesma (401). Limite de 10 tentativas por minuto por IP (429). |
| **BO-03** | Toda rota `/v1/backoffice/*` (menos o login) exige token de operador válido, não revogado, de conta ainda ativa. A conta é conferida a cada requisição: desativar o operador corta o acesso na hora. `POST /auth/logout` revoga o token. |
| **BO-04** | Lista de escolas com CNPJ, cidade/UF, status e contagens (alunos, ativos, aguardando senha, turmas). Cada linha tem ações em **ícone** (com dica e nome acessível): editar dados (lápis) e desativar/reativar (liga/desliga). No topo da escola: "Editar dados" e "Desativar escola"/"Reativar escola". A tela fala em **desativar** (status `suspended` no backend): bloqueia login e renovação de sessão de todos da escola, é reversível, e a confirmação informa quantas pessoas perdem o acesso. Escola desativada mostra aviso na própria página. |
| **BO-05** | Escola: usuários (filtro por nome/login, papel e status; sem hash de senha), turmas (professor e nº de alunos), auditoria da escola. |
| **BO-06** | Auditoria só de inclusão: login, criar/suspender/reativar escola, importação (sem dry-run), emitir convite, desativar/reativar usuário. Guarda operador, horário, escola, alvo e detalhe, nunca o token. A CLI aparece como `cli:<usuário do sistema>`. |
| **BO-07** | Importação por upload de `turmas.csv` e `usuarios.csv` (multipart, até 10 MB). O botão **Importar** só habilita depois de uma **validação** (dry-run) sem erros dos mesmos arquivos. Erros aparecem com arquivo e linha. Ao terminar, a tela oferece o CSV de convites (mesmo formato da CLI) e avisa que os links não aparecem de novo. |
| **BO-08** | Gerar convite (ou link de redefinição, para quem já tem senha) e desativar/reativar usuário, com confirmação. O link aparece uma vez, com botão de copiar. |
| **BO-09** | Respostas do backoffice levam `Cache-Control: no-store`. Os links usam `APP_BASE_URL`; sem ela, a origem da própria requisição. |
| **BO-10** | O token de operador fica em `sessionStorage` (aba atual) e é apagado no 401 ou no "Sair". |
| **BO-11** | Cadastro completo da escola, obrigatório para criar e para salvar edição: nome, razão social, **CNPJ** (14 dígitos, dígitos verificadores conferidos, único entre as escolas), **endereço** (CEP de 8 dígitos, logradouro, número, complemento opcional, bairro, cidade, UF válida) e **responsável** (nome, e-mail, telefone com DDD, 10 ou 11 dígitos). Gravado só com dígitos (CNPJ, CEP, telefone) e exibido com máscara. O ID não muda na edição. Validação no cliente e no servidor, com erro por campo. Escolas anteriores a este requisito aparecem como "CNPJ pendente" até serem editadas. A auditoria da edição registra quais grupos mudaram, sem os valores. A CLI `school create` exige os mesmos campos. |
| **BO-12** | Menu lateral igual ao do app: marca, itens **Escolas** e **Auditoria** com ícone, item ativo destacado, operador e "Sair" no rodapé. "Nova escola" não fica no menu, só como botão na lista. Dentro de uma escola (e em Nova escola), "Escolas" continua marcado. Abaixo de 900px, uma barra no topo abre o menu como gaveta (rótulos inteiros), que fecha ao navegar, com Esc ou tocando fora. |
| **BO-13** | Nenhuma mensagem nativa do navegador: confirmações em modal próprio (`alertdialog`, foco preso, Esc e clique fora cancelam, foco volta ao botão de origem; ação destrutiva começa em "Cancelar"), dicas próprias nos ícones (no lugar de `title`) e seletor de arquivo próprio. |
| **BO-15** | **Painel**: todo login leva ao Painel, mesmo começando de uma página interna (ex.: sessão expirada em uma escola). taxa de ativação em destaque (ativos ÷ ativos + aguardando senha; desativados fora), escolas ativas, aguardando senha, quem acessou nos últimos 7 dias e chamadas de IA em 7/30 dias. Gráficos de uma série (sem legenda): **chamadas de IA por dia** nos últimos 30 dias (colunas, rótulo só no máximo, dica no hover/foco, alternância para tabela) e **ativação por escola** (barras de 0 a 100% com valor na ponta e referência de 50%). Listas: **convites que vencem em 3 dias** sem uso (com reemissão pelo modal próprio) e **escolas ativas abaixo de 50%**. Tabela de uso por escola (ativação, acessos em 7 dias, último acesso, IA 7/30). Dados novos: **último acesso** gravado em todo login e renovação de sessão; **contador de chamadas de IA** por escola e dia (horário de Brasília), somado em cada rota de IA sem bloquear a geração se falhar. Conta chamadas, **não custo**. Acessos anteriores a este requisito não aparecem. |
| **BO-16** | **Adicionar usuário** pela aba de usuários da escola, sem CSV: papel (padrão Coordenador; diretora entra como coordenadora, o papel com área própria no app), nome, e-mail e/ou usuário e, para aluno, as turmas. Atalho "Usar dados do responsável" preenche com o contato da escola. Passa pelas mesmas regras da importação (é uma importação de uma linha); turmas vão por ID, então também alcança turmas criadas pelo professor. Aluno sem e-mail nem usuário ganha usuário gerado pelo nome + turma. Ao salvar, mostra o link de convite (uma vez). Pessoa já cadastrada → conflito com orientação para gerar convite pela lista. Auditado como "usuario.adicionar". |
| **BO-14** | Responsivo de 375px a telas largas, sem rolagem horizontal da página. O conteúdo ocupa a largura disponível. Abaixo de 720px, tabelas viram cartões (nome em destaque, cada dado com o rótulo da coluna) e as abas da escola rolam dentro da própria faixa. |

## 3. Fora do escopo

- MFA do operador (recomendado antes de ampliar além do piloto).
- Papéis diferentes entre operadores (todos têm o mesmo acesso).
- Ver conteúdo pedagógico (planos, notas, áudio): o backoffice só mostra cadastro.
- Editar nome/e-mail de usuário pela tela (corrige-se reimportando).
- Preencher o endereço pelo CEP (ViaCEP): exige chamada a serviço externo.
- Custo de IA em R$: exige registrar os tokens de cada resposta do modelo.
- Uso de conteúdo por escola (planos, avaliações criados): não agregado ainda.
- Cota de IA por escola e cobrança.
