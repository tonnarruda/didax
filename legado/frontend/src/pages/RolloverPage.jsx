import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { getRollover, runRollover } from '../api/classes.js'
import { classRoster } from '../api/students.js'
import { useConfirm } from '../components/Confirm.jsx'
import GradeSelect from '../components/GradeSelect.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { CLASS_STATUS_LABEL } from '../lib/classSubjects.js'
import { defaultFromYear, rolloverCounts, rolloverPending, stageNote } from '../lib/rollover.js'
import './ModulePages.css'
import './RolloverPage.css'

/**
 * Virada do ano letivo (F1-18), da administração: cria as turmas do ano
 * seguinte a partir das do ano de origem, numa ação, levando professores,
 * coordenadores e alunos. As turmas antigas continuam consultáveis; encerrar
 * é um passo à parte, para não travar chamada e notas antes do fim do ano.
 */
/**
 * Alunos da turma na virada (SPEC-025 VA-02): todos marcados; quem for
 * desmarcado (ficou retido, saiu da escola) não é rematriculado.
 */
function RolloverStudents({ classId, skip, disabled, onChange }) {
  const { data, error, loading, reload } = useAsync((signal) => classRoster(classId, signal), { deps: [classId] })
  if (loading) return <PanelLoading rows={2} />
  if (error) return <PanelError error={error} onRetry={reload} />
  const items = data?.items ?? []
  if (items.length === 0) return <p className="rollover__meta">Nenhum aluno matriculado nesta turma.</p>
  return (
    <ul className="rollover__students">
      {items.map((st) => (
        <li key={st.id}>
          <label className="module-check">
            <input type="checkbox" checked={!skip.includes(st.id)} disabled={disabled}
              onChange={(e) => onChange(e.target.checked ? skip.filter((x) => x !== st.id) : [...skip, st.id])} />
            {st.name}
          </label>
        </li>
      ))}
    </ul>
  )
}

