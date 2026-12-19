import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import * as quizzes from '../../api/quizzes.js'
import { useAsync } from '../../hooks/useAsync.js'
import { usePagination } from '../../hooks/usePagination.js'
import { useRole } from '../../hooks/useRole.jsx'
import { relativeDate } from '../../lib/format.js'
import { useConfirm } from '../Confirm.jsx'
import { IconPlus, IconSearch, IconSparkles, IconTrash } from '../icons/Icons.jsx'
import Pagination from '../Pagination.jsx'
import { Tag } from '../planEditor/PlanEditorParts.jsx'
import { Banner, Menu, Spinner } from '../ui.jsx'
import NewQuizModal from './NewQuizModal.jsx'
import './Quiz.css'

/**
 * Aba Quiz de Materiais (QZ-10), no padrão das listas de Planos e Avaliações.
 * "Novo quiz" fica no cabeçalho da página (creating/setCreating vêm dela).
 */
export default function QuizzesPanel({ creating, setCreating }) {
  const navigate = useNavigate()
  const confirm = useConfirm()
  const { readOnly, href } = useRole()
  const [q, setQ] = useState('')
  const [trashed, setTrashed] = useState(false)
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
    item.subject,
    item.grade,
    `${item.question_count} ${item.question_count === 1 ? 'pergunta' : 'perguntas'}`,
  ].filter(Boolean).join(' · ')

  return (
    <>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)} autoCloseMs={feedback.tone === 'success' ? 3000 : undefined}>{feedback.text}</Banner>}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input className="pe-input pl-search__input" type="search" placeholder="Buscar quizzes" aria-label="Buscar quizzes" value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <div className="pl-filters">
          <button
            type="button"
            className="filter__trigger pl-fav"
            aria-pressed={trashed}
            onClick={() => setTrashed((v) => !v)}
          >
            <IconTrash /> Lixeira
          </button>
        </div>
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando quizzes…
        </p>
      )}
      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar os quizzes.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}
      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconSparkles className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{trashed ? 'A lixeira está vazia' : q ? 'Nenhum quiz com essa busca' : 'Nenhum quiz ainda'}</h2>
            <p className="pl-empty__desc">
              {trashed
                ? 'Quizzes movidos para a lixeira aparecem aqui.'
                : q
                  ? 'Tente outro termo.'
                  : 'Monte um quiz de competição para jogar com a turma pelo celular.'}
            </p>
          </div>
          {!readOnly && !trashed && !q && (
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreating(true)}>
              <IconPlus /> Criar o primeiro quiz
            </button>
          )}
        </div>
      )}
      {!loading && !error && items.length > 0 && (
        <>
          <ul className="pl-grid">
            {pager.items.map((item) => (
              <li className="plan-card" key={item.id}>
                <div className="plan-card__top">
                  <h2 className="plan-card__h">
                    {trashed ? (
                      <span className="plan-card__title">{item.title}</span>
                    ) : (
                      <Link className="plan-card__link" to={href(`/quizzes/${item.id}`)}>
                        <span className="plan-card__title">{item.title}</span>
                      </Link>
                    )}
                  </h2>
                  {!trashed && (item.ready ? <Tag tone="positive">Pronto</Tag> : <Tag tone="warning">Rascunho</Tag>)}
                </div>
                <p className="plan-card__meta">{meta(item)}</p>
                <div className="plan-card__foot">
                  <p className="plan-card__date">Atualizado {relativeDate(item.updated_at)}</p>
                  <div className="plan-card__tools">
                    {!readOnly && !trashed && item.ready && (
                      <button className="pe-btn pe-btn--ghost ml-card-action" type="button" disabled={Boolean(opening)} onClick={() => play(item)} aria-label={`Jogar ${item.title}`}>
                        <IconSparkles /> {opening === item.id ? 'Abrindo…' : 'Jogar'}
                      </button>
                    )}
                    {!readOnly && !trashed && (
                      // Menu chama onSelect: com onClick, Duplicar e Lixeira quebravam.
                      <Menu label={`Ações do quiz ${item.title}`} items={[
                        { label: 'Duplicar', onSelect: () => duplicate(item) },
                        { label: 'Mover para a lixeira', onSelect: () => remove(item), danger: true },
                      ]} />
                    )}
                    {!readOnly && trashed && (
                      <button className="pe-btn pe-btn--ghost ml-card-action" type="button" onClick={() => act(() => quizzes.restore(item.id), 'Quiz restaurado.')}>Restaurar</button>
                    )}
                  </div>
                </div>
              </li>
            ))}
          </ul>
          <Pagination pager={pager} noun={['quiz', 'quizzes']} label="Paginação dos quizzes" />
        </>
      )}
      {creating && <NewQuizModal onClose={() => setCreating(false)} />}
    </>
  )
}
