import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import FeedbackView from '../components/literacy/FeedbackView.jsx'
import HandwritingUpload from '../components/literacy/HandwritingUpload.jsx'
import TranscriptionCheck from '../components/literacy/TranscriptionCheck.jsx'
import '../components/literacy/Literacy.css'
import VersionCompare from '../components/literacy/VersionCompare.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip, Modal } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import {
  ACTIVITY_STATUS_LABEL,
  MIN_SUBMIT_WORDS,
  SUBMISSION_STATUS_LABEL,
  dueLabel,
  genreLabel,
  gradeLabel,
  gradeStage,
  remainingLabel,
  simuladoDeadline,
  studentStatus,
  wordCount,
} from '../lib/literacy.js'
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
  const { href } = useRole()
  const confirm = useConfirm()
  const [view, setView] = useState(null)
  const [error, setError] = useState(null)
  const [notice, setNotice] = useState('')
  const [content, setContent] = useState('')
  const [saveState, setSaveState] = useState('idle')
  const [busy, setBusy] = useState(false)
  const [restore, setRestore] = useState(null)
  const [now, setNow] = useState(() => Date.now())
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
  useDocumentTitle(view?.activity?.prompt?.title || 'Produção')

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

  if (error) return <PanelError error={error} onRetry={load} />
  if (!view) return <PanelLoading rows={6} label="Abrindo a produção…" />

  const act = view.activity
  const published = view.results.filter((r) => r.review_status === 'published')
  const latest = published[published.length - 1]
  const latestVersion = view.versions[view.versions.length - 1]
  const words = wordCount(content)
  const young = gradeStage(act.prompt.grade) === 'ef_iniciais'
  const canRewrite = sub.status === 'completed' && latest && latest.version_id === sub.current_version_id && sub.rewrite_count < act.max_rewrites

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
  const timeUp = Boolean(deadline) && editable && !sub.rewriting && now >= deadline
  if (timeUp && !autoSubmitted.current && !busy) {
    autoSubmitted.current = true
    Promise.resolve()
      .then(() => (dirtyRef.current ? save() : null))
      .then(() => api.submitSubmission(sub.id))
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
        <Link to={href('/letramento/producao-textual')}>← Minhas produções</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{act.prompt.title}</h1>
          <p className="page-head__subtitle">
            <Chip tone={latest ? 'teal' : 'neutral'}>{studentStatus(sub, Boolean(latest))}</Chip>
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

      {editable && sub.input_type !== 'handwritten' && (
        <section className="lit-editor" aria-label="Seu texto">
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

      {editable && !sub.rewriting && act.modes.includes('handwritten') && (
        <HandwritingUpload submission={sub} onDone={load} />
      )}

      {sub.status === 'awaiting_validation' && gradeStage(act.prompt.grade) !== 'ef_iniciais' && <TranscriptionCheck submission={sub} onDone={load} />}
      {sub.status === 'awaiting_validation' && gradeStage(act.prompt.grade) === 'ef_iniciais' && (
        <PanelEmpty message="O professor está conferindo a leitura da sua redação antes da correção." />
      )}
      {!editable && !latest && sub.status !== 'awaiting_validation' && (
        <PanelEmpty message="Produção enviada. O professor vai revisar a correção e publicar o feedback." />
      )}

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

function TeacherActivity({ activityId }) {
  const { href, readOnly } = useRole()
  const activity = useAsync((signal) => api.getActivity(activityId, signal), { deps: [activityId] })
  const subs = useAsync((signal) => api.listSubmissions({ activity_id: activityId }, signal), { deps: [activityId] })
  const [failure, setFailure] = useState('')
  const [checking, setChecking] = useState(null)
  useDocumentTitle(activity.data?.prompt?.title || 'Atividade')
  if (activity.error) return <PanelError error={activity.error} onRetry={activity.reload} />
  if (!activity.data) return <PanelLoading rows={4} label="Carregando atividade…" />
  const a = activity.data
  const items = subs.data?.items ?? []

  const retry = async (s) => {
    setFailure('')
    try {
      await api.retrySubmission(s.id)
      subs.reload()
    } catch (err) {
      setFailure(err.userMessage || err.message)
    }
  }

  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={href('/letramento/producao-textual')}>← Produção Textual</Link>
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
      {failure && (
        <Banner tone="error" onClose={() => setFailure('')}>
          {failure}
        </Banner>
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
                  <td>
                    {s.result_status === 'pending_review' ? 'Correção pendente' : s.result_status === 'published' ? 'Feedback publicado' : SUBMISSION_STATUS_LABEL[s.status]}
                    {s.late && ' · atrasada'}
                    {s.needs_attention && ' · pede atenção'}
                    {s.job_status === 'waiting_credits' && ' · aguardando créditos'}
                  </td>
                  <td>{s.version_count}</td>
                  <td>
                    {s.result_id && (
                      <Link className="btn btn--subtle" to={href(`/letramento/producao-textual/correcoes/${s.result_id}`)}>
                        {s.result_status === 'pending_review' && !readOnly ? 'Revisar' : 'Ver correção'}
                      </Link>
                    )}
                    {s.status === 'awaiting_validation' && !readOnly && gradeStage(a.prompt.grade) === 'ef_iniciais' && (
                      <button type="button" className="btn btn--subtle" onClick={() => setChecking(s)}>
                        Conferir leitura
                      </button>
                    )}
                    {s.status === 'failed' && !readOnly && (
                      <button type="button" className="btn btn--subtle" onClick={() => retry(s)}>
                        Tentar de novo
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {checking && (
        <Modal title={`Leitura da redação de ${checking.student_name || 'aluno'}`} onClose={() => setChecking(null)} wide>
          <TranscriptionCheck
            submission={checking}
            onDone={() => {
              setChecking(null)
              subs.reload()
            }}
          />
        </Modal>
      )}
    </div>
  )
}
