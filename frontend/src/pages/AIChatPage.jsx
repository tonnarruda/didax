import { useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { listMessages, postMessage } from '../api/aichat.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import Tuco from '../components/Tuco.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import './AIChatPage.css'

export default function AIChatPage() {
  const navigate = useNavigate()
  const { data, error, loading, reload, setData } = useAsync((signal) => listMessages(signal))
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const messages = data?.messages ?? []

  const send = async (e) => {
    e.preventDefault()
    if (!text.trim() || busy) return
    setBusy(true)
    try {
      const thread = await postMessage(text.trim())
      setData(thread)
      setText('')
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="ai-chat page">
      <div className="page__main">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">IA Didax</h1>
            <p className="page-head__subtitle">Converse com o Tuco sobre turmas, agenda e criação de conteúdos.</p>
          </div>
        </header>

        {feedback && (
          <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
            {feedback.text}
          </Banner>
        )}

        <section className="card ai-chat__panel">
          <div className="ai-chat__intro">
            <Tuco className="ai-chat__mascot" />
            <p>Pergunte sobre turmas, próximos eventos ou peça ajuda para criar um plano ou avaliação.</p>
          </div>

          {loading && <PanelLoading rows={4} label="Carregando conversa" />}
          {!loading && error && <PanelError error={error} onRetry={reload} />}

          {!loading && !error && (
            <ul className="ai-chat__messages">
              {messages.length === 0 && (
                <li className="ai-chat__empty">Nenhuma mensagem ainda. Digite abaixo para começar.</li>
              )}
              {messages.map((m, i) => (
                <li
                  key={`${m.created_at}-${i}`}
                  className={`ai-chat__bubble ai-chat__bubble--${m.role === 'user' ? 'user' : 'bot'}`}
                >
                  {m.content}
                </li>
              ))}
            </ul>
          )}

          <form className="ai-chat__form" onSubmit={send}>
            <input
              className="module-input"
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder="Escreva sua pergunta…"
              disabled={busy}
            />
            <button type="submit" className="btn btn--primary" disabled={busy || !text.trim()}>
              {busy ? <Spinner /> : null}
              Enviar
            </button>
          </form>

          <div className="ai-chat__shortcuts">
            <button type="button" className="btn btn--ghost" onClick={() => navigate('/planos/novo')}>
              Criar plano
            </button>
            <button type="button" className="btn btn--ghost" onClick={() => navigate('/avaliacoes')}>
              Avaliações
            </button>
            <button type="button" className="btn btn--ghost" onClick={() => navigate('/calendario')}>
              Calendário
            </button>
          </div>
        </section>
      </div>
    </div>
  )
}
