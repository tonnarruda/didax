# SPEC-023 · Fase 2 — Redação ENEM

- **Contexto:** PRD §7, §19 (Fase 2), RF-014 a RF-022, RN-012, RN-013. Constrói sobre a Fase 1 ([spec.md](spec.md)):
  a mesma proposta, atividade, produção, fila, correção, revisão e reescrita, com rubrica, prompt e regras de
  apresentação próprios do ENEM.
- **Aceite da fase (PRD §19):** o estudante faz a redação, recebe avaliação por competência, consulta o feedback e
  acompanha a evolução.
- **Fora do escopo:** correção oficial; garantia de nota; ranking (PRD §22).
- **Status:** implementação iniciada em 10/12/2026, com execução autônoma (D-08).

## 1. Decisões de desenho

1. **ENEM é uma rubrica, não um módulo paralelo.** A matriz ENEM vira uma rubrica DIDAX do tipo `enem`, com as cinco
   competências como critérios e seis níveis cada (0, 40, 80, 120, 160, 200 pontos). Toda a esteira da Fase 1 vale:
   fila, validação da citação, revisão docente, publicação, reescrita, histórico. Assim a Fase 2 reaproveita o que
   já foi testado, e o PRD §7.9 (matriz versionada, sem alterar avaliação concluída) sai das regras de versão da rubrica.
2. **Total de 0 a 1.000 = soma dos pontos dos níveis**, calculado no backend (PRD §7.4, §16.5). A IA escolhe o nível
   de cada competência; nunca manda nota.
3. **Modo por série (PRD §7.5, RN-012):**
   - 9º ano: `formativo`. O aluno vê o nível de cada competência e o feedback, **sem pontuação**.
   - 1º e 2º ano EM: `desenvolvimento`. Pontuação estimada por competência e total, com o aviso.
   - 3º ano EM: `simulado`. Pontuação estimada de 0 a 1.000, com o aviso.
   - O professor vê tudo, em qualquer série.
   - Aviso fixo em toda tela com pontuação: "Pontuação estimada pelo DIDAX. Não é a nota oficial do Inep e não
     prevê a nota no ENEM" (PRD §7.5, §7.7, RN-013).
4. **Simulado = atividade com tempo de prova.** A atividade ganha `time_limit_minutes`. O relógio começa quando o aluno
   abre a produção (`started_at`); salvar rascunho para depois do prazo (com 30 s de tolerância) e o envio fecha o texto
   (PRD §7.6: cronômetro, salvamento automático, controle de envio, bloqueio após entrega).
5. **Banco de temas (PRD §7.8) é um catálogo**, separado das propostas: temas DIDAX (globais, provisórios, com textos de
   apoio escritos pelo time, sem dados, notícias ou citações inventados) e temas da escola. "Usar tema" cria uma
   proposta em rascunho na biblioteca do professor, já com a rubrica ENEM.
6. **Trilha (RF-014):** o foco de cada série (PRD §7.2) é dado estático por série, mostrado ao aluno com a evolução por
   competência e as recomendações.
7. **Recomendações por competência (RF-022)** são determinísticas: as duas competências mais fracas nas últimas
   correções publicadas viram recomendações com habilidade, evidência, justificativa, atividade e objetivo (PRD §8.3),
   de um catálogo fixo por competência e nível. Sem IA nesta fase.
8. **Comparação (RF-021, PRD §7.7):** histórico das correções ENEM publicadas do aluno, com total e competências por
   data, para o gráfico de evolução e a tabela de comparação.

## 2. Requisitos

| ID | Requisito |
|---|---|
| **EN-01** | `Rubric.Kind` (`standard` ou `enem`) e `Rubric.MatrixYear`. Rubrica ENEM DIDAX semeada, provisória, para 9º ao 3º EM, gênero dissertativo-argumentativo, com os descritores das cinco competências da cartilha do participante, resumidos. |
| **EN-02** | `Rubric.EnemTotal(níveis)`: soma dos pontos (0–1.000). O resultado guarda `enem_total` além da nota 0–10. |
| **EN-03** | `EnemMode(série)`: `formativo` (EF9), `desenvolvimento` (EM1, EM2), `simulado` (EM3). Nas outras séries a rubrica ENEM não serve. |
| **EN-04** | Correção ENEM com prompt próprio (`letramento-enem.md`): cada competência separada, pontos positivos, problemas e sugestões, sem nota e sem texto pronto (PRD §16.5). C5 avalia ação, agente, meio, finalidade, detalhamento e respeito aos direitos humanos. |
| **EN-05** | Atividade com `time_limit_minutes` (0 = sem tempo, até 180). A produção guarda `started_at`; rascunho recusado depois do prazo + 30 s; o front mostra o cronômetro e envia sozinho ao zerar. |
| **EN-06** | Banco de temas: `enem_topics` (tema, contextualização, área temática, séries, textos de apoio, fonte, ano, dificuldade, habilidades, provisório). Temas DIDAX semeados; escola cria os próprios. Listar com filtros e "Usar tema". |
| **EN-07** | Progresso ENEM do aluno: correções publicadas em ordem, com total e pontos por competência; acesso do próprio aluno, do professor da turma e da gestão. |
| **EN-08** | Recomendações por competência a partir do progresso (as duas mais fracas). |
| **EN-09** | Apresentação por modo: o aluno do 9º ano não recebe `score` nem `enem_total`; nos outros modos recebe com o aviso. |
| **EN-10** | Front: menu "Redação ENEM" (professor e aluno do 9º ano em diante), banco de temas, cronômetro, tabela de competências e trilha com evolução e recomendações. |

## 3. Testes

| ID | Teste |
|---|---|
| **T-EN1** | Total ENEM = soma dos pontos; competência faltando ou nível inexistente recusado. |
| **T-EN2** | Modo por série e corte do que o aluno vê (9º ano sem pontuação). |
| **T-EN3** | Simulado: rascunho depois do prazo recusado; envio fecha o texto. |
| **T-EN4** | "Usar tema" cria proposta com a rubrica ENEM; tema DIDAX visível para todas as escolas, tema da escola só para ela. |
| **T-EN5** | Progresso e recomendações com duas correções publicadas. |
| **T-EN6** | Rubrica ENEM nova versão não altera correção concluída (herda o teste da Fase 1). |
