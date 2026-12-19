import { useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import EnemProgressView, { EnemProgressBody } from '../components/literacy/EnemProgressView.jsx'
import '../components/literacy/Literacy.css'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner, Chip, Modal } from '../components/ui.jsx'
import AICost from '../components/AICost.jsx'
import { useAIBlocked } from '../hooks/useAICredits.jsx'
import PendingPanel from '../components/literacy/PendingPanel.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useCorrectionQueue } from '../hooks/useCorrectionQueue.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLiteracyManage } from '../hooks/useLiteracyManage.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  DIFFICULTY_LABEL,
  ENEM_MODE_SHORT,
  ENEM_COMPETENCIES,
  competencyLabel,
  delta,
  deltaText,
  deltaTone,
  enemActivityKind,
  enemBand,
  enemClasses,
  enemModeFor,
  enemTasks,
  nextEnemTask,
  TASK_STATE_LABEL,
  gradesRange,
  isEnemActivity,
  topicBody,
  topicErrors,
  topicForm,
  keysText,
  weakestKeys,
} from '../lib/enem.js'
import { ACTIVITY_STATUS_LABEL, ENEM_DISCLAIMER, ENEM_GRADES, ENEM_MODE_LABEL, ENEM_RUBRIC_ID, dueLabel, gradeLabel } from '../lib/literacy.js'
import { pendingCount } from '../lib/correctionQueue.js'
import './ModulePages.css'

const TABS = [
  { id: 'turmas', label: 'Desempenho' },
  { id: 'aplicadas', label: 'Redações e simulados' },
  { id: 'temas', label: 'Banco de temas' },
  { id: 'trilha', label: 'Trilha por série' },
]

/**
 * Redação ENEM (SPEC-023 Fase 2, PRD §7 e §12). Equipe: desempenho da turma por
 * competência, redações e simulados aplicados, banco de temas e trilha do 9º ao
 * 3º EM. Aluno: o que fazer agora, a trilha da série, a evolução e o que treinar.
 * Com `:studentId`, a evolução ENEM de um aluno.
 */
export default function EnemPage() {
  const { studentId } = useParams()
  const { isStudent } = useRole()
  useDocumentTitle(isStudent ? 'Minha preparação ENEM' : 'Redação ENEM')
  if (isStudent) return <StudentEnem />
  if (studentId) return <StudentEnemForStaff studentId={studentId} />
  return <StaffEnem />
}

function StaffEnem() {
  const [params, setParams] = useSearchParams()
  const { canManage } = useLiteracyManage()
  // Tudo do ENEM fica aqui, inclusive as correções (só as redações da matriz ENEM).
  const queue = useCorrectionQueue(canManage)
  const count = pendingCount(queue.waiting.data?.items, queue.pending.data?.items, 'enem')
  const tabs = canManage ? [{ id: 'pendentes', label: 'Correções pendentes', count }, ...TABS] : TABS
  const first = tabs[0].id
  const tab = tabs.some((t) => t.id === params.get('aba')) ? params.get('aba') : first
  const setTab = (id) => setParams(id === first ? {} : { aba: id }, { replace: true })
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h2 className="lit-section-title">Redação ENEM</h2>
          <p className="page-head__subtitle">Do 9º ano ao 3º ano do Ensino Médio, pelas cinco competências da matriz.</p>
        </div>
      </header>
      <Tabs tabs={tabs} active={tab} onChange={setTab} idPrefix="enem" label="Redação ENEM" />
      <TabPanel idPrefix="enem" id={tab}>
        {tab === 'pendentes' && <PendingPanel queue={queue} scope="enem" />}
        {tab === 'turmas' && <ClassesTab />}
        {tab === 'aplicadas' && <AppliedTab onPickTopic={() => setTab('temas')} />}
        {tab === 'temas' && <TopicsBank />}
        {tab === 'trilha' && <TrackView />}
      </TabPanel>
    </div>
  )
}

/* ---------- Desempenho (PRD §7.7, §8.4, §12.3 "Indicadores ENEM") ---------- */

