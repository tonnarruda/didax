import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import FeedbackView from '../components/literacy/FeedbackView.jsx'
import HandwritingUpload, { SentPages } from '../components/literacy/HandwritingUpload.jsx'
import '../components/literacy/Handwriting.css'
import '../components/literacy/Literacy.css'
import VersionCompare from '../components/literacy/VersionCompare.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  ACTIVITY_STATUS_LABEL,
  MIN_SUBMIT_WORDS,
  dueLabel,
  genreLabel,
  gradeLabel,
  gradeStage,
  remainingLabel,
  simuladoDeadline,
  wordCount,
} from '../lib/literacy.js'
import { canAskAI, deliveryMode, teacherSubmissionLabel, writingState } from '../lib/studentWork.js'
import { useLeaveDelivers } from '../hooks/useLeaveDelivers.js'
import { useLetramentoArea } from '../hooks/useLetramentoArea.js'
import { isEnemActivity } from '../lib/enem.js'
import './ModulePages.css'

const AUTOSAVE_MS = 1500

/**
 * Atividade de produção textual (SPEC-023 Entregas E, I e J). O aluno escreve,
 * envia, acompanha e reescreve; o professor e a gestão veem as produções da
 * turma e vão para a revisão.
 */
export default function WritingActivityPage() {
  const { id } = useParams()
  const { isStudent } = useRole()
  return isStudent ? <StudentWriting activityId={id} /> : <TeacherActivity activityId={id} />
}

function PromptCard({ activity }) {
  const p = activity.prompt
  return (
    <section className="lit-prompt" aria-label="Proposta">
      <p className="lit-muted">
        {gradeLabel(p.grade)} · {genreLabel(p.genre)} · {dueLabel(activity.due_at)}
        {p.min_words || p.max_words ? ` · ${p.min_words || 0} a ${p.max_words || '…'} palavras` : ''}
      </p>
      {p.description && <p className="lit-criteria__text">{p.description}</p>}
      {p.instructions && (
        <div>
          <h2 className="lit-h3">O que fazer</h2>
          <p className="lit-text">{p.instructions}</p>
        </div>
      )}
      {p.motivating_texts.map((t, i) => (
        <details key={i} className="lit-details" open={i === 0}>
          <summary>{t.title || `Texto de apoio ${i + 1}`}</summary>
          <p className="lit-text">{t.body}</p>
          {t.source && <p className="lit-muted">Fonte: {t.source}</p>}
        </details>
      ))}
    </section>
  )
}

