# PRD — Módulo de Fluência Leitora (v1.0 Completa)

**Produto:** didax  
**Módulo:** Fluência Leitora (Anos Iniciais — 1º ao 5º ano do Ensino Fundamental)  
**Status:** Pronto para revisão técnica, jurídica/contratual e implantação  
**Premissa declarada pelo produto:** Compreensão oral/escrita fora do escopo v1; governança de dados/LGPD assumida como atendida por políticas e controles de plataforma (com requisitos mínimos de segurança e rastreabilidade documentados para evitar bloqueio em auditorias e contratos).

---

## 1. Resumo Executivo e Problema

Escolas e redes de ensino precisam avaliar a capacidade e a evolução de leitura em voz alta do 1º ao 5º ano com evidência verificável, sem depender exclusivamente de cronômetro manual nem de julgamento opaco de caixa-preta.

O módulo resolve isso com:
1. **Coleta padronizada de 60s** (com pré-checagem de ruído e flags de acessibilidade).
2. **Pipeline de IA com evidência por token** (ASR com *timestamps*, alinhamento fonético, extração acústica de prosódia 1–4 e motor determinístico de métricas).
3. **Revisão docente (*human-in-the-loop*)** sobre trechos ancorados no áudio, antes da consolidação.
4. **Classificação em 4 faixas** (*Pré-leitor*, *Leitor iniciante*, *Leitor em desenvolvimento*, *Leitor fluente*) com auditoria completa (`ai_draft` vs. `teacher_adjusted`).

---

## 2. Alinhamento Regulatório e Riscos de Escopo

* **BNCC (Língua Portuguesa — Anos Iniciais):** Itens versionados e mapeados por ano/habilidade (`EF01LP01–08`, `EF02LP01–04`/`EF12LP01`, `EF35LP01–05`).
* **Equidade linguística:** Separação explícita entre erro de decodificação e variação fonética regional (sotaques/oralidade).
* **Sem ranking punitivo:** Painéis priorizam evolução longitudinal, cobertura e agrupamentos pedagógicos.
* **Risco comercial assumido (ausência de compreensão no v1):** Editais ou redes que exigirem compreensão como trava de fluência devem receber aviso explícito de limitação de escopo v1 na proposta técnica.
* **Governança de dados/LGPD (premissa operacional):** Mesmo assumindo conformidade geral da plataforma, o módulo exige isolamento multi-tenant (`tenant_id`, `school_id`), criptografia em trânsito/repouso, TTL de expurgo de áudio e *opt-out* de treinamento de modelos externos com voz de menor.

---

## 3. Escopo (In / Out / Futuro)

### In-Scope (v1)
* Banco de textos versionado (`text_version_id` imutável) com contagem oficial de palavras e mapeamento BNCC.
* Coleta de áudio de 60s com verificação de SNR/ganho e suporte a modo *offline-first* (fila local até reconexão).
* Pipeline assíncrono de IA: VAD, ASR com *timestamps*, alinhamento fonético por token, extração acústica de prosódia (1–4).
* Cálculo determinístico de PPM, PCPM, precisão (%) e taxas de silabação, repetição, autocorreção e hesitação.
* Fila priorizada de revisão docente com *player* por *timestamp* e ajuste de tokens/prosódia.
* Classificação nas 4 faixas, *audit log*, histórico longitudinal e expurgo/anonimização via TTL.
* Controle de créditos/custos de IA por sessão e teto por turma/escola.

### Out-of-Scope (v1)
* Avaliação de compreensão oral ou escrita.
* Consolidação 100% automática sem possibilidade de revisão docente.
* Rankings públicos de alunos, turmas ou escolas.
* Suporte a idiomas fora de PT-BR.

### Futuro (v2+)
* Módulo opcional de compreensão literal/inferencial.
* Calibração automática de sotaques por microrregião com *calibration sets*.
* Integração direta com sistemas acadêmicos/SIGED externos via webhooks assinados.

---

## 4. Personas e RBAC

| Persona | Escopo de acesso | Ações permitidas | Restrições |
| :--- | :--- | :--- | :--- |
| **Aluno** | Sessão ativa | Ler texto em voz alta; repetir tentativa se `invalid_audio` | Não acessa histórico, notas, faixas ou áudio próprio |
| **Professor / Mediador** | Turmas vinculadas | Iniciar sessão, revisar *diff*, ouvir trechos, ajustar tokens/prosódia, consolidar | Não altera textos oficiais publicados nem exporta dados fora do escopo |
| **Coordenação / Gestão** | `school_id` / `tenant_id` | Ver cobertura, distribuição nas 4 faixas, evolução por janela, alertas de custo | Sem ranking punitivo; sem acesso irrestrito a áudio bruto se política bloquear |
| **Curadoria Pedagógica** | Backoffice | Criar, revisar, publicar e versionar textos e tabelas de limiares | Não pode mutar `text_version_id` já usado em sessão consolidada |
| **Admin / SecOps** | Plataforma | Configurar TTL, feature flags, *kill switch* de IA, quotas e auditoria | Acesso a logs técnicos mascarados (sem PII desnecessária) |

