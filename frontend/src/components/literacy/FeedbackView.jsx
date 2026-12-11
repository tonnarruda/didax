import { MASTERY_LABELS, highlightEvidence } from "../../lib/literacy.js";
import EnemScores from "./EnemScores.jsx";

/**
 * Feedback publicado (SPEC-023 RV-06): nível (e nota do 6º ano em diante,
 * quando vier), pontos positivos, o que melhorar com o trecho do texto,
 * próximos passos e orientação de reescrita. Aviso fixo de IA revisada (RV-07).
 */
export default function FeedbackView({ result, text }) {
  const f = result.final;
  const quotes = f.criteria.flatMap((c) => c.evidence.map((e) => e.quote));
  const parts = text ? highlightEvidence(text, quotes) : null;
  return (
    <section className="lit-feedback" aria-label="Feedback da produção">
      <p className="lit-ai-note">
        {result.manual
          ? 'Correção feita pelo professor.'
          : 'Correção sugerida com apoio de IA e revisada pelo professor.'}
      </p>
      {result.enem_mode ? (
        <EnemScores result={result} />
      ) : (
        <div className="lit-feedback__head">
          <span className="lit-mastery">
            {MASTERY_LABELS[result.mastery_level] ?? result.mastery_level}
          </span>
          {result.score != null && (
            <span className="lit-score">
              Nota {result.score.toFixed(1).replace(".", ",")}
            </span>
          )}
        </div>
      )}
      {result.teacher_comment && (
        <blockquote className="lit-teacher-comment">
          <strong>Recado do professor:</strong> {result.teacher_comment}
        </blockquote>
      )}
      {f.strengths.length > 0 && (
        <div>
          <h3 className="lit-h3">O que ficou bom</h3>
          <ul className="lit-list">
            {f.strengths.map((x) => (
              <li key={x}>{x}</li>
            ))}
          </ul>
        </div>
      )}
      <div>
        <h3 className="lit-h3">Por critério</h3>
        <ul className="lit-criteria">
          {f.criteria.map((c) => (
            <li key={c.key} className="lit-criteria__item">
              <div className="lit-criteria__head">
                <strong>{c.name}</strong>
                <span className="lit-level">{c.level_label}</span>
              </div>
              {c.feedback && <p className="lit-criteria__text">{c.feedback}</p>}
              {c.evidence.map((e, i) => (
                <p key={i} className="lit-quote">
                  “{e.quote}” <span className="lit-muted">{e.comment}</span>
                </p>
              ))}
            </li>
          ))}
        </ul>
      </div>
      {f.next_steps.length > 0 && (
        <div>
          <h3 className="lit-h3">Próximos passos</h3>
          <ul className="lit-list">
            {f.next_steps.map((x) => (
              <li key={x}>{x}</li>
            ))}
          </ul>
        </div>
      )}
      {f.rewrite_guidance && (
        <div>
          <h3 className="lit-h3">Para reescrever</h3>
          <p className="lit-criteria__text">{f.rewrite_guidance}</p>
        </div>
      )}
      {parts && (
        <details className="lit-details">
          <summary>Ver meu texto com os trechos comentados</summary>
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
        </details>
      )}
    </section>
  );
}
