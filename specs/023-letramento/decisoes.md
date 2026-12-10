# Letramento: decisões de produto e arquitetura

Decisões tomadas sobre o [PRD do Letramento](prd.md). Cada uma vale até ser revogada aqui, com data.

## D-01 · Ordem das fases segue o PRD (10/12/2026)

As fases seguem o §19 do PRD sem reordenar: 1) Fundação e Produção Textual, 2) Redação ENEM,
3) Fluência Leitora, 4) Inteligência Pedagógica. A fluência atual não é reescrita antes da Fase 3.

## D-02 · Rotas e coleções seguem o PRD (10/12/2026)

Endpoints do §15 com o prefixo que o código já usa: `/v1/literacy/...`, sem `/api`. O próprio §15 manda
"respeitar os padrões existentes no DIDAX", e todas as rotas atuais começam em `/v1/` (ajuste de 10/12/2026,
ver spec LF-02). Coleções do §14. As rotas atuais `/v1/fluency-*`
são substituídas na Fase 3. O pacote `internal/app/letramento/` (licença por professor) é mantido.
**Em aberto:** a migração do id interno do módulo `fluencia` (spec 022, MD-03) e o tratamento dos
dados de fluência já gravados.

## D-03 · Fluência: a IA avalia, o sistema conta (10/12/2026)

Para escola e aluno, a experiência é "grava e a IA avalia e classifica no nível". Por dentro:

| Etapa | Responsável |
|---|---|
| Transcrição palavra a palavra, com tempo de cada palavra | Provedor de fala (`SpeechRecognitionProvider`) |
| Alinhamento com o texto de referência: acertos, omissões, substituições, adições | Backend, determinístico |
| Palavras corretas por minuto (fórmula do §5.4) | Backend, determinístico |
| Expressividade (ritmo, pausas, entonação), como estimativa | IA, ouvindo o áudio |
| Classificação no nível da escala, com justificativa e evidências | IA, recebendo as contagens já calculadas |
| Feedback e correção das questões de compreensão | IA |

**Por quê:** o §5.4 fixa a fórmula, o §5.5 exige comparar com a referência e proíbe decidir o nível
só pela velocidade, e a RN-008 exige rastreabilidade. Se a IA desse a nota direto do áudio, não
haveria evidência por palavra e a nota não seria reproduzível.

**Alternativa descartada:** a IA ouve o áudio e devolve a nota final.

**Ainda não decidido:** o fornecedor de fala. Vai ser escolhido num teste com 20 a 30 gravações
reais de crianças (com autorização), comparando cada candidato com a contagem feita por uma pessoa.
Candidatos: Azure Speech com avaliação de pronúncia, e transcrição genérica com alinhamento próprio.
Risco a medir: o modelo "corrigir" o erro de leitura da criança.

## D-04 · Fluência usa a escala nacional das redes públicas (10/12/2026)

A classificação de fluência usa a escala das avaliações de fluência das redes públicas:
Pré-leitor 1, Pré-leitor 2, Pré-leitor 3, Pré-leitor 4, Leitor iniciante e Leitor fluente.

**Por quê:** é a escala que as secretarias já leem. Isso pesa na venda para prefeituras.

**Origem da escala (levantamento de 10/12/2026, [pesquisa-escala-fluencia.md](pesquisa-escala-fluencia.md)):**
não é do MEC nem do Inep. São os "perfis de leitor" da Avaliação de Fluência em Leitura do **CAEd/UFJF**,
aplicada na PARC e por redes como SP, PR, ES e Curitiba. A interface e o material comercial nunca dizem
"escala do MEC"; dizem "perfis de leitor usados nas avaliações de fluência das redes (CAEd)".

