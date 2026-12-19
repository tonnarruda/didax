import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { listMessages, postMessage } from '../api/aichat.js'
import { getPlan } from '../api/lessonPlans.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import Tuco from '../components/Tuco.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './AIChatPage.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'

const ACTIONS = [
  { id: 'plano', label: 'Gerar plano', path: '/planos/novo' },
  {
    id: 'bncc',
    label: 'Explicar habilidade BNCC',
    prompt: 'Explique uma habilidade da BNCC adequada à minha turma e como trabalhar em aula.',
  },
  { id: 'prova', label: 'Montar prova', path: '/avaliacoes' },
]

export default function AIChatPage() {
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const navigate = useNavigate()
  const { href, readOnly } = useRole()
  // Coordenação não cria plano: o atalho levava a uma rota
  // inexistente para ela e mostrava "id do plano deve ser um UUID" (B2).
  const actions = readOnly ? ACTIONS.filter((a) => a.id !== 'plano') : ACTIONS
  const { data, error, loading, reload, setData } = useAsync((signal) => listMessages(signal))
  // P3.4: aberto a partir de um plano (?plano=<id>), o Tuco conversa sabendo dele.
  const [params, setParams] = useSearchParams()
  const planId = params.get('plano')
  const { data: plan } = useAsync((signal) => (planId ? getPlan(planId, signal) : Promise.resolve(null)), { deps: [planId] })
  const dropPlan = () => {
    const next = new URLSearchParams(params)
    next.delete('plano')
    setParams(next, { replace: true })
  }
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  const messages = data?.messages ?? []

  const sendText = async (value) => {
    const content = value.trim()
    if (!content || busy) return
    setBusy(true)
    // Sem crédito para a mensagem, não chama a IA; o texto fica no campo.
    const short = await checkCredits([{ feature: 'chat' }])
    if (short) {
      setFeedback({ tone: 'error', text: short })
      setBusy(false)
      return
    }
    try {
      const thread = await postMessage(content, undefined, planId)
      setData(thread)
      setText('')
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const send = async (e) => {
    e.preventDefault()
    await sendText(text)
  }

  return (
    <div className="ai-chat page">
      <div className="page__main">
        <header className="page-head">
          <div>
            <h1 className="page-head__title">Tuco</h1>
            <p className="page-head__subtitle">O mesmo assistente dos planos: gere aula, explique BNCC ou monte uma prova.</p>
          </div>
        </header>

        {feedback && (
          <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
            {feedback.text}
          </Banner>
        )}

        {planId && (
          <div className="ai-chat__context" role="status">
            <span>
              Conversando sobre o plano{' '}
              <Link to={href(`/planos/${planId}`)}>
                <strong>{plan?.info?.title ?? '…'}</strong>
              </Link>
              . O Tuco lê os objetivos, as etapas e a BNCC dele.
            </span>
            <button type="button" className="ai-chat__context-drop" onClick={dropPlan}>
              Conversar sem o plano
            </button>
          </div>
        )}

        <section className="card ai-chat__panel">
          <div className="ai-chat__intro">
            <Tuco className="ai-chat__mascot" />
            <p>Sou o Tuco. Peça um plano de aula, a explicação de uma habilidade da BNCC ou uma prova.</p>
          </div>

          {loading && <PanelLoading rows={4} label="Carregando conversa" />}
          {!loading && error && <PanelError error={error} onRetry={reload} />}

          {!loading && !error && (
            <ul className="ai-chat__messages">
              {messages.length === 0 && (
                <li className="ai-chat__empty">Nenhuma mensagem ainda. Digite abaixo ou escolha uma ação.</li>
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
            <AICost feature="chat" />
            <button type="submit" className="btn btn--primary" disabled={busy || aiBlocked || !text.trim()}>
              {busy ? <Spinner /> : null}
              Enviar
            </button>
          </form>

          <div className="ai-chat__shortcuts">
            {actions.map((action) => (
              <button
                key={action.id}
                type="button"
                className="btn btn--ghost"
                disabled={busy}
                onClick={() => {
                  if (action.prompt) sendText(action.prompt)
                  else navigate(href(action.path))
                }}
              >
                {action.label}
              </button>
            ))}
          </div>
        </section>
      </div>
    </div>
  )
}
