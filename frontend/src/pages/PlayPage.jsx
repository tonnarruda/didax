import { useEffect, useRef, useState } from 'react'
import { livePlayErrorMessage } from '../lib/modules.js'
import { Link, useNavigate, useParams } from 'react-router-dom'

import * as live from '../api/live.js'
import Logo from '../components/Logo.jsx'
import { PlayerPodium, PlayerQuestion, PlayerReveal } from '../components/quiz/PlayerScreens.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { cleanCode, clockOffset, formatCode } from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

/**
 * Tela do aluno no celular (SPEC-020 QZ-22, QZ-25, QZ-27). Pública: o QR Code
 * do telão abre /jogar/<código>. Aluno logado neste aparelho pode entrar com a
 * conta; sem conta, escolhe um apelido (se a sala aceita anônimos).
 */
export default function PlayPage() {
  const { code: codeParam } = useParams()
  const code = cleanCode(codeParam ?? '')
  useDocumentTitle('Quiz')
  const [seat, setSeat] = useState(() => (code ? live.loadSeat(code) : null))

  return (
    <main className="play">
      <header className="play__head"><Logo /></header>
      {!code && <CodeStep />}
      {code && !seat && <JoinStep code={code} onJoined={(s) => { live.saveSeat(code, s); setSeat(s) }} />}
      {code && seat && <Game code={code} seat={seat} onLeave={() => { live.forgetSeat(code); setSeat(null) }} />}
    </main>
  )
}

function CodeStep() {
  const navigate = useNavigate()
  const [value, setValue] = useState('')
  const digits = cleanCode(value)
  return (
    <form className="play__card" onSubmit={(e) => { e.preventDefault(); if (digits.length === 6) navigate(`/jogar/${digits}`) }}>
      <h1 className="play__title">Entrar no quiz</h1>
      <label className="play__label" htmlFor="play-code">Código da sala</label>
      <input
        id="play-code"
        className="play__code"
        inputMode="numeric"
        autoComplete="off"
        placeholder="000 000"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        autoFocus
      />
      <p className="play__hint">O código aparece no telão do professor. Também dá para ler o QR Code.</p>
      <button type="submit" className="btn btn--primary play__go" disabled={digits.length !== 6}>Continuar</button>
    </form>
  )
}

function JoinStep({ code, onJoined }) {
  const { user, ready } = useAuth()
  const student = ready && user?.role === 'aluno'
  const [nick, setNick] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const join = async (withAccount) => {
    setBusy(true)
    setError('')
    try {
      const res = await live.join(code, withAccount ? '' : nick, withAccount)
      onJoined({ sessionId: res.session_id, token: res.token, nickname: res.nickname })
    } catch (err) {
      setError(livePlayErrorMessage(err))
      setBusy(false)
    }
  }

  return (
    <div className="play__card">
      <p className="play__code-label">Sala {formatCode(code)}</p>
      {student && (
        <>
          <h1 className="play__title">Olá, {user.name?.split(' ')[0]}!</h1>
          <button type="button" className="btn btn--primary play__go" disabled={busy} onClick={() => join(true)}>Entrar com a minha conta</button>
          <p className="play__or">ou jogue com um apelido</p>
        </>
      )}
      {!student && <h1 className="play__title">Como você quer aparecer?</h1>}
      <form onSubmit={(e) => { e.preventDefault(); join(false) }}>
        <label className="play__label" htmlFor="play-nick">Apelido</label>
        <input id="play-nick" className="input play__nick" maxLength={20} value={nick} onChange={(e) => setNick(e.target.value)} placeholder="Como vai aparecer no telão" autoFocus={!student} disabled={busy} />
        {error && <p className="play__error" role="alert">{error}</p>}
        <button type="submit" className={`btn ${student ? 'btn--ghost' : 'btn--primary'} play__go`} disabled={busy || nick.trim().length < 2}>
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
      </form>
      {!student && ready && (
        <p className="play__hint">
          Tem conta de aluno no Didax? <Link to="/login" state={{ from: { pathname: `/jogar/${code}` } }}>Entre com ela</Link> para o resultado ficar no seu histórico.
        </p>
      )}
    </div>
  )
}

