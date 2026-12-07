import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import * as quizzes from '../api/quizzes.js'
import { IconChevronLeft, IconPresent } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { MODES } from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

/** Configurar a partida e abrir a sala (SPEC-020 QZ-20, QZ-30 a QZ-33). */
export default function QuizPlayPage() {
  const { id } = useParams()
  const { href } = useRole()
  const { data: quiz, error, loading, reload } = useAsync((signal) => quizzes.get(id, signal), { deps: [id] })
  const { data: classesData } = useAsync((signal) => listClasses(signal))
  const [mode, setMode] = useState('classic')
  const [teams, setTeams] = useState(2)
  const [classId, setClassId] = useState('')
  const [anonymous, setAnonymous] = useState(null) // null = padrão do servidor
  const [busy, setBusy] = useState(false)
  const [fail, setFail] = useState('')
  useDocumentTitle(quiz ? `Jogar · ${quiz.title}` : 'Jogar')

  if (loading) return <section className="card module-card"><PanelLoading rows={4} /></section>
  if (error) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  // A lista do professor já vem só com as turmas dele; o servidor confere de
  // novo ao abrir a sala (QZ-20).
  const myClasses = (classesData?.items ?? []).filter((c) => (c.status || 'active') === 'active')
  const anonOn = anonymous ?? !classId

  const open = async () => {
    setBusy(true)
    setFail('')
    try {
      const view = await quizzes.openSession(id, {
        mode, class_id: classId, allow_anonymous: anonOn, ...(mode === 'teams' ? { teams } : {}),
      })
      // O telão abre fora da casca do app: tela cheia para o projetor.
      window.location.assign(`/telao/${view.session_id}`)
    } catch (err) {
      setFail(err.userMessage || err.message)
      setBusy(false)
    }
  }

  return (
    <div className="module-page quiz-setup">
      <header className="page-head">
        <div>
          <Link className="quiz-setup__back" to={href(`/quizzes/${id}`)}><IconChevronLeft /> Voltar ao editor</Link>
          <h1 className="page-head__title">Como vai ser a partida?</h1>
          <p className="page-head__subtitle">{quiz.title} · {quiz.question_count} {quiz.question_count === 1 ? 'pergunta' : 'perguntas'}</p>
        </div>
      </header>
      {!quiz.ready && <Banner tone="error">O quiz ainda tem perguntas incompletas. Volte ao editor para completar.</Banner>}
      {fail && <Banner tone="error" onClose={() => setFail('')}>{fail}</Banner>}
      <div className="quiz-setup__grid">
        <div className="quiz-setup__modes" role="radiogroup" aria-label="Modo da partida">
          {MODES.map((m) => (
            <button key={m.value} type="button" role="radio" aria-checked={mode === m.value} className={`quiz-mode${mode === m.value ? ' is-on' : ''}`} onClick={() => setMode(m.value)}>
              <strong>{m.label}</strong>
              <span>{m.description}</span>
            </button>
          ))}
        </div>
        <section className="card quiz-setup__side">
          {mode === 'teams' && (
            <fieldset className="quiz-new__fieldset">
              <legend>Número de times</legend>
              <div className="quiz-chips">
                {[2, 3, 4, 5, 6].map((n) => (
                  <button key={n} type="button" className={`quiz-chip${teams === n ? ' is-on' : ''}`} aria-pressed={teams === n} onClick={() => setTeams(n)}>{n}</button>
                ))}
              </div>
            </fieldset>
          )}
          <label className="field__label" htmlFor="setup-class">Turma</label>
          <select id="setup-class" className="select" value={classId} onChange={(e) => { setClassId(e.target.value); setAnonymous(null) }}>
            <option value="">Não vincular a uma turma</option>
            {myClasses.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
          <p className="field__hint">Com turma, só os alunos dela entram com a conta, e o resultado fica guardado por aluno.</p>
          <label className="quiz-switch">
            <input type="checkbox" checked={anonOn} onChange={(e) => setAnonymous(e.target.checked)} />
            <span>
              <strong>Aceitar jogadores sem conta</strong>
              <small>Ligado, qualquer um com o código entra com um apelido. Desligado, só alunos com conta.</small>
            </span>
          </label>
          <button type="button" className="btn btn--primary quiz-setup__open" disabled={busy || !quiz.ready} onClick={open}>
            <IconPresent /> {busy ? 'Abrindo a sala…' : 'Abrir a sala'}
          </button>
        </section>
      </div>
    </div>
  )
}
