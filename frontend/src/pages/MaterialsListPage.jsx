import { targetLabel } from '../lib/targeting.js'
import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import * as quizzes from '../api/quizzes.js'
import { IconMaterials, IconPlus, IconSearch, IconPresent, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { useClassNames } from '../hooks/useClassNames.js'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import QuizzesPanel from '../components/quiz/QuizzesPanel.jsx'
import './ModulePages.css'
import { useConfirm } from '../components/Confirm.jsx'

const typeLabel = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Outro', quiz: 'Quiz' }

const contains = (value, needle) => !needle || (value ?? '').toLocaleLowerCase('pt-BR').includes(needle.trim().toLocaleLowerCase('pt-BR'))

/**
 * Os quizzes entram na lista de Materiais junto com os outros materiais. O
 * filtro de tipo e o de status valem para eles também: quiz sem tudo pronto
 * conta como rascunho, e quiz não tem "publicado" nem "arquivado".
 */
async function loadQuizzes(filters, signal) {
  if (filters.type && filters.type !== 'quiz') return []
  if (filters.status && filters.status !== 'draft') return []
  try {
    const data = await quizzes.list({ q: filters.q }, signal)
    return (data?.items ?? [])
      .filter((q) => contains(q.subject, filters.subject) && contains(q.grade, filters.grade))
      .filter((q) => !filters.status || !q.ready)
      .map((q) => ({ ...q, kind: 'quiz', type: 'quiz' }))
  } catch (err) {
    if (err?.name === 'AbortError') throw err
    return [] // a lista de materiais não cai se o quiz falhar
  }
}

async function loadAll(filters, signal) {
  const onlyQuiz = filters.type === 'quiz'
  const [mats, quizItems] = await Promise.all([
    onlyQuiz ? { items: [] } : materials.list(filters, signal),
    loadQuizzes(filters, signal),
  ])
  const items = [...(mats?.items ?? []), ...quizItems]
  items.sort((a, b) => String(b.updated_at ?? '').localeCompare(String(a.updated_at ?? '')))
  return { items }
}

/**
 * Materiais, com duas abas: os materiais e o Quiz (SPEC-020 QZ-10, decisão de
 * 07/12/2026: o quiz mora em Materiais). A aba fica na URL (?aba=quiz) para o
 * "voltar" do editor do quiz cair nela.
 */
export default function MaterialsListPage() {
  const [params, setParams] = useSearchParams()
  const tab = params.get('aba') === 'quiz' ? 'quiz' : 'materiais'
  const change = (id) => setParams(id === 'quiz' ? { aba: 'quiz' } : {}, { replace: true })
  return (
    <>
      <Tabs
        idPrefix="materials"
        label="Materiais e quiz"
        active={tab}
        onChange={change}
        tabs={[{ id: 'materiais', label: 'Materiais' }, { id: 'quiz', label: 'Quiz' }]}
        className="assessments-tabs"
      />
      <TabPanel idPrefix="materials" id={tab}>
        {tab === 'quiz' ? <QuizPage /> : <MaterialsList />}
      </TabPanel>
    </>
  )
}

function QuizPage() {
  const { readOnly, scopeLabel } = useRole()
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Quiz</h1>
          <p className="page-head__subtitle">
            {readOnly ? `Consulte os quizzes ${scopeLabel}.` : 'Monte o quiz, projete na sala e a turma responde pelo celular.'}
          </p>
        </div>
      </header>
      <QuizzesPanel />
    </div>
  )
}

