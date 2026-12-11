import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";

import * as api from "../api/literacy.js";
import "../components/literacy/Literacy.css";
import { PanelError, PanelLoading } from "../components/PanelState.jsx";
import { TabPanel, Tabs } from "../components/Tabs.jsx";
import { Banner, Chip } from "../components/ui.jsx";
import { useAsync } from "../hooks/useAsync.js";
import { useDocumentTitle } from "../hooks/useDocumentTitle.js";
import { useRole } from "../hooks/useRole.jsx";
import { HandwritingPages } from "../components/literacy/TranscriptionCheck.jsx";
import { highlightEvidence, wordDiff } from "../lib/literacy.js";
import { nextReview } from "../lib/correctionQueue.js";
import "./ModulePages.css";

const lines = (arr) => (arr ?? []).join("\n");
const toList = (text) =>
  text
    .split("\n")
    .map((s) => s.trim())
    .filter(Boolean);

/** Rascunho editável da revisão a partir da correção. */
function draftFrom(result) {
  return {
    criteria: result.final.criteria.map((c) => ({
      key: c.key,
      level_code: c.level_code,
      feedback: c.feedback,
      keep: c.evidence.map((_, i) => i),
    })),
    strengths: lines(result.final.strengths),
    difficulties: lines(result.final.difficulties),
    next_steps: lines(result.final.next_steps),
    rewrite_guidance: result.final.rewrite_guidance,
    teacher_comment: result.teacher_comment,
  };
}

function bodyFrom(draft) {
  return {
    criteria: draft.criteria.map((c) => ({
      key: c.key,
      level_code: c.level_code,
      feedback: c.feedback,
      keep_evidence: c.keep,
    })),
    strengths: toList(draft.strengths),
    difficulties: toList(draft.difficulties),
    next_steps: toList(draft.next_steps),
    rewrite_guidance: draft.rewrite_guidance,
    teacher_comment: draft.teacher_comment,
  };
}

/**
 * Revisão docente (SPEC-023 Entrega I). A IA sugere; o professor troca níveis,
 * edita textos e remove evidências; a nota é recalculada no servidor; nada vai
 * ao aluno antes de "Publicar". Depois de publicada, só revisão com motivo.
 */
