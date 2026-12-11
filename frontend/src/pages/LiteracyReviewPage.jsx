import { useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import '../components/literacy/Literacy.css'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { HandwritingPages } from '../components/literacy/TranscriptionCheck.jsx'
import { highlightEvidence, wordDiff } from '../lib/literacy.js'
import './ModulePages.css'

const lines = (arr) => (arr ?? []).join('\n')
const toList = (text) =>
  text
    .split('\n')
    .map((s) => s.trim())
    .filter(Boolean)

/** Rascunho editável da revisão a partir da correção. */
function draftFrom(result) {
  return {
    criteria: result.final.criteria.map((c) => ({ key: c.key, level_code: c.level_code, feedback: c.feedback, keep: c.evidence.map((_, i) => i) })),
    strengths: lines(result.final.strengths),
    difficulties: lines(result.final.difficulties),
    next_steps: lines(result.final.next_steps),
    rewrite_guidance: result.final.rewrite_guidance,
    teacher_comment: result.teacher_comment,
  }
}

function bodyFrom(draft) {
  return {
    criteria: draft.criteria.map((c) => ({ key: c.key, level_code: c.level_code, feedback: c.feedback, keep_evidence: c.keep })),
    strengths: toList(draft.strengths),
    difficulties: toList(draft.difficulties),
    next_steps: toList(draft.next_steps),
    rewrite_guidance: draft.rewrite_guidance,
    teacher_comment: draft.teacher_comment,
  }
}

/**
 * Revisão docente (SPEC-023 Entrega I). A IA sugere; o professor troca níveis,
 * edita textos e remove evidências; a nota é recalculada no servidor; nada vai
 * ao aluno antes de "Publicar". Depois de publicada, só revisão com motivo.
 */
export default function LiteracyReviewPage() {
  const { id } = useParams()
  const { href, readOnly } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.getResult(id, signal), { deps: [id] })
  const [view, setView] = useState(null)
  const [draft, setDraft] = useState(null)
  const [focus, setFocus] = useState(null)
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [failure, setFailure] = useState('')
  const [reason, setReason] = useState('')
  useEffect(() => {
    if (data) {
      setView(data)
      setDraft(draftFrom(data.result))
    }
  }, [data])
  useDocumentTitle(view ? `Correção · ${view.submission.student_name}` : 'Correção')

  const quotes = useMemo(() => {
    if (!view) return []
    const crit = view.result.final.criteria
    const pick = focus ? crit.filter((c) => c.key === focus) : crit
    return pick.flatMap((c) => c.evidence.map((e) => e.quote))
  }, [view, focus])

  if (error) return <PanelError error={error} onRetry={reload} />
  if (loading || !view || !draft) return <PanelLoading rows={6} label="Carregando correção…" />

  const r = view.result
  const published = r.review_status === 'published'
  const editable = !readOnly && !published
  const parts = highlightEvidence(view.version.content, quotes)
  const levelsOf = (key) => view.rubric.criteria.find((c) => c.key === key)?.levels ?? []
  const setCrit = (i, patch) => setDraft({ ...draft, criteria: draft.criteria.map((c, j) => (j === i ? { ...c, ...patch } : c)) })

  const run = async (fn, ok) => {
    setBusy(true)
    setFailure('')
    setNotice('')
    try {
      const v = await fn()
      setView(v)
      setDraft(draftFrom(v.result))
      setNotice(ok)
    } catch (err) {
      setFailure(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  const saveReview = () => run(() => api.reviewResult(id, bodyFrom(draft)), 'Revisão salva. A nota foi recalculada.')
  const publish = () =>
    run(async () => {
      await api.reviewResult(id, bodyFrom(draft))
      return api.publishResult(id)
    }, 'Correção publicada para o aluno.')
  const revise = () => run(() => api.reviseResult(id, { ...bodyFrom(draft), reason }), 'Revisão registrada com o motivo.')

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={href(`/letramento/producao-textual/atividades/${view.activity.id}`)}>← {view.activity.prompt.title}</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{view.submission.student_name || 'Produção'}</h1>
          <p className="page-head__subtitle lit-card__chips">
            <Chip tone={published ? 'teal' : 'neutral'}>{published ? 'Publicada' : 'Aguardando revisão'}</Chip>
            <span className="lit-muted">
              Versão {r.version_number} · rubrica “{view.rubric.name}” v{r.rubric_version} ·{' '}
              {r.enem_total != null ? `${r.enem_total} / 1000 (estimativa)` : `nota ${r.score?.toFixed(1).replace('.', ',')}`}
            </span>
            {r.enem_mode && (
              <Link className="lit-link" to={href(`/letramento/redacao-enem/alunos/${view.submission.student_id}`)}>
                Evolução ENEM do aluno
              </Link>
            )}
          </p>
        </div>
      </header>
      {r.needs_attention && (
        <Banner tone="info">
          Pede atenção: {r.attention_reasons.join('; ')}.
        </Banner>
      )}
      {notice && (
        <Banner tone="success" onClose={() => setNotice('')}>
          {notice}
        </Banner>
      )}
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
      )}
      <p className="lit-ai-note">Correção sugerida com apoio de IA. Revise antes de publicar: o aluno só vê depois disso.</p>

      <div className="lit-review">
        <section className="lit-review__text" aria-label="Texto do aluno">
          <h2 className="lit-h3">Texto {focus ? '(evidências do critério escolhido)' : '(todas as evidências)'}</h2>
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
          {view.submission.input_type === 'handwritten' && (
            <>
              <details className="lit-details">
                <summary>Fotos da redação</summary>
                <HandwritingPages submissionId={view.submission.id} count={view.submission.file_count} />
              </details>
              {view.submission.transcription && view.submission.transcription.trim() !== view.version.content.trim() && (
                <details className="lit-details" open={view.submission.needs_review}>
                  <summary>Diferença entre a leitura da IA e o texto validado{view.submission.needs_review ? ' (muito editado)' : ''}</summary>
                  <p className="lit-text lit-diff">
                    {wordDiff(view.submission.transcription, view.version.content).map((p, i) =>
                      p.type === 'same' ? <span key={i}>{p.text}</span> : p.type === 'add' ? <ins key={i} className="lit-ins">{p.text}</ins> : <del key={i} className="lit-del">{p.text}</del>,
                    )}
                  </p>
                </details>
              )}
            </>
          )}
        </section>

        <section className="lit-review__panel" aria-label="Critérios">
          {r.final.criteria.map((c, i) => {
            const d = draft.criteria[i]
            const ai = r.ai_output?.criteria.find((x) => x.key === c.key)
            return (
              <fieldset key={c.key} className="lit-crit" disabled={readOnly || busy}>
                <legend className="lit-crit__legend">
                  <button type="button" className="lit-link" onClick={() => setFocus(focus === c.key ? null : c.key)} aria-pressed={focus === c.key}>
                    {c.name}
                  </button>
                </legend>
                <label className="field">
                  <span className="field__label">Nível</span>
                  <select className="select" value={d.level_code} onChange={(e) => setCrit(i, { level_code: e.target.value })}>
                    {levelsOf(c.key).map((l) => (
                      <option key={l.code} value={l.code}>
                        {l.label}
                      </option>
                    ))}
                  </select>
                  {ai && ai.level_code !== d.level_code && <span className="field__hint">A IA sugeriu {ai.level_label}.</span>}
                </label>
                {c.justification && <p className="lit-muted">Por que a IA escolheu: {c.justification}</p>}
                {c.confidence != null && c.confidence < 0.6 && <Chip tone="amber">Confiança baixa</Chip>}
                <label className="field">
                  <span className="field__label">Feedback para o aluno</span>
                  <textarea className="textarea" rows={3} value={d.feedback} onChange={(e) => setCrit(i, { feedback: e.target.value })} />
                </label>
                {c.evidence.map((e, k) => (
                  <label key={k} className="lit-check">
                    <input
                      type="checkbox"
                      checked={d.keep.includes(k)}
                      onChange={(ev) => setCrit(i, { keep: ev.target.checked ? [...d.keep, k].sort() : d.keep.filter((x) => x !== k) })}
                    />
                    <span>
                      “{e.quote}” <span className="lit-muted">{e.comment}</span>
                    </span>
                  </label>
                ))}
              </fieldset>
            )
          })}
          <fieldset className="lit-crit" disabled={readOnly || busy}>
            <legend className="lit-crit__legend">Feedback geral</legend>
            <label className="field">
              <span className="field__label">O que ficou bom (um por linha)</span>
              <textarea className="textarea" rows={3} value={draft.strengths} onChange={(e) => setDraft({ ...draft, strengths: e.target.value })} />
            </label>
            <label className="field">
              <span className="field__label">Dificuldades (um por linha)</span>
              <textarea className="textarea" rows={3} value={draft.difficulties} onChange={(e) => setDraft({ ...draft, difficulties: e.target.value })} />
            </label>
            <label className="field">
              <span className="field__label">Próximos passos (um por linha)</span>
              <textarea className="textarea" rows={3} value={draft.next_steps} onChange={(e) => setDraft({ ...draft, next_steps: e.target.value })} />
            </label>
            <label className="field">
              <span className="field__label">Orientação para reescrever</span>
              <textarea className="textarea" rows={2} value={draft.rewrite_guidance} onChange={(e) => setDraft({ ...draft, rewrite_guidance: e.target.value })} />
            </label>
            <label className="field">
              <span className="field__label">Recado do professor (opcional)</span>
              <textarea className="textarea" rows={2} value={draft.teacher_comment} onChange={(e) => setDraft({ ...draft, teacher_comment: e.target.value })} />
            </label>
          </fieldset>

          {!readOnly && !published && (
            <div className="lit-actions">
              <button type="button" className="btn btn--ghost" onClick={saveReview} disabled={busy || !editable}>
                Salvar revisão
              </button>
              <button type="button" className="btn btn--primary" onClick={publish} disabled={busy}>
                {busy ? 'Publicando…' : 'Publicar para o aluno'}
              </button>
            </div>
          )}
          {!readOnly && published && (
            <div className="lit-crit">
              <label className="field">
                <span className="field__label">Motivo da revisão (obrigatório)</span>
                <input className="input" value={reason} onChange={(e) => setReason(e.target.value)} maxLength={300} />
              </label>
              <button type="button" className="btn btn--primary" onClick={revise} disabled={busy || !reason.trim()}>
                Registrar revisão
              </button>
              {r.revisions?.length > 0 && (
                <ul className="lit-list">
                  {r.revisions.map((rv, i) => (
                    <li key={i}>
                      {new Date(rv.at).toLocaleString('pt-BR')}: {rv.reason} (nota {rv.score_before.toFixed(1)} → {rv.score_after.toFixed(1)})
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}
