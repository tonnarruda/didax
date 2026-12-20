import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Banner, Spinner } from '../components/ui.jsx'
import { liveCodeLabel } from '../lib/quiz.js'

export default function LiveHostPage() {
  const { id, sessionId } = useParams()
  const [session, setSession] = useState(null)
  const [error, setError] = useState('')

  async function load() {
    try {
      setSession(await request(`/v1/live/sessions/${sessionId}/host`))
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  useEffect(() => {
    load()
    const timer = setInterval(load, 2000)
    return () => clearInterval(timer)
  }, [sessionId]) // eslint-disable-line react-hooks/exhaustive-deps

  async function command(name) {
    await request(`/v1/live/sessions/${sessionId}/commands`, { method: 'POST', body: { command: name } })
    await load()
  }

  if (!session && !error) return <p role="status"><Spinner /> Abrindo o telão…</p>
  const question = session?.questions?.[session.index]

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Telão do quiz</h1>
          <p className="page-head__subtitle">Código {liveCodeLabel(session?.code)} · {(session?.players ?? []).length} na sala</p>
        </div>
        <Link className="pe-btn pe-btn--ghost" to={`/quizzes/${id}`}>Voltar</Link>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      <p>Situação: {session?.status}</p>
      {session?.status === 'live' && question ? <h2>{question.prompt}</h2> : <p>Aguardando a turma entrar pelo código.</p>}
      <div className="pl-filters">
        <button type="button" className="pe-btn pe-btn--primary" onClick={() => command('start')}>Começar</button>
        <button type="button" className="pe-btn pe-btn--secondary" onClick={() => command('next')}>Próxima</button>
        <button type="button" className="pe-btn pe-btn--ghost" onClick={() => command('end')}>Encerrar</button>
        <Link className="pe-btn pe-btn--secondary" to={`/quizzes/${id}/partidas/${sessionId}/relatorio`}>Relatório</Link>
      </div>
    </div>
  )
}
