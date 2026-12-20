import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { ListEmpty } from '../components/ListPage.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { IconPlus, IconQuestionBank, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import { Banner, Field, FilterSelect, Modal } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import {
  canManageQuestions,
  filterQuestions,
  linesOf,
  questionListTabs,
} from '../lib/questions.js'

const emptyForm = {
  prompt: '',
  type: 'mcq',
  choices: 'Alternativa A\nAlternativa B',
  answer: 'Alternativa A',
  difficulty: 'medium',
  subject: 'Matemática',
  grade: '5º ano',
  skill: '',
}

export default function QuestionsPage({ role, support }) {
  const confirm = useConfirm()
  const manage = canManageQuestions(role, support)
  const [params, setParams] = useSearchParams()
  const [items, setItems] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [form, setForm] = useState(emptyForm)
  const [editing, setEditing] = useState(null)
  const [generating, setGenerating] = useState(false)
  const [theme, setTheme] = useState('')
  const [count, setCount] = useState('2')
  const [genType, setGenType] = useState('mcq')
  const tabs = questionListTabs()
  const tab = tabs.find((item) => item.id === params.get('tab'))?.id ?? 'todas'
  const q = params.get('q') ?? ''
  const type = params.get('type') ?? ''
  const subject = params.get('subject') ?? ''
  const grade = params.get('grade') ?? ''
  const difficulty = params.get('difficulty') ?? ''

  function update(mutate) {
    const next = new URLSearchParams(params)
    mutate(next)
    setParams(next, { replace: true })
  }

  async function load() {
    const data = await request('/v1/questions')
    setItems(data.items ?? [])
  }

  useEffect(() => {
    if (!manage) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        const data = await request('/v1/questions')
        if (!cancelled) {
          setItems(data.items ?? [])
          setError('')
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [manage])

  const visible = useMemo(
    () => filterQuestions(items, { tab, q, type, subject, grade, difficulty }),
    [items, tab, q, type, subject, grade, difficulty],
  )
  const filtering = Boolean(q || type || subject || grade || difficulty)

  function bodyFromForm() {
    return {
      prompt: form.prompt,
      type: form.type,
      choices: form.type === 'mcq' ? linesOf(form.choices) : [],
      answer: form.answer,
      difficulty: form.difficulty,
      subject: form.subject,
      grade: form.grade,
      skill_codes: form.skill ? [form.skill] : [],
    }
  }

  async function save(event) {
    event.preventDefault()
    try {
      if (editing?.id) await request(`/v1/questions/${editing.id}`, { method: 'PATCH', body: bodyFromForm() })
      else await request('/v1/questions', { method: 'POST', body: bodyFromForm() })
      setEditing(null)
      setForm(emptyForm)
      await load()
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function generate(event) {
    event.preventDefault()
    try {
      await request('/v1/questions/generate', {
        method: 'POST',
        body: { subject: form.subject, grade: form.grade, theme, count: Number(count) || 1, type: genType, skill_codes: form.skill ? [form.skill] : [] },
      })
      setGenerating(false)
      setTheme('')
      await load()
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function remove(item) {
    const ok = await confirm({
      title: 'Excluir questão?',
      message: 'A questão sai do banco. As avaliações que já usam esta questão não mudam. Não dá para desfazer.',
      confirmLabel: 'Excluir questão',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await request(`/v1/questions/${item.id}`, { method: 'DELETE', body: {} })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  if (!manage) {
    return <ListEmpty icon={IconQuestionBank} title="Sem permissão" text="O banco de questões fica com professor e coordenação." />
  }

  return (
    <div className="pe pl ql">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Banco de questões</h1>
          <p className="pl-head__sub">Suas questões e as dos colegas que dão as mesmas disciplinas, prontas para reaproveitar nas avaliações.</p>
        </div>
        <div className="al-create">
          <button type="button" className="pe-btn pe-btn--secondary" onClick={() => { setForm(emptyForm); setEditing({}) }}>
            <IconPlus /> Nova questão
          </button>
          <button type="button" className="pe-btn pe-btn--primary" onClick={() => setGenerating(true)}>
            <IconSparkles /> Gerar com IA
          </button>
        </div>
      </div>
      {error ? <Banner tone="error">{error}</Banner> : null}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input className="pe-input pl-search__input" type="search" placeholder="Buscar por enunciado" aria-label="Buscar por enunciado" value={q} onChange={(e) => update((p) => { if (e.target.value) p.set('q', e.target.value); else p.delete('q') })} />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={subject} options={[...new Set(items.map((item) => item.subject).filter(Boolean))].map((item) => ({ value: item, label: item }))} onChange={(v) => update((p) => { if (v) p.set('subject', v); else p.delete('subject') })} />
          <FilterSelect label="Série" value={grade} options={[...new Set(items.map((item) => item.grade).filter(Boolean))].map((item) => ({ value: item, label: item }))} onChange={(v) => update((p) => { if (v) p.set('grade', v); else p.delete('grade') })} />
          <FilterSelect label="Dificuldade" value={difficulty} options={[{ value: 'easy', label: 'Fácil' }, { value: 'medium', label: 'Média' }, { value: 'hard', label: 'Difícil' }]} onChange={(v) => update((p) => { if (v) p.set('difficulty', v); else p.delete('difficulty') })} />
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          tabs={tabs.map((item) => ({ id: item.id, label: item.label, count: item.id === tab ? visible.length : undefined }))}
          active={tab}
          onChange={(id) => update((p) => { if (id === 'todas') p.delete('tab'); else p.set('tab', id) })}
          idPrefix="banco"
          label="Filtrar por habilidade BNCC"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      {loading ? <p role="status" className="pe-loading pl-loading">Carregando questões…</p> : null}

      {!loading && items.length > 0 ? (
        <div className="ql-types" role="radiogroup" aria-label="Tipo de questão">
          {[['', 'Todos os tipos'], ['mcq', 'Múltipla escolha'], ['true_false', 'Verdadeiro ou falso'], ['open', 'Discursiva']].map(([value, label]) => (
            <button key={value || 'todos'} type="button" role="radio" aria-checked={type === value} className={`ql-type${type === value ? ' is-on' : ''}`} onClick={() => update((p) => { if (value) p.set('type', value); else p.delete('type') })}>
              {label}
              <span className="ql-type__count">{value ? items.filter((item) => item.type === value).length : items.length}</span>
            </button>
          ))}
        </div>
      ) : null}

      {!loading && visible.length === 0 ? (
        <ListEmpty
          icon={IconQuestionBank}
          title={filtering ? 'Nenhuma questão com esses filtros' : tab === 'sem-bncc' ? 'Nenhuma questão sem habilidade BNCC' : 'Seu banco ainda não tem questões'}
          text={filtering ? 'Tente outro termo ou limpe os filtros.' : 'Gere com o Tuco a partir do tema e da BNCC, ou escreva a primeira.'}
        />
      ) : null}

      {!loading && visible.length > 0 ? (
        <div className="qcard-list ql-list">
          {visible.map((item, index) => (
            <QuestionCard
              key={item.id}
              question={item}
              index={index}
              collapsible
              details={[item.subject, item.grade].filter(Boolean)}
              flagMissingSkills
              onEdit={() => { setEditing(item); setForm({ prompt: item.prompt ?? '', type: item.type ?? 'open', choices: (item.choices ?? []).join('\n'), answer: item.answer ?? '', difficulty: item.difficulty ?? 'medium', subject: item.subject ?? '', grade: item.grade ?? '', skill: (item.skill_codes ?? [])[0] ?? '' }) }}
              onRemove={() => remove(item)}
            />
          ))}
        </div>
      ) : null}

      {editing ? (
        <Modal title={editing.id ? 'Editar questão' : 'Nova questão'} onClose={() => setEditing(null)}>
          <form onSubmit={save}>
            <label className="field" htmlFor="question-prompt">
              <span>Enunciado</span>
              <textarea id="question-prompt" value={form.prompt} onChange={(e) => setForm({ ...form, prompt: e.target.value })} required />
            </label>
            <label className="field" htmlFor="question-kind">
              <span>Tipo</span>
              <select id="question-kind" value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value, answer: e.target.value === 'true_false' ? 'true' : form.answer })}>
                <option value="mcq">Múltipla escolha</option>
                <option value="open">Discursiva</option>
                <option value="true_false">Verdadeiro ou falso</option>
              </select>
            </label>
            {form.type === 'mcq' ? (
              <label className="field" htmlFor="question-choices">
                <span>Alternativas, uma por linha</span>
                <textarea id="question-choices" value={form.choices} onChange={(e) => setForm({ ...form, choices: e.target.value })} />
              </label>
            ) : null}
            <Field id="question-answer" label="Gabarito" value={form.answer} onChange={(e) => setForm({ ...form, answer: e.target.value })} />
            <Field id="question-subject" label="Disciplina" value={form.subject} onChange={(e) => setForm({ ...form, subject: e.target.value })} />
            <Field id="question-grade" label="Série" value={form.grade} onChange={(e) => setForm({ ...form, grade: e.target.value })} />
            <Field id="question-skill" label="Habilidade BNCC" value={form.skill} onChange={(e) => setForm({ ...form, skill: e.target.value })} />
            <button type="submit" className="pe-btn pe-btn--primary">Salvar questão</button>
          </form>
        </Modal>
      ) : null}

      {generating ? (
        <Modal title="Gerar questões" onClose={() => setGenerating(false)}>
          <form onSubmit={generate}>
            <Field id="question-theme" label="Tema" value={theme} onChange={(e) => setTheme(e.target.value)} required />
            <Field id="question-count" label="Quantidade" type="number" min="1" max="20" value={count} onChange={(e) => setCount(e.target.value)} />
            <label className="field" htmlFor="question-gen-type">
              <span>Tipo</span>
              <select id="question-gen-type" value={genType} onChange={(e) => setGenType(e.target.value)}>
                <option value="mcq">Múltipla escolha</option>
                <option value="open">Discursiva</option>
                <option value="true_false">Verdadeiro ou falso</option>
              </select>
            </label>
            <button type="submit" className="pe-btn pe-btn--primary"><IconSparkles /> Gerar com IA</button>
          </form>
        </Modal>
      ) : null}
    </div>
  )
}
