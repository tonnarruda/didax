import { uniqueById } from '../lib/classSubjects.js'
import { useEffect, useState } from 'react'

import { listLessons, recordLesson, scheduleLesson, unscheduleLesson } from '../api/lessonPlans.js'
import { isoDay } from '../lib/schedule.js'
import { IconTrash } from './icons/Icons.jsx'
import { Spinner } from './ui.jsx'
import './PlanLessons.css'
import { useConfirm } from './Confirm.jsx'

function when(iso) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  const day = d.toLocaleDateString('pt-BR', { weekday: 'short', day: '2-digit', month: '2-digit', year: 'numeric' })
  const time = d.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  return `${day} • ${time}`
}

/**
 * Aulas agendadas do plano (P1.1). Cada aula é um evento do calendário com a
 * turma e o horário dela. Agendar numa turma que o plano ainda não tem inclui
 * a turma no plano, o que gera versão nova: por isso o editor salva antes
 * (beforeChange) e recarrega depois (onLinkedClass).
 */
export default function PlanLessons({ planId, classes: allClasses, subject, grade, planClassIds, readOnly, beforeChange, onLinkedClass, onError }) {
  const confirm = useConfirm()
  // Só turmas da disciplina e série do plano (ou já vinculadas a ele), como o
  // seletor de turma do cabeçalho; sem nenhuma, todas.
  const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()
  const fitting = allClasses.filter(
    (c) => (same(c.subject, subject) && same(c.grade, grade)) || planClassIds.includes(c.id),
  )
  const classes = uniqueById(fitting.length ? fitting : allClasses)
  const [items, setItems] = useState(null)
  const [classId, setClassId] = useState('')
  const [date, setDate] = useState(() => isoDay(new Date()))
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const ctrl = new AbortController()
    listLessons(planId, ctrl.signal)
      .then((res) => setItems(res?.items ?? []))
      .catch((err) => {
        if (err?.name !== 'AbortError') setItems([])
      })
    return () => ctrl.abort()
  }, [planId])

  // Pré-escolhe a turma do plano, se for do professor.
  useEffect(() => {
    if (classId || !classes.length) return
    const own = classes.find((c) => planClassIds.includes(c.id)) ?? classes[0]
    setClassId(own.id)
  }, [classes, planClassIds, classId])

  const className = (id) => allClasses.find((c) => c.id === id)?.name ?? 'Turma'

  const add = async (e) => {
    e.preventDefault()
    if (!classId || !date || busy) return
    setBusy(true)
    try {
      await beforeChange?.()
      const ev = await scheduleLesson(planId, { classId, date })
      setItems((cur) => [...(cur ?? []), ev].sort((a, b) => a.starts_at.localeCompare(b.starts_at)))
      if (!planClassIds.includes(classId)) await onLinkedClass?.()
    } catch (err) {
      onError?.(err)
    } finally {
      setBusy(false)
    }
  }

  const remove = async (ev) => {
    const ok = await confirm({
      title: 'Remover aula do calendário?',
      message: <>A aula de <strong>{when(ev.starts_at)}</strong> sai do calendário. O plano continua igual.</>,
      confirmLabel: 'Remover aula',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await unscheduleLesson(planId, ev.id)
      setItems((cur) => (cur ?? []).filter((x) => x.id !== ev.id))
    } catch (err) {
      onError?.(err)
    }
  }

  return (
    <section className="ie-card plan-lessons" id="ie-sec-lessons">
      <header className="ie-card__head">
        <h3 className="ie-card__title">Aulas agendadas</h3>
      </header>

      {items === null ? (
        <p className="plan-lessons__empty">
          <Spinner /> Carregando aulas…
        </p>
      ) : items.length === 0 ? (
        <p className="plan-lessons__empty">Nenhuma aula agendada. Agende para o plano aparecer no calendário da turma.</p>
      ) : (
        <ul className="plan-lessons__list">
          {items.map((ev) => (
            <li key={ev.id} className="plan-lessons__entry">
              <div className="plan-lessons__item">
                <span className="plan-lessons__when">{when(ev.starts_at)}</span>
                <span className="plan-lessons__class">{className(ev.class_id)}</span>
                {!readOnly && (
                  <button
                    type="button"
                    className="plan-lessons__remove"
                    aria-label={`Remover aula de ${when(ev.starts_at)}`}
                    onClick={() => remove(ev)}
                  >
                    <IconTrash />
                  </button>
                )}
              </div>
              <LessonRecord
                planId={planId}
                lesson={ev}
                readOnly={readOnly}
                onSaved={(next) => setItems((cur) => cur.map((x) => (x.id === next.id ? next : x)))}
                onError={onError}
              />
            </li>
          ))}
        </ul>
      )}

      {!readOnly && (
        classes.length === 0 ? (
          <p className="plan-lessons__hint">Cadastre uma turma para agendar aulas.</p>
        ) : (
          <form className="plan-lessons__form" onSubmit={add}>
            <label className="plan-lessons__field">
              <span>Turma</span>
              <select className="select" value={classId} onChange={(e) => setClassId(e.target.value)}>
                {classes.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </label>
            <label className="plan-lessons__field">
              <span>Data</span>
              <input className="input" type="date" value={date} onChange={(e) => setDate(e.target.value)} required />
            </label>
            <button type="submit" className="btn btn--ghost" disabled={busy || !classId || !date}>
              {busy ? <Spinner /> : null} Agendar aula
            </button>
          </form>
        )
      )}
      {!readOnly && classes.length > 0 && (
        <p className="plan-lessons__hint">O horário vem da grade da turma (Turmas → Editar turma).</p>
      )}
    </section>
  )
}

/* --------------------------------------------- registro pós-aula (P3.1) --- */

const OUTCOMES = [
  { value: 'completa', label: 'Deu tudo' },
  { value: 'parcial', label: 'Deu parte' },
  { value: 'nao_dada', label: 'Não aconteceu' },
]
const outcomeLabel = (v) => OUTCOMES.find((o) => o.value === v)?.label ?? v

/**
 * "Como foi a aula?": aparece depois que a aula começa. O que ficou para a
 * próxima entra no plano completo da aula seguinte da sequência.
 */
function LessonRecord({ planId, lesson, readOnly, onSaved, onError }) {
  const started = new Date(lesson.starts_at) <= new Date()
  const record = lesson.record
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState({ outcome: '', carryover: '', notes: '' })
  const [busy, setBusy] = useState(false)

  if (!started) return null
  if (!record && readOnly) return <p className="lesson-record__none">Sem registro de como foi a aula.</p>

  const edit = () => {
    setForm({ outcome: record?.outcome ?? '', carryover: record?.carryover ?? '', notes: record?.notes ?? '' })
    setOpen(true)
  }

  const save = async (e) => {
    e.preventDefault()
    if (!form.outcome || busy) return
    setBusy(true)
    try {
      onSaved(await recordLesson(planId, lesson.id, form))
      setOpen(false)
    } catch (err) {
      onError?.(err)
    } finally {
      setBusy(false)
    }
  }

  if (open) {
    return (
      <form className="lesson-record lesson-record--form" onSubmit={save}>
        <span className="lesson-record__title">Como foi a aula?</span>
        <div className="lesson-record__outcomes" role="radiogroup" aria-label="Como foi a aula">
          {OUTCOMES.map((o) => (
            <button
              key={o.value}
              type="button"
              role="radio"
              aria-checked={form.outcome === o.value}
              className={`lesson-record__outcome${form.outcome === o.value ? ' is-on' : ''}`}
              onClick={() => setForm((f) => ({ ...f, outcome: o.value }))}
            >
              {o.label}
            </button>
          ))}
        </div>
        <label className="lesson-record__field">
          <span>O que ficou para a próxima aula</span>
          <textarea
            className="stage__text"
            value={form.carryover}
            onChange={(e) => setForm((f) => ({ ...f, carryover: e.target.value }))}
            placeholder="Ex.: não deu tempo do fechamento com a tira de papel"
          />
        </label>
        <label className="lesson-record__field">
          <span>Observações</span>
          <textarea
            className="stage__text"
            value={form.notes}
            onChange={(e) => setForm((f) => ({ ...f, notes: e.target.value }))}
            placeholder="Ex.: a turma se envolveu bem na atividade em dupla"
          />
        </label>
        <div className="lesson-record__actions">
          <button type="button" className="btn btn--ghost" onClick={() => setOpen(false)} disabled={busy}>
            Cancelar
          </button>
          <button type="submit" className="btn btn--primary" disabled={busy || !form.outcome}>
            {busy ? <Spinner /> : null} Salvar registro
          </button>
        </div>
      </form>
    )
  }

  if (!record) {
    return (
      <button type="button" className="lesson-record__ask" onClick={edit}>
        Como foi a aula? Registre para a próxima aula levar isso em conta.
      </button>
    )
  }

  return (
    <div className="lesson-record">
      <span className={`lesson-record__badge lesson-record__badge--${record.outcome}`}>{outcomeLabel(record.outcome)}</span>
      <span className="lesson-record__text">
        {record.carryover ? `Ficou para a próxima: ${record.carryover}` : 'Nada ficou pendente.'}
        {record.notes ? ` · ${record.notes}` : ''}
      </span>
      {!readOnly && (
        <button type="button" className="lesson-record__edit" onClick={edit}>
          Editar
        </button>
      )}
    </div>
  )
}
