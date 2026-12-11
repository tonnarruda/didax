import { useState } from "react";
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";

import * as api from "../api/literacy.js";
import "../components/literacy/Literacy.css";
import { PanelError, PanelLoading } from "../components/PanelState.jsx";
import { HandwritingPages } from "../components/literacy/TranscriptionCheck.jsx";
import { TabPanel, Tabs } from "../components/Tabs.jsx";
import { Banner } from "../components/ui.jsx";
import { useAsync } from "../hooks/useAsync.js";
import { useDocumentTitle } from "../hooks/useDocumentTitle.js";
import { useRole } from "../hooks/useRole.jsx";
import { genreLabel, gradeLabel } from "../lib/literacy.js";
import "./ModulePages.css";

const toList = (text) =>
  text
    .split("\n")
    .map((s) => s.trim())
    .filter(Boolean);

/**
 * Correção manual (D-19): o professor lê a redação (ou a foto) e escolhe o
 * nível de cada critério da rubrica da atividade, com feedback. A nota é
 * calculada no servidor, pela mesma rubrica da correção com IA.
 */
export default function ManualCorrectionPage() {
  const { submissionId } = useParams();
  const { href } = useRole();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const noCredit = params.get("motivo") === "sem-credito";
  const { data, error, loading, reload } = useAsync(
    (signal) => api.getManualForm(submissionId, signal),
    { deps: [submissionId] },
  );
  const [levels, setLevels] = useState({});
  const [feedback, setFeedback] = useState({});
  const [general, setGeneral] = useState({
    strengths: "",
    difficulties: "",
    next_steps: "",
    rewrite_guidance: "",
    teacher_comment: "",
  });
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState("");
  const [tried, setTried] = useState(false);
  const [tab, setTab] = useState(null);
  useDocumentTitle(
    data ? `Correção · ${data.submission.student_name}` : "Correção",
  );
  const queueHref = href("/letramento/producao-textual?aba=pendentes");

  if (error) return <PanelError error={error} onRetry={reload} />;
  if (loading || !data)
    return <PanelLoading rows={6} label="Abrindo a redação…" />;

  const { submission: s, activity: a, rubric, text } = data;
  const missing = rubric.criteria.filter((c) => !levels[c.key]);
  // Um critério por aba, mais o feedback geral; "✓" quando o nível já foi escolhido.
  const tabs = [
    ...rubric.criteria.map((c) => ({
      id: c.key,
      label: levels[c.key] ? `${c.name} ✓` : c.name,
    })),
    { id: "geral", label: "Feedback geral" },
  ];
  const current = tabs.some((t) => t.id === tab) ? tab : tabs[0].id;
  const crit = rubric.criteria.find((c) => c.key === current);
  const nextTab = tabs[tabs.findIndex((t) => t.id === current) + 1];
  const save = async (publish) => {
    setTried(true);
    if (missing.length) {
      setTab(missing[0].key);
      setFailure(
        `Escolha o nível de ${missing.length === 1 ? "um critério que faltou" : `${missing.length} critérios que faltaram`}: ${missing.map((c) => c.name).join(", ")}.`,
      );
      return;
    }
    setBusy(true);
    setFailure("");
    try {
      await api.saveManualAssessment(s.id, {
        criteria: rubric.criteria.map((c) => ({
          key: c.key,
          level_code: levels[c.key],
          feedback: feedback[c.key] ?? "",
        })),
        strengths: toList(general.strengths),
        difficulties: toList(general.difficulties),
        next_steps: toList(general.next_steps),
        rewrite_guidance: general.rewrite_guidance,
        teacher_comment: general.teacher_comment,
        publish,
      });
      navigate(queueHref);
    } catch (err) {
      setFailure(err.userMessage || err.message);
      setBusy(false);
    }
  };

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={queueHref}>← Correções pendentes</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{s.student_name || "Aluno"}</h1>
          <p className="page-head__subtitle">
            {a.prompt.title} · {gradeLabel(a.prompt.grade)} ·{" "}
            {genreLabel(a.prompt.genre)} · correção manual
          </p>
        </div>
      </header>
      {noCredit && (
        <Banner tone="info">
          Você está sem créditos de IA, então esta correção é manual. Escolha o
          nível de cada critério e escreva o feedback.
        </Banner>
      )}
      {failure && (
        <Banner tone="error" onClose={() => setFailure("")}>
          {failure}
        </Banner>
      )}

      <div className="mc-head">
        <Tabs
          tabs={tabs}
          active={current}
          onChange={setTab}
          idPrefix="mc"
          label="Critérios da rubrica"
        />
        <p className="mc-progress">
          {rubric.criteria.length - missing.length} de {rubric.criteria.length}{" "}
          critérios com nível escolhido
        </p>
      </div>

      <div className="lit-review">
        <section className="lit-review__text" aria-label="Redação do aluno">
          <h2 className="lit-h3">Redação</h2>
          {text ? (
            <p className="lit-text">{text}</p>
          ) : (
            <p className="lit-muted">
              {s.no_text
                ? "O aluno saiu da página sem escrever nada."
                : "Redação entregue por foto."}
            </p>
          )}
          {s.input_type === "handwritten" && s.file_count > 0 && (
            <details className="lit-details" open={!text}>
              <summary>Fotos da redação</summary>
              <HandwritingPages submissionId={s.id} count={s.file_count} />
            </details>
          )}
        </section>

        <TabPanel
          idPrefix="mc"
          id={current}
          className="lit-review__panel mc-tabpanel"
        >
          {current === "geral" ? (
            <fieldset className="lit-crit mc-panel" disabled={busy}>
              <legend className="sr-only">Feedback geral</legend>
              {[
                ["strengths", "O que ficou bom (um por linha)"],
                ["difficulties", "O que melhorar (um por linha)"],
                ["next_steps", "Próximos passos (um por linha)"],
                ["rewrite_guidance", "Orientação para reescrever"],
                ["teacher_comment", "Recado do professor (opcional)"],
              ].map(([k, label]) => (
                <label key={k} className="field">
                  <span className="field__label">{label}</span>
                  <textarea
                    className="textarea"
                    rows={2}
                    value={general[k]}
                    onChange={(e) =>
                      setGeneral({ ...general, [k]: e.target.value })
                    }
                  />
                </label>
              ))}
            </fieldset>
          ) : (
            <fieldset
              className={`lit-crit mc-panel${tried && !levels[crit.key] ? " lit-crit--missing" : ""}`}
              disabled={busy}
            >
              <legend className="sr-only">{crit.name}</legend>
              {crit.description && (
                <p className="lit-muted">{crit.description}</p>
              )}
              <div
                className="mc-levels"
                role="radiogroup"
                aria-label={`Nível em ${crit.name}`}
              >
                {crit.levels.map((l) => (
                  <label key={l.code} className="mc-level">
                    <input
                      type="radio"
                      name={`lvl-${crit.key}`}
                      value={l.code}
                      checked={levels[crit.key] === l.code}
                      onChange={() =>
                        setLevels({ ...levels, [crit.key]: l.code })
                      }
                    />
                    <span className="mc-level__label">{l.label}</span>
                    {l.descriptor && (
                      <span className="mc-level__desc">{l.descriptor}</span>
                    )}
                  </label>
                ))}
              </div>
              <label className="field">
                <span className="field__label">
                  Feedback para o aluno (opcional)
                </span>
                <textarea
                  className="textarea"
                  rows={2}
                  value={feedback[crit.key] ?? ""}
                  onChange={(e) =>
                    setFeedback({ ...feedback, [crit.key]: e.target.value })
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
              Próximo: {nextTab.label.replace(" ✓", "")}
            </button>
          )}
          <div className="lit-actions">
            <button
              type="button"
              className="btn btn--primary"
              onClick={() => save(true)}
              disabled={busy}
            >
              {busy ? "Publicando…" : "Publicar para o aluno"}
            </button>
            <button
              type="button"
              className="btn btn--ghost"
              onClick={() => save(false)}
              disabled={busy}
            >
              Salvar sem publicar
            </button>
          </div>
        </TabPanel>
      </div>
    </div>
  );
}
