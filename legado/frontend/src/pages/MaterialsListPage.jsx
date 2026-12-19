import { targetLabel } from '../lib/targeting.js'
import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import * as quizzes from '../api/quizzes.js'
import { GRADES, SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconMaterials, IconPlus, IconSearch, IconPresent, IconSparkles } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { Tag } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, FilterSelect, Menu, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useRole } from '../hooks/useRole.jsx'
import { useClassNames } from '../hooks/useClassNames.js'
import { useSeenValues } from '../hooks/useSeenValues.js'
import { filterOptions } from '../lib/filterOptions.js'
import { relativeDate } from '../lib/format.js'
import { planStatus } from '../lib/planStatus.js'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import QuizzesPanel from '../components/quiz/QuizzesPanel.jsx'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './AssessmentsListPage.css'
import './MaterialsListPage.css'
import { useConfirm } from '../components/Confirm.jsx'

const typeLabel = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Outro', quiz: 'Quiz' }
const STATUS_OPTIONS = [
  { value: 'draft', label: 'Rascunho' },
  { value: 'published', label: 'Publicado' },
  { value: 'archived', label: 'Arquivado' },
]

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
 * 07/12/2026: o quiz mora em Materiais). No padrão das listas de Planos e
 * Avaliações: um cabeçalho só, com a ação de criar da aba aberta. A aba fica
 * na URL (?aba=quiz) para o "voltar" do editor do quiz cair nela.
 */
export default function MaterialsListPage() {
  const { readOnly, href, scopeLabel } = useRole()
  const [params, setParams] = useSearchParams()
  const [creatingQuiz, setCreatingQuiz] = useState(false)
  const tab = params.get('aba') === 'quiz' ? 'quiz' : 'materiais'
  const change = (id) => setParams(id === 'quiz' ? { aba: 'quiz' } : {}, { replace: true })
  const quiz = tab === 'quiz'

  return (
    <div className="pe pl">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Materiais</h1>
          <p className="pl-head__sub">
            {readOnly
              ? `Consulte os materiais e quizzes ${scopeLabel}.`
              : quiz
                ? 'Monte o quiz, projete na sala e a turma responde pelo celular.'
                : 'Slides e folhas de atividades para a aula, com ou sem o Tuco.'}
          </p>
        </div>
        {!readOnly && (quiz ? (
          <button type="button" className="pe-btn pe-btn--primary" onClick={() => setCreatingQuiz(true)}>
            <IconPlus /> Novo quiz
          </button>
        ) : (
          <Link className="pe-btn pe-btn--primary" to={href('/materiais/novo')}>
            <IconPlus /> Novo material
          </Link>
        ))}
      </div>

      <div className="pl-tabs-row">
        <Tabs
          idPrefix="materials"
          label="Materiais e quiz"
          active={tab}
          onChange={change}
          tabs={[{ id: 'materiais', label: 'Materiais' }, { id: 'quiz', label: 'Quiz' }]}
          className="pe-tabs pl-tabs"
        />
      </div>

      <TabPanel idPrefix="materials" id={tab} className="ml-panel">
        {quiz ? <QuizzesPanel creating={creatingQuiz} setCreating={setCreatingQuiz} /> : <MaterialsList />}
      </TabPanel>
    </div>
  )
}