---

## 5. Especificação de Áudio, IA e Métricas

### 5.1 Padrão de Captura de Áudio
* **Formato preferencial:** Opus em OGG/WebM ou WAV PCM mono (fallback controlado).
* **Taxa de amostragem:** 16 kHz (mínimo) a 48 kHz, 1 canal (mono).
* **Duração:** Janela alvo de 60s de leitura + tolerância de conclusão da frase em curso (teto hard de captura, ex.: 120s).
* **Qualidade mínima:** SNR acima do limiar configurado (ex.: ≥ 15 dB) e ausência de *clipping* severo; caso contrário, `invalid_audio`.

### 5.2 Taxonomia de Tokens (Alinhamento Fonético)
Cada palavra esperada no texto recebe exatamente um estado primário na análise:
* `correct`: acerto de decodificação.
* `substitution`: troca por outra palavra.
* `omission`: omissão não recuperada.
* `insertion`: acréscimo indevido.
* `repetition`: repetição de palavra/trecho.
* `self_correction`: autocorreção em até 3s (não entra como erro bruto em PCPM).
* `syllabification`: silabação audível (registrada separadamente para diagnóstico).
* `hesitation`: pausa/bloqueio > 3s.

### 5.3 Fórmulas Determinísticas
* **Segundos efetivos (`elapsed_s`):** tempo entre primeira emissão válida e marcação de encerramento da janela (normalizado em 60s quando aplicável).
* **PPM:** `(total_tokens_read / elapsed_s) * 60`
* **Erros não corrigidos (`uncorrected_errors`):** `substitution + omission + insertion` (com regra configurável para `repetition` e `syllabification` por ano).
* **PCPM:** `((total_tokens_read - uncorrected_errors) / elapsed_s) * 60`
* **Precisão (%):** `(correct_tokens / total_tokens_read) * 100`

### 5.4 Tabela de Limiares e Precedência (v1 — Configurável por Rede)

| Faixa | Critério de cobertura e precisão | Prosódia / Ritmo | Regra de desempate e precedência |
| :--- | :--- | :--- | :--- |
| **Pré-leitor** | Cobertura `< 2` frases completas em 60s OU precisão `< 70%` OU `omission_rate` crítica | N/A ou 1 | Avaliada primeiro (trava de base) |
| **Leitor iniciante** | Precisão `70%–89%` OU alta `syllabification_rate` em 1º–2º ano | 1–2 | Precedência sobre *desenvolvimento* se silabação dominar a leitura |
| **Leitor em desenvolvimento** | Precisão `90%–94%` OU PCPM abaixo da meta da janela/ano | 1–3 | Inclui casos com `ai_confidence` baixa até revisão docente |
| **Leitor fluente** | Precisão `>= 95%`, PCPM `>= meta_ano_janela`, sem bloqueio de revisão | `>= 3` | Exige confirmação/ausência de veto docente |

> **Regra de ajuste parcial do docente:** Se o professor alterar apenas o nível de prosódia, o sistema recalcula a faixa sem apagar o `diff` de tokens; se alterar um token, recalcula PPM, PCPM, precisão e faixa em transação única, preservando `ai_draft` no histórico.

---

## 6. Máquina de Estados e Edge Cases

### 6.1 Estados da Sessão
`created` → `audio_validated` → `processing_ai` → `pending_teacher_review` → `teacher_adjusted` *(opcional)* → `consolidated` → `audio_purged`

Ramificações de exceção:
* `invalid_audio` (ruído, silêncio, arquivo corrompido) → permite nova tentativa sem consumir crédito de laudo consolidado.
* `failed_retryable` (timeout/erro de worker) → *retry* com *backoff* exponencial e *jitter*.
* `dead_letter` (esgotou tentativas) → envia para DLQ e notifica operação/docente para reprocessamento manual.
* `cancelled` / `expired` → descarta rascunho incompleto sem poluir séries históricas.

### 6.2 Edge Cases Obrigatórios de Sala de Aula
* **Voz dupla (mediador/colega soprando):** detector de sobreposição/diarização sinaliza `overlapping_speech` e prioriza revisão docente.
* **Salto de linha / leitura do título / recomeço:** alinhador usa programação dinâmica com janela de busca; leitura do título é isolada por `section_type: "title" | "body"`.
* **Queda de rede / fechamento de aba:** cliente salva *chunks* locais criptografados temporariamente e retoma upload por *idempotency_key*.
* **Aceite tácito (opcional por rede):** se `auto_consolidate_after_days` estiver habilitado e `ai_confidence >= threshold` sem *flags* críticas, consolida com marca `auto_consolidated_policy`; caso contrário, exige clique explícito.

---

## 7. Contratos Técnicos, Idempotência e Arquitetura