**Cortes conhecidos (só para o 2º ano, leitura de 60 s):** Pré-leitor 1 a 3 são qualitativos (não lê, nomeia
letras, lê silabando); Pré-leitor 4, até 10 palavras e 5 pseudopalavras; Leitor iniciante, 11 ou mais palavras
e 6 ou mais pseudopalavras; Leitor fluente, mais de 65 palavras corretas por minuto no texto e mais de 90% de
precisão. A prosódia é registrada mas não muda o perfil.

**Consequências:**
- A escala é uma rubrica versionada, como a matriz ENEM (§7.9 e RN-006/007), com fonte e ano registrados.
- **O teste da escala tem três partes:** lista de palavras, lista de pseudopalavras e texto, com 60 s cada,
  mais perguntas de compreensão. A fluência atual do Didax só tem texto. Para classificar nesta escala, a Fase 3
  precisa das duas listas. Sem elas, Pré-leitor 4 e Leitor iniciante não podem ser distinguidos.
- O documento técnico primário do CAEd não está acessível (os links dão 404). Antes da Fase 3, os cortes
  precisam ser confirmados com o CAEd ou com uma rede parceira.
- O §8.2 prevê quatro níveis de domínio "configuráveis". Falta decidir como os seis níveis da
  fluência aparecem no perfil de aprendizagem da Fase 4: escala própria ou mapeamento para os quatro
  níveis. **Em aberto.**

## D-05 · Recorte por ano escolar da Fluência Leitora (10/12/2026)

A Área 1 do PRD (§5) junta leitura oral e compreensão. As duas metades têm recortes diferentes:

| | 1º ao 5º ano do EF | 6º ano do EF ao 3º do EM |
|---|---|---|
| Leitura oral gravada (palavras corretas por minuto, precisão, expressividade, nível da escala) | Trilha padrão | Só sob demanda: o professor aplica para o aluno com dificuldade identificada |
| Compreensão (questões sobre o texto) | Sim | Sim, é o foco |
| Classificação nos perfis de leitor (D-04) | **Só no 2º ano**, o único com cortes publicados. 1º, 3º, 4º e 5º anos mostram só as contagens | Não: mostra só as contagens, sem nível |

**Por quê:** o §4 só cita fluência no 2º e 3º ano. Do 6º ano em diante, a leitura do PRD é compreensão,
inferência e leitura crítica. Classificar o 6º ano em diante numa escala feita para alfabetização
quebra a equivalência pedagógica (princípio 6, RN-015).

**Educação Infantil:** fica fora da leitura oral gravada. O §4.1 prioriza oralidade e observação, sem avaliação convencional.

**Atualização de 10/12/2026:** o levantamento achou cortes públicos só para o 2º ano. O MEC diz que a fluência
do Compromisso Nacional Criança Alfabetizada vai do 2º ao 5º ano, mas não publica os cortes. Uma nota da Seduc-SP
(mar/2026) traz outro critério de fluente (45 a 60 palavras por minuto e 97% de precisão), de origem pouco clara.
Até haver régua oficial para o 3º, 4º e 5º ano, esses anos mostram as contagens sem perfil. **Não inventar cortes.**

## D-06 · Padrões da Fase 1 (10/12/2026)

As 7 perguntas abertas da [spec](spec.md) §17 foram aprovadas com o padrão proposto:

1. Educação Infantil fica fora da Fase 1.
2. A Produção Textual exige turma de Português, como a fluência.
3. A biblioteca da Fase 1 é a de propostas.
4. O lote impresso com QR fica fora da Fase 1. É candidato para a Fase 2.
5. A transcrição é validada pelo aluno do 6º ano em diante e pelo professor do 1º ao 5º.
6. O crédito da correção sai da franquia da escola, registrado no professor dono da atividade. Sem saldo, a correção espera.
7. A revisão docente é obrigatória na Fase 1.

**Risco aceito no item 5:** o aluno pode consertar a própria ortografia ao validar a transcrição. Isso é
mitigado pela diferença mostrada ao professor e pela sinalização de edição acima de 15% (MS-21). Revisar depois do piloto.