function ClassesTab() {
  const { scopeLabel } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.literacyOverview(signal), { deps: [] })
  const [selected, setSelected] = useState('')
  if (loading && !data) return <PanelLoading rows={3} label="Carregando turmas…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const classes = enemClasses(data.items ?? [])
  if (!classes.length)
    return <PanelEmpty message={`Nenhuma turma do 9º ano ao 3º ano do Ensino Médio ${scopeLabel}. A trilha ENEM começa no 9º ano.`} />
  const current = classes.some((c) => c.class_id === selected) ? selected : classes[0].class_id
  return (
    <div className="lit-rubrics">
      {classes.length > 1 && (
        <div className="lit-toolbar">
          <label className="field lit-class-picker">
            <span className="field__label">Turma</span>
            <select className="select" value={current} onChange={(e) => setSelected(e.target.value)}>
              {classes.map((c) => (
                <option key={c.class_id} value={c.class_id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
        </div>
      )}
      <ClassEnem key={current} classId={current} />
    </div>
  )
}

function ClassEnem({ classId }) {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => api.classEnemProgress(classId, signal), { deps: [classId] })
  if (loading && !data) return <PanelLoading rows={4} label="Carregando a turma…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const d = data
  const weakest = weakestKeys(d.avg)
  const students = d.students ?? []
  return (
    <>
      <div className="lit-section-head">
        <h2 className="lit-h3">{d.name}</h2>
        <Chip tone="neutral">{ENEM_MODE_LABEL[d.mode] ?? d.mode}</Chip>
      </div>
      {d.mode === 'formativo' && (
        <p className="lit-muted">
          No 9º ano a avaliação é formativa: o aluno vê só o nível de cada competência, sem pontos. Os pontos abaixo são para você acompanhar a turma.
        </p>
      )}
      <div className="lit-metrics" aria-label="Resumo da turma">
        <div className="lit-metric">
          <span className="lit-metric__value">
            {d.essays}/{students.length}
          </span>
          <span className="lit-metric__label">Alunos com redação corrigida</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{d.avg.total != null ? Math.round(d.avg.total) : '—'}</span>
          <span className="lit-metric__label">Total médio estimado (de 1.000)</span>
        </div>
        <div className="lit-metric">
          <span className="lit-metric__value">{weakest.length ? keysText(weakest) : '—'}</span>
          <span className="lit-metric__label">{weakest.length > 1 ? 'Competências' : 'Competência'} com mais dificuldade</span>
        </div>
      </div>
      {d.essays === 0 ? (
        <PanelEmpty message="Nenhuma redação ENEM corrigida e publicada nesta turma ainda. Aplique um tema e publique as correções para ver o desempenho." />
      ) : (
        <>
          <section aria-label="Média por competência">
            <h2 className="lit-h3">Média por competência · última redação de cada aluno</h2>
            <ul className="lit-bars lit-bars--wide lit-bars--enem">
              {ENEM_COMPETENCIES.map((c) => (
                <li key={c.key}>
                  <span className="lit-bars__label" title={competencyLabel(c.key)}>
                    {weakest.includes(c.key) ? <strong>{competencyLabel(c.key)}</strong> : competencyLabel(c.key)}
                    {weakest.includes(c.key) && <span className="lit-trend lit-trend--down"> · mais fraca</span>}
                  </span>
                  <span className="lit-bars__track">
                    <span className={`lit-bars__fill lit-bars__fill--${enemBand(d.avg[c.key])}`} style={{ width: `${((d.avg[c.key] ?? 0) / 200) * 100}%` }} />
                  </span>
                  <span className="lit-bars__value">
                    {Math.round(d.avg[c.key] ?? 0)} / 200
                  </span>
                </li>
              ))}
            </ul>
          </section>
          <section aria-label="Alunos">
            <h2 className="lit-h3">Alunos</h2>
            <div className="lit-table-wrap">
              <table className="lit-table">
                <thead>
                  <tr>
                    <th scope="col">Aluno</th>
                    <th scope="col">Redações</th>
                    <th scope="col">Última (total)</th>
                    <th scope="col">Desde a anterior</th>
                    <th scope="col">Mais fraca(s)</th>
                  </tr>
                </thead>
                <tbody>
                  {students.map((s) => {
                    const dt = delta(s.last?.total, s.previous?.total)
                    return (
                      <tr key={s.student_id}>
                        <th scope="row">
                          <Link className="lit-card__link" to={href(`/letramento/redacao-enem/alunos/${s.student_id}`)}>
                            {s.name}
                          </Link>
                        </th>
                        <td>{s.essays}</td>
                        <td>{s.last ? s.last.total : <span className="lit-muted">Sem redação corrigida</span>}</td>
                        <td>{dt == null ? '—' : <span className={`lit-trend lit-trend--${deltaTone(dt)}`}>{deltaText(dt)}</span>}</td>
                        <td>{!s.last ? '—' : s.weakest?.length ? s.weakest.map(competencyLabel).join(', ') : <span className="lit-muted">Todas iguais</span>}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </section>
        </>
      )}
      <p className="lit-ai-note">{d.disclaimer || ENEM_DISCLAIMER}</p>
    </>
  )
}

/* ---------- Redações e simulados aplicados (PRD §7.6, RF-018, RF-019) ---------- */

function AppliedTab({ onPickTopic }) {
  const { href } = useRole()
  const { canManage } = useLiteracyManage()
  const { data, error, loading, reload } = useAsync((signal) => api.listActivities({}, signal))
  const prompts = useAsync((signal) => (canManage ? api.listPrompts({}, signal) : Promise.resolve({ items: [] })), { deps: [canManage] })
  const [failure, setFailure] = useState('')
  if (loading && !data) return <PanelLoading rows={3} label="Carregando redações…" />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = (data?.items ?? []).filter(isEnemActivity)
  // Propostas da matriz ENEM que ainda não viraram atividade (ex.: "Aplicar tema" sem publicar).
  const applied = new Set(items.map((a) => a.prompt_id))
  const drafts = (prompts.data?.items ?? []).filter((p) => p.rubric_id === ENEM_RUBRIC_ID && p.status !== 'archived' && !applied.has(p.id))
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
      <p className="lit-muted">
        Para aplicar, escolha um tema no banco, revise a proposta e publique para a turma. Com tempo de prova, a redação vira simulado: cronômetro, salvamento automático e envio
        ao fim do tempo.
      </p>
      {canManage && (
        <div className="lit-toolbar">
          <div className="lit-toolbar__actions">
            <button type="button" className="btn btn--primary" onClick={onPickTopic}>
              Escolher tema no banco
            </button>
          </div>
        </div>
      )}
      {drafts.length > 0 && (
        <section aria-labelledby="enem-drafts">
          <h2 id="enem-drafts" className="lit-h3">
            Propostas ainda não aplicadas
          </h2>
          <ul className="lit-rubrics__list">
            {drafts.map((p) => (
              <li key={p.id}>
                <Link className="lit-card" to={href(`/letramento/redacao-enem/propostas/${p.id}`)}>
                  <span className="lit-card__title">{p.title}</span>
                  <span className="lit-card__meta">{gradeLabel(p.grade)}</span>
                  <span className="lit-card__chips">
                    <Chip tone={p.status === 'approved' ? 'teal' : 'neutral'}>{p.status === 'approved' ? 'Aprovada, falta publicar' : 'Rascunho'}</Chip>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      {!items.length ? (
        <PanelEmpty message="Nenhuma redação ENEM aplicada ainda." />
      ) : (
        <ul className="lit-rubrics__list">
          {items.map((a) => {
            const kind = enemActivityKind(a)
            return (
              <li key={a.id}>
                <div className="lit-card lit-card--static">
                  <Link className="lit-card__title lit-card__link" to={href(`/letramento/redacao-enem/atividades/${a.id}`)}>
                    {a.prompt.title}
                  </Link>
                  <span className="lit-card__meta">
                    {gradeLabel(a.prompt.grade)} · {dueLabel(a.due_at)}
                  </span>
                  <span className="lit-card__chips">
                    <Chip tone={kind.kind === 'simulado' ? 'amber' : 'neutral'}>{kind.label}</Chip>
                    <Chip tone={a.status === 'published' ? 'teal' : 'neutral'}>{ACTIVITY_STATUS_LABEL[a.status]}</Chip>
                  </span>
                  {canManage && a.status === 'published' && (
                    <button type="button" className="btn btn--subtle" onClick={() => close(a)}>
                      Encerrar envios
                    </button>
                  )}
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}

/* ---------- Banco de temas (PRD §7.8, RF-020) ---------- */

function TopicsBank() {
  const navigate = useNavigate()
  const { href } = useRole()
  const { canManage } = useLiteracyManage()
  const [filters, setFilters] = useState({ grade: '', q: '' })
  const { data, error, loading, reload } = useAsync((signal) => api.listTopics(filters, signal), { deps: [filters.grade, filters.q] })
  const [using, setUsing] = useState(null)
  // false: fechado; 'manual' ou 'ai' (o mesmo formulário, com o pedido à IA no topo).
  const [creating, setCreating] = useState(false)
  const [failure, setFailure] = useState('')

  const use = async (topic, grade) => {
    setFailure('')
    try {
      const p = await api.useTopic(topic.id, grade)
      navigate(href(`/letramento/redacao-enem/propostas/${p.id}`))
    } catch (err) {
      setUsing(null)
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
      <div className="lit-toolbar">
        <label className="field lit-toolbar__search">
          <span className="field__label">Buscar tema</span>
          <input className="input" type="search" value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })} />
        </label>
        <label className="field">
          <span className="field__label">Série</span>
          <select className="select" value={filters.grade} onChange={(e) => setFilters({ ...filters, grade: e.target.value })}>
            <option value="">Todas</option>
            {ENEM_GRADES.map((g) => (
              <option key={g} value={g}>
                {gradeLabel(g)}
              </option>
            ))}
          </select>
        </label>
        {canManage && (
          <div className="lit-toolbar__actions">
            <button type="button" className="btn btn--ghost" onClick={() => setCreating('manual')}>
              Novo tema da escola
            </button>
            <button type="button" className="btn btn--ai" onClick={() => setCreating('ai')}>
              Gerar com IA
            </button>
          </div>
        )}
      </div>
      {loading && !data ? (
        <PanelLoading rows={3} />
      ) : error ? (
        <PanelError error={error} onRetry={reload} />
      ) : !(data?.items ?? []).length ? (
        <PanelEmpty message="Nenhum tema com esses filtros." />
      ) : (
        <ul className="lit-rubrics__list">
          {data.items.map((t) => (
            <li key={t.id}>
              <TopicCard topic={t} canManage={canManage} onUse={() => setUsing(t)} />
            </li>
          ))}
        </ul>
      )}
      {using && (
        <Modal title="Aplicar tema" onClose={() => setUsing(null)}>
          <p className="lit-card__title">{using.theme}</p>
          <ol className="lit-list lit-steps">
            <li>Escolha a série: ela define o modo de avaliação.</li>
            <li>Revise e aprove a proposta, que nasce em rascunho com a matriz ENEM.</li>
            <li>Publique para a turma. Informe o tempo de prova para aplicar como simulado.</li>
          </ol>
          <div className="lit-actions">
            {using.grades.map((g) => (
              <button key={g} type="button" className="btn btn--ghost" onClick={() => use(using, g)}>
                {gradeLabel(g)} · {ENEM_MODE_SHORT[enemModeFor(g)]}
              </button>
            ))}
          </div>
        </Modal>
      )}
      {creating && <NewTopicModal withAI={creating === 'ai'} onClose={() => setCreating(false)} onDone={() => (setCreating(false), reload())} />}
    </div>
  )
}

function TopicCard({ topic: t, canManage, onUse }) {
  const meta = [t.area, gradesRange(t.grades, gradeLabel), DIFFICULTY_LABEL[t.difficulty] && `Dificuldade ${DIFFICULTY_LABEL[t.difficulty].toLowerCase()}`].filter(Boolean)
  return (
    <div className="lit-card lit-card--static">
      <span className="lit-card__title">{t.theme}</span>
      <span className="lit-card__meta">{meta.join(' · ')}</span>
      <span className="lit-card__chips">
        {t.global ? <Chip tone="teal">DIDAX</Chip> : <Chip>Da escola</Chip>}
        {t.provisional && <Chip tone="amber">Provisório</Chip>}
      </span>
      <details className="lit-details lit-topic__details">
        <summary>Contextualização e textos motivadores ({t.motivating_texts.length})</summary>
        {t.context && <p className="lit-criteria__text">{t.context}</p>}
        {t.motivating_texts.map((m, i) => (
          <blockquote key={i} className="lit-topic__text">
            <strong>{m.title || `Texto ${i + 1}`}</strong>
            <p>{m.body}</p>
            {m.source && <cite>Fonte: {m.source}</cite>}
          </blockquote>
        ))}
        <p className="lit-muted">
          {t.source ? `Fonte: ${t.source}` : 'Sem fonte registrada'}
          {t.year ? ` · ${t.year}` : ''}
        </p>
      </details>
      {canManage && (
        <button type="button" className="btn btn--subtle" onClick={onUse}>
          Aplicar tema
        </button>
      )}
    </div>
  )
}

function NewTopicModal({ withAI = false, onClose, onDone }) {
  const [form, setForm] = useState(() => topicForm(null, ENEM_GRADES))
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)
  const [error, setError] = useState('')
  const [idea, setIdea] = useState('')
  const [generating, setGenerating] = useState(false)
  const [generated, setGenerated] = useState(false)
  const aiBlocked = useAIBlocked()
  const errors = topicErrors(form)
  const toggleGrade = (g) => setForm({ ...form, grades: form.grades.includes(g) ? form.grades.filter((x) => x !== g) : [...form.grades, g] })
  const setText = (i, patch) => setForm({ ...form, texts: form.texts.map((t, j) => (j === i ? { ...t, ...patch } : t)) })
  const removeText = (i) => setForm({ ...form, texts: form.texts.filter((_, j) => j !== i) })
  const addText = () => setForm({ ...form, texts: [...form.texts, { title: `Texto ${form.texts.length + 1}`, body: '' }] })

  // A IA preenche o formulário; nada é salvo até o professor revisar e clicar em Salvar.
  const generate = async () => {
    if (!form.grades.length) {
      setTried(true)
      return
    }
    setGenerating(true)
    setError('')
    try {
      const draft = await api.generateTopic({ grades: form.grades, idea: idea.trim(), area: form.area.trim(), difficulty: form.difficulty })
      setForm(topicForm(draft, form.grades))
      setGenerated(true)
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setGenerating(false)
    }
  }
  const save = async () => {
    setTried(true)
    if (Object.keys(errors).length) return
    setBusy(true)
    setError('')
    try {
      await api.createTopic(topicBody(form))
      onDone()
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  const show = (k) => tried && errors[k]
  const locked = busy || generating
  return (
    <Modal
      title={withAI ? 'Gerar tema com IA' : 'Novo tema da escola'}
      onClose={generating ? () => {} : onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={generating}>
            Cancelar
          </button>
          <button type="button" className="btn btn--primary" onClick={save} disabled={locked}>
            Salvar tema
          </button>
        </>
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      {withAI && (
        <div className="lit-topic-ai">
          <label className="field">
            <span className="field__label">Assunto (opcional)</span>
            <input
              className="input"
              value={idea}
              placeholder="Ex.: lixo eletrônico, saúde mental dos jovens"
              disabled={locked}
              onChange={(e) => setIdea(e.target.value)}
            />
            <span className="field__hint">A IA usa também a área, as séries e a dificuldade escolhidas abaixo.</span>
          </label>
          <div className="ai-cost-row">
            <button type="button" className="btn btn--ai" onClick={generate} disabled={locked || aiBlocked}>
              {generating ? 'Gerando…' : generated ? 'Gerar outro' : 'Gerar rascunho'}
            </button>
            <AICost feature="letramento_proposta" />
          </div>
          {generated && (
            <p className="lit-muted">
              Rascunho da IA: revise o tema e os textos antes de salvar. Os textos motivadores não trazem dados, leis nem citações reais; se quiser
              usar um dado, inclua com a fonte.
            </p>
          )}
        </div>
      )}
      <label className="field">
        <span className="field__label">Tema</span>
        <input className="input" value={form.theme} aria-invalid={Boolean(show('theme'))} disabled={generating} onChange={(e) => setForm({ ...form, theme: e.target.value })} />
        {show('theme') && <span className="field__error">{errors.theme}</span>}
      </label>
      <label className="field">
        <span className="field__label">Contextualização</span>
        <textarea className="textarea" rows={3} value={form.context} disabled={generating} onChange={(e) => setForm({ ...form, context: e.target.value })} />
      </label>
      <label className="field">
        <span className="field__label">Área temática</span>
        <input
          className="input"
          value={form.area}
          placeholder="Ex.: Saúde, Tecnologia, Meio ambiente"
          disabled={generating}
          onChange={(e) => setForm({ ...form, area: e.target.value })}
        />
      </label>
      <fieldset className="field lit-fieldset">
        <legend className="field__label">Séries</legend>
        <div className="lit-checks">
          {ENEM_GRADES.map((g) => (
            <label key={g} className="lit-check">
              <input type="checkbox" checked={form.grades.includes(g)} disabled={generating} onChange={() => toggleGrade(g)} />
              {gradeLabel(g)}
            </label>
          ))}
        </div>
        {show('grades') && <span className="field__error">{errors.grades}</span>}
      </fieldset>
      <label className="field">
        <span className="field__label">Dificuldade</span>
        <select className="select" value={form.difficulty} disabled={generating} onChange={(e) => setForm({ ...form, difficulty: e.target.value })}>
          <option value="">Não informada</option>
          {Object.entries(DIFFICULTY_LABEL).map(([v, l]) => (
            <option key={v} value={v}>
              {l}
            </option>
          ))}
        </select>
      </label>
      <fieldset className="field lit-fieldset">
        <legend className="field__label">Textos motivadores (opcional)</legend>
        {form.texts.map((t, i) => (
          <div key={i} className="lit-topic-text">
            <div className="lit-topic-text__head">
              <input
                className="input"
                value={t.title}
                aria-label={`Título do texto motivador ${i + 1}`}
                disabled={generating}
                onChange={(e) => setText(i, { title: e.target.value })}
              />
              {form.texts.length > 1 && (
                <button type="button" className="btn btn--subtle" disabled={generating} onClick={() => removeText(i)}>
                  Remover
                </button>
              )}
            </div>
            <textarea
              className="textarea"
              rows={4}
              value={t.body}
              aria-label={`Texto motivador ${i + 1}`}
              disabled={generating}
              onChange={(e) => setText(i, { body: e.target.value })}
            />
          </div>
        ))}
        {form.texts.length < MAX_TOPIC_TEXTS && (
          <button type="button" className="btn btn--subtle lit-topic-text__add" disabled={generating} onClick={addText}>
            Adicionar texto motivador
          </button>
        )}
        <span className="field__hint">Use texto próprio ou com fonte citada. Não copie material protegido nem invente dados.</span>
      </fieldset>
      <label className="field">
        <span className="field__label">Fonte</span>
        <input className="input" value={form.source} aria-invalid={Boolean(show('source'))} disabled={generating} onChange={(e) => setForm({ ...form, source: e.target.value })} />
        {show('source') && <span className="field__error">{errors.source}</span>}
      </label>
    </Modal>
  )
}

// Limite de textos motivadores por tema (MaxMotivatingTexts no backend).
const MAX_TOPIC_TEXTS = 4

/* ---------- Trilha (PRD §7.2, §7.5, RF-014) ---------- */

function TrackView() {
  const { data, error, loading, reload } = useAsync((signal) => api.enemTrack(signal))
  if (loading && !data) return <PanelLoading rows={4} />
  if (error) return <PanelError error={error} onRetry={reload} />
  return (
    <div className="lit-rubrics">
      <ul className="lit-rubrics__list">
        {data.tracks.map((t) => (
          <li key={t.grade}>
            <div className="lit-card lit-card--static">
              <span className="lit-card__title">{gradeLabel(t.grade)}</span>
              <span className="lit-card__chips">
                <Chip tone="neutral">{ENEM_MODE_LABEL[t.mode]}</Chip>
              </span>
              <span className="lit-card__meta">
                {t.shows_score ? 'O aluno vê a pontuação estimada por competência e o total.' : 'O aluno vê o nível de cada competência e o feedback, sem pontos.'}
              </span>
              <ul className="lit-list">
                {t.focus.map((f) => (
                  <li key={f}>{f}</li>
                ))}
              </ul>
            </div>
          </li>
        ))}
      </ul>
      <p className="lit-ai-note">{data.disclaimer || ENEM_DISCLAIMER}</p>
    </div>
  )
}

/* ---------- Evolução de um aluno (equipe) ---------- */

function StudentEnemForStaff({ studentId }) {
  const { href } = useRole()
  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={href('/letramento/redacao-enem')}>← Redação ENEM</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Evolução na redação ENEM</h1>
          <p className="page-head__subtitle">Redações corrigidas pelas cinco competências, comparadas uma a uma.</p>
        </div>
      </header>
      <EnemProgressView studentId={studentId} />
    </div>
  )
}

/* ---------- Aluno (PRD §12.2 "Minha preparação ENEM", §12.4) ---------- */

function StudentEnem() {
  const { data, error, loading, reload } = useAsync(async (signal) => {
    const [progress, activities, submissions] = await Promise.all([
      api.enemProgress('me', signal),
      api.listActivities({}, signal),
      api.listSubmissions({}, signal),
    ])
    return { progress, activities: activities.items ?? [], submissions: submissions.items ?? [] }
  })
  const sub = data?.progress?.mode ? `${gradeLabel(data.progress.grade)} · ${ENEM_MODE_LABEL[data.progress.mode]}` : 'Sua trilha de redação para o ENEM.'
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Preparação ENEM</h1>
          <p className="page-head__subtitle">{sub}</p>
        </div>
      </header>
      {loading && !data ? (
        <PanelLoading rows={4} label="Carregando sua preparação…" />
      ) : error ? (
        <PanelError error={error} onRetry={reload} />
      ) : !data.progress.mode ? (
        <PanelEmpty message="A preparação para a redação do ENEM começa no 9º ano." />
      ) : (
        <div className="enem-body">
          <NextStep
            tasks={enemTasks(
              data.activities,
              data.submissions,
              (data.progress.points ?? []).map((p) => p.activity_id),
            )}
          />
          <EnemProgressBody data={data.progress} student />
        </div>
      )}
    </div>
  )
}

function NextStep({ tasks }) {
  const { href } = useRole()
  const next = nextEnemTask(tasks)
  const others = tasks.filter((t) => t !== next)
  const to = (t) => href(`/letramento/redacao-enem/atividades/${t.activity.id}`)
  return (
    <>
      {next ? (
        <section className="enem-next" aria-labelledby="enem-next">
          <span className="enem-next__eyebrow">
            {next.state === 'nova' ? 'Próximo passo' : TASK_STATE_LABEL[next.state]} · {next.kind.label}
          </span>
          <h2 id="enem-next" className="enem-next__title">
            {next.activity.prompt.title}
          </h2>
          <p className="enem-next__meta">
            {dueLabel(next.activity.due_at)}
            {next.minutesLeft != null && ` · faltam ${next.minutesLeft} min`}
          </p>
          {next.state === 'nova' && next.kind.kind === 'simulado' && (
            <p className="enem-next__hint">
              O cronômetro começa quando você abrir e não para. Reserve {next.activity.time_limit_minutes} minutos sem interrupção; o texto é enviado sozinho no fim do tempo.
            </p>
          )}
          <Link className="btn btn--primary enem-next__cta" to={to(next)}>
            {next.action}
          </Link>
        </section>
      ) : (
        <section className="enem-next enem-next--idle" aria-label="Próximo passo">
          <p className="enem-next__meta">Nenhuma redação ENEM para fazer agora. Quando o professor publicar uma, ela aparece aqui.</p>
        </section>
      )}
      {others.length > 0 && (
        <ul className="enem-tasks" aria-label="Outras redações">
          {others.map((t) => (
            <li key={t.activity.id}>
              <Link className="enem-task" to={to(t)}>
                <span className="enem-essay__main">
                  <span className="enem-essay__title">{t.activity.prompt.title}</span>
                  <span className="enem-muted">
                    {TASK_STATE_LABEL[t.state]} · {t.kind.label} · {dueLabel(t.activity.due_at)}
                  </span>
                </span>
                <span className="enem-essay__go">{t.action || 'Ver'}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
