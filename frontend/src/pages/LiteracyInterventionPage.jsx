import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import InterventionApplyDialog from '../components/literacy/InterventionApplyDialog.jsx'
import { Button, SectionCard, Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { tagTone } from '../lib/interventions.js'
import { INTERVENTION_STATUS_LABEL, interventionActions, interventionApplyKind, progressLabel, studentsLabel, toConclude } from '../lib/literacy.js'
import { canRadar } from '../lib/radar.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './InterventionsPage.css'

const TONE = { planejada: 'warn', em_andamento: 'info', concluida: 'ok', cancelada: 'neutral' }
const day = (iso) => new Date(iso).toLocaleDateString('pt-BR')

const APPLY = { redacao: 'Aplicar redação', enem: 'Aplicar simulado' }

/**
 * Intervenção do Letramento: só o que fazer (D-22, D-23). O topo diz a
 * situação e a ação seguinte: aplicar uma atividade para o grupo. Depois da
 * correção, o andamento de cada aluno no critério (antes → depois) e a
 * proposta de concluir para quem avançou; quem conclui é o professor, e quem
 * não avançou segue em acompanhamento. O porquê e o histórico ficam
 * recolhidos; a evolução do aluno fica na Evolução.
 */
export default function LiteracyInterventionPage() {
  const { id } = useParams()
  const { href, readOnly } = useRole()
  const { user } = useAuth()
  // Com o Radar, a lista que junta as duas origens é a dele.
  const listHref = href(canRadar(user, 'intervencoes') ? '/radar/intervencoes' : '/letramento/intervencoes')
  const { data: it, error, loading, reload } = useAsync((signal) => api.getLiteracyIntervention(id, signal), { deps: [id] })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [applying, setApplying] = useState(false)
  useDocumentTitle(it ? it.recommendation.skill : 'Intervenção')

  if (loading && !it) {
    return (
      <div className="pe iv">
        <p role="status" className="pe-loading">
          <Spinner /> Carregando a intervenção…
        </p>
      </div>
    )
  }
  if (error) {
    return (
      <div className="pe iv">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a intervenção</h1>
          <p className="pe-fail__text">{error.userMessage || 'Ela pode ter sido removida ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={listHref}>
              Voltar às intervenções
            </Link>
          </div>
        </div>
      </div>
    )
  }

  const rec = it.recommendation
  const closed = it.status === 'concluida' || it.status === 'cancelada'
  const manage = !readOnly && !closed
  // "Começar" fica no menu: aplicar a atividade já põe em andamento.
  const more = readOnly ? [] : interventionActions(it.status)
  const names = it.student_names ?? []
  const progress = it.progress ?? []
  const proposal = toConclude(progress)
  const applyKind = interventionApplyKind(rec.competency)
  const conclude = async () => {
    setBusy(true)
    setFeedback(null)
    try {
      const res = await api.concludeIntervention(it.id, proposal.map((p) => p.student_id))
      const rest = progress.length - (res.concluded?.length ?? 0)
      setFeedback({
        tone: 'success',
        text: rest > 0 ? `Concluída para ${studentsLabel(proposal.map((p) => p.name))}. ${rest === 1 ? 'Um aluno segue' : `${rest} alunos seguem`} em acompanhamento.` : 'Intervenção concluída para todos.',
      })
      reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }
  const change = async (a) => {
    setBusy(true)
    setFeedback(null)
    try {
      await api.updateIntervention(it.id, { status: a.status })
      setFeedback({ tone: 'success', text: `Intervenção ${INTERVENTION_STATUS_LABEL[a.status].toLowerCase()}.` })
      reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="pe iv">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={listHref}>Intervenções</Link> / <span className="pe-crumbs__here">Letramento</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <h1 className="iv-title">{rec.skill}</h1>
          <div className="pe-head__meta">
            <span>{['Letramento', it.class_name, `${names.length} ${names.length === 1 ? 'aluno' : 'alunos'}`].filter(Boolean).join(' · ')}</span>
            <Tag tone={tagTone(TONE[it.status])}>{INTERVENTION_STATUS_LABEL[it.status] ?? it.status}</Tag>
          </div>
          <p className="iv-dates">Registrada em {day(it.created_at)}</p>
        </div>
        {manage && (
          <div className="pe-head__actions">
            <Button disabled={busy} variant={proposal.length ? 'secondary' : 'primary'} onClick={() => setApplying(true)}>
              {(it.activities ?? []).length ? `${APPLY[applyKind]} de novo` : APPLY[applyKind]}
            </Button>
            {more.length > 0 && <Menu label="Mais ações da intervenção" items={more.map((a) => ({ label: a.label, danger: a.danger, onSelect: () => change(a) }))} />}
          </div>
        )}
      </header>
      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}
      {manage && proposal.length > 0 && (
        <div className="iv-lit__proposal" role="status">
          <p>
            <strong>{studentsLabel(proposal.map((p) => p.name))}</strong> {proposal.length === 1 ? 'avançou' : 'avançaram'} em {rec.skill.toLowerCase()}
            {proposal.length === 1 && proposal[0].before && proposal[0].after ? `: ${proposal[0].before.label} → ${proposal[0].after.label}` : ''}.
            {progress.length > proposal.length ? ' Quem ainda não avançou segue em acompanhamento.' : ''}
          </p>
          <Button disabled={busy} onClick={conclude}>
            {proposal.length === 1 ? `Concluir para ${proposal[0].name}` : `Concluir para ${proposal.length} alunos`}
          </Button>
        </div>
      )}
      {applying && (
        <InterventionApplyDialog
          it={it}
          onClose={() => setApplying(false)}
          onApplied={() => {
            setApplying(false)
            setFeedback({ tone: 'success', text: 'Atividade publicada para o grupo. A intervenção está em andamento.' })
            reload()
          }}
        />
      )}

      <div className="iv-lit">
        <SectionCard title="O que fazer">
          <p className="iv-lit__todo">{rec.activity}</p>
          {rec.goal && (
            <p className="iv-lit__goal">
              <span className="iv-lit__label">Objetivo</span> {rec.goal}
            </p>
          )}
        </SectionCard>

        <SectionCard title={names.length === 1 ? 'Com quem' : `Com quem · ${names.length} alunos`}>
          <div className="lit-table-wrap">
            <table className="lit-table iv-lit__table">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col">Antes</th>
                  <th scope="col">Depois</th>
                  <th scope="col">Situação</th>
                </tr>
              </thead>
              <tbody>
                {progress.map((p) => {
                  const st = progressLabel(p)
                  return (
                    <tr key={p.student_id}>
                      <th scope="row">{p.name}</th>
                      <td>{p.before?.label ?? <span className="lit-muted">sem avaliação</span>}</td>
                      <td>{p.after?.label ?? <span className="lit-muted">—</span>}</td>
                      <td>
                        <Tag tone={tagTone(st.tone)}>{st.text}</Tag>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
          {(it.activities ?? []).length > 0 && (
            <p className="iv-lit__acts">
              <span className="iv-lit__label">Aplicadas</span> {it.activities.map((a) => a.title + (a.published ? '' : ' (rascunho)')).join(' · ')}
            </p>
          )}
        </SectionCard>

        {(rec.evidence || rec.justification) && (
          <details className="iv-lit__more">
            <summary>Por que esta intervenção</summary>
            {rec.evidence && <p>{rec.evidence}</p>}
            {rec.justification && <p>{rec.justification}</p>}
          </details>
        )}
        <details className="iv-lit__more">
          <summary>Histórico</summary>
          <ul>
            {(it.history ?? []).map((h, i) => (
              <li key={i}>
                {day(h.at)} · {INTERVENTION_STATUS_LABEL[h.status] ?? h.status}
                {h.note ? ` · ${h.note}` : ''}
              </li>
            ))}
          </ul>
        </details>
      </div>
    </div>
  )
}