function Game({ code, seat, onLeave }) {
  const [view, setView] = useState(null)
  const [status, setStatus] = useState('connecting')
  const [fatal, setFatal] = useState(null)
  const [mine, setMine] = useState({}) // pergunta → alternativa enviada
  const [busy, setBusy] = useState(false)
  const [note, setNote] = useState('')
  const [imageSrc, setImageSrc] = useState('')
  const offset = useRef(0)

  useEffect(() => {
    // Volta da aba com token: confere antes de abrir o stream.
    const stop = live.openStream(seat.sessionId, {
      token: seat.token,
      onSnapshot: (v) => {
        offset.current = clockOffset(v.server_time)
        setView(v)
        setStatus('live')
      },
      onStatus: setStatus,
      onFatal: (err) => setFatal(err),
    })
    return stop
  }, [seat.sessionId, seat.token])

  const imageId = view?.question?.image_id
  useEffect(() => {
    setImageSrc('')
    if (!imageId) return
    live.playerImage(seat.sessionId, seat.token, imageId).then(setImageSrc)
  }, [imageId, seat.sessionId, seat.token])

  if (fatal?.code === 'module_disabled') {
    return (
      <div className="play__card">
        <h1 className="play__title">Partida encerrada</h1>
        <p className="play__hint">{livePlayErrorMessage(fatal)}</p>
      </div>
    )
  }
  if (fatal) {
    const kicked = fatal.status === 403
    return (
      <div className="play__card">
        <h1 className="play__title">{kicked ? 'Você saiu da partida' : 'Partida não encontrada'}</h1>
        <p className="play__hint">{kicked ? fatal.message : 'A partida acabou ou o acesso expirou.'}</p>
        <button type="button" className="btn btn--primary play__go" onClick={onLeave}>Entrar de novo</button>
      </div>
    )
  }
  if (!view) return <div className="play__card"><p className="play__hint" role="status">Conectando…</p></div>

  const send = async (choice) => {
    const index = view.question.index
    setBusy(true)
    setNote('')
    try {
      await live.answer(seat.sessionId, seat.token, index, choice)
      setMine((m) => ({ ...m, [index]: choice }))
    } catch (err) {
      setNote(err.status === 409 ? 'O tempo acabou antes da resposta chegar.' : livePlayErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const index = view.question?.index
  const answered = view.answered || mine[index] !== undefined
  const myChoice = view.answered ? view.my_choice : mine[index] ?? -1

  return (
    <div className="play__game">
      <div className="play__who">
        <span>{view.nickname}</span>
        {view.team_name && <span className="player-team" style={{ '--team': view.team_color }}>Time {view.team_name}</span>}
        {view.mode !== 'no_points' && view.state !== 'lobby' && <span>{view.score} pts</span>}
      </div>
      {status === 'reconnecting' && <p className="play__offline" role="status">Reconectando…</p>}
      {view.state === 'lobby' && (
        <div className="play__card play__card--center">
          <h1 className="play__title">Você está na sala!</h1>
          <p className="play__hint">Espere o professor começar. Seu nome já aparece no telão.</p>
        </div>
      )}
      {view.state === 'question' && view.question && (
        view.status === 'eliminated'
          ? (
            <div className="play__card play__card--center">
              <p className="player-question__prompt">{view.question.prompt}</p>
              <p className="play__hint">Você está assistindo até o fim.</p>
            </div>
          )
          : <PlayerQuestion question={view.question} offset={offset.current} answered={answered} myChoice={myChoice} busy={busy} onAnswer={send} imageSrc={imageSrc} />
      )}
      {(view.state === 'reveal' || view.state === 'leaderboard') && <PlayerReveal view={{ ...view, answered }} />}
      {(view.state === 'podium' || view.state === 'finished') && (
        <>
          <PlayerPodium view={view} />
          <button type="button" className="btn btn--ghost play__go" onClick={onLeave}>Sair</button>
        </>
      )}
      {note && <p className="play__error" role="alert">{note}</p>}
      <p className="play__footer">Sala {formatCode(code)}</p>
    </div>
  )
}
