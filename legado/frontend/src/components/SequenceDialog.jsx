import { uniqueById } from '../lib/classSubjects.js'
import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { generateSequence } from '../api/lessonPlans.js'
import { useRole } from '../hooks/useRole.jsx'
import { dayLabel, isoDay, lessonDates, scheduleLabel } from '../lib/schedule.js'
import { IconSparkles } from './icons/Icons.jsx'
import { Banner, Field, Modal, Spinner } from './ui.jsx'
import './SequenceDialog.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from './AICost.jsx'

const MAX_LESSONS = 30
const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()

/**
 * Gera as aulas de uma unidade do plano anual (P1.2). As datas saem da grade
 * da turma, a partir do dia escolhido e até o fim do período; o professor
 * confere e pode tirar datas antes de gerar. Uma chamada à IA monta a
 * sequência; cada aula vira um rascunho com turma e data no calendário.
 */
export default function SequenceDialog({ annualId, info, period, periodIndex, unit, unitIndex, classes, beforeGenerate, onClose }) {
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const { href } = useRole()
  const fitting = useMemo(
    () => classes.filter((c) => same(c.subject, info.subject) && same(c.grade, info.grade)),
    [classes, info.subject, info.grade],
  )
  const options = uniqueById(fitting.length ? fitting : classes)
  const today = isoDay(new Date())
  const [classId, setClassId] = useState(options[0]?.id ?? '')
  const [count, setCount] = useState(Math.min(Math.max(unit.lessons || 1, 1), MAX_LESSONS))
  // Começa em hoje se hoje cai no período; antes dele, no início; depois do
  // fim, também no início: "hoje" depois do fim não deixava data nenhuma
  // (QA IA-PROFESSOR A-13).
  const [from, setFrom] = useState(() => {
    if (period.start && period.start > today) return period.start
    if (period.end && today > period.end) return period.start || today
    return today
  })
  const [removed, setRemoved] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const [result, setResult] = useState(null)

  const klass = classes.find((c) => c.id === classId)
  const weekdays = useMemo(() => klass?.weekdays ?? [], [klass])
  // Busca datas a mais para repor as que o professor tirar.
  const candidates = useMemo(
    () => lessonDates({ weekdays, from, count: count + removed.length, until: period.end || undefined }),
    [weekdays, from, count, removed.length, period.end],
  )
  const dates = candidates.filter((d) => !removed.includes(d)).slice(0, count)
  const short = weekdays.length > 0 && dates.length < count

  const reset = (fn) => (value) => {
    setRemoved([])
    fn(value)
  }

  const submit = async () => {
    if (!dates.length || busy) return
    setBusy(true)
    setError(null)
    // Sem crédito para a sequência, não chama a IA.
    const short = await checkCredits([{ feature: 'plano_sequencia' }])
    if (short) {
      setError(short)
      setBusy(false)
      return
    }
    try {
      await beforeGenerate?.()
      const res = await generateSequence(annualId, { periodIndex, unitIndex, classId, dates })
      setResult(res)
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  if (result) {
    return (
      <Modal
        title="Aulas criadas"
        onClose={onClose}
        footer={
          <button type="button" className="btn btn--primary" onClick={onClose}>
            Fechar
          </button>
        }
      >
        <p className="seq-lead">
          {result.plans.length} rascunhos criados para <strong>{klass?.name}</strong>, já no calendário. Abra cada
          um para gerar o plano completo.
        </p>
        <ol className="seq-result">
          {result.plans.map((p, i) => (
            <li key={p.id}>
              <span className="seq-result__date">
                {/* Dia local da aula: o starts_at vem em UTC e viraria o dia seguinte após as 21h. */}
                {result.lessons[i]?.starts_at ? dayLabel(isoDay(new Date(result.lessons[i].starts_at))) : '—'}
              </span>
              <Link to={href(`/planos/${p.id}`)}>{p.info.title}</Link>
            </li>
          ))}
        </ol>
      </Modal>
    )
  }

  return (
    <Modal
      title="Gerar aulas da unidade"
      onClose={() => !busy && onClose()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onClose}>
            Cancelar
          </button>
          <AICost feature="plano_sequencia" />
          <button type="button" className="btn btn--ai" disabled={busy || aiBlocked || !dates.length} onClick={submit}>
            {busy ? <Spinner /> : <IconSparkles />}{' '}
            {dates.length ? `Gerar ${dates.length} ${dates.length === 1 ? 'aula' : 'aulas'}` : 'Gerar aulas'}
          </button>
        </>
      }
    >
      <p className="seq-lead">
        <strong>{unit.title}</strong> · {period.name}
        {unit.skills?.length ? ` · ${unit.skills.map((s) => s.code).join(', ')}` : ''}
      </p>
      {error && <Banner tone="error">{error}</Banner>}

      {classes.length === 0 ? (
        <p className="seq-warn">
          Você ainda não tem turmas. <Link to={href('/turmas')}>Cadastre uma turma</Link> para gerar as aulas.
        </p>
      ) : (
        <div className="seq-form">
          <Field label="Turma" htmlFor="seq-class" hint={klass ? scheduleLabel(klass) ?? 'Sem dias de aula' : undefined}>
            <select id="seq-class" className="select" value={classId} onChange={(e) => reset(setClassId)(e.target.value)}>
              {options.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
          <div className="seq-row">
            <Field label="Aulas" htmlFor="seq-count" hint={`Previstas na unidade: ${unit.lessons || 0}`}>
              <input
                id="seq-count"
                className="input"
                type="number"
                min={1}
                max={MAX_LESSONS}
                value={count}
                onChange={(e) => reset(setCount)(Math.min(Math.max(Number(e.target.value) || 1, 1), MAX_LESSONS))}
              />
            </Field>
            <Field label="A partir de" htmlFor="seq-from" hint={period.end ? `Até o fim do período: ${dayLabel(period.end)}` : undefined}>
              <input id="seq-from" className="input" type="date" value={from} onChange={(e) => reset(setFrom)(e.target.value)} />
            </Field>
          </div>

          {weekdays.length === 0 ? (
            klass?.permissions?.edit ? (
              <p className="seq-warn">
                A turma {klass?.name} não tem dias de aula. Defina em{' '}
                <Link to={href(`/turmas/${classId}`)}>Turmas → Editar turma</Link>.
              </p>
            ) : (
              // O professor não edita a turma: quem define os dias é a
              // administração (QA IA-PROFESSOR A-13).
              <p className="seq-warn">
                A turma {klass?.name} não tem dias de aula. Peça à administração da escola para cadastrá-los
                em Turmas → Editar turma.
              </p>
            )
          ) : (
            <div className="seq-dates">
              <span className="seq-dates__head">
                Datas ({dates.length}) — confira e tire as que não terão aula
              </span>
              <ul className="seq-dates__list">
                {dates.map((d, i) => (
                  <li key={d} className="seq-date">
                    <span className="seq-date__n">{i + 1}</span>
                    <span className="seq-date__label">{dayLabel(d)}</span>
                    <button
                      type="button"
                      className="seq-date__remove"
                      aria-label={`Tirar ${dayLabel(d)}`}
                      onClick={() => setRemoved((r) => [...r, d])}
                    >
                      ×
                    </button>
                  </li>
                ))}
              </ul>
              {short && (
                <p className="seq-warn">
                  Só cabem {dates.length} de {count} aulas até o fim do período.
                </p>
              )}
            </div>
          )}
          <p className="seq-note">
            A IA monta a sequência (título, objetivos e habilidades de cada aula) numa única chamada. O plano completo
            de cada aula é gerado depois, no editor.
          </p>
        </div>
      )}
    </Modal>
  )
}
