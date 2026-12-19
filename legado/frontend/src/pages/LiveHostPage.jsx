import { useCallback, useEffect, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'

import * as live from '../api/live.js'
import * as quizzes from '../api/quizzes.js'
import { useConfirm } from '../components/Confirm.jsx'
import { IconClose } from '../components/icons/Icons.jsx'
import Countdown from '../components/quiz/Countdown.jsx'
import { ChoiceMark, choiceLabel } from '../components/quiz/ChoiceMark.jsx'
import QRCode from '../components/quiz/QRCode.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { CHOICE_STYLES, clockOffset, distributionPercents, formatCode, joinURL, modeLabel, ordinal } from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

/**
 * Telão do professor (SPEC-020 QZ-21, QZ-23, QZ-24): fora da casca do app,
 * com letra grande e alto contraste para o projetor. O estado vem do stream;
 * cada comando também devolve a visão nova, para a tela não esperar o stream.
 */
export default function LiveHostPage() {
  const { sessionId } = useParams()
  const confirm = useConfirm()
  const [view, setView] = useState(null)
  const [status, setStatus] = useState('connecting')
  const [fatal, setFatal] = useState(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [imageSrc, setImageSrc] = useState('')
  const offset = useRef(0)
  useDocumentTitle(view ? `Telão · ${view.title}` : 'Telão do quiz')

  const accept = useCallback((v) => {
    offset.current = clockOffset(v.server_time)
    // O stream e a resposta do comando podem chegar fora de ordem: fica a versão mais nova.
    setView((cur) => (cur && cur.version > v.version ? cur : v))
  }, [])

  useEffect(() => live.openStream(sessionId, {
    onSnapshot: (v) => { accept(v); setStatus('live') },
    onStatus: setStatus,
    onFatal: setFatal,
  }), [sessionId, accept])

  const imageId = view?.question?.image_id
  useEffect(() => {
    setImageSrc('')
    if (!imageId) return undefined
    const c = new AbortController()
    quizzes.imageDataURL(imageId, c.signal).then(setImageSrc).catch(() => {})
    return () => c.abort()
  }, [imageId])

  const run = async (action, extra) => {
    setBusy(true)
    setError('')
    try {
      accept(await quizzes.command(sessionId, action, extra))
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  // Ação principal da tela: o que o professor faria a seguir. Vale para o
  // botão grande e para o teclado/passador de slides.
  const primary = () => {
    if (!view) return null
    if (view.state === 'lobby') return (view.players?.length ?? 0) > 0 ? 'start' : null
    if (view.state === 'question') return 'reveal'
    if (view.state === 'reveal' || view.state === 'leaderboard') return 'next'
    return null
  }

  // Espaço, Enter, → e PageDown (o que o passador de slides manda) avançam.
  useEffect(() => {
    const onKey = (e) => {
      if (![' ', 'Enter', 'ArrowRight', 'PageDown'].includes(e.key)) return
      if (e.target.closest?.('input, select, textarea, button, a, [role="alertdialog"]')) return
      const action = primary()
      if (!action || busy) return
      e.preventDefault()
      run(action)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  const end = async () => {
    const ok = await confirm({ title: 'Encerrar a partida?', message: 'A partida vai direto para o pódio.', confirmLabel: 'Encerrar', tone: 'danger' })
    if (ok) run('end')
  }

  const fullscreen = () => {
    if (document.fullscreenElement) document.exitFullscreen?.()
    else document.documentElement.requestFullscreen?.()
  }

  if (fatal) {
    return <main className="qstage qstage--center"><p className="qstage__big">Partida não encontrada.</p><a className="btn btn--primary" href="/materiais?aba=quiz">Voltar ao Quiz</a></main>
  }
  if (!view) return <main className="qstage qstage--center"><p className="qstage__big" role="status">Abrindo o telão…</p></main>

  const scored = view.mode !== 'no_points'
  const reportHref = `/quizzes/${view.quiz_id}/partidas/${view.session_id}`

  return (
    <main className="qstage">
      <header className="qstage__bar">
        <strong className="qstage__title">{view.title}</strong>
        <span className="qstage__meta">{modeLabel(view.mode)}{view.state !== 'lobby' && view.state !== 'finished' ? ` · Código ${formatCode(view.code)}` : ''}</span>
        {status === 'reconnecting' && <span className="qstage__offline" role="status">Reconectando…</span>}
        <span className="qstage__spacer" />
        {primary() && <span className="qstage__hint">Espaço ou → avança</span>}
        <button type="button" className="btn btn--ghost" onClick={fullscreen}>Tela cheia</button>
        {view.state !== 'podium' && view.state !== 'finished' && <button type="button" className="btn btn--ghost" onClick={end} disabled={busy}>Encerrar</button>}
      </header>
      {error && <p className="qstage__error" role="alert">{error}</p>}

      {view.state === 'lobby' && <Lobby view={view} busy={busy} run={run} />}
      {view.state === 'question' && view.question && (
        <section className="qstage__question">
          <div className="qstage__qhead">
            <span>Pergunta {view.question.index + 1} de {view.question.total}</span>
            <Countdown deadline={view.question.deadline} offset={offset.current} total={view.question.time_limit} big />
            <span className="qstage__answers">{view.answered} de {view.active} responderam</span>
          </div>
          <h1 className="qstage__prompt">{view.question.prompt}</h1>
          {imageSrc && <img className="qstage__image" src={imageSrc} alt="Imagem da pergunta" />}
          <Choices question={view.question} />
          <footer className="qstage__foot"><button type="button" className="btn btn--primary btn--lg" onClick={() => run('reveal')} disabled={busy}>Revelar agora</button></footer>
        </section>
      )}
      {/* A revelação já traz o top 5: um clique leva à próxima pergunta.
          'leaderboard' só aparece em partida aberta antes dessa mudança. */}
      {(view.state === 'reveal' || view.state === 'leaderboard') && view.question && (
        <section className="qstage__question">
          <div className="qstage__qhead"><span>Pergunta {view.question.index + 1} de {view.question.total}</span><span className="qstage__answers">{view.answered} de {view.active} responderam</span></div>
          <h1 className="qstage__prompt">{view.question.prompt}</h1>
          <Choices question={view.question} reveal={view.reveal} />
          {scored && view.leaderboard?.length > 0 && <TopFive rows={view.leaderboard} />}
          <footer className="qstage__foot"><button type="button" className="btn btn--primary btn--lg" onClick={() => run('next')} disabled={busy}>{nextLabel(view)}</button></footer>
        </section>
      )}
      {(view.state === 'podium' || view.state === 'finished') && (
        <section className="qstage__board">
          <h1 className="qstage__big">{view.state === 'finished' ? 'Partida encerrada' : 'Pódio'}</h1>
          {scored && (view.mode === 'teams' ? <TeamBoard teams={view.teams} podium /> : <Podium rows={view.leaderboard} />)}
          {!scored && <p className="qstage__sub">Modo sem pontos: veja o acerto de cada pergunta no relatório.</p>}
          <footer className="qstage__foot">
            <a className="btn btn--primary btn--lg" href={reportHref}>Ver relatório</a>
          </footer>
        </section>
      )}
    </main>
  )
}

function nextLabel(view) {
  const last = view.question && view.question.index >= view.question.total - 1
  const lastStanding = view.mode === 'survival' && view.active <= 1
  return last || lastStanding ? 'Ver pódio' : 'Próxima pergunta'
}

function Lobby({ view, busy, run }) {
  const url = joinURL(view.code)
  const players = view.players ?? []
  return (
    <section className="qstage__lobby">
      <div className="qstage__join">
        <p className="qstage__sub">Entre pelo celular em <strong>{url.replace(/^https?:\/\//, '').replace(/\/jogar\/\d+$/, '/jogar')}</strong></p>
        <p className="qstage__code" aria-label={`Código ${view.code.split('').join(' ')}`}>{formatCode(view.code)}</p>
        <QRCode value={url} size={260} label={`QR Code para entrar na sala ${view.code}`} />
        <label className="qstage__switch">
          <input type="checkbox" checked={view.allow_anonymous} disabled={busy} onChange={(e) => run('anonymous', { allow_anonymous: e.target.checked })} />
          <span>Aceitar jogadores sem conta</span>
        </label>
        {!view.allow_anonymous && <p className="qstage__sub">Só alunos com conta do Didax.</p>}
      </div>
      <div className="qstage__players">
        <div className="qstage__players-head">
          <strong>{players.length} {players.length === 1 ? 'jogador' : 'jogadores'}</strong>
          <button type="button" className="btn btn--primary btn--lg" disabled={busy || players.length === 0} onClick={() => run('start')}>Começar</button>
        </div>
        {players.length === 0 && <p className="qstage__sub">Esperando os alunos entrarem…</p>}
        <ul className="qstage__names">
          {players.map((p) => (
            <li key={p.id} className="qstage__name" style={view.mode === 'teams' ? { '--team': view.teams?.find((t) => t.team === p.team)?.color } : undefined}>
              <span>{p.nickname}</span>
              {view.mode === 'teams' && (
                <select aria-label={`Time de ${p.nickname}`} value={p.team} onChange={(e) => run('move', { player_id: p.id, team: Number(e.target.value) })} disabled={busy}>
                  {[...(view.teams ?? [])].sort((a, b) => a.team - b.team).map((t) => <option key={t.team} value={t.team}>{t.name}</option>)}
                </select>
              )}
              <button type="button" className="qstage__kick" aria-label={`Remover ${p.nickname}`} onClick={() => run('kick', { player_id: p.id })} disabled={busy}><IconClose /></button>
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}

function Choices({ question, reveal }) {
  const pct = reveal ? distributionPercents(reveal.distribution) : []
  return (
    <div className={`qstage__choices qstage__choices--${question.choices.length}`}>
      {question.choices.map((text, i) => {
        const correct = reveal && reveal.correct === i
        const wrong = reveal && reveal.correct !== null && reveal.correct !== undefined && !correct
        return (
          <div key={i} className={`qstage__choice${correct ? ' is-correct' : ''}${wrong ? ' is-wrong' : ''}`} style={{ '--choice': CHOICE_STYLES[i].color }} aria-label={choiceLabel(i)}>
            <ChoiceMark index={i} size={40} />
            <span className="qstage__choice-text">{text}</span>
            {reveal && (
              <span className="qstage__dist">
                <span className="qstage__dist-bar" style={{ width: `${pct[i]}%` }} />
                <span className="qstage__dist-num">{reveal.distribution[i]} · {pct[i]}%</span>
              </span>
            )}
            {correct && <span className="qstage__check" aria-label="Resposta certa">✓</span>}
          </div>
        )
      })}
    </div>
  )
}

function TopFive({ rows = [] }) {
  return (
    <ol className="qstage__top" aria-label="Placar: os cinco primeiros">
      {rows.slice(0, 5).map((r) => (
        <li key={r.player_id}>
          <span className="qstage__pos">{ordinal(r.position)}</span>
          <span className="qstage__who">{r.nickname}</span>
          <span className="qstage__pts">{r.score}</span>
        </li>
      ))}
    </ol>
  )
}

function TeamBoard({ teams = [], podium }) {
  return (
    <ol className="qstage__ranking">
      {teams.map((t, i) => (
        <li key={t.team} style={{ '--team': t.color }} className="is-team">
          <span className="qstage__pos">{ordinal(i + 1)}</span>
          <span className="qstage__who">Time {t.name}{podium && t.highlight ? <small> · destaque: {t.highlight}</small> : null}</span>
          <span className="qstage__pts">{t.score} pts</span>
        </li>
      ))}
    </ol>
  )
}

function Podium({ rows = [] }) {
  const top = rows.slice(0, 3)
  const order = [top[1], top[0], top[2]].filter(Boolean)
  return (
    <div className="qstage__podium">
      {order.map((r) => (
        <div key={r.player_id} className={`qstage__step qstage__step--${r.position}`}>
          <span className="qstage__who">{r.nickname}</span>
          <span className="qstage__pts">{r.score} pts</span>
          <span className="qstage__place">{ordinal(r.position)}</span>
        </div>
      ))}
    </div>
  )
}
