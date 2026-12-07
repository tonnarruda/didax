import { targetLabel } from '../lib/targeting.js'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { useState } from 'react'

import * as assessments from '../api/assessments.js'
import { IconAssessment, IconPlus, IconSearch, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useClassNames } from '../hooks/useClassNames.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds } from '../lib/format.js'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import QuizzesPanel from '../components/quiz/QuizzesPanel.jsx'
import './ModulePages.css'
import { useConfirm } from '../components/Confirm.jsx'

/**
 * Avaliações. Para quem não é aluno, a página tem duas abas: as avaliações e
 * os quizzes ao vivo (SPEC-020 QZ-10). A aba fica na URL (?aba=quizzes) para
 * o "voltar" do editor do quiz cair nela.
 */
export default function AssessmentsListPage() {
  const { isStudent } = useRole()
  const [params, setParams] = useSearchParams()
  if (isStudent) return <AssessmentsList />
  const tab = params.get('aba') === 'quizzes' ? 'quizzes' : 'avaliacoes'
  const change = (id) => setParams(id === 'quizzes' ? { aba: 'quizzes' } : {}, { replace: true })
  return (
    <>
      <Tabs
        idPrefix="assessments"
        label="Avaliações e quizzes"
        active={tab}
        onChange={change}
        tabs={[{ id: 'avaliacoes', label: 'Avaliações' }, { id: 'quizzes', label: 'Quizzes ao vivo' }]}
        className="assessments-tabs"
      />
      <TabPanel idPrefix="assessments" id={tab}>
        {tab === 'quizzes' ? <QuizzesPage /> : <AssessmentsList />}
      </TabPanel>
    </>
  )
}

function QuizzesPage() {
  const { readOnly, scopeLabel } = useRole()
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Quizzes ao vivo</h1>
          <p className="page-head__subtitle">
            {readOnly ? `Consulte os quizzes ${scopeLabel}.` : 'Monte o quiz, projete na sala e a turma responde pelo celular.'}
          </p>
        </div>
      </header>
      <QuizzesPanel />
    </div>
  )
}

function AssessmentsList() {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const { readOnly, href, isStudent, scopeLabel } = useRole()
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '', status: '' })
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => assessments.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade, filters.status] },
  )

  const classListLabel = useClassNames()
  const kindLabel = Object.fromEntries(assessmentKinds.map((k) => [k.value, k.label]))
  const metaOf = (item) => {
    const n = item.items?.length ?? 0
    return [
      kindLabel[item.kind] || 'Prova',
      item.subject,
      item.grade,
      classListLabel(item.class_ids),
      // Atividade direcionada (F2-06): o aluno recebe sempre a lista vazia.
      item.student_ids?.length ? `para ${targetLabel(item.student_ids)}` : '',
      `${n} ${n === 1 ? 'questão' : 'questões'}`,
    ].filter(Boolean).join(' • ')
  }

  const remove = async (item) => {
    const ok = await confirm({
      title: 'Excluir avaliação?',
      message: <>A avaliação <strong>“{item.title}”</strong> será excluída. Não dá para desfazer.</>,
      confirmLabel: 'Excluir avaliação',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await assessments.remove(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade, filters.status].join('|'))
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Avaliações</h1>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Faça suas provas e acompanhe o envio.'
              : readOnly
                ? `Consulte as avaliações ${scopeLabel}.`
                : 'Crie, edite e publique avaliações.'}
          </p>
        </div>
        {!readOnly && (
          <div className="module-actions">
            <button className="btn btn--ghost" type="button" onClick={() => navigate(href('/avaliacoes/novo'))}>
              <IconPlus /> Nova avaliação
            </button>
            <button className="btn btn--primary" type="button" onClick={() => navigate(href('/avaliacoes/novo?gerar=1'))}>
              <IconSparkles /> Gerar com IA
            </button>
          </div>
        )}
      </header>
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" type="search" placeholder="Buscar avaliações" value={filters.q} onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))} /></div>
        <input className="module-input" placeholder="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
        <input className="module-input" placeholder="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
        <select className="module-select" value={filters.status} onChange={(e) => setFilters((value) => ({ ...value, status: e.target.value }))}><option value="">Todos os status</option><option value="draft">Rascunho</option><option value="published">Publicado</option><option value="archived">Arquivado</option></select>
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          <PanelEmpty
            message="Nenhuma avaliação encontrada."
            actionLabel={readOnly ? undefined : 'Gerar com IA'}
            onAction={readOnly ? undefined : () => navigate(href('/avaliacoes/novo?gerar=1'))}
          />
        </section>
      )}
      {!loading && !error && items.length > 0 && (
        <>
        <ul className="module-list">
          {pager.items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <IconAssessment />
              <div className="module-list__body">
                <Link className="module-list__title" to={href(`/avaliacoes/${item.id}`)}>{item.title}</Link>
                <p className="module-list__meta">{metaOf(item)}</p>
              </div>
              <StatusBadge status={item.status} />
              {!readOnly && (
                <button className="module-icon-button" type="button" aria-label="Excluir avaliação" onClick={() => remove(item)}><IconTrash /></button>
              )}
            </li>
          ))}
        </ul>
        <Pagination pager={pager} noun={['avaliação', 'avaliações']} label="Paginação das avaliações" />
        </>
      )}
    </div>
  )
}
