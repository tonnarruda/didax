import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { getIntervention, linkActivity, unlinkActivity, updateIntervention } from '../api/interventions.js'
import { useConfirm } from '../components/Confirm.jsx'
import { IconChevronLeft, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import RecoveryDialog from '../components/RecoveryDialog.jsx'
import { Banner, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { CONFIDENCE } from '../lib/diagnosis.js'
import {
  activityEvidenceNote, activityProgress, baselineRows, comparisonRows, interventionDates, interventionStatus, outcomeInfo, skillSummaryText,
} from '../lib/interventions.js'
import './ModulePages.css'
import './InterventionsPage.css'

const MAX_NOTES = 2000

/**
 * Uma intervenção pedagógica (F2-08): o diagnóstico que a motivou (a foto,
 * que não muda), os alunos, as atividades com o andamento, as anotações e a
 * situação. Quem conduz (can_manage) edita, liga atividades e conclui; os
 * outros acompanham.
 */
export default function InterventionPage() {
  const { id } = useParams()
  const { href } = useRole()
  const { user } = useAuth()
  const confirm = useConfirm()
  const { data, error, loading, reload } = useAsync((signal) => getIntervention(id, signal), { deps: [id] })
  const [it, setIt] = useState(null)
  const [notes, setNotes] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [recovering, setRecovering] = useState(false)
  const [linkId, setLinkId] = useState('')
  useEffect(() => {
    if (data) {
      setIt(data)
      setNotes(data.notes ?? '')
    }
  }, [data])
  const manage = Boolean(it?.can_manage)
  const active = it?.status === 'active'
  // Avaliações da turma que podem entrar (do próprio professor; a coordenação, as do recorte).
  const linkable = useAsync(
    (signal) => (manage && active ? assessments.list({}, signal) : Promise.resolve(null)),
    { deps: [manage, active, it?.id] },
  )
  // Só as que trabalham alguma habilidade da intervenção (o servidor exige).
  const options = (linkable.data?.items ?? []).filter((a) => a.class_ids?.includes(it?.class_id) && !a.intervention_id &&
    !(it?.activities ?? []).some((x) => x.id === a.id) && a.status !== 'trashed' &&
    (a.items ?? []).some((q) => (q.skill_codes ?? []).some((c) => it?.skill_codes?.includes(c))))

  if (loading && !it) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (error && !it) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>
  if (!it) return null

  const run = async (fn, ok) => {
    setBusy(true)
    setFeedback(null)
    try {
      setIt(await fn())
      if (ok) setFeedback({ tone: 'success', text: ok })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }
  const setStatus = async (status, label) => {
    const ok = await confirm({
      title: `${label} a intervenção?`,
      message: status === 'active'
        ? 'Ela volta para "Em andamento" e pode receber atividades.'
        : 'A foto do diagnóstico, os alunos e as atividades ficam guardados. Dá para reabrir depois.',
      confirmLabel: label,
      tone: status === 'canceled' ? 'danger' : undefined,
    })
    if (ok) run(() => updateIntervention(it.id, { status }), `Intervenção ${interventionStatus(status).label.toLowerCase()}.`)
  }
  const st = interventionStatus(it.status)
  const rows = baselineRows(it)
  const canRecover = manage && active && user?.role === 'professor'

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/intervencoes')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div>
            <h1 className="page-head__title">{it.title}</h1>
            <p className="page-head__subtitle">
              <span className={`itv-status itv-status--${st.tone}`} data-testid="itv-status">{st.label}</span>{' '}
              {interventionDates(it)}
            </p>
          </div>
        </div>
        {manage && (
          <div className="module-actions">
            {active ? (
              <>
                <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setStatus('canceled', 'Cancelar')}>Cancelar intervenção</button>
                <button type="button" className="btn btn--primary" disabled={busy} onClick={() => setStatus('done', 'Concluir')}>Concluir</button>
              </>
            ) : (
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setStatus('active', 'Reabrir')}>Reabrir</button>
            )}
          </div>
        )}
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <div className="itv-sections">
        <section className="card module-card itv-card itv-wide" aria-label="Resumo">
          <p className="itv-sub" data-testid="itv-summary">
            {[it.class_name, it.subject, it.skill_codes.join(', '), it.responsible_name ? `Responsável: ${it.responsible_name}` : ''].filter(Boolean).join(' • ')}
          </p>
          {!manage && <p className="itv-sub">Você acompanha esta intervenção. Quem conduz é o responsável, quem registrou e a coordenação.</p>}
        </section>

        <section className="card module-card itv-card" aria-label="Diagnóstico de origem" data-testid="itv-baseline">
          <h2 className="module-section-title">Diagnóstico de origem</h2>
          <p className="itv-sub">
            Como cada aluno estava quando a intervenção foi aberta{it.baseline?.diagnosed_at ? ` (${new Date(it.baseline.diagnosed_at).toLocaleDateString('pt-BR')})` : ''}.
            Esta foto não muda, mesmo que as notas sejam corrigidas depois.
          </p>
          <ul className="itv-rows">
            {rows.map((r) => (
              <li key={r.id}>
                <span className="itv-rows__name">{r.name}</span>
                <span className="itv-rows__detail">{r.skills.join('; ')}</span>
              </li>
            ))}
          </ul>
          {it.baseline?.students?.[0]?.confidence && (
            <p className="itv-sub">Confiança do diagnóstico: {[...new Set(it.baseline.students.map((s) => CONFIDENCE[s.confidence] ?? s.confidence))].join(', ')}.</p>
          )}
        </section>

        <section className="card module-card itv-card" aria-label="Atividades" data-testid="itv-activities">
          <h2 className="module-section-title">Atividades</h2>
          {it.activities.length === 0 ? (
            <PanelEmpty message="Nenhuma atividade ainda. Gere uma recuperação ou ligue uma avaliação da turma." />
          ) : (
            <ul className="itv-rows">
              {it.activities.map((a) => (
                <li key={a.id} className="itv-act">
                  <span className="itv-act__main">
                    <span className="itv-rows__name">
                      {a.missing ? 'Atividade removida' : <Link to={href(`/avaliacoes/${a.id}`)}>{a.title}</Link>}{' '}
                      {!a.missing && <StatusBadge status={a.status} />}
                    </span>
                    <span className="itv-rows__detail">{activityProgress(a)}</span>
                    {activityEvidenceNote(a) && <span className="itv-rows__detail itv-evidence">{activityEvidenceNote(a)}</span>}
                  </span>
                  <span className="itv-actions">
                    {manage && active && (
                      <button type="button" className="btn btn--ghost" disabled={busy}
                        onClick={() => run(() => unlinkActivity(it.id, a.id), 'Atividade desligada. Ela continua em Avaliações.')}>
                        Desligar
                      </button>
                    )}
                  </span>
                </li>
              ))}
            </ul>
          )}
          {manage && active && (
            <div className="itv-actions">
              {canRecover && (
                <button type="button" className="btn btn--ai" disabled={busy} onClick={() => setRecovering(true)} data-testid="itv-recovery-btn">
                  <IconSparkles /> Gerar recuperação
                </button>
              )}
              <div className="itv-link">
                <select className="module-select" aria-label="Avaliação da turma para ligar" value={linkId} onChange={(e) => setLinkId(e.target.value)} disabled={busy || linkable.loading}>
                  <option value="">{options.length ? 'Ligar uma avaliação da turma…' : 'Nenhuma avaliação da turma para ligar'}</option>
                  {options.map((a) => <option key={a.id} value={a.id}>{a.title}</option>)}
                </select>
                <button type="button" className="btn btn--ghost" disabled={busy || !linkId}
                  onClick={() => run(() => linkActivity(it.id, linkId), 'Atividade ligada.').then(() => setLinkId(''))}>
                  Ligar
                </button>
              </div>
            </div>
          )}
        </section>

        <Comparison it={it} />

        <section className="card module-card itv-card itv-wide itv-notes" aria-label="Anotações">
          <h2 className="module-section-title">O que está sendo feito</h2>
          {manage ? (
            <>
              <textarea className="module-textarea" maxLength={MAX_NOTES} value={notes} onChange={(e) => setNotes(e.target.value)} disabled={busy}
                aria-label="Anotações da intervenção" placeholder="Ex.: reforço às terças; agrupamento por mesas; retomar em 3 semanas." />
              <div className="itv-actions">
                <span className="itv-sub">{notes.length}/{MAX_NOTES}. Não registre saúde, família ou religião sem necessidade pedagógica.</span>
                <button type="button" className="btn btn--primary" disabled={busy || notes === (it.notes ?? '')}
                  onClick={() => run(() => updateIntervention(it.id, { notes }), 'Anotações salvas.')}>
                  {busy ? <Spinner /> : null} Salvar
                </button>
              </div>
            </>
          ) : (
            <p className="itv-notes__text">{it.notes || 'Sem anotações.'}</p>
          )}
        </section>
      </div>

      {recovering && (
        <RecoveryDialog skillCodes={it.skill_codes} candidates={[]} klass={{ id: it.class_id, name: it.class_name }}
          fixedIntervention={it} onClose={() => setRecovering(false)} />
      )}
    </div>
  )
}

