# Fluência Leitora: autorizações e proteção de dados

| Campo | Valor |
|---|---|
| Para quem | Responsável jurídico ou de proteção de dados que vai aprovar a coleta |
| Task | V01 do [plano](DIDAX-PRD-FL-001-fluxo-de-tasks.md) |
| Situação | **Minuta da equipe técnica. Não é parecer jurídico e não autoriza nenhuma coleta** |

## O que precisa de aprovação

Queremos gravar crianças lendo em voz alta, para comparar a contagem do sistema com a de especialistas. São duas finalidades diferentes, que pedem análise separada:

| Finalidade | O que é | Situação |
|---|---|---|
| **A. Avaliação pedagógica** | A gravação que o professor pede e revisa no Didax | Funcionalidade que já existe |
| **B. Validação do sistema** | Usar gravações para medir e escolher o reconhecedor de fala | Não iniciada; depende deste documento |

A aprovação de A não cobre B. **Treinar modelos com as vozes está fora das duas** e não será feito.

## O que o sistema faz hoje

Fatos conferidos no código em 25/12/2026:

| Tema | Como é |
|---|---|
| Quem ouve a gravação | Os professores da turma, a coordenação, nas turmas que acompanha, a direção e a administração da escola. O aluno ouve a própria gravação, também depois de enviar |
| Guarda do áudio | Apagado depois de 90 dias |
| Transcrição e resultado | Ficam no banco, sem prazo automático de descarte |
| Pedido de anonimização | Alcança áudio, transcrição e nome do aluno nas leituras |
| Quem transcreve | Um serviço externo compatível com a API da OpenAI, quando configurado. Ele recebe o áudio, sem o nome do aluno |
| Quem analisa | A Anthropic (modelo Claude Sonnet) recebe as medidas, o texto e as palavras lidas com erro, para escrever o diagnóstico. Não recebe o áudio nem o nome do aluno |
| O que a análise produz | Categoria do leitor (pré-leitor a fluente) e se está apto para a série. O aluno não vê a categoria; vê uma mensagem depois que o professor publica |
| Autorização do responsável | **O sistema não registra nem confere** se ela existe antes de gravar |

O último item vale também para a finalidade A, que já está em uso. Precisa de decisão mesmo que a validação não aconteça.

## Pontos legais para o parecer

- **LGPD, art. 14:** o tratamento de dados de crianças deve atender ao melhor interesse delas. O consentimento, quando for a base usada, é específico, em destaque e dado por um dos pais ou responsável.
- **Base legal:** a ANPD entende que outras bases dos arts. 7º e 11 também podem ser usadas, se o melhor interesse prevalecer no caso concreto ([Enunciado CD/ANPD nº 1/2023](https://www.gov.br/anpd/pt-br/assuntos/deliberacoes-do-conselho-diretor-1/cds-ano-2023/cd-11-2023-votos.pdf)). A escolha precisa ser justificada por escrito.
- **ECA Digital (Lei 15.211/2025):** [em vigor desde 17/03/2026](https://www12.senado.leg.br/noticias/materias/2026/03/17/eca-digital-para-protecao-on-line-de-criancas-e-adolescentes-entra-em-vigor), com fiscalização da ANPD. Falta avaliar quais obrigações alcançam o Didax.
- **Voz como dado sensível:** o Didax não usa a voz para identificar a criança. O parecer deve dizer se, ainda assim, ela será tratada como dado sensível.
- **Decisão automatizada (LGPD, art. 20):** a categoria nasce de tratamento automatizado. O parecer deve dizer se a revisão pelo professor basta e como a família pede a revisão.
- **Transferência internacional:** vale também para a análise feita pela Anthropic. Se o transcritor estiver fora do Brasil, é preciso definir o mecanismo legal e conferir no contrato o prazo de guarda do áudio e a proibição de treinar com ele.

## Proposta para a finalidade B

A equipe técnica recomenda o caminho mais protetivo, a confirmar no parecer:

| Tema | Proposta |
|---|---|
| Base legal | Consentimento específico do responsável, separado do contrato escolar |
| Vontade da criança | Explicar em linguagem simples e respeitar a recusa, mesmo com autorização do responsável |
| Efeito da recusa | Nenhum: nota, acesso e atendimento continuam iguais |
| Identificação | Gravações com código. A lista que liga código e nome fica só com a escola |
| Onde fica | Computador com disco criptografado e acesso nominal; nunca em e-mail, mensagem ou repositório de código |
| Quem acessa | Os dois especialistas e uma pessoa técnica, com termo de confidencialidade |
| Prazo | Apagar os áudios até 6 meses depois da coleta ou na decisão do modelo, o que vier primeiro. Os totais sem identificação podem ficar |
| Serviço externo | Só com autorização expressa no termo. Sem ela, usar apenas modelos que rodam no nosso computador |
| Desistência | A escola informa o código; áudio, planilhas e transcrições são apagados |

Limite conhecido: a voz e o que a criança diz podem identificá-la mesmo sem o nome. Por isso o lote é tratado como dado pessoal até ser apagado, e não como dado anônimo.

## Minuta do termo para o responsável

> **Autorização para uso da gravação de leitura**
>
> A escola [NOME] e o Didax pedem sua autorização para usar a gravação da leitura em voz alta de [NOME DA CRIANÇA].
>
> **Para quê:** conferir se o Didax conta corretamente os acertos e erros de leitura. Especialistas em alfabetização vão ouvir a gravação e comparar com o resultado do sistema.
>
> **O que é usado:** a voz gravada, o texto lido, a série, a região e o tipo de aparelho. O nome é trocado por um código.
>
> **O que não fazemos:** não usamos a gravação para treinar inteligência artificial, para propaganda nem para reconhecer a criança pela voz. O resultado não vale nota.
>
> **Por quanto tempo:** a gravação é apagada em até [6 MESES].
>
> **Sua escolha:** autorizar é opcional, e dizer não não muda nada na escola. Você pode desistir quando quiser, falando com [CONTATO].
>
> ( ) Autorizo o uso da gravação para essa conferência.
>
> ( ) Autorizo também o envio da gravação, sem o nome, ao serviço [NOME DO SERVIÇO], em [PAÍS], só para transformar a fala em texto.
>
> Nome do responsável, parentesco, data e assinatura.

## Decisões para aprovar

| # | Decisão | Quem decide | Resposta |
|---|---|---|---|
| 1 | Base legal da finalidade A e como registrar a autorização no sistema | Jurídico | |
| 2 | Base legal da finalidade B | Jurídico | |
| 3 | Papéis da escola e do Didax (controlador e operador) em cada finalidade | Jurídico | |
| 4 | Envio de voz a serviço externo, com país e contrato | Jurídico e direção | |
| 5 | Prazo do áudio e da transcrição, em A e B | Jurídico e pedagógico | |
| 6 | Necessidade de relatório de impacto (RIPD) | Jurídico | |
| 7 | Texto final do termo | Jurídico e escola | |

A coleta só começa com as decisões 2 a 7 preenchidas, e com nome e data de quem aprovou.
