import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty, statusTone } from '../components/ListPage.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { IconAssessment, IconPlus, IconPrinter, IconSearch, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import { Banner, Field, FilterSelect, Modal } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import {
  assessmentListMeta,
  assessmentListTabs,
  assessmentStatusLabel,
  canManageAssessments,
  canReadAssessments,
  canTakeAssessment,
  filterAssessments,
} from '../lib/assessments.js'
import { relativeDate } from '../lib/contentPath.js'
import { pointsLabel, questionCountLabel, totalPoints } from '../lib/questionLabels.js'

export default function AssessmentsPage({ role, support }) {
  const confirm = useConfirm()
  const navigate = useNavigate()
  const location = useLocation()
  const creating = location.pathname.endsWith('/novo')
  const generateFirst = new URLSearchParams(location.search).get('gerar') === '1'
  const [params, setParams] = useSearchParams()
  const manage = canManageAssessments(role, support)
  const read = canReadAssessments(role, support)
  const take = canTakeAssessment(role)
  const student = role === 'aluno' && !support
  const tabs = assessmentListTabs(student ? 'aluno' : role)
  const tab = tabs.find((item) => item.id === params.get('tab')) ?? tabs[0] ?? { id: 'todas', status: '' }
  const [items, setItems] = useState([])
  const [classes, setClasses] = useState([])
  const [plans, setPlans] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [title, setTitle] = useState('')
  const [subject, setSubject] = useState('Matemática')
  const [grade, setGrade] = useState('5º ano')
  const [classId, setClassId] = useState('')
  const [theme, setTheme] = useState('')
  const [count, setCount] = useState('2')
  const [planId, setPlanId] = useState('')
  const q = params.get('q') ?? ''
  const filterSubject = params.get('subject') ?? ''
  const filterGrade = params.get('grade') ?? ''

  useEffect(() => {
    if (!read && !take) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const data = await request('/v1/assessments')
        if (!cancelled) {
          setItems(data.items ?? [])
          setError('')
        }
        const classData = await request('/v1/classes').catch(() => ({ items: [] }))
        if (!cancelled) setClasses(classData.items ?? [])
        if (manage) {
          const planData = await request('/v1/lesson-plans')
          if (!cancelled) {
            setPlans(planData.items ?? [])
            if ((classData.items ?? [])[0]) setClassId(classData.items[0].id)
            if ((planData.items ?? [])[0]) setPlanId(planData.items[0].id)
          }
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [manage, read, take])

  const visible = useMemo(
    () => filterAssessments(items, { tab: tab.id, q, subject: filterSubject, grade: filterGrade }),
    [items, tab.id, q, filterSubject, filterGrade],
  )

  function update(mutate) {
    const next = new URLSearchParams(params)
    mutate(next)
    setParams(next, { replace: true })
  }

  async function create(event) {
    event.preventDefault()
    try {
      const created = await request('/v1/assessments', {
        method: 'POST',
        body: { title, subject, grade, class_ids: classId ? [classId] : [], items: [] },
      })
      navigate(`/avaliacoes/${created.id}`)
    } catch (err) {
      setError(err.message)
    }
  }

  async function generate(event) {
    event.preventDefault()
    try {
      const created = await request('/v1/assessments/generate', {
        method: 'POST',
        body: { title: title || `Prova de ${theme}`, subject, grade, theme, count: Number(count), class_ids: classId ? [classId] : [] },
      })
      navigate(`/avaliacoes/${created.id}`)
    } catch (err) {
      setError(err.message)
    }
  }

  function classNames(ids) {
    return (ids ?? []).map((id) => classes.find((item) => item.id === id)?.name).filter(Boolean)
  }

  async function printExam(item) {
    try {
      const exported = await request(`/v1/assessments/${item.id}/export`)
      const win = window.open('', '_blank')
      if (!win) return
      const lines = (exported.items ?? []).map((question, index) => `<p>${index + 1}. ${question.prompt}</p>`).join('')
      win.document.write(`<html><head><title>${exported.title}</title></head><body><h1>${exported.title}</h1><p>${exported.subject} · ${exported.grade}</p>${lines}</body></html>`)
      win.document.close()
      win.print()
    } catch (err) {
      setError(err.message)
    }
  }

  async function removeExam(item) {
    const ok = await confirm({
      title: 'Excluir avaliação?',
      message: `A avaliação “${item.title}” será excluída. Não dá para desfazer.`,
      confirmLabel: 'Excluir avaliação',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await request(`/v1/assessments/${item.id}`, { method: 'DELETE', body: {} })
      setItems((current) => current.filter((row) => row.id !== item.id))
    } catch (err) {
      setError(err.message)
    }
  }

  async function fromPlan(event) {
    event.preventDefault()
    try {
      const created = await request('/v1/assessments/from-plan', { method: 'POST', body: { plan_id: planId, class_ids: classId ? [classId] : [] } })
      navigate(`/avaliacoes/${created.id}`)
    } catch (err) {
      setError(err.message)
    }
  }

  if (!read && !take) {
    return <ListEmpty icon={IconAssessment} title="Sem permissão" text="As avaliações ficam com professor, coordenação, direção e aluno." />
  }

  const subtitle = student
    ? 'Faça suas provas e acompanhe o envio.'
    : manage
      ? 'Gere com o Tuco a partir do tema e da BNCC, ou monte com questões do banco.'
      : 'Consulte as avaliações da escola.'

  return (
    <div className="pe pl">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Avaliações</h1>
          <p className="pl-head__sub">{subtitle}</p>
        </div>
        {manage ? (
          <div className="al-create">
            <Link className="pe-btn pe-btn--secondary" to="/avaliacoes/novo"><IconPlus /> Montar sem IA</Link>
            <Link className="pe-btn pe-btn--primary" to="/avaliacoes/novo?gerar=1"><IconSparkles /> Gerar com IA</Link>
          </div>
        ) : null}
      </div>
      {error ? <Banner tone="error">{error}</Banner> : null}
      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input className="pe-input pl-search__input" type="search" placeholder="Buscar avaliações" aria-label="Buscar avaliações" value={q} onChange={(e) => update((p) => (e.target.value ? p.set('q', e.target.value) : p.delete('q')))} />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={filterSubject} options={[...new Set(items.map((item) => item.subject).filter(Boolean))].map((item) => ({ value: item, label: item }))} onChange={(v) => update((p) => (v ? p.set('subject', v) : p.delete('subject')))} />
          <FilterSelect label="Série" value={filterGrade} options={[...new Set(items.map((item) => item.grade).filter(Boolean))].map((item) => ({ value: item, label: item }))} onChange={(v) => update((p) => (v ? p.set('grade', v) : p.delete('grade')))} />
        </div>
      </div>
      {tabs.length > 0 ? (
        <div className="pl-tabs-row">
          <Tabs tabs={tabs.map((item) => ({ id: item.id, label: item.label, count: item.id === tab.id ? visible.length : undefined }))} active={tab.id} onChange={(id) => update((p) => (id === 'todas' ? p.delete('tab') : p.set('tab', id)))} idPrefix="situacao-avaliacao" label="Filtrar por situação" panels={false} className="pe-tabs pl-tabs" />
        </div>
      ) : null}
      {loading ? <p role="status" className="pe-loading pl-loading">Carregando avaliações…</p> : null}
      {!loading && visible.length === 0 ? (
        <ListEmpty
          icon={IconAssessment}
          title={q || filterSubject || filterGrade ? 'Nenhuma avaliação com esses filtros' : student ? 'Nenhuma avaliação para fazer' : 'Nenhuma avaliação ainda'}
          text={student ? 'Quando o professor publicar uma avaliação para a sua turma, ela aparece aqui.' : 'Conte o tema e a série e o Tuco monta a prova com gabarito e habilidades da BNCC.'}
          action={manage ? <Link className="pe-btn pe-btn--primary" to="/avaliacoes/novo?gerar=1"><IconSparkles /> Gerar a primeira avaliação</Link> : null}
        />
      ) : null}
      {!loading && visible.length > 0 ? (
        <div className="al-list" role="region" aria-label="Avaliações">
          <div className="al-list__head" aria-hidden="true">
            <span>Avaliação</span>
            <span>Questões</span>
            {!student ? <span>Situação</span> : null}
            <span>Atualizada</span>
            <span />
          </div>
          <ul className="al-rows">
            {visible.map((item) => {
              const questions = item.items ?? []
              const n = questions.length
              return (
                <li key={item.id} className={`al-row${student ? ' al-row--student' : ''}`}>
                  <div className="al-row__main">
                    <h2 className="al-row__title">
                      <Link className="al-row__link" to={`/avaliacoes/${item.id}`}>{item.title}</Link>
                      {item.origin === 'ai' ? <span className="al-row__ai" title="Gerada com IA" aria-label="Gerada com IA"><IconSparkles /></span> : null}
                    </h2>
                    <p className="al-row__meta">{assessmentListMeta(item, classNames(item.class_ids))}</p>
                  </div>
                  <p className="al-row__count">
                    <strong>{questionCountLabel(n)}</strong>
                    {n > 0 ? <span>{pointsLabel(totalPoints(questions))}</span> : null}
                  </p>
                  {!student ? <p className="al-row__status"><span className={`pe-tag pe-tag--${statusTone(item.status)}`}>{assessmentStatusLabel(item.status)}</span></p> : null}
                  <p className="al-row__date">{item.updated_at ? relativeDate(item.updated_at) : '—'}</p>
                  <div className="al-row__tools">
                    {!student && n > 0 ? (
                      <button type="button" className="al-row__icon" aria-label={`Imprimir ${item.title}`} title="Imprimir" onClick={() => printExam(item)}>
                        <IconPrinter />
                      </button>
                    ) : null}
                    {manage && item.status === 'draft' ? (
                      <button type="button" className="al-row__icon al-row__icon--danger" aria-label={`Excluir ${item.title}`} title="Excluir" onClick={() => removeExam(item)}>
                        <IconTrash />
                      </button>
                    ) : null}
                  </div>
                </li>
              )
            })}
          </ul>
        </div>
      ) : null}

      {creating && manage ? (
        <Modal title={generateFirst ? 'Gerar avaliação' : 'Montar avaliação'} onClose={() => navigate('/avaliacoes')}>
          {generateFirst ? (
            <form onSubmit={generate}>
              <Field id="assessment-theme" label="Tema" value={theme} onChange={(e) => setTheme(e.target.value)} required />
              <Field id="assessment-subject" label="Disciplina" value={subject} onChange={(e) => setSubject(e.target.value)} />
              <Field id="assessment-grade" label="Série" value={grade} onChange={(e) => setGrade(e.target.value)} />
              <Field id="assessment-count" label="Quantidade" type="number" min="1" max="20" value={count} onChange={(e) => setCount(e.target.value)} />
              <button type="submit" className="pe-btn pe-btn--primary">Gerar com IA</button>
            </form>
          ) : (
            <>
              <form onSubmit={create}>
                <Field id="assessment-title" label="Título" value={title} onChange={(e) => setTitle(e.target.value)} required />
                <Field id="assessment-subject-manual" label="Disciplina" value={subject} onChange={(e) => setSubject(e.target.value)} />
                <Field id="assessment-grade-manual" label="Série" value={grade} onChange={(e) => setGrade(e.target.value)} />
                <label className="field" htmlFor="assessment-class">
                  <span>Turma</span>
                  <select id="assessment-class" value={classId} onChange={(e) => setClassId(e.target.value)}>
                    <option value="">Sem turma</option>
                    {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </select>
                </label>
                <button type="submit" className="pe-btn pe-btn--primary">Criar rascunho</button>
              </form>
              <form onSubmit={fromPlan}>
                <label className="field" htmlFor="assessment-plan">
                  <span>A partir de um plano</span>
                  <select id="assessment-plan" value={planId} onChange={(e) => setPlanId(e.target.value)}>
                    <option value="">Escolha o plano</option>
                    {plans.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
                  </select>
                </label>
                <button type="submit" className="pe-btn pe-btn--secondary" disabled={!planId}>Criar do plano</button>
              </form>
            </>
          )}
        </Modal>
      ) : null}
    </div>
  )
}