/**
 * Antes e depois (F2-09, PRD §7.4). O antes é a foto de origem; o depois,
 * as notas das atividades da intervenção corrigidas depois da abertura.
 * Uma melhora isolada não conta: "Atingiu o critério" pede a evidência
 * mínima dos critérios da escola.
 */
function Comparison({ it }) {
  const cmp = it.comparison
  if (!cmp) return null
  const rows = comparisonRows(it)
  // Uma habilidade só: a coluna repetiria o mesmo código em todas as linhas
  // e empurraria o Resultado para fora da tela estreita.
  const manySkills = new Set(rows.map((r) => r.skill)).size > 1
  const crit = it.baseline?.criteria
  const when = it.compared_at ? new Date(it.compared_at).toLocaleDateString('pt-BR') : ''
  return (
    <section className="card module-card itv-card itv-wide" aria-label="Antes e depois" data-testid="itv-comparison">
      <h2 className="module-section-title">Antes e depois</h2>
      <p className="itv-sub">
        {it.frozen
          ? `Resultado registrado na conclusão (${when}). Notas corrigidas depois não mudam este registro.`
          : 'Calculado agora com as atividades da intervenção corrigidas depois da abertura.'}
        {crit && ` Só conta como superada com pelo menos ${crit.min_questions} questões em ${crit.min_assessments} avaliações depois; uma melhora isolada não basta.`}
      </p>
      {cmp.skills.map((s) => (
        <p key={s.skill_code} className="itv-summary" data-testid="itv-skill-summary">
          <strong>{s.skill_code}</strong> · {skillSummaryText(s)}
        </p>
      ))}
      {rows.length === 0 ? (
        <PanelEmpty message="Nenhum aluno para comparar." />
      ) : (
        <div className="reports-table__wrap">
          <table className="reports-table itv-table" data-testid="itv-comparison-table">
            <thead>
              <tr>
                <th scope="col">Aluno</th>
                {manySkills && <th scope="col">Habilidade</th>}
                <th scope="col">Antes</th>
                <th scope="col">Depois</th>
                <th scope="col">Resultado</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => {
                const o = outcomeInfo(r.outcome)
                return (
                  <tr key={r.key}>
                    <th scope="row">{r.name}</th>
                    {manySkills && <td data-label="Habilidade">{r.skill}</td>}
                    <td data-label="Antes">{r.before}</td>
                    <td data-label="Depois">
                      {r.after}{r.delta && <span className="itv-rows__detail"> ({r.delta})</span>}
                      {r.afterEvidence && <span className="itv-rows__detail itv-missing">{r.afterEvidence}</span>}
                    </td>
                    <td data-label="Resultado">
                      <span className={`itv-status itv-status--${o.tone}`}>{o.label}</span>
                      {r.missing && <span className="itv-rows__detail itv-missing">{r.missing}</span>}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