export default function LiteracyReviewPage() {
  const { id } = useParams();
  const { href, readOnly } = useRole();
  const { data, error, loading, reload } = useAsync(
    (signal) => api.getResult(id, signal),
    { deps: [id] },
  );
  const navigate = useNavigate();
  const queue = useAsync(
    (signal) =>
      readOnly ? Promise.resolve({ items: [] }) : api.pendingReviews(signal),
    { deps: [id, readOnly] },
  );
  const [view, setView] = useState(null);
  const [draft, setDraft] = useState(null);
  const [tab, setTab] = useState(null);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [failure, setFailure] = useState("");
  const [reason, setReason] = useState("");
  useEffect(() => {
    if (data) {
      setView(data);
      setDraft(draftFrom(data.result));
    }
  }, [data]);
  useDocumentTitle(
    view ? `Correção · ${view.submission.student_name}` : "Correção",
  );

  const quotes = useMemo(() => {
    if (!view) return [];
    const crit = view.result.final.criteria;
    // A aba aberta destaca no texto os trechos daquele critério; "Feedback geral", todos.
    const focus = crit.some((c) => c.key === tab)
      ? tab
      : crit.length && !tab
        ? crit[0].key
        : null;
    const pick = focus ? crit.filter((c) => c.key === focus) : crit;
    return pick.flatMap((c) => c.evidence.map((e) => e.quote));
  }, [view, tab]);

  if (error) return <PanelError error={error} onRetry={reload} />;
  if (loading || !view || !draft)
    return <PanelLoading rows={6} label="Carregando correção…" />;

  const r = view.result;
  const published = r.review_status === "published";
  const editable = !readOnly && !published;
  const parts = highlightEvidence(view.version.content, quotes);
  const levelsOf = (key) =>
    view.rubric.criteria.find((c) => c.key === key)?.levels ?? [];
  const setCrit = (i, patch) =>
    setDraft({
      ...draft,
      criteria: draft.criteria.map((c, j) =>
        j === i ? { ...c, ...patch } : c,
      ),
    });
  // Um critério por aba, mais o feedback geral; "(ajustado)" quando o professor mudou o nível da IA.
  const aiLevel = (key) =>
    r.ai_output?.criteria.find((x) => x.key === key)?.level_code;
  const tabs = [
    ...r.final.criteria.map((c, i) => ({
      id: c.key,
      label:
        !r.manual &&
        aiLevel(c.key) &&
        aiLevel(c.key) !== draft.criteria[i].level_code
          ? `${c.name} (ajustado)`
          : c.name,
    })),
    { id: "geral", label: "Feedback geral" },
  ];
  const current = tabs.some((t) => t.id === tab) ? tab : tabs[0].id;
  const ci = r.final.criteria.findIndex((c) => c.key === current);
  const nextTab = tabs[tabs.findIndex((t) => t.id === current) + 1];

  const run = async (fn, ok) => {
    setBusy(true);
    setFailure("");
    setNotice("");
    try {
      const v = await fn();
      setView(v);
      setDraft(draftFrom(v.result));
      setNotice(ok);
    } catch (err) {
      setFailure(err.userMessage || err.message);
    } finally {
      setBusy(false);
    }
  };
  const saveReview = () =>
    run(
      () => api.reviewResult(id, bodyFrom(draft)),
      "Revisão salva. A nota foi recalculada.",
    );
  const next = nextReview(queue.data?.items ?? [], id, view.activity.id);
  const queueHref = href("/letramento/producao-textual?aba=pendentes");
  // Publica e segue na fila: a próxima correção (mesma atividade primeiro) ou a fila.
  const publish = async (goNext) => {
    setBusy(true);
    setFailure("");
    setNotice("");
    try {
      await api.reviewResult(id, bodyFrom(draft));
      await api.publishResult(id);
      navigate(
        goNext && next
          ? href(`/letramento/producao-textual/correcoes/${next}`)
          : queueHref,
      );
    } catch (err) {
      setFailure(err.userMessage || err.message);
      setBusy(false);
    }
  };
  const revise = () =>
    run(
      () => api.reviseResult(id, { ...bodyFrom(draft), reason }),
      "Revisão registrada com o motivo.",
    );

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link
          to={
            published || readOnly
              ? href(
                  `/letramento/producao-textual/atividades/${view.activity.id}`,
                )
              : queueHref
          }
        >
          ←{" "}
          {published || readOnly
            ? view.activity.prompt.title
            : "Correções pendentes"}
        </Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">
            {view.submission.student_name || "Produção"}
          </h1>
          <p className="page-head__subtitle lit-card__chips">
            <Chip tone={published ? "teal" : "neutral"}>
              {published
                ? "Publicada"
                : r.manual
                  ? "Sua correção, falta publicar"
                  : "Aguardando sua aprovação"}
            </Chip>
            <span className="lit-muted">
              Versão {r.version_number} · rubrica “{view.rubric.name}” v
              {r.rubric_version} ·{" "}
              {r.enem_total != null
                ? `${r.enem_total} / 1000 (estimativa)`
                : `nota ${r.score?.toFixed(1).replace(".", ",")}`}
            </span>
            {r.enem_mode && (
              <Link
                className="lit-link"
                to={href(
                  `/letramento/redacao-enem/alunos/${view.submission.student_id}`,
                )}
              >
                Evolução ENEM do aluno
              </Link>
            )}
          </p>
        </div>
      </header>
      {r.needs_attention && (
        <Banner tone="info">
          Pede atenção: {r.attention_reasons.join("; ")}.
        </Banner>
      )}
      {notice && (
        <Banner tone="success" onClose={() => setNotice("")}>
          {notice}
        </Banner>
      )}
      {failure && (
        <Banner tone="error" onClose={() => setFailure("")}>
          {failure}
        </Banner>
      )}
      {!published && !r.manual && (
        <p className="cq-intro">
          <strong>A IA corrigiu esta redação.</strong> Confira os níveis e o
          feedback: se estiver de acordo, aprove; se não, ajuste antes. O aluno
          só vê depois que você aprovar.
        </p>
      )}
      {r.manual && (
        <p className="lit-ai-note">Correção feita pelo professor, sem IA.</p>
      )}

      <div className="mc-head">
        <Tabs
          tabs={tabs}
          active={current}
          onChange={setTab}
          idPrefix="rv"
          label="Critérios da correção"
        />
      </div>

      <div className="lit-review">
        <section className="lit-review__text" aria-label="Texto do aluno">
          <h2 className="lit-h3">
            Texto{" "}
            {ci >= 0
              ? `(trechos de ${r.final.criteria[ci].name})`
              : "(todos os trechos usados)"}
          </h2>
          <p className="lit-text">
            {parts.map((p, i) =>
              p.marks.length ? (
                <mark key={i} className="lit-mark">
                  {p.text}
                </mark>
              ) : (
                <span key={i}>{p.text}</span>
              ),
            )}
          </p>
          {view.submission.input_type === "handwritten" && (
            <>
              <details className="lit-details">
                <summary>Fotos da redação</summary>
                <HandwritingPages
                  submissionId={view.submission.id}
                  count={view.submission.file_count}
                />
              </details>
              {view.submission.transcription &&
                view.submission.transcription.trim() !==
                  view.version.content.trim() && (
                  <details
                    className="lit-details"
                    open={view.submission.needs_review}
                  >
                    <summary>
                      Diferença entre a leitura da IA e o texto validado
                      {view.submission.needs_review ? " (muito editado)" : ""}
                    </summary>
                    <p className="lit-text lit-diff">
                      {wordDiff(
                        view.submission.transcription,
                        view.version.content,
                      ).map((p, i) =>
                        p.type === "same" ? (
                          <span key={i}>{p.text}</span>
                        ) : p.type === "add" ? (
                          <ins key={i} className="lit-ins">
                            {p.text}
                          </ins>
                        ) : (
                          <del key={i} className="lit-del">
                            {p.text}
                          </del>
                        ),
                      )}
                    </p>
                  </details>
                )}
            </>
          )}
        </section>

        <TabPanel
          idPrefix="rv"
          id={current}
          className="lit-review__panel mc-tabpanel"
        >
          {ci >= 0 ? (
            (() => {
              const c = r.final.criteria[ci];
              const d = draft.criteria[ci];
              const ai = r.ai_output?.criteria.find((x) => x.key === c.key);
              return (
                <fieldset
                  className="lit-crit mc-panel"
                  disabled={readOnly || busy}
                >
                  <legend className="sr-only">{c.name}</legend>
                  <div
                    className="mc-levels"
                    role="radiogroup"
                    aria-label={`Nível em ${c.name}`}
                  >
                    {levelsOf(c.key).map((l) => (
                      <label key={l.code} className="mc-level">
                        <input
                          type="radio"
                          name={`rv-${c.key}`}
                          value={l.code}
                          checked={d.level_code === l.code}
                          onChange={() => setCrit(ci, { level_code: l.code })}
                        />
                        <span className="mc-level__label">
                          {l.label}
                          {!r.manual && ai?.level_code === l.code && (
                            <span className="mc-level__ai">Sugestão da IA</span>
                          )}
                        </span>
                        {l.descriptor && (
                          <span className="mc-level__desc">{l.descriptor}</span>
                        )}
                      </label>
                    ))}
                  </div>
                  {!r.manual && c.justification && (
                    <p className="lit-muted">
                      Por que a IA escolheu: {c.justification}
                    </p>
                  )}
                  {!r.manual && c.confidence != null && c.confidence < 0.6 && (
                    <Chip tone="amber">Confiança baixa</Chip>
                  )}
                  <label className="field">
                    <span className="field__label">Feedback para o aluno</span>
                    <textarea
                      className="textarea"
                      rows={3}
                      value={d.feedback}
                      onChange={(e) =>
                        setCrit(ci, { feedback: e.target.value })
                      }
                    />
                  </label>
                  {c.evidence.length > 0 && (
                    <div className="mc-evidence">
                      <span className="field__label">
                        Trechos que justificam (destacados no texto)
                      </span>
                      {c.evidence.map((e, k) => (
                        <label key={k} className="lit-check">
                          <input
                            type="checkbox"
                            checked={d.keep.includes(k)}
                            onChange={(ev) =>
                              setCrit(ci, {
                                keep: ev.target.checked
                                  ? [...d.keep, k].sort()
                                  : d.keep.filter((x) => x !== k),
                              })
                            }
                          />
                          <span>
                            “{e.quote}”{" "}
                            <span className="lit-muted">{e.comment}</span>
                          </span>
                        </label>
                      ))}
                    </div>
                  )}
                </fieldset>
              );
            })()
          ) : (
            <fieldset className="lit-crit mc-panel" disabled={readOnly || busy}>
              <legend className="sr-only">Feedback geral</legend>
              <label className="field">
                <span className="field__label">
                  O que ficou bom (um por linha)
                </span>
                <textarea
                  className="textarea"
                  rows={3}
                  value={draft.strengths}
                  onChange={(e) =>
                    setDraft({ ...draft, strengths: e.target.value })
                  }
                />
              </label>
              <label className="field">
                <span className="field__label">
                  Dificuldades (um por linha)
                </span>
                <textarea
                  className="textarea"
                  rows={3}
                  value={draft.difficulties}
                  onChange={(e) =>
                    setDraft({ ...draft, difficulties: e.target.value })
                  }
                />
              </label>
              <label className="field">
                <span className="field__label">
                  Próximos passos (um por linha)
                </span>
                <textarea
                  className="textarea"
                  rows={3}
                  value={draft.next_steps}
                  onChange={(e) =>
                    setDraft({ ...draft, next_steps: e.target.value })
                  }
                />
              </label>
              <label className="field">
                <span className="field__label">Orientação para reescrever</span>
                <textarea
                  className="textarea"
                  rows={2}
                  value={draft.rewrite_guidance}
                  onChange={(e) =>
                    setDraft({ ...draft, rewrite_guidance: e.target.value })
                  }
                />
              </label>
              <label className="field">
                <span className="field__label">
                  Recado do professor (opcional)
                </span>
                <textarea
                  className="textarea"
                  rows={2}
                  value={draft.teacher_comment}
                  onChange={(e) =>
                    setDraft({ ...draft, teacher_comment: e.target.value })
                  }
                />
              </label>
            </fieldset>
          )}
          {nextTab && (
            <button
              type="button"
              className="btn btn--ghost mc-next"
              onClick={() => setTab(nextTab.id)}
            >
              Próximo: {nextTab.label.replace(" (ajustado)", "")}
            </button>
          )}

          {!readOnly && !published && (
            <div className="lit-actions">
              <button
                type="button"
                className="btn btn--primary"
                onClick={() => publish(Boolean(next))}
                disabled={busy}
              >
                {busy
                  ? "Publicando…"
                  : next
                    ? "Aprovar e corrigir a próxima"
                    : "Aprovar e publicar"}
              </button>
              {next && (
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={() => publish(false)}
                  disabled={busy}
                >
                  Aprovar e voltar à lista
                </button>
              )}
              <button
                type="button"
                className="btn btn--ghost"
                onClick={saveReview}
                disabled={busy || !editable}
              >
                Salvar ajustes sem publicar
              </button>
            </div>
          )}
          {!readOnly && published && (
            <div className="lit-crit">
              <label className="field">
                <span className="field__label">
                  Motivo da revisão (obrigatório)
                </span>
                <input
                  className="input"
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                  maxLength={300}
                />
              </label>
              <button
                type="button"
                className="btn btn--primary"
                onClick={revise}
                disabled={busy || !reason.trim()}
              >
                Registrar revisão
              </button>
              {r.revisions?.length > 0 && (
                <ul className="lit-list">
                  {r.revisions.map((rv, i) => (
                    <li key={i}>
                      {new Date(rv.at).toLocaleString("pt-BR")}: {rv.reason}{" "}
                      (nota {rv.score_before.toFixed(1)} →{" "}
                      {rv.score_after.toFixed(1)})
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </TabPanel>
      </div>
    </div>
  );
}
