import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import '../components/literacy/Literacy.css'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import TranscriptionCheck from '../components/literacy/TranscriptionCheck.jsx'
import { Banner } from '../components/ui.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useLetramentoArea } from '../hooks/useLetramentoArea.js'
import { isEnemActivity } from '../lib/enem.js'
import './ModulePages.css'

const POLL_MS = 3000

/**
 * "Corrigir com IA" de um aluno (D-18): enquanto a IA corrige, espera aqui; quando
 * a correção fica pronta, abre o resultado para o professor aprovar ou ajustar.
 * Foto difícil de ler: confere a leitura aqui mesmo. Falhou: tentar de novo ou
 * corrigir manualmente.
 */
export default function CorrectionWaitPage() {
  const { submissionId } = useParams()
  const { path, enem } = useLetramentoArea()
  const navigate = useNavigate()
  const [view, setView] = useState(null)
  const [error, setError] = useState(null)
  const [failure, setFailure] = useState('')
  const base = path('/correcoes')
  const queueHref = path('?aba=pendentes')

  const load = useCallback(async () => {
    try {
      const v = await api.getSubmission(submissionId)
      const ready = (v.results ?? []).find((r) => r.version_id === v.submission.current_version_id && r.review_status === 'pending_review')
      if (ready) {
        navigate(`${base}/${ready.id}`, { replace: true })
        return
      }
      if (isEnemActivity(v.activity) && !enem) {
        navigate(path(`/correcoes/aluno/${submissionId}`, 'redacao-enem'), { replace: true })
        return
      }
      setView(v)
    } catch (err) {
      setError(err)
    }
  }, [submissionId, navigate, base, enem, path])

  useEffect(() => {
    load()
  }, [load])
  const status = view?.submission?.status
  // A escola está sem pacote de correções do Letramento: a correção da IA fica
  // na fila. O professor não espera: abre a correção manual (D-19), sem saldo.
  const noPack = status === 'submitted' && view?.submission?.job_status === 'waiting_pack'
  const working = !noPack && (status === 'submitted' || status === 'processing' || status === 'evaluating')
  useEffect(() => {
    if (noPack) navigate(`${base}/manual/${submissionId}?motivo=ia-indisponivel`, { replace: true })
  }, [noPack, navigate, base, submissionId])
  useEffect(() => {
    if (!working) return undefined
    const t = setInterval(load, POLL_MS)
    return () => clearInterval(t)
  }, [working, load])
  useDocumentTitle(view ? `Correção · ${view.submission.student_name}` : 'Correção')

  if (error) return <PanelError error={error} onRetry={load} />
  if (!view) return <PanelLoading rows={4} label="Abrindo a correção…" />
  const s = view.submission
  const retry = async () => {
    setFailure('')
    try {
      await api.retrySubmission(s.id)
      await load()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={queueHref}>← Correções pendentes</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{s.student_name || 'Aluno'}</h1>
          <p className="page-head__subtitle">{view.activity?.prompt?.title}</p>
        </div>
      </header>
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
      )}
      {working && (
        <section className="cq-wait" aria-live="polite">
          <span className="spinner" aria-hidden="true" />
          <div>
            <strong>{status === 'processing' ? 'A IA está lendo as fotos da redação…' : 'A IA está corrigindo a redação…'}</strong>
            <p className="lit-muted">Pode levar alguns segundos. O resultado abre aqui sozinho, para você aprovar ou ajustar.</p>
          </div>
        </section>
      )}
      {status === 'awaiting_validation' && (
        <section className="cq-step-box" aria-label="Conferir a leitura da foto">
          <h2 className="lit-h3">Antes da correção, confira a leitura da foto</h2>
          <p className="lit-muted">{s.transcription_confidence != null && s.transcription_confidence < 0.85 ? 'A IA leu esta letra com pouca confiança. ' : ''}Compare a leitura da IA com a foto. Corrija só o que ela leu errado; os erros do aluno ficam como estão. A correção começa quando você confirmar.</p>
          <TranscriptionCheck submission={s} onDone={load} />
        </section>
      )}
      {status === 'failed' && (
        <section className="cq-step-box">
          <h2 className="lit-h3">A IA não conseguiu corrigir esta redação</h2>
          <p className="lit-muted">Corrija você mesmo pela rubrica.</p>
          <div className="lit-actions lit-actions--tight">
            <Link className="btn btn--primary" to={`${base}/manual/${s.id}`}>
              Corrigir manualmente
            </Link>
            <button type="button" className="btn btn--ghost" onClick={retry}>
              Tentar de novo com IA
            </button>
          </div>
        </section>
      )}
      {noPack && (
        <section className="cq-step-box">
          <h2 className="lit-h3">Correção por IA indisponível no momento</h2>
          <p className="lit-muted">A redação fica na fila e a IA corrige sozinha quando voltar. Se não quiser esperar, corrija você mesmo; em caso de dúvida, fale com a coordenação.</p>
          <div className="lit-actions lit-actions--tight">
            <Link className="btn btn--primary" to={`${base}/manual/${s.id}`}>
              Corrigir manualmente
            </Link>
          </div>
        </section>
      )}
      {!working && !noPack && !['awaiting_validation', 'failed'].includes(status) && (
        <section className="cq-step-box">
          <p>Esta redação não está esperando correção.</p>
          <Link className="btn btn--ghost" to={queueHref}>
            Voltar às correções pendentes
          </Link>
        </section>
      )}
    </div>
  )
}
