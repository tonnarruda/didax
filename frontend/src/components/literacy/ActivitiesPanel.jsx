import { useState } from 'react'
import { Link } from 'react-router-dom'

import * as api from '../../api/literacy.js'
import { useAsync } from '../../hooks/useAsync.js'
import { useRole } from '../../hooks/useRole.jsx'
import { isEnemActivity } from '../../lib/enem.js'
import { ACTIVITY_STATUS_LABEL, dueLabel, genreLabel, gradeLabel } from '../../lib/literacy.js'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Chip } from '../ui.jsx'
import './Literacy.css'

/**
 * Atividades publicadas (SPEC-023 Entrega D). Professor: as próprias, com
 * encerrar; gestão: as da escola; aluno: as que se dirigem a ele, com o link
 * para escrever (Entrega E).
 */
export default function ActivitiesPanel({ canManage, student = false }) {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.listActivities({}, signal))
  const [failure, setFailure] = useState('')
  if (loading && !data) return <PanelLoading rows={3} label="Carregando atividades…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  // As redações ENEM ficam na seção Redação ENEM.
  const items = (data?.items ?? []).filter((a) => !isEnemActivity(a))
  if (!items.length)
    return (
      <PanelEmpty
        message={
          student
            ? 'Nenhuma produção por enquanto. Quando o professor publicar uma proposta para a sua turma, ela aparece aqui.'
            : 'Nenhuma atividade publicada. Aprove uma proposta e use “Publicar para turmas”.'
        }
      />
    )

  const close = async (a) => {
    setFailure('')
    try {
      await api.closeActivity(a.id)
      reload()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  return (
    <div className="lit-rubrics">
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
      )}
      <ul className="lit-rubrics__list">
        {items.map((a) => (
          <li key={a.id}>
            <div className="lit-card lit-card--static">
              <Link className="lit-card__title lit-card__link" to={href(`/letramento/producao-textual/atividades/${a.id}`)}>
                {a.prompt.title}
              </Link>
              <span className="lit-card__meta">
                {gradeLabel(a.prompt.grade)} · {genreLabel(a.prompt.genre)} · {dueLabel(a.due_at)}
              </span>
              <span className="lit-card__chips">
                <Chip tone={a.status === 'published' ? 'teal' : 'neutral'}>{ACTIVITY_STATUS_LABEL[a.status]}</Chip>
                {a.modes.includes('handwritten') && <Chip tone="neutral">Aceita manuscrita</Chip>}
              </span>
              {canManage && !student && a.status === 'published' && (
                <button type="button" className="btn btn--subtle" onClick={() => close(a)}>
                  Encerrar envios
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}