function MaterialsList() {
  const confirm = useConfirm()
  const classListLabel = useClassNames()
  const navigate = useNavigate()
  const { readOnly, href, scopeLabel } = useRole()
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '', type: '', status: '' })
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => loadAll(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade, filters.type, filters.status] },
  )

  const [opening, setOpening] = useState('')
  const play = async (item) => {
    setOpening(item.id)
    try {
      await quizzes.playQuiz(item.id)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setOpening('')
    }
  }

  const removeQuiz = async (item) => {
    const ok = await confirm({
      title: 'Mover para a lixeira?',
      message: <>O quiz <strong>“{item.title}”</strong> vai para a lixeira. Dá para restaurar na aba Quiz.</>,
      confirmLabel: 'Mover para a lixeira',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await quizzes.trash(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const remove = async (item) => {
    if (item.kind === 'quiz') return removeQuiz(item)
    const ok = await confirm({
      title: 'Excluir material?',
      message: <>O material <strong>“{item.title}”</strong> será excluído. Não dá para desfazer.</>,
      confirmLabel: 'Excluir material',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await materials.remove(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade, filters.type, filters.status].join('|'))
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Materiais</h1>
          <p className="page-head__subtitle">
            {readOnly ? `Consulte os materiais ${scopeLabel}.` : 'Crie e organize materiais didáticos.'}
          </p>
        </div>
        {!readOnly && (
          <button className="btn btn--primary" type="button" onClick={() => navigate(href('/materiais/novo'))}>
            <IconPlus /> Novo material
          </button>
        )}
      </header>
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" type="search" placeholder="Buscar materiais" value={filters.q} onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))} /></div>
        <input className="module-input" placeholder="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
        <input className="module-input" placeholder="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
        <select className="module-select" value={filters.type} onChange={(e) => setFilters((value) => ({ ...value, type: e.target.value }))}><option value="">Todos os tipos</option><option value="slides">Slides</option><option value="worksheet">Folha de atividades</option><option value="other">Outro</option><option value="quiz">Quiz</option></select>
        <select className="module-select" value={filters.status} onChange={(e) => setFilters((value) => ({ ...value, status: e.target.value }))}><option value="">Todos os status</option><option value="draft">Rascunho</option><option value="published">Publicado</option><option value="archived">Arquivado</option></select>
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty
            message="Nenhum material encontrado."
            actionLabel={readOnly ? undefined : 'Criar material'}
            onAction={readOnly ? undefined : () => navigate(href('/materiais/novo'))}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
        <ul className="module-list">
          {pager.items.map((item) => item.kind === 'quiz' ? (
            <li className="module-list__item" key={`quiz-${item.id}`}>
              <IconSparkles />
              <div className="module-list__body">
                <Link className="module-list__title" to={href(`/quizzes/${item.id}`)}>{item.title}</Link>
                <p className="module-list__meta">{['Quiz', item.subject, item.grade, `${item.question_count} ${item.question_count === 1 ? 'pergunta' : 'perguntas'}`].filter(Boolean).join(' • ')}</p>
              </div>
              {!item.ready && <StatusBadge status="draft" />}
              {!readOnly && item.ready && (
                <button className="btn btn--ghost module-list__present" type="button" disabled={Boolean(opening)} onClick={() => play(item)} aria-label={`Jogar ${item.title}`}>
                  <IconPresent /> {opening === item.id ? 'Abrindo…' : 'Jogar'}
                </button>
              )}
              {!readOnly && (
                <button className="module-icon-button" type="button" aria-label={`Excluir ${item.title}`} onClick={() => remove(item)}><IconTrash /></button>
              )}
            </li>
          ) : (
            <li className="module-list__item" key={item.id}>
              <IconMaterials />
              <div className="module-list__body">
                <Link className="module-list__title" to={href(`/materiais/${item.id}`)}>{item.title}</Link>
                <p className="module-list__meta">{[typeLabel[item.type], item.subject, item.grade, classListLabel(item.class_ids), item.student_ids?.length ? `para ${targetLabel(item.student_ids)}` : ''].filter(Boolean).join(' • ')}</p>
              </div>
              <StatusBadge status={item.status} />
              {item.type === 'slides' && (item.slides ?? []).length > 0 && (
                <Link className="btn btn--ghost module-list__present" to={href(`/materiais/${item.id}?apresentar=1`)} aria-label={`Apresentar ${item.title}`}>
                  <IconPresent /> Apresentar
                </Link>
              )}
              {!readOnly && (
                <button className="module-icon-button" type="button" aria-label={`Excluir ${item.title}`} onClick={() => remove(item)}><IconTrash /></button>
              )}
            </li>
          ))}
        </ul>
        <Pagination pager={pager} noun={['material', 'materiais']} label="Paginação dos materiais" />
        </>
      )}
    </div>
  )
}
