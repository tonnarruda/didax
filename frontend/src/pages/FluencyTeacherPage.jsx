import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import * as fluency from '../api/fluency.js'
import { classRoster } from '../api/students.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { Banner, Chip, Field, FilterSelect } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { fluencyGradeNumber, parseWordList, publishedMaterials, selectedStudents, teacherReadingRows, teacherStudentRows, teacherWaitingRows, typedReadingText } from '../lib/fluency.js'
import { toggleTarget } from '../lib/targeting.js'
import './FluencyPages.css'
import './ModulePages.css'
import './PlanEditorPage.css'

const TABS = [
  { id: 'revisar', label: 'Revisar' },
  { id: 'aguardando', label: 'Aguardando' },
  { id: 'alunos', label: 'Alunos' },
]

function rosterItems(data) {
  return data?.items || data || []
}

export default function FluencyTeacherPage() {
  const { href } = useRole()
  const { user } = useAuth()
  const [params, setParams] = useSearchParams()
  const texts = useAsync((signal) => fluency.listTexts(undefined, signal))
  const sessions = useAsync((signal) => fluency.listSessions(undefined, signal))
  const classes = useAsync((signal) => listClasses(signal))
  const [classId, setClassId] = useState('')
  const [studentIds, setStudentIds] = useState([])
  const [textId, setTextId] = useState('')
  const [material, setMaterial] = useState('text')
  const [wordSource, setWordSource] = useState('typed')
  const [typedText, setTypedText] = useState('')
  const [typedWords, setTypedWords] = useState('')
  const [filterClass, setFilterClass] = useState(params.get('turma') || '')
  const [extendedTime, setExtendedTime] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [names, setNames] = useState({})
  const rosterClassId = classId || (params.get('aba') === 'alunos' ? filterClass : '')
  const roster = useAsync(async (signal) => {
    if (!rosterClassId) return { classId: '', items: [] }
    const data = await classRoster(rosterClassId, signal)
    return { classId: rosterClassId, items: rosterItems(data) }
  }, { deps: [rosterClassId] })

  const reloadSessions = sessions.reload
  useEffect(() => {
    const timer = setInterval(() => reloadSessions(), 3000)
    return () => clearInterval(timer)
  }, [reloadSessions])

  const classItems = useMemo(() => classes.data?.items || classes.data || [], [classes.data])
  const classMap = useMemo(
    () => Object.fromEntries(classItems.map((c) => [c.id, c.name])),
    [classItems],
  )

  useEffect(() => {
    const ids = [...new Set([
      ...classItems.map((c) => c.id),
      ...(sessions.data?.items || []).map((s) => s.class_id),
    ].filter(Boolean))]
    if (ids.length === 0) return undefined
    const controller = new AbortController()
    Promise.all(ids.map((id) => classRoster(id, controller.signal).catch(() => ({ items: [] }))))
      .then((rosters) => {
        const next = {}
        rosters.forEach((data) => {
          rosterItems(data).forEach((student) => {
            const id = student.id || student.student_id
            if (id && student.name) next[id] = student.name
          })
        })
        setNames(next)
      })
      .catch(() => {})
    return () => controller.abort()
  }, [classItems, sessions.data])

  const publishedLists = useMemo(
    () => publishedMaterials(texts.data?.items || [], 'words'),
    [texts.data],
  )
  const selectedClass = classItems.find((c) => c.id === classId)
  const rosterReady = Boolean(rosterClassId) && roster.data?.classId === rosterClassId
  const rosterLoading = Boolean(rosterClassId) && !rosterReady
  const rosterStudents = rosterReady ? rosterItems(roster.data) : []
  const chosenStudents = selectedStudents(studentIds)
  const typedList = parseWordList(typedWords)
  const readingText = typedReadingText(typedText)
  const canCurate = user?.role === 'administrador' || user?.role === 'diretor'
  const lookup = { names, classes: classMap, classId: filterClass }
  const sent = teacherReadingRows(sessions.data?.items || [], lookup)
  const doneRows = sent.filter((row) => row.state === 'consolidated' || row.state === 'audio_purged')
  const reviewRows = sent.filter((row) => row.state !== 'consolidated' && row.state !== 'audio_purged')
  const waiting = teacherWaitingRows(sessions.data?.items || [], lookup)
  const studentRows = teacherStudentRows(rosterStudents, sessions.data?.items || [], { classId: filterClass })
  const loading = (sessions.loading && !sessions.data) || (classes.loading && !classes.data)
  const loadError = sessions.error || classes.error
  const aba = params.get('aba')
  const current = aba === 'pedir' || TABS.some((tab) => tab.id === aba) ? aba : 'revisar'
  const tabs = TABS.map((tab) => {
    if (tab.id === 'revisar') return { ...tab, count: reviewRows.filter((row) => row.action === 'Revisar').length }
    if (tab.id === 'aguardando') return { ...tab, count: waiting.length }
    return tab
  })

  function setTab(id) {
    const next = {}
    if (id !== 'revisar') next.aba = id
    if (filterClass) next.turma = filterClass
    setParams(next, { replace: true })
  }

  function changeFilter(nextClass) {
    setFilterClass(nextClass)
    const next = {}
    if (current !== 'revisar') next.aba = current
    if (nextClass) next.turma = nextClass
    setParams(next, { replace: true })
  }

  async function start(e) {
    e.preventDefault()
    if (chosenStudents.length === 0) {
      setError('Escolha ao menos um aluno.')
      return
    }
    const payload = {
      class_id: classId,
      window_id: `janela_${new Date().getFullYear()}`,
      accessibility_flags: extendedTime ? ['extended_time'] : [],
    }
    if (material === 'text') {
      if (!readingText) {
        setError('Digite o texto que o aluno vai ler.')
        return
      }
      const grade = fluencyGradeNumber(selectedClass?.grade)
      if (!grade) {
        setError('A turma precisa ser do 1º ao 5º ano para a leitura.')
        return
      }
      payload.assessment_type = 'text'
      payload.text = readingText
      payload.grade = grade
    } else if (wordSource === 'published') {
      const list = publishedLists.find((t) => t.id === textId)
      if (!list) return
      payload.text_version_id = list.current_version_id
      payload.grade = list.grade
      payload.assessment_type = 'words'
    } else {
      if (typedList.length === 0) {
        setError('Digite ao menos uma palavra para o aluno ler.')
        return
      }
      const grade = fluencyGradeNumber(selectedClass?.grade)
      if (!grade) {
        setError('A turma precisa ser do 1º ao 5º ano para a lista de palavras.')
        return
      }
      payload.assessment_type = 'words'
      payload.words = typedList
      payload.grade = grade
    }
    setBusy(true)
    setError(null)
    try {
      for (const studentRef of chosenStudents) {
        await fluency.createSession({ ...payload, student_ref: studentRef })
      }
      setStudentIds([])
      sessions.reload()
      setTab('aguardando')
    } catch (err) {
      setError(err.userMessage || err.message)
      sessions.reload()
    } finally {
      setBusy(false)
    }
  }

  async function cancel(id) {
    setError(null)
    try {
      await fluency.cancelSession(id)
      sessions.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    }
  }

  async function reprocess(id) {
    setError(null)
    try {
      await fluency.reprocessSession(id)
      sessions.reload()
    } catch (err) {
      setError(err.userMessage || err.message)
    }
  }

  return (
    <div className="flu-teach">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Fluência Leitora</h1>
          <p className="page-head__subtitle">
            {current === 'pedir' && 'Escolha a turma, o material e os alunos que vão ler.'}
            {current === 'aguardando' && 'Leituras pedidas que o aluno ainda não enviou.'}
            {current === 'alunos' && 'Abra a ficha para ver a evolução de cada aluno.'}
            {current === 'revisar' && 'Revise a faixa que a IA sugeriu. A classificação final sai depois da sua revisão.'}
          </p>
        </div>
        <div className="flu-teach__head-actions">
          {current !== 'pedir' && (
            <button className="pe-btn pe-btn--secondary" type="button" onClick={() => setTab('pedir')}>Pedir leitura</button>
          )}
          {canCurate && (
            <Link className="pe-btn pe-btn--secondary" to={href('/fluencia/textos')}>Curadoria de textos</Link>
          )}
        </div>
      </header>

      {error && <Banner tone="error">{error}</Banner>}

      {current === 'pedir' ? (
        <p className="flu-teach__back">
          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => setTab('revisar')}>← Voltar</button>
        </p>
      ) : (
        <Tabs tabs={tabs} active={current} onChange={setTab} idPrefix="flu" label="Fluência Leitora" />
      )}

      {current !== 'pedir' && (
        <div className="flu-teach__toolbar">
          <FilterSelect
            label="Turma"
            value={filterClass}
            onChange={changeFilter}
            options={classItems.map((c) => ({ value: c.id, label: c.name }))}
          />
        </div>
      )}

      {loading && <PanelLoading rows={4} label="Carregando as leituras" />}
      {!loading && loadError && (
        <PanelError error={loadError} onRetry={() => { sessions.reload(); classes.reload() }} />
      )}

      {!loading && !loadError && (
        current === 'pedir' ? (
          <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Pedir leitura</h2>
              <form onSubmit={start}>
                <div className="flu-teach__form">
                  <Field label="Turma">
                    <select className="module-select" value={classId} onChange={(e) => { setClassId(e.target.value); setStudentIds([]) }} required>
                      <option value="">Escolha a turma</option>
                      {classItems.map((c) => (
                        <option key={c.id} value={c.id}>{c.name}</option>
                      ))}
                    </select>
                  </Field>
                  <Field label="O aluno vai ler">
                    <div className="flu-teach__choice" role="group" aria-label="O aluno vai ler">
                      <button
                        className={`pe-btn ${material === 'text' ? 'pe-btn--primary' : 'pe-btn--secondary'}`}
                        type="button"
                        onClick={() => { setMaterial('text'); setTextId('') }}
                      >
                        Texto
                      </button>
                      <button
                        className={`pe-btn ${material === 'words' ? 'pe-btn--primary' : 'pe-btn--secondary'}`}
                        type="button"
                        onClick={() => { setMaterial('words'); setTextId('') }}
                      >
                        Palavras
                      </button>
                    </div>
                  </Field>
                  <div className="flu-teach__students">
                    <Field label="Alunos">
                      {!classId && <p className="flu-teach__hint">Escolha a turma para ver os alunos.</p>}
                      {rosterLoading && <p className="flu-teach__hint">Carregando os alunos…</p>}
                      {classId && !rosterLoading && rosterStudents.length === 0 && (
                        <p className="flu-teach__hint">Esta turma ainda não tem aluno.</p>
                      )}
                      {classId && !rosterLoading && rosterStudents.length > 0 && (
                        <ul className="flu-teach__pick">
                          {rosterStudents.map((s) => {
                            const id = s.id || s.student_id
                            return (
                              <li key={id}>
                                <label className="flu-teach__check">
                                  <input
                                    type="checkbox"
                                    checked={studentIds.includes(id)}
                                    onChange={() => setStudentIds((currentIds) => toggleTarget(currentIds, id))}
                                  />
                                  {s.name}
                                </label>
                              </li>
                            )
                          })}
                        </ul>
                      )}
                    </Field>
                  </div>
                  {material === 'text' && (
                    <div className="flu-teach__material">
                      <Field label="Texto">
                        <textarea
                          className="module-textarea"
                          value={typedText}
                          onChange={(e) => setTypedText(e.target.value)}
                          placeholder="Digite o texto que o aluno vai ler"
                          required
                        />
                      </Field>
                    </div>
                  )}
                  {material === 'words' && (
                    <Field label="Origem das palavras">
                      <div className="flu-teach__choice" role="group" aria-label="Origem das palavras">
                        <button
                          className={`pe-btn ${wordSource === 'typed' ? 'pe-btn--primary' : 'pe-btn--secondary'}`}
                          type="button"
                          onClick={() => setWordSource('typed')}
                        >
                          Digitar agora
                        </button>
                        <button
                          className={`pe-btn ${wordSource === 'published' ? 'pe-btn--primary' : 'pe-btn--secondary'}`}
                          type="button"
                          onClick={() => { setWordSource('published'); setTextId('') }}
                        >
                          Lista publicada
                        </button>
                      </div>
                    </Field>
                  )}
                  {material === 'words' && wordSource === 'published' && (
                    <Field label="Lista publicada">
                      <select className="module-select" value={textId} onChange={(e) => setTextId(e.target.value)} required>
                        <option value="">Escolha a lista</option>
                        {publishedLists.map((t) => (
                          <option key={t.id} value={t.id}>{t.grade}º ano · {t.title || `${t.word_count} palavras`}</option>
                        ))}
                      </select>
                    </Field>
                  )}
                  {material === 'words' && wordSource === 'typed' && (
                    <div className="flu-teach__material">
                      <Field label="Palavras para ler">
                        <textarea
                          className="module-textarea"
                          value={typedWords}
                          onChange={(e) => setTypedWords(e.target.value)}
                          placeholder="Uma palavra por linha, ou separadas por vírgula"
                          required
                        />
                      </Field>
                    </div>
                  )}
                </div>
                <div className="flu-teach__start">
                  <label className="flu-teach__check">
                    <input type="checkbox" checked={extendedTime} onChange={(e) => setExtendedTime(e.target.checked)} />
                    Tempo estendido
                  </label>
                  <button className="pe-btn pe-btn--primary" type="submit" disabled={busy}>Pedir leitura</button>
                </div>
              </form>
              {material === 'words' && wordSource === 'published' && publishedLists.length === 0 && !texts.loading && (
                <p className="flu-teach__hint">Ainda não há lista de palavras publicada. Você pode digitar as palavras agora.</p>
              )}
              {material === 'words' && wordSource === 'typed' && typedList.length > 0 && (
                <p className="flu-teach__hint">{typedList.length} {typedList.length === 1 ? 'palavra' : 'palavras'} para o aluno ler.</p>
              )}
              {chosenStudents.length > 0 && (
                <p className="flu-teach__hint">{chosenStudents.length === 1 ? '1 aluno escolhido.' : `${chosenStudents.length} alunos escolhidos.`}</p>
              )}
              {classItems.length === 0 && !classes.loading && (
                <p className="flu-teach__hint">Você ainda não tem turma para pedir a leitura.</p>
              )}
          </section>
        ) : (
        <TabPanel idPrefix="flu" id={current}>
          {current === 'revisar' && (
            <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Para revisar</h2>
              {reviewRows.length === 0 && doneRows.length === 0 && (
                <p className="flu-teach__empty">Nenhum aluno enviou a leitura ainda.</p>
              )}
              {reviewRows.length === 0 && doneRows.length > 0 && (
                <p className="flu-teach__empty">Nada pendente de revisão agora.</p>
              )}
              {reviewRows.length > 0 && (
                <ul className="flu-teach__list">
                  {reviewRows.map((row) => (
                    <li key={row.id} className="flu-teach__row">
                      <div className="flu-teach__main">
                        <strong className="flu-teach__name">{row.studentName}</strong>
                        <span className="flu-teach__meta">
                          {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      <Chip tone={row.classification === 'IA analisando' ? 'teal' : 'neutral'}>{row.classification}</Chip>
                      <div className="flu-teach__actions">
                        {row.action && (
                          <Link className="pe-btn pe-btn--primary" to={href(`/fluencia/sessoes/${row.id}`)}>{row.action}</Link>
                        )}
                        {row.canReprocess && (
                          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => reprocess(row.id)}>Reprocessar</button>
                        )}
                        {row.canCancel && (
                          <button className="pe-btn pe-btn--secondary" type="button" onClick={() => cancel(row.id)}>Cancelar</button>
                        )}
                      </div>
                    </li>
                  ))}
                </ul>
              )}
              {doneRows.length > 0 && (
                <>
                  <h3 className="flu-teach__subhead">Já revisadas</h3>
                  <ul className="flu-teach__list">
                    {doneRows.map((row) => (
                      <li key={row.id} className="flu-teach__row">
                        <div className="flu-teach__main">
                          <strong className="flu-teach__name">{row.studentName}</strong>
                          <span className="flu-teach__meta">
                            {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                          </span>
                        </div>
                        <Chip tone="neutral">{row.classification}</Chip>
                        <div className="flu-teach__actions">
                          <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>Ver leitura</Link>
                        </div>
                      </li>
                    ))}
                  </ul>
                </>
              )}
            </section>
          )}

          {current === 'aguardando' && (
            <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Aguardando leitura</h2>
              {waiting.length === 0 && (
                <p className="flu-teach__empty">Nenhum aluno está com leitura pendente.</p>
              )}
              {waiting.length > 0 && (
                <ul className="flu-teach__list">
                  {waiting.map((row) => (
                    <li key={row.id} className="flu-teach__row">
                      <div className="flu-teach__main">
                        <strong className="flu-teach__name">{row.studentName}</strong>
                        <span className="flu-teach__meta">
                          {[row.className, row.stateLabel].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      <div className="flu-teach__actions">
                        <button className="pe-btn pe-btn--secondary" type="button" onClick={() => cancel(row.id)}>Cancelar</button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}

          {current === 'alunos' && (
            <section className="card flu-teach__card">
              <h2 className="flu-teach__heading">Alunos da turma</h2>
              {!filterClass && <p className="flu-teach__empty">Escolha a turma para ver os alunos.</p>}
              {filterClass && rosterLoading && <p className="flu-teach__hint">Carregando os alunos…</p>}
              {filterClass && !rosterLoading && studentRows.length === 0 && (
                <p className="flu-teach__empty">Esta turma ainda não tem aluno.</p>
              )}
              {filterClass && !rosterLoading && studentRows.length > 0 && (
                <ul className="flu-teach__list">
                  {studentRows.map((row) => (
                    <li key={row.id} className="flu-teach__row">
                      <div className="flu-teach__main">
                        <strong className="flu-teach__name">{row.name}</strong>
                        <span className="flu-teach__meta">
                          {[row.tierLabel, row.reviewCount ? `${row.reviewCount} para revisar` : '', row.waitingCount ? `${row.waitingCount} aguardando` : ''].filter(Boolean).join(' · ')}
                        </span>
                      </div>
                      <div className="flu-teach__actions">
                        <Link className="pe-btn pe-btn--primary" to={href(`/fluencia/alunos/${row.id}?turma=${encodeURIComponent(filterClass)}`)}>Ver ficha</Link>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}
        </TabPanel>
        )
      )}
    </div>
  )
}
