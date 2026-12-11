import { useState } from 'react'
import { Link } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { MASTERY_LABELS } from '../../lib/literacy.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Chip } from '../ui.jsx'

/**
 * Correções pendentes (SPEC-023 RV-01, RV-05): as que pedem atenção primeiro.
 * Publicar em lote só as que não pedem atenção, depois de ver o resumo.
 */
export default function PendingPanel() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.pendingReviews(signal))
  const [selected, setSelected] = useState(new Set())
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  if (loading && !data) return <PanelLoading rows={3} label="Carregando correções…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = data?.items ?? []
  if (!items.length) return <PanelEmpty message="Nenhuma correção esperando revisão." />

  const toggle = (id) => {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setSelected(next)
  }
  const publish = async () => {
    setBusy(true)
    try {
      const res = await api.publishBatch([...selected])
      setNotice(`${res.published.length} publicadas${res.skipped.length ? `; ${res.skipped.length} ficaram para revisar uma a uma` : ''}.`)
      setSelected(new Set())
      reload()
    } catch (err) {
      setNotice(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="lit-rubrics">
      {notice && (
        <Banner tone="info" onClose={() => setNotice('')}>
          {notice}
        </Banner>
      )}
      <ul className="lit-pending">
        {items.map(({ result, submission, activity_title: title }) => (
          <li key={result.id} className="lit-pending__item">
            {!result.needs_attention ? (
              <input type="checkbox" aria-label={`Selecionar ${submission.student_name}`} checked={selected.has(result.id)} onChange={() => toggle(result.id)} />
            ) : (
              <span className="lit-pending__spacer" aria-hidden="true" />
            )}
            <div className="lit-pending__body">
              <Link className="lit-card__title lit-card__link" to={href(`/letramento/producao-textual/correcoes/${result.id}`)}>
                {submission.student_name || 'Aluno'} · {title}
              </Link>
              <span className="lit-card__meta">
                Sugestão da IA: {MASTERY_LABELS[result.mastery_level]} · nota {result.score?.toFixed(1).replace('.', ',')} · versão {result.version_number}
              </span>
              {result.needs_attention && <Chip tone="amber">Pede atenção: {result.attention_reasons.join('; ')}</Chip>}
            </div>
          </li>
        ))}
      </ul>
      <div className="lit-actions">
        <button type="button" className="btn btn--primary" onClick={publish} disabled={busy || selected.size === 0}>
          Publicar selecionadas ({selected.size})
        </button>
      </div>
    </div>
  )
}
