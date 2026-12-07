import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import * as quizzes from '../../api/quizzes.js'
import { useAsync } from '../../hooks/useAsync.js'
import { usePagination } from '../../hooks/usePagination.js'
import { useRole } from '../../hooks/useRole.jsx'
import { shortDate } from '../../lib/format.js'
import { useConfirm } from '../Confirm.jsx'
import { IconPlus, IconPresent, IconSearch, IconSparkles } from '../icons/Icons.jsx'
import Pagination from '../Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../PanelState.jsx'
import { Banner, Menu } from '../ui.jsx'
import NewQuizModal from './NewQuizModal.jsx'
import './Quiz.css'

/** Aba "Quizzes ao vivo" em Avaliações (QZ-10). */
export default function QuizzesPanel() {
  const navigate = useNavigate()
  const confirm = useConfirm()
  const { readOnly, href } = useRole()
  const [q, setQ] = useState('')
  const [trashed, setTrashed] = useState(false)
  const [creating, setCreating] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [opening, setOpening] = useState('')
  const { data, error, loading, reload } = useAsync(
    (signal) => quizzes.list({ q, trashed: trashed ? 1 : undefined }, signal),
    { deps: [q, trashed] },
  )
  const items = data?.items ?? []
  const pager = usePagination(items, `${q}|${trashed}`)

  const act = async (fn, ok) => {
    try {
      const out = await fn()
      if (ok) setFeedback({ tone: 'success', text: ok })
      await reload()
      return out
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      return null
    }
  }

  const remove = async (item) => {
    const yes = await confirm({
      title: 'Mover para a lixeira?',
      message: <>O quiz <strong>“{item.title}”</strong> vai para a lixeira. Dá para restaurar depois.</>,
      confirmLabel: 'Mover para a lixeira',
      tone: 'danger',
    })
    if (yes) act(() => quizzes.trash(item.id), 'Quiz movido para a lixeira.')
  }

  const duplicate = async (item) => {
    const cp = await act(() => quizzes.duplicate(item.id))
    if (cp) navigate(href(`/quizzes/${cp.id}`))
  }

  // Um clique abre a sala no telão (sem tela de configuração).
  const play = async (item) => {
    setOpening(item.id)
    try {
      await quizzes.playQuiz(item.id)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setOpening('')
    }
  }

  const meta = (item) => [
    item.grade,
    item.subject,
    `${item.question_count} ${item.question_count === 1 ? 'pergunta' : 'perguntas'}`,
    `atualizado: ${shortDate(item.updated_at)}`,
  ].filter(Boolean).join(' • ')

  return (
    <div className="module-page">
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" type="search" placeholder="Buscar quizzes" value={q} onChange={(e) => setQ(e.target.value)} /></div>
        <select className="module-select" value={trashed ? 'trash' : ''} onChange={(e) => setTrashed(e.target.value === 'trash')} aria-label="Mostrar">
          <option value="">Ativos</option>
          <option value="trash">Lixeira</option>
        </select>
        {!readOnly && (
          <button className="btn btn--primary" type="button" onClick={() => setCreating(true)}>
            <IconPlus /> Novo quiz
          </button>
        )}
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)} autoCloseMs={feedback.tone === 'success' ? 3000 : undefined}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={4} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty
            message={trashed ? 'A lixeira está vazia.' : 'Nenhum quiz ainda. Monte um quiz de competição para jogar com a turma pelo celular.'}
            actionLabel={readOnly || trashed ? undefined : 'Criar quiz'}
            onAction={readOnly || trashed ? undefined : () => setCreating(true)}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
          <ul className="module-list">
            {pager.items.map((item) => (
              <li className="module-list__item" key={item.id}>
                <span className="quiz-list__icon" aria-hidden="true"><IconSparkles /></span>
                <div className="module-list__body">
                  {trashed ? <span className="module-list__title">{item.title}</span> : <Link className="module-list__title" to={href(`/quizzes/${item.id}`)}>{item.title}</Link>}
                  <p className="module-list__meta">{meta(item)}</p>
                </div>
                {!item.ready && !trashed && <span className="quiz-badge quiz-badge--warn">Rascunho</span>}
                {!readOnly && !trashed && item.ready && (
                  <button className="btn btn--ghost btn--sm" type="button" disabled={Boolean(opening)} onClick={() => play(item)}>
                    <IconPresent /> {opening === item.id ? 'Abrindo…' : 'Jogar'}
                  </button>
                )}
                {!readOnly && !trashed && (
                  <Menu label={`Ações do quiz ${item.title}`} items={[
                    { label: 'Duplicar', onClick: () => duplicate(item) },
                    { label: 'Mover para a lixeira', onClick: () => remove(item), danger: true },
                  ]} />
                )}
                {!readOnly && trashed && (
                  <button className="btn btn--ghost btn--sm" type="button" onClick={() => act(() => quizzes.restore(item.id), 'Quiz restaurado.')}>Restaurar</button>
                )}
              </li>
            ))}
          </ul>
          <Pagination pager={pager} noun={['quiz', 'quizzes']} label="Paginação dos quizzes" />
        </>
      )}
      {creating && <NewQuizModal onClose={() => setCreating(false)} />}
    </div>
  )
}
