import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import * as fluency from '../api/fluency.js'
import { classRoster } from '../api/students.js'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { teacherActivityDetail } from '../lib/fluency.js'
import './FluencyPages.css'
import './ModulePages.css'
import './PlanEditorPage.css'

function formatNumber(value) {
  return Number(value || 0).toFixed(1).replace('.', ',')
}

function formatClock(seconds) {
  const total = Math.max(0, Math.round(Number(seconds) || 0))
  const min = Math.floor(total / 60)
  const sec = String(total % 60).padStart(2, '0')
  return `${min}:${sec}`
}

function rosterItems(data) {
  return data?.items || data || []
}

function FluencyAudioPlay({ sessionId, durationS }) {
  const audioRef = useRef(null)
  const urlRef = useRef('')
  const [playing, setPlaying] = useState(false)
  const [busy, setBusy] = useState(false)

  useEffect(() => () => {
    if (urlRef.current) URL.revokeObjectURL(urlRef.current)
  }, [])

  async function toggle() {
    const el = audioRef.current
    if (!el || !sessionId) return
    if (playing) {
      el.pause()
      setPlaying(false)
      return
    }
    if (!el.src) {
      setBusy(true)
      try {
        const blob = await fluency.audioBlob(sessionId)
        urlRef.current = URL.createObjectURL(blob)
        el.src = urlRef.current
      } catch {
        setBusy(false)
        return
      }
      setBusy(false)
    }
    try {
      await el.play()
      setPlaying(true)
    } catch {
      setPlaying(false)
    }
  }

  return (
    <div className="flu-audio">
      <button
        className="flu-audio__play"
        type="button"
        onClick={toggle}
        disabled={busy || !sessionId}
        aria-label={playing ? 'Pausar áudio' : 'Ouvir áudio'}
      >
        {playing ? '❚❚' : '▶'}
      </button>
      <span className="flu-audio__wave" aria-hidden="true">
        <span /><span /><span /><span /><span /><span /><span /><span /><span /><span />
      </span>
      {durationS ? <span className="flu-audio__time">{formatClock(durationS)}</span> : null}
      <audio ref={audioRef} onEnded={() => setPlaying(false)} />
    </div>
  )
}

export default function FluencyActivityPage() {
  const [params] = useSearchParams()
  const key = params.get('chave') || ''
  const classId = params.get('turma') || key.split('|')[0] || ''
  const listen = params.get('ouvir') === '1'
  const { href } = useRole()
  const sessions = useAsync((signal) => fluency.listSessions(classId || undefined, signal), { deps: [classId] })
  const classes = useAsync((signal) => listClasses(signal))
  const roster = useAsync(
    (signal) => (classId ? classRoster(classId, signal) : Promise.resolve({ items: [] })),
    { deps: [classId] },
  )
  const students = rosterItems(roster.data)
  const names = Object.fromEntries(students.map((student) => [student.id || student.student_id, student.name || 'Aluno']))
  const className = (classes.data?.items || classes.data || []).find((item) => item.id === classId)?.name || ''
  const detail = teacherActivityDetail(sessions.data?.items || [], students, {
    key,
    names,
    classes: classId && className ? { [classId]: className } : {},
  })
  useDocumentTitle(detail?.title ? detail.title : 'Resultado da atividade')

  const back = href(`/fluencia?aba=atividades${classId ? `&turma=${encodeURIComponent(classId)}` : ''}`)

  if ((sessions.loading && !sessions.data) || (roster.loading && !roster.data)) {
    return <PanelLoading label="Carregando o resultado da atividade…" />
  }
  if (sessions.error && !sessions.data) {
    return <PanelError error={sessions.error} onRetry={sessions.reload} />
  }
  if (!detail) {
    return (
      <div className="flu-page">
        <Link className="pe-btn pe-btn--secondary" to={back}>← Voltar para Atividades</Link>
        <PanelEmpty message="Atividade não encontrada. Volte para a lista e abra de novo o resultado da turma." />
      </div>
    )
  }

  return (
    <div className="flu-page flu-ativ-det">
      <Link className="pe-btn pe-btn--secondary" to={back}>← Voltar para Atividades</Link>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{listen ? 'Áudios da atividade' : 'Resultado da atividade'}</h1>
          <p className="page-head__subtitle">
            {[detail.title, detail.kindLabel, detail.className, `${detail.submitted}/${detail.asked} alunos`].filter(Boolean).join(' · ')}
          </p>
        </div>
      </header>

      <section className="card flu-teach__card">
        <div className="flu-table-wrap flu-ativ-det__table">
          <table className="flu-table">
            <thead>
              <tr>
                <th>Aluno</th>
                <th>Situação</th>
                <th>PCPM</th>
                <th>Precisão</th>
                <th>Nível</th>
                <th>{listen ? 'Áudio' : 'Ações'}</th>
              </tr>
            </thead>
            <tbody>
              {detail.items.map((row) => (
                <tr key={row.id}>
                  <td><strong className="flu-teach__name">{row.name}</strong></td>
                  <td>{row.stateLabel}</td>
                  <td>{row.pcpm == null ? '—' : `${formatNumber(row.pcpm)} PCPM`}</td>
                  <td>{row.accuracy == null ? '—' : `${formatNumber(row.accuracy)}%`}</td>
                  <td>{row.tierLabel}</td>
                  <td>
                    {listen ? (
                      row.hasAudio ? <FluencyAudioPlay sessionId={row.id} durationS={row.durationS} /> : '—'
                    ) : (
                      <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>
                        {row.state === 'pending_teacher_review' || row.state === 'teacher_adjusted' ? 'Revisar' : 'Ver leitura'}
                      </Link>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <ul className="flu-ativ-det__list">
          {detail.items.map((row) => (
            <li key={row.id} className="flu-ativ__row">
              <strong className="flu-teach__name">{row.name}</strong>
              <span className="flu-teach__meta">{row.stateLabel}</span>
              <span className="flu-teach__meta">
                {row.pcpm == null ? row.tierLabel : `${formatNumber(row.pcpm)} PCPM · ${row.tierLabel}`}
              </span>
              {listen ? (
                row.hasAudio ? <FluencyAudioPlay sessionId={row.id} durationS={row.durationS} /> : <span className="flu-teach__meta">Sem áudio</span>
              ) : (
                <Link className="pe-btn pe-btn--secondary" to={href(`/fluencia/sessoes/${row.id}`)}>
                  {row.state === 'pending_teacher_review' || row.state === 'teacher_adjusted' ? 'Revisar' : 'Ver leitura'}
                </Link>
              )}
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
