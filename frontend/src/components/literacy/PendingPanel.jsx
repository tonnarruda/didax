import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAICredits } from '../../hooks/useAICredits.jsx'
import { useLetramentoArea } from '../../hooks/useLetramentoArea.js'
import { ROW_KINDS, canAffordAI, correctionOptions, correctionRows, queueActivities } from '../../lib/correctionQueue.js'
import AICost from '../AICost.jsx'
import { PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Chip, Modal } from '../ui.jsx'

const day = (iso) => (iso ? new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' }) : '')

/**
 * Correções pendentes (SPEC-023; D-18, D-19): a lista de alunos, cada um com
 * "Corrigir". Na primeira vez o professor escolhe: com a IA (ela corrige e ele
 * aprova ou ajusta) ou manualmente (ele preenche a rubrica). Se já há correção
 * da IA pronta, ou a IA está corrigindo, "Corrigir" leva direto para ela.
 */
export default function PendingPanel({ queue, scope = 'writing' }) {
  const { path } = useLetramentoArea()
  const navigate = useNavigate()
  const { waiting, pending } = queue
  const credits = useAICredits()
  // A leitura das fotos só é cobrada se ainda não foi feita ("foto difícil de ler" já foi lida).
  const needsReading = (row) => row.submission.input_type === 'handwritten' && !row.submission.current_version_id && row.kind !== 'validate'
  // Sem crédito de IA para esta correção (escola ou professor): "Corrigir" abre direto a manual.
  const affords = (row) => !credits.blocked && canAffordAI(credits.data, { needsReading: needsReading(row), enem: row.enem })
  const [params, setParams] = useSearchParams()
  const activity = params.get('atividade') ?? ''
  const [choosing, setChoosing] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  if ((waiting.loading && !waiting.data) || (pending.loading && !pending.data)) return <PanelLoading rows={4} label="Carregando as correções…" />
  if (waiting.error) return <PanelError error={waiting.error} onRetry={queue.reload} />
  if (pending.error) return <PanelError error={pending.error} onRetry={queue.reload} />

  const wItems = waiting.data?.items ?? []
  const pItems = pending.data?.items ?? []
  const activities = queueActivities(wItems, pItems, scope)
  const rows = correctionRows(wItems, pItems, activity, scope)
  const setActivity = (id) => {
    const next = new URLSearchParams(params)
    if (id) next.set('atividade', id)
    else next.delete('atividade')
    setParams(next, { replace: true })
  }
  const base = path('/correcoes')

  // "Corrigir" abre sempre a escolha (com IA ou manual). Só a correção manual
  // salva sem publicar vai direto: é do próprio professor.
  const open = (row) => {
    setError('')
    if (row.kind === 'manual_draft') return navigate(`${base}/${row.result.id}`)
    // Sem crédito, não há escolha a fazer: vai para a correção manual. A correção que a
    // IA já fez continua com a escolha (ver não gasta crédito).
    if (row.kind === 'no_credits' || (['correct', 'validate', 'failed'].includes(row.kind) && !affords(row))) {
      return navigate(`${base}/manual/${row.submission.id}?motivo=sem-credito`)
    }
    setChoosing(row)
  }
  const choose = async (row, option) => {
    const sub = row.submission
    if (option === 'manual') return navigate(`${base}/manual/${sub.id}`)
    if (option === 'open_ai') return navigate(`${base}/${row.result.id}`)
    if (option === 'follow') return navigate(`${base}/aluno/${sub.id}`)
    setBusy(true)
    setError('')
    try {
      if (option === 'retry') await api.retrySubmission(sub.id)
      else if (row.kind === 'correct') await api.correctWithAI([sub.id])
      // Foto difícil de ler: a conferência abre na tela de espera.
      navigate(`${base}/aluno/${sub.id}`)
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
      setChoosing(null)
    }
  }

  return (
    <div className="cq">
      {activities.length > 1 && (
        <label className="field cq__filter">
          <span className="field__label">Atividade</span>
          <select className="select" value={activity} onChange={(e) => setActivity(e.target.value)}>
            <option value="">Todas as atividades</option>
            {activities.map((a) => (
              <option key={a.id} value={a.id}>
                {a.title}
              </option>
            ))}
          </select>
        </label>
      )}
      {error && (
        <Banner tone="error" onClose={() => setError('')}>
          {error}
        </Banner>
      )}
      {!rows.length ? (
        <div className="cq__done">
          <strong>Tudo em dia.</strong>
          <span className="lit-muted">Nenhuma redação para corrigir{activity ? ' nesta atividade' : ''}. Quando um aluno entregar, ele aparece aqui.</span>
        </div>
      ) : (
        <ul className="cq__list" aria-label="Alunos com redação para corrigir">
          {rows.map((row) => {
            const s = row.submission
            const kind = ROW_KINDS[row.kind]
            const marks = [row.activityTitle, s.submitted_at ? `entregue em ${day(s.submitted_at)}` : '', s.input_type === 'handwritten' && 'por foto', s.left_page && 'entregue ao sair'].filter(Boolean)
            return (
              <li key={row.result?.id ?? s.id} className="cq__row">
                <div className="cq__body">
                  <span className="cq__name">{s.student_name || 'Aluno'}</span>
                  <span className="cq__meta">{marks.join(' · ')}</span>
                  {row.kind !== 'correct' && <Chip tone={kind.tone}>{kind.label}</Chip>}
                </div>
                <div className="cq__action">
                  <button type="button" className="btn btn--primary" onClick={() => open(row)}>
                    Corrigir
                  </button>
                </div>
              </li>
            )
          })}
        </ul>
      )}

      {choosing && (
        <Modal title={`Corrigir a redação de ${choosing.submission.student_name || 'aluno'}`} onClose={() => !busy && setChoosing(null)}>
          <p className="lit-muted">{choosing.activityTitle}</p>
          <div className="cq-choice">
            {correctionOptions(choosing.kind).map((o, i) => (
              <button
                key={o.id}
                type="button"
                className={`cq-choice__option${i === 0 ? ' cq-choice__option--main' : ''}`}
                onClick={() => choose(choosing, o.id)}
                disabled={busy || o.disabled}
              >
                <span className="cq-choice__title">{busy && i === 0 && o.id !== 'manual' ? 'Enviando…' : o.title}</span>
                <span className="cq-choice__text">{o.text}</span>
                {(o.id === 'ai' || o.id === 'retry') && (
                  // Total da correção: a leitura das fotos entra na soma quando ainda falta.
                  <AICost
                    feature={choosing.enem ? 'letramento_enem' : 'letramento_correcao'}
                    next={needsReading(choosing) ? 'letramento_transcricao' : undefined}
                    title={needsReading(choosing) ? 'Leitura das fotos mais a correção: quanto desconta dos seus créditos de IA' : undefined}
                  />
                )}
              </button>
            ))}
          </div>
        </Modal>
      )}
    </div>
  )
}