function MaterialsList() {
  const confirm = useConfirm()
  const classListLabel = useClassNames()
  const { readOnly, href } = useRole()
  const [params, setParams] = useSearchParams()
  const filters = {
    q: params.get('q') ?? '',
    subject: params.get('subject') ?? '',
    grade: params.get('grade') ?? '',
    type: params.get('type') ?? '',
    status: params.get('status') ?? '',
  }
  const setParam = (key) => (value) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }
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
      setFeedback({ tone: 'success', text: 'Quiz movido para a lixeira.' })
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
      setFeedback({ tone: 'success', text: 'Material excluído.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const items = data?.items ?? []
  const seenSubjects = useSeenValues(items, 'subject')
  const seenGrades = useSeenValues(items, 'grade')
  const filtered = Boolean(filters.q || filters.subject || filters.grade || filters.type || filters.status)
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade, filters.type, filters.status].join('|'))

  return (
    <>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            placeholder="Buscar materiais"
            aria-label="Buscar materiais"
            value={filters.q}
            onChange={(e) => setParam('q')(e.target.value)}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={filters.subject} options={filterOptions(SUBJECTS, seenSubjects)} onChange={setParam('subject')} />
          <FilterSelect label="Série" value={filters.grade} options={filterOptions(GRADES, seenGrades)} onChange={setParam('grade')} />
          <FilterSelect label="Tipo" value={filters.type} options={Object.entries(typeLabel).map(([value, label]) => ({ value, label }))} onChange={setParam('type')} />
          <FilterSelect label="Situação" value={filters.status} options={STATUS_OPTIONS} onChange={setParam('status')} />
        </div>
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando materiais…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar os materiais.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconMaterials className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">{filtered ? 'Nenhum material com esses filtros' : 'Nenhum material ainda'}</h2>
            <p className="pl-empty__desc">
              {filtered
                ? 'Tente outro termo ou limpe os filtros.'
                : 'Escreva o roteiro e o Tuco monta os slides ou a folha de atividades da aula.'}
            </p>
          </div>
          {!filtered && !readOnly && (
            <Link className="pe-btn pe-btn--primary" to={href('/materiais/novo')}>
              <IconPlus /> Criar o primeiro material
            </Link>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <ul className="pl-grid">
            {pager.items.map((item) => {
              const isQuiz = item.kind === 'quiz'
              const status = isQuiz
                ? item.ready ? { label: 'Pronto', tone: 'positive' } : { label: 'Rascunho', tone: 'warning' }
                : planStatus(item)
              const meta = isQuiz
                ? ['Quiz', item.subject, item.grade, `${item.question_count} ${item.question_count === 1 ? 'pergunta' : 'perguntas'}`]
                : [typeLabel[item.type], item.subject, item.grade, classListLabel(item.class_ids), item.student_ids?.length ? `para ${targetLabel(item.student_ids)}` : '']
              const to = href(isQuiz ? `/quizzes/${item.id}` : `/materiais/${item.id}`)
              const canPresent = !isQuiz && item.type === 'slides' && (item.slides ?? []).length > 0
              return (
                <li key={`${item.kind ?? 'material'}-${item.id}`} className="plan-card">
                  <div className="plan-card__top">
                    <h2 className="plan-card__h">
                      {/* O link cobre o cartão inteiro (::after), mas o leitor de tela lê só o título. */}
                      <Link className="plan-card__link" to={to}>
                        <span className="plan-card__title">{item.title}</span>
                      </Link>
                    </h2>
                    <Tag tone={status.tone}>{status.label}</Tag>
                  </div>
                  <p className="plan-card__meta">{meta.filter(Boolean).join(' · ')}</p>
                  <div className="plan-card__foot">
                    <p className="plan-card__date">{item.updated_at ? `Atualizado ${relativeDate(item.updated_at)}` : ''}</p>
                    <div className="plan-card__tools">
                      {canPresent && (
                        <Link className="pe-btn pe-btn--ghost ml-card-action" to={href(`/materiais/${item.id}?apresentar=1`)} aria-label={`Apresentar ${item.title}`}>
                          <IconPresent /> Apresentar
                        </Link>
                      )}
                      {isQuiz && item.ready && !readOnly && (
                        <button type="button" className="pe-btn pe-btn--ghost ml-card-action" disabled={Boolean(opening)} onClick={() => play(item)} aria-label={`Jogar ${item.title}`}>
                          <IconSparkles /> {opening === item.id ? 'Abrindo…' : 'Jogar'}
                        </button>
                      )}
                      {!readOnly && (
                        <Menu
                          label={`Ações de ${item.title}`}
                          items={[{ label: isQuiz ? 'Mover para a lixeira' : 'Excluir', danger: true, onSelect: () => remove(item) }]}
                        />
                      )}
                    </div>
                  </div>
                </li>
              )
            })}
          </ul>
          <Pagination pager={pager} noun={['material', 'materiais']} label="Paginação dos materiais" />
        </>
      )}
    </>
  )
}