export default function RolloverPage() {
  const confirm = useConfirm()
  const { href } = useRole()
  const [fromYear, setFromYear] = useState(() => defaultFromYear(new Date()))
  const { data, error, loading, reload } = useAsync((signal) => getRollover(fromYear, signal), { deps: [fromYear] })
  const items = useMemo(() => data?.items ?? [], [data])
  const toYear = fromYear + 1

  // Escolha de cada turma: marcada, nome e série do ano novo. A turma que
  // fecha uma etapa (9º ano, 3ª série) começa desmarcada.
  const [rows, setRows] = useState({})
  useEffect(() => {
    const next = {}
    for (const it of items) {
      next[it.class_id] = { on: !it.promoted_to && !it.ends_stage, name: it.suggested_name, grade: it.suggested_grade }
    }
    setRows(next)
  }, [items])
  const [copy, setCopy] = useState({ teachers: true, coordinators: true, students: true })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const chosen = items.filter((it) => !it.promoted_to && rows[it.class_id]?.on)
  const missingName = chosen.some((it) => !rows[it.class_id]?.name?.trim())
  const pending = rolloverPending(items)
  const set = (id, patch) => setRows((r) => ({ ...r, [id]: { ...r[id], ...patch } }))

  async function run() {
    const ok = await confirm({
      title: `Criar ${chosen.length} ${chosen.length === 1 ? 'turma' : 'turmas'} de ${toYear}?`,
      message: <>As turmas de {fromYear} continuam como estão, ativas e consultáveis. Uma turma passada não é passada de novo.</>,
      confirmLabel: 'Criar turmas',
    })
    if (!ok) return
    setBusy(true)
    setFeedback(null)
    try {
      const res = await runRollover({
        fromYear,
        classes: chosen.map((it) => ({
          class_id: it.class_id, name: rows[it.class_id].name.trim(), grade: rows[it.class_id].grade,
          skip_students: copy.students ? rows[it.class_id].skip ?? [] : [],
        })),
        copyTeachers: copy.teachers,
        copyCoordinators: copy.coordinators,
        copyStudents: copy.students,
      })
      const n = res.created.length
      const moved = res.reenrolled ?? 0
      const already = res.already_enrolled?.length ?? 0
      setFeedback({
        tone: 'success',
        link: true,
        text: `${n} ${n === 1 ? 'turma criada' : 'turmas criadas'} para ${toYear}.` +
          (copy.students ? ` ${moved} ${moved === 1 ? 'aluno rematriculado' : 'alunos rematriculados'}.` : '') +
          (already ? ` ${already} já ${already === 1 ? 'tinha' : 'tinham'} matrícula em ${toYear} e ${already === 1 ? 'ficou' : 'ficaram'} como ${already === 1 ? 'estava' : 'estavam'}.` : ''),
      })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  async function endOld() {
    const ok = await confirm({
      title: `Encerrar ${pending} ${pending === 1 ? 'turma' : 'turmas'} de ${fromYear}?`,
      message: <>Só as turmas já passadas para {toYear}. Chamada, notas e alunos ficam só para leitura; boletim e histórico continuam consultáveis.</>,
      confirmLabel: 'Encerrar',
      tone: 'danger',
    })
    if (!ok) return
    setBusy(true)
    setFeedback(null)
    try {
      const res = await runRollover({ fromYear, endOld: true })
      const n = res.ended.length
      setFeedback({ tone: 'success', text: `${n} ${n === 1 ? 'turma encerrada' : 'turmas encerradas'} de ${fromYear}.` })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const thisYear = new Date().getFullYear()
  return (
    <div className="module-page rollover">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Virada do ano letivo</h1>
          <p className="page-head__subtitle">
            Crie as turmas de {toYear} a partir das de {fromYear}, com os mesmos professores e coordenadores, e rematricule os alunos marcados. As turmas de {fromYear} continuam consultáveis.
          </p>
        </div>
        <Link className="btn btn--ghost" to={href('/turmas')}>Voltar para turmas</Link>
      </header>

      <div className="module-toolbar rollover__toolbar">
        <label className="rollover__field">
          <span>Ano de origem</span>
          <select className="module-select" aria-label="Ano de origem" value={fromYear} onChange={(e) => setFromYear(Number(e.target.value))}>
            {[thisYear - 1, thisYear].map((y) => <option key={y} value={y}>{y} → {y + 1}</option>)}
          </select>
        </label>
        <fieldset className="rollover__copy">
          <legend>Levar para as turmas novas</legend>
          <label className="module-check"><input type="checkbox" checked={copy.teachers} onChange={(e) => setCopy((c) => ({ ...c, teachers: e.target.checked }))} /> Professores</label>
          <label className="module-check"><input type="checkbox" checked={copy.coordinators} onChange={(e) => setCopy((c) => ({ ...c, coordinators: e.target.checked }))} /> Coordenadores</label>
          <label className="module-check"><input type="checkbox" checked={copy.students} onChange={(e) => setCopy((c) => ({ ...c, students: e.target.checked }))} /> Rematricular os alunos marcados</label>
        </fieldset>
      </div>

      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}{' '}
          {feedback.link && <Link to={href(`/turmas?ano=${toYear}`)}>Ver as turmas de {toYear}</Link>}
        </Banner>
      )}

      {loading && !data && <section className="card module-card"><PanelLoading rows={4} /></section>}
      {error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {data && items.length === 0 && (
        <section className="card module-card"><PanelEmpty message={`Nenhuma turma em ${fromYear}.`} /></section>
      )}

      {items.length > 0 && (
        <section className="card module-card">
          <p className="rollover__summary" data-testid="rollover-summary">{rolloverCounts(items, rows)}</p>
          <ul className="rollover__list" data-testid="rollover-list">
            {items.map((it) => {
              const row = rows[it.class_id] ?? {}
              const done = Boolean(it.promoted_to)
              const note = stageNote(it.ends_stage)
              return (
                <li key={it.class_id} className={`rollover__item${done ? ' rollover__item--done' : ''}`} data-testid="rollover-item">
                  <label className="rollover__pick">
                    <input
                      type="checkbox"
                      aria-label={`Passar ${it.name} para ${toYear}`}
                      checked={!done && Boolean(row.on)}
                      disabled={done || busy}
                      onChange={(e) => set(it.class_id, { on: e.target.checked })}
                    />
                  </label>
                  <div className="rollover__from">
                    <strong>{it.name}</strong>
                    <span className="rollover__meta">
                      {[it.grade, it.status !== 'active' && CLASS_STATUS_LABEL[it.status]].filter(Boolean).join(' · ')}
                    </span>
                    <span className="rollover__meta">
                      {it.teachers} {it.teachers === 1 ? 'professor' : 'professores'} · {it.coordinators} {it.coordinators === 1 ? 'coordenador' : 'coordenadores'} · {it.students} {it.students === 1 ? 'aluno' : 'alunos'}
                    </span>
                    {note && <span className="rollover__note">{note}</span>}
                    {!done && row.on && copy.students && it.students > 0 && (
                      <details className="rollover__who" onToggle={(e) => set(it.class_id, { open: e.currentTarget.open })}>
                        <summary>
                          Alunos a rematricular: {it.students - (row.skip?.length ?? 0)} de {it.students}
                        </summary>
                        {row.open && (
                          <RolloverStudents classId={it.class_id} skip={row.skip ?? []} disabled={busy}
                            onChange={(skip) => set(it.class_id, { skip })} />
                        )}
                      </details>
                    )}
                  </div>
                  {done ? (
                    <div className="rollover__to rollover__to--done">
                      Já passada para <Link to={href(`/turmas/${it.promoted_to}`)}>{it.promoted_to_name || 'a turma nova'}</Link>
                    </div>
                  ) : (
                    <div className="rollover__to">
                      <label className="rollover__field">
                        <span>Nome em {toYear}</span>
                        <input
                          className="input"
                          value={row.name ?? ''}
                          disabled={!row.on || busy}
                          onChange={(e) => set(it.class_id, { name: e.target.value })}
                        />
                      </label>
                      <label className="rollover__field">
                        <span>Série em {toYear}</span>
                        <GradeSelect value={row.grade ?? ''} onChange={(grade) => set(it.class_id, { grade })} />
                      </label>
                    </div>
                  )}
                </li>
              )
            })}
          </ul>
          <div className="rollover__actions">
            {missingName && <span className="rollover__warn">Toda turma marcada precisa de nome.</span>}
            <button type="button" className="btn btn--primary" disabled={busy || chosen.length === 0 || missingName} onClick={run}>
              {busy ? <Spinner /> : null}
              Criar {chosen.length} {chosen.length === 1 ? 'turma' : 'turmas'} de {toYear}
            </button>
          </div>
        </section>
      )}

      {pending > 0 && (
        <section className="card module-card rollover__end" data-testid="rollover-end">
          <div>
            <h2 className="rollover__end-title">Encerrar as turmas de {fromYear}</h2>
            <p className="rollover__meta">
              {pending} {pending === 1 ? 'turma já passada continua ativa' : 'turmas já passadas continuam ativas'}. Encerre quando o ano de {fromYear} terminar: a chamada e as notas ficam só para leitura.
            </p>
          </div>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={endOld}>Encerrar turmas de {fromYear}</button>
        </section>
      )}
    </div>
  )
}
