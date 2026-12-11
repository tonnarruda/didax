# SPEC-023 · Fase 3 — Fluência Leitora

- **Contexto:** PRD §5, §19 (Fase 3), RF-023 a RF-030; decisões D-03 (a IA transcreve, o sistema conta), D-04
  (perfis de leitor do CAEd), D-05 (recorte por série), D-11 (mesma flag) e D-12 (expressividade por tempos e provedor
  trocável); levantamento em [pesquisa-escala-fluencia.md](pesquisa-escala-fluencia.md).
- **Aceite da fase (PRD §19):** o professor aplica a avaliação e consulta os indicadores.
- **Fora do escopo:** substituir agora a Fluência antiga (`/v1/fluency-*`), que segue até a nova ser liberada (D-11).
- **Status:** implementação iniciada em 10/12/2026 (D-08).

## 1. Desenho

1. **Biblioteca de textos de leitura** (`reading_texts`, PRD §5.2): título, conteúdo, autor, fonte, gênero, série,
   dificuldade, extensão (calculada) e habilidades. Textos DIDAX provisórios semeados (escritos pelo time) e textos da
   escola.
2. **Avaliação de leitura** = atividade de leitura (`reading_activities`): um texto da biblioteca, turmas, prazo,
   questões de compreensão opcionais e, no **teste de fluência** (2º ano, D-04/D-05), as listas de palavras e de
   pseudopalavras.
3. **Gravação → reconhecimento → alinhamento:** o aluno grava (até 90 s por parte); a fila chama o
   `SpeechRecognitionProvider` (palavras com tempo); o domínio alinha com o texto de referência por distância de edição
   de palavras (normalizada: caixa, acento e pontuação) e conta corretas, omissões, substituições e adições.
4. **Indicadores (PRD §5.4):** palavras corretas por minuto = (lidas − incorretas) / minutos; precisão = corretas /
   (corretas + erradas); expressividade estimada (D-12); compreensão (múltipla escolha corrigida na hora, resposta curta
   pelo professor).
5. **Perfil de leitor** (só no teste de fluência do 2º ano, D-05): Pré-leitor 1 a 4, Leitor iniciante e Leitor fluente,
   pelos cortes da tabela versionada (fonte: SME Curitiba 2023, adaptada do CAEd/PARC; "confirmar com o CAEd"). Pré-leitor
   1 a 3 são qualitativos: o sistema sugere e o professor confirma na revisão.
6. **Incerteza (PRD §5.5):** gravação curta ou silenciosa, baixa confiança do reconhecimento ou muitas palavras não
   reconhecidas marcam `needs_review`; o professor pode ajustar as contagens (registrado, RN-020).
7. **Áudio:** guardado cifrado, apagado em 90 dias (mesma regra da Fluência antiga), consultável pelo professor da
   turma e pelo próprio aluno (PRD §5.5).

## 2. Requisitos

| ID | Requisito |
|---|---|
| **FL-01** | `ReadingText` + biblioteca com busca e filtros; textos DIDAX semeados; textos da escola. |
| **FL-02** | `ReadingActivity` com texto, turmas, prazo, tipo (`leitura` ou `teste_fluencia`), listas do teste e questões. |
| **FL-03** | `ReadingAttempt` por aluno e parte; áudio no store `literacy-reading-audio`; tarefa `recognize` na fila. |
| **FL-04** | `SpeechRecognitionProvider` (palavras, início, fim, confiança); fake e adaptador compatível com OpenAI (`STT_API_KEY`, `STT_BASE_URL`, `STT_MODEL`). |
| **FL-05** | Alinhamento e contagens (domínio, determinístico, teste de tabela). |
| **FL-06** | Indicadores e expressividade estimada. |
| **FL-07** | Perfil de leitor do 2º ano pela tabela versionada; Pré-leitor 1-3 confirmado pelo professor. |
| **FL-08** | Compreensão: múltipla escolha automática; resposta curta corrigida pelo professor. |
| **FL-09** | Revisão: o professor ouve, ajusta contagens e perfil, publica; ajuste registrado. |
| **FL-10** | Histórico do aluno e relatório da atividade (tabela de indicadores). |
| **FL-11** | Front: aba "Fluência" no Letramento (biblioteca, atividades, relatório), gravação do aluno com microfone e
  revisão do professor com o áudio e o texto marcado. |