### 7.1 Endpoints Essenciais (REST)
* `POST /v1/fluency/sessions` — Cria sessão (`Idempotency-Key` obrigatória).
* `POST /v1/fluency/sessions/{id}/upload-url` — Gera URL assinada de upload com TTL.
* `POST /v1/fluency/sessions/{id}/complete-upload` — Confirma checksum e publica `FluencySessionCreated`.
* `GET /v1/fluency/sessions/{id}/review` — Retorna texto, tokens com `start_ms`/`end_ms`, prosódia sugerida e URL de reprodução segura.
* `PATCH /v1/fluency/sessions/{id}/review` — Salva ajustes do professor (`teacher_adjusted`), recalcula métricas e grava *audit log*.
* `POST /v1/fluency/sessions/{id}/consolidate` — Grava *snapshot* imutável (`consolidated`) e dispara evento de evolução.

### 7.2 Contrato de Evento de Saída do Worker (`FluencyAnalysisCompleted`)
```json
{
  "event_id": "evt_01J...",
  "idempotency_key": "sess_01J...:pipeline_v1",
  "session_id": "sess_01J...",
  "tenant_id": "ten_01",
  "school_id": "sch_42",
  "text_version_id": "txt_3ano_v4",
  "rubric_version": "prosody_v1",
  "model_pipeline_version": "asr_align_v1.3.0",
  "audio_quality": { "snr_db": 21.4, "valid": true, "flags": [] },
  "metrics": {
    "elapsed_s": 60,
    "ppm": 78.0,
    "pcpm": 72.0,
    "accuracy_pct": 92.3,
    "syllabification_rate": 0.05,
    "repetition_rate": 0.02,
    "self_correction_count": 2
  },
  "prosody": { "suggested_level": 3, "confidence": 0.86 },
  "classification": { "suggested_tier": "leitor_em_desenvolvimento", "needs_priority_review": true },
  "tokens": [
    { "index": 0, "expected": "A", "status": "correct", "start_ms": 120, "end_ms": 260, "confidence": 0.99 }
  ]
}


7.3 Modelos de Dados (Resumo — MongoDB / Documental)
fluency_texts: _id, tenant_id, grade, bncc_codes, version, status, body, word_count, created_at.

fluency_sessions: _id, tenant_id, school_id, class_id, student_ref, window_id, text_version_id, accessibility_flags, state, idempotency_key, audio_meta, ai_draft, final_snapshot, credit_ledger_ref, purge_at.

fluency_audit_logs: _id, session_id, actor_id, actor_role, action, before, after, timestamp.

7.4 Créditos, Custos e Resiliência
Reserva e estorno de créditos: reservar estimativa na criação; liquidar no consolidated; estornar automaticamente em invalid_audio ou dead_letter.

Teto operacional: alerta em 80% e bloqueio configurável em 100% do orçamento de IA por turma/escola/janela.

Kill switch: flag para desativar IA e manter apenas coleta/fila sem derrubar o restante do portal.

8. UX do HITL, Rollout, KPIs e Critérios de Aceite
8.1 UX de Revisão Docente (Meta ≤ 60s)
Destaque visual apenas nos tokens com confidence < limiar ou flags (overlapping_speech, syllabification, substitution).

Atalhos de teclado para play/pause do trecho, alternar status e avançar para a próxima divergência.

Modo "revisão rápida" para turmas com alta concordância e fila priorizada para casos críticos.

8.2 Plano de Rollout
Fase 0 — Shadow mode: IA roda em paralelo a avaliações piloto; sem exibir faixa automática ao docente.

Fase 1 — Piloto controlado (1–3 escolas): HITL obrigatório em 100% das sessões; calibração de limiares e sotaques.

Fase 2 — Expansão por janela: liberação gradual por rede com monitoramento de custo, latência e taxa de ajuste.

8.3 KPIs e Metas
Áudio válido na 1ª tentativa: ≥ 85%.

Latência P95 do pipeline (upload → pending_teacher_review): ≤ 60s.

Concordância IA × Docente (faixa final): ≥ 85%.

Tempo médio de revisão docente: ≤ 60s.

Taxa de expurgo no prazo (audio_purged): 100%.

8.4 Critérios de Aceite (Resumo QA)
Dado um áudio com SNR abaixo do limiar, quando o upload for concluído, então a sessão deve ir para invalid_audio e não consumir crédito definitivo.

Dado um FluencyAnalysisCompleted duplicado com mesma idempotency_key, quando o consumidor processar, então não deve duplicar tokens, créditos nem logs.

Dado um ajuste docente em PATCH /review, quando salvo, então PPM, PCPM, precisão e faixa devem refletir o novo estado e manter ai_draft intacto na trilha de auditoria.

Dado uma sessão consolidada com purge_at vencido, quando o job de retenção executar, então o binário de áudio deve ser removido mantendo métricas e histórico longitudinal.