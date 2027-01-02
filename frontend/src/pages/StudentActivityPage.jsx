import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { answerMyActivity, getMyActivity } from '../api/radar.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { LETTERS } from '../lib/radar.js'
import '../components/radar/Radar.css'
import './ModulePages.css'
import './PlanEditorPage.css'

/**
 * "Atividade para você": uma questão por vez, com a resposta guardada a cada
 * uma. O aluno não vê habilidade, dificuldade, acerto nem conclusão. Se a
 * conexão cair, a resposta escolhida fica na tela e reenviar não a duplica.
 */
export default function StudentActivityPage() {
  const { id } = useParams()
  const { href } = useRole()
  const { data, error, loading, reload, setData } = useAsync((signal) => getMyActivity(id, signal), { deps: [id] })
  const [choice, setChoice] = useState(null)
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(null)
  const headRef = useRef(null)
  const moved = useRef(false)
  useDocumentTitle('Atividade para você')

  // Trocou a questão: o foco vai para o enunciado novo, e não se perde.
  const at = data?.question?.id ?? data?.status
  useEffect(() => {
    if (moved.current) headRef.current?.focus()
  }, [at])

  if (loading && !data) return <section className="card module-card"><PanelLoading rows={4} label="Carregando a atividade" /></section>
  if (!data) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  const send = async (e) => {
    e.preventDefault()
    if (choice === null || busy) return
    setBusy(true)
    setFailed(null)
    try {
      const next = await answerMyActivity(id, data.question.id, choice)
      moved.current = true
      setChoice(null)
      setData(next)
    } catch (err) {
      // A atividade pode ter andado em outra aba ou sido encerrada: relê.
      if (err.status === 409) {
        moved.current = true
        setChoice(null)
        reload()
      } else setFailed(err.userMessage || 'Não deu para enviar. Confira a internet e tente de novo: sua escolha continua marcada.')
    } finally {
      setBusy(false)
    }
  }

  const q = data.question
  if (!q) {
    return (
      <div className="pe act" data-testid="activity-done">
        <section className="pe-card">
          <h1 className="act__prompt" ref={headRef} tabIndex={-1}>{data.answered > 0 ? 'Pronto, você terminou!' : 'Esta atividade foi encerrada'}</h1>
          <p className="rd-text">{data.answered > 0 ? `Suas respostas já foram enviadas para ${data.teacher || 'o professor'}. Esta atividade não vale nota.` : 'Você não precisa fazer mais nada aqui.'}</p>
          <Link className="pe-btn pe-btn--primary act__send" to={href('/')}>Voltar ao início</Link>
        </section>
      </div>
    )
  }
  return (
    <form className="pe act" onSubmit={send} data-testid="activity">
      <header className="rd-stack">
        <div>
          <h1 className="pl-head__title">Atividade para você</h1>
          <p className="rd-muted">{[data.subject, data.teacher].filter(Boolean).join(' · ')} · Não vale nota. Responda sozinho, do jeito que você sabe.</p>
        </div>
        <div>
          <p className="rd-muted">Questão {q.number} de até {data.max}</p>
          <div className="act__bar" aria-hidden="true"><span style={{ width: `${((q.number - 1) / data.max) * 100}%` }} /></div>
        </div>
      </header>
      <section className="pe-card">
        <h2 className="act__prompt" id="act-prompt" ref={headRef} tabIndex={-1}>{q.prompt}</h2>
        <fieldset className="act__choices" aria-labelledby="act-prompt" disabled={busy}>
          {q.choices.map((c, i) => (
            <label key={`${q.id}|${i}`} className="act__choice">
              <input type="radio" name="choice" checked={choice === i} onChange={() => setChoice(i)} />
              <span>{LETTERS[i]}) {c}</span>
            </label>
          ))}
        </fieldset>
        {failed && <Banner tone="error">{failed}</Banner>}
        <button type="submit" className="pe-btn pe-btn--primary act__send" disabled={busy || choice === null}>{busy ? <Spinner /> : null} {busy ? 'Enviando…' : 'Responder'}</button>
        <p className="rd-muted">Pode parar e voltar depois: o que você respondeu fica guardado.</p>
      </section>
    </form>
  )
}