function StudentWriting({ activityId }) {
  const { path, enem } = useLetramentoArea()
  const navigate = useNavigate()
  const confirm = useConfirm()
  const [view, setView] = useState(null)
  const [error, setError] = useState(null)
  const [notice, setNotice] = useState('')
  const [content, setContent] = useState('')
  const [saveState, setSaveState] = useState('idle')
  const [busy, setBusy] = useState(false)
  const [restore, setRestore] = useState(null)
  const [now, setNow] = useState(() => Date.now())
  const [mode, setMode] = useState(null)
  const autoSubmitted = useRef(false)
  const versionRef = useRef(0)
  const dirtyRef = useRef(false)
  const savingRef = useRef(false)

  const load = useCallback(async () => {
    try {
      const sub = await api.openSubmission(activityId)
      const v = await api.getSubmission(sub.id)
      setView(v)
      versionRef.current = v.submission.draft_version
      setContent(v.submission.draft_content || '')
      // Cópia local mais nova que a do servidor: oferece recuperar (ED-05).
      const local = JSON.parse(localStorage.getItem(`lit-draft:${sub.id}`) || 'null')
      if (local && v.submission.status === 'draft' && local.content && local.content !== v.submission.draft_content) setRestore(local)
    } catch (err) {
      setError(err)
    }
  }, [activityId])
  useEffect(() => {
    load()
  }, [load])
  useDocumentTitle(view?.activity?.prompt?.title || 'Redação')
  // Redação ENEM mora na seção Redação ENEM.
  useEffect(() => {
    if (view?.activity && isEnemActivity(view.activity) && !enem) navigate(path(`/atividades/${activityId}`, 'redacao-enem'), { replace: true })
  }, [view, enem, navigate, path, activityId])

  const sub = view?.submission
  const editable = sub?.status === 'draft'

  const save = useCallback(async () => {
    if (!sub || savingRef.current || !dirtyRef.current) return
    savingRef.current = true
    setSaveState('saving')
    const text = content
    try {
      const updated = await api.saveDraft(sub.id, text, versionRef.current)
      versionRef.current = updated.draft_version
      if (text === content) dirtyRef.current = false
      localStorage.removeItem(`lit-draft:${sub.id}`)
      setSaveState('saved')
    } catch (err) {
      setSaveState(err.code === 'version_conflict' ? 'conflict' : 'error')
    } finally {
      savingRef.current = false
    }
  }, [sub, content])

  useEffect(() => {
    if (!editable || !dirtyRef.current) return undefined
    const t = setTimeout(save, AUTOSAVE_MS)
    return () => clearTimeout(t)
  }, [content, editable, save])

  useEffect(() => {
    const warn = (e) => {
      if (dirtyRef.current) {
        e.preventDefault()
        e.returnValue = ''
      }
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [])

  const deadline = view ? simuladoDeadline(view.activity, view.submission) : null
  // Cronômetro do simulado (EN-05): atualiza a cada segundo enquanto houver tempo.
  useEffect(() => {
    if (!deadline || view?.submission?.status !== 'draft' || view?.submission?.rewriting) return undefined
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [deadline, view?.submission?.status, view?.submission?.rewriting])

  // D-17: com a redação digitada aberta, sair entrega ao professor do jeito que está.
  const typing = Boolean(editable && deliveryMode(view?.activity, sub, mode) === 'digitar' && (view?.activity?.modes ?? []).includes('digital') || (editable && sub?.rewriting))
  const timeOver = Boolean(deadline) && editable && !sub?.rewriting && now >= deadline
  const { markDelivered } = useLeaveDelivers({
    active: typing && !timeOver,
    young: gradeStage(view?.activity?.prompt?.grade) === 'ef_iniciais',
    snapshot: () => ({ id: sub?.id, content, version: versionRef.current }),
    onDelivered: () => {
      dirtyRef.current = false
      if (sub) localStorage.removeItem(`lit-draft:${sub.id}`)
    },
  })

  if (error) return <PanelError error={error} onRetry={load} />
  if (!view) return <PanelLoading rows={6} label="Abrindo a produção…" />

  const act = view.activity
  const published = view.results.filter((r) => r.review_status === 'published')
  const latest = published[published.length - 1]
  const latestVersion = view.versions[view.versions.length - 1]
  const words = wordCount(content)
  const young = gradeStage(act.prompt.grade) === 'ef_iniciais'
  // Mesma regra da lista "Minhas redações" (situação do aluno, não da atividade).
  const pageState = writingState(act, { ...sub, result_status: latest && latest.version_id === sub.current_version_id ? 'published' : '' })
  const canRewrite = sub.status === 'completed' && latest && latest.version_id === sub.current_version_id && sub.rewrite_count < act.max_rewrites
  // Entrega: digitar ou enviar foto/PDF. Com fotos já recebidas, fica no envio de fotos.
  const acceptsPaper = editable && !sub.rewriting && act.modes.includes('handwritten')
  const hasPages = sub.input_type === 'handwritten' && sub.file_count > 0
  const delivery = deliveryMode(act, sub, mode)

  const onChange = (e) => {
    setContent(e.target.value)
    dirtyRef.current = true
    setSaveState('dirty')
    localStorage.setItem(`lit-draft:${sub.id}`, JSON.stringify({ content: e.target.value, at: Date.now() }))
  }

  const submit = async () => {
    const ok = await confirm({
      title: young ? 'Terminou o seu texto?' : 'Enviar a produção?',
      message: young ? 'Depois de enviar, você não consegue mais mudar o texto até o professor corrigir.' : 'Depois de enviar, o texto fica bloqueado até a correção.',
      confirmLabel: 'Enviar',
    })
    if (!ok) return
    setBusy(true)
    try {
      if (dirtyRef.current) await save()
      markDelivered()
      await api.submitSubmission(sub.id)
      dirtyRef.current = false
      localStorage.removeItem(`lit-draft:${sub.id}`)
      setNotice('Produção enviada! Você recebe um aviso quando o professor publicar o feedback.')
      await load()
    } catch (err) {
      setNotice('')
      setError(null)
      setSaveState('error')
      alertError(err)
    } finally {
      setBusy(false)
    }
  }
  const alertError = (err) => setNotice(err.userMessage || err.message)

  // Tempo esgotado: envia o que já está salvo, uma vez (EN-05).
  const timeUp = timeOver
  if (timeUp && !autoSubmitted.current && !busy) {
    autoSubmitted.current = true
    markDelivered()
    Promise.resolve()
      .then(() => api.leaveSubmission(sub.id, content, versionRef.current))
      .then(() => {
        dirtyRef.current = false
        setNotice('O tempo da prova acabou e a redação foi enviada.')
        return load()
      })
      .catch(alertError)
  }

  const rewrite = async () => {
    setBusy(true)
    try {
      await api.startRewrite(sub.id)
      await load()
    } catch (err) {
      alertError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className={`module-page${young ? ' lit-young' : ''}`}>
      <p className="lit-back">
        <Link to={path('')}>{enem ? '← Preparação ENEM' : '← Minhas redações'}</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{act.prompt.title}</h1>
          <p className="page-head__subtitle">
            <Chip tone={pageState.tone}>{pageState.label}</Chip>
          </p>
        </div>
      </header>
      {notice && (
        <Banner tone="info" onClose={() => setNotice('')}>
          {notice}
        </Banner>
      )}
      {restore && (
        <Banner tone="info" onClose={() => setRestore(null)}>
          Encontramos um texto salvo neste aparelho mais recente que o do servidor.{' '}
          <button
            type="button"
            className="btn btn--subtle"
            onClick={() => {
              setContent(restore.content)
              dirtyRef.current = true
              setRestore(null)
            }}
          >
            Recuperar
          </button>
        </Banner>
      )}
      <PromptCard activity={act} />

      {acceptsPaper && act.modes.includes('digital') && !hasPages && (
        <fieldset className="deliver">
          <legend className="deliver__legend">Como você vai entregar?</legend>
          <div className="deliver__options">
            <label className="deliver__option">
              <input type="radio" name="entrega" value="digitar" checked={delivery === 'digitar'} onChange={() => setMode('digitar')} />
              <span className="deliver__name">Digitar aqui</span>
              <span className="deliver__hint">Escreva no editor; o texto é salvo sozinho.</span>
            </label>
            <label className="deliver__option">
              <input type="radio" name="entrega" value="papel" checked={delivery === 'papel'} onChange={() => setMode('papel')} />
              <span className="deliver__name">Enviar foto ou PDF</span>
              <span className="deliver__hint">Escreveu no papel? Fotografe as páginas.</span>
            </label>
          </div>
          {delivery === 'papel' && content.trim() && <p className="lit-muted">O que você digitou fica salvo, caso volte para o editor.</p>}
        </fieldset>
      )}

      {editable && delivery === 'digitar' && sub.input_type !== 'handwritten' && (
        <section className="lit-editor" aria-label="Seu texto">
          <Banner tone="warning">
            {young
              ? 'Atenção: se você sair desta página, o seu texto vai para o professor do jeito que está.'
              : 'Atenção: se você sair desta página, a redação é enviada ao professor do jeito que está e não pode mais ser alterada.'}
          </Banner>
          {sub.rewriting && <Banner tone="info">Reescrita: ajuste o seu texto com base no feedback e envie de novo.</Banner>}
          {deadline && !sub.rewriting && (
            <p className={`lit-timer${deadline - now < 5 * 60000 ? ' lit-timer--end' : ''}`} role="timer" aria-live="off">
              Tempo restante: <strong>{remainingLabel(deadline, now)}</strong>
            </p>
          )}
          <label className="field">
            <span className="field__label">Seu texto</span>
            <textarea className="textarea lit-editor__area" value={content} onChange={onChange} rows={16} spellCheck lang="pt-BR" disabled={timeUp} />
          </label>
          <div className="lit-editor__bar">
            <span className={words < MIN_SUBMIT_WORDS ? 'lit-muted' : ''}>
              {words} {words === 1 ? 'palavra' : 'palavras'}
              {act.prompt.max_words ? ` de ${act.prompt.min_words || 0} a ${act.prompt.max_words}` : ''}
            </span>
            <span className="lit-muted" aria-live="polite">
              {{ saving: 'Salvando…', saved: 'Salvo', dirty: 'Alterações não salvas', conflict: 'O texto mudou em outra aba: recarregue', error: 'Não foi possível salvar' }[saveState] ?? ''}
            </span>
          </div>
          <div className="lit-actions">
            <button type="button" className="btn btn--primary" onClick={submit} disabled={busy || words < MIN_SUBMIT_WORDS}>
              {busy ? 'Enviando…' : 'Enviar produção'}
            </button>
            {words < MIN_SUBMIT_WORDS && <span className="lit-muted">Escreva pelo menos {MIN_SUBMIT_WORDS} palavras para enviar.</span>}
          </div>
        </section>
      )}

      {acceptsPaper && delivery === 'papel' && (
        <HandwritingUpload
          submission={sub}
          young={young}
          onDone={async (msg) => {
            if (msg) setNotice(msg)
            await load()
          }}
        />
      )}

      {sub.status === 'awaiting_validation' && <PanelEmpty message="O professor está conferindo a leitura da sua redação antes da correção." />}
      {sub.status === 'failed' && (
        <Banner tone="error">A correção automática não terminou. Seu texto está guardado e o professor pode pedir a correção de novo; você não precisa enviar outra vez.</Banner>
      )}
      {!editable && !latest && !['awaiting_validation', 'failed'].includes(sub.status) && (
        <PanelEmpty message={submittedMessage(sub)} />
      )}
      {!editable && <SentPages submission={sub} />}

      {latest && (
        <>
          <FeedbackView result={latest} text={view.versions.find((v) => v.id === latest.version_id)?.content} />
          {canRewrite && (
            <div className="lit-actions">
              <button type="button" className="btn btn--primary" onClick={rewrite} disabled={busy}>
                Reescrever ({act.max_rewrites - sub.rewrite_count} {act.max_rewrites - sub.rewrite_count === 1 ? 'restante' : 'restantes'})
              </button>
            </div>
          )}
        </>
      )}
      {view.versions.length > 1 && (
        <details className="lit-details">
          <summary>Comparar versões</summary>
          <VersionCompare versions={view.versions} results={published} />
        </details>
      )}
      {!editable && latestVersion && !latest && (
        <details className="lit-details">
          <summary>Ver o texto enviado</summary>
          <p className="lit-text">{latestVersion.content}</p>
        </details>
      )}
    </div>
  )
}

/** O que o aluno lê depois de entregar, antes do feedback (D-17, D-18). */
function submittedMessage(sub) {
  if (sub.no_text) return 'Você saiu da página sem escrever nada, e a redação foi entregue em branco ao professor.'
  if (sub.status === 'processing' || sub.status === 'evaluating') return 'O professor pediu a correção: a sua redação está sendo corrigida.'
  const how = sub.left_page ? 'Você saiu da página e a redação foi entregue do jeito que estava.' : 'Produção entregue.'
  return `${how} O professor vai corrigir e publicar o feedback.`
}

function TeacherActivity({ activityId }) {
  const { readOnly } = useRole()
  const { path, enem } = useLetramentoArea()
  const navigate = useNavigate()
  const activity = useAsync((signal) => api.getActivity(activityId, signal), { deps: [activityId] })
  const subs = useAsync((signal) => api.listSubmissions({ activity_id: activityId }, signal), { deps: [activityId] })
  useDocumentTitle(activity.data?.prompt?.title || 'Atividade')
  useEffect(() => {
    if (activity.data && isEnemActivity(activity.data) && !enem) navigate(path(`/atividades/${activityId}`, 'redacao-enem'), { replace: true })
  }, [activity.data, enem, navigate, path, activityId])
  if (activity.error) return <PanelError error={activity.error} onRetry={activity.reload} />
  if (!activity.data) return <PanelLoading rows={4} label="Carregando atividade…" />
  const a = activity.data
  const items = subs.data?.items ?? []
  // A correção acontece só em "Correções pendentes" (D-18): aqui a lista só informa.
  const waitingYou = items.filter((s) => canAskAI(s) || s.status === 'awaiting_validation' || s.status === 'failed' || s.result_status === 'pending_review')
  const queueHref = path(`?aba=pendentes&atividade=${encodeURIComponent(a.id)}`)

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={path(enem ? '?aba=aplicadas' : '?aba=atividades')}>{enem ? '← Redações e simulados' : '← Atividades'}</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{a.prompt.title}</h1>
          <p className="page-head__subtitle lit-card__chips">
            <Chip tone={a.status === 'published' ? 'teal' : 'neutral'}>{ACTIVITY_STATUS_LABEL[a.status]}</Chip>
            <span className="lit-muted">
              {gradeLabel(a.prompt.grade)} · {genreLabel(a.prompt.genre)} · {dueLabel(a.due_at)} · rubrica versão {a.rubric_version}
            </span>
          </p>
        </div>
      </header>
      {!readOnly && waitingYou.length > 0 && (
        <div className="lit-ai-bar">
          <p className="lit-ai-bar__text">
            <strong>
              {waitingYou.length} {waitingYou.length === 1 ? 'redação desta atividade espera' : 'redações desta atividade esperam'} você.
            </strong>{' '}
            A correção é feita em Correções pendentes.
          </p>
          <Link className="btn btn--primary" to={queueHref}>
            Corrigir agora
          </Link>
        </div>
      )}
      {subs.loading && !subs.data ? (
        <PanelLoading rows={4} />
      ) : items.length === 0 ? (
        <PanelEmpty message="Nenhum aluno abriu a produção ainda." />
      ) : (
        <div className="lit-table-wrap">
          <table className="lit-table lit-table--list">
            <thead>
              <tr>
                <th scope="col">Aluno</th>
                <th scope="col">Situação</th>
                <th scope="col">Versões</th>
                <th scope="col">
                  <span className="sr-only">Ações</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {items.map((s) => (
                <tr key={s.id}>
                  <th scope="row">{s.student_name || 'Aluno'}</th>
                  <td>{teacherSubmissionLabel(s)}</td>
                  <td>{s.version_count}</td>
                  <td>
                    {s.result_id && s.result_status === 'published' && (
                      <Link className="btn btn--subtle" to={path(`/correcoes/${s.result_id}`)}>
                        Ver correção
                      </Link>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
