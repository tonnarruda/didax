import { useState } from 'react'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'

export default function PlayPage() {
  const [code, setCode] = useState('')
  const [name, setName] = useState('')
  const [joined, setJoined] = useState(null)
  const [session, setSession] = useState(null)
  const [error, setError] = useState('')

  async function join() {
    try {
      const got = await request('/v1/live/join', { method: 'POST', body: { code, name } })
      setJoined(got)
      setSession(await request(`/v1/live/sessions/${got.session_id}/me`))
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function answer(choice) {
    await request(`/v1/live/sessions/${joined.session_id}/answers`, { method: 'POST', body: { player_id: joined.player_id, choice } })
    setSession(await request(`/v1/live/sessions/${joined.session_id}/me`))
  }

  const question = session?.questions?.[session.index]

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Entrar no quiz</h1>
          <p className="page-head__subtitle">Digite o código do telão e responda pelo celular.</p>
        </div>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {!joined ? (
        <div className="pl-filters">
          <input value={code} onChange={(event) => setCode(event.target.value)} placeholder="Código" aria-label="Código da sala" />
          <input value={name} onChange={(event) => setName(event.target.value)} placeholder="Seu nome" aria-label="Seu nome" />
          <button type="button" className="pe-btn pe-btn--primary" onClick={join}>Entrar</button>
        </div>
      ) : (
        <>
          <p>Você entrou. Situação: {session?.status}</p>
          {session?.status === 'live' && question ? (
            <>
              <h2>{question.prompt}</h2>
              <div className="pl-filters">
                {(question.choices ?? []).map((choice, index) => (
                  <button key={choice} type="button" className="pe-btn pe-btn--secondary" onClick={() => answer(index)}>{choice}</button>
                ))}
              </div>
            </>
          ) : <p>Aguarde o professor começar.</p>}
        </>
      )}
    </div>
  )
}
