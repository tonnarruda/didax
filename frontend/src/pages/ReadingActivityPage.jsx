import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as api from '../api/literacy.js'
import AudioRecorder from '../components/literacy/AudioRecorder.jsx'
import '../components/literacy/Literacy.css'
import PartAudio from '../components/literacy/PartAudio.jsx'
import PartReading from '../components/literacy/PartReading.jsx'
import ReadingDiagnosis from '../components/literacy/ReadingDiagnosis.jsx'
import ReadingVersions from '../components/literacy/ReadingVersions.jsx'
import { AlignedWords, PartAnalysis, PartMetrics, PartReliability, partLabel } from '../components/literacy/ReadingParts.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Chip, Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import LiteracyInterventionDialog from '../components/literacy/LiteracyInterventionDialog.jsx'
import { PROFILE_OPTIONS, PROSODY_LABEL, READING_KIND_LABEL, lowestConfidence, percent, recordingLimit } from '../lib/literacy.js'
import { diagnosisCell, isPending } from '../lib/readingDiagnosis.js'
import { attemptStatus, nextInQueue } from '../lib/readingReview.js'
import './ModulePages.css'

/**
 * Avaliação de leitura (SPEC-023 Fase 3). O aluno grava cada parte, responde
 * a compreensão e envia; depois da publicação vê os indicadores. O professor
 * vê o relatório da turma e revisa cada leitura.
 */
export default function ReadingActivityPage() {
  const { id } = useParams()
  const { isStudent } = useRole()
  return isStudent ? <StudentReading activityId={id} /> : <TeacherReading activityId={id} />
}

const PROSODY_OPTIONS = ['baixa', 'media', 'boa']
const REFRESH_MS = 5000 // enquanto houver leitura em análise
const DIAGNOSIS_MS = 2000
// O que o aluno lê: sem termos internos da medição.
const STUDENT_STATUS = {
  in_progress: 'Para gravar',
  submitted: 'Enviada · aguardando o professor',
  completed: 'Enviada · aguardando o professor',
  published: 'Resultado disponível',
  rejected: 'Leitura não aproveitada',
  failed: 'Problema na medição',
}

function StudentReading({ activityId }) {
  const { href } = useRole()
  const [view, setView] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [choice, setChoice] = useState({})
  const [take, setTake] = useState(0)

  const load = useCallback(async () => {
    try {
      setView(await api.openReadingAttempt(activityId))
    } catch (err) {
      setError(err)
    }
  }, [activityId])
  useEffect(() => {
    load()
  }, [load])
  useDocumentTitle(view?.activity?.text?.title || 'Leitura')
  if (error) return <PanelError error={error} onRetry={load} />
  if (!view) return <PanelLoading rows={5} label="Abrindo a leitura…" />

  const { attempt: t, activity: a } = view
  const editing = t.status === 'in_progress'
  const limit = recordingLimit(a.kind)
  const run = async (fn, ok) => {
    setBusy(true)
    setNotice('')
    try {
      setView(await fn())
      if (ok) setNotice(ok)
    } catch (err) {
      setNotice(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  const upload = (part) => (blob, seconds) => run(() => api.uploadReadingAudio(t.id, part, blob, seconds), 'Gravação guardada.').then(() => setTake((n) => n + 1))
  const submit = () =>
    run(async () => {
      const answers = a.questions.map((q) => ({ question_id: q.id, choice: choice[q.id] }))
      if (answers.length) await api.answerReading(t.id, answers)
      return api.submitReading(t.id)
    }, 'Leitura enviada! O professor vai conferir e publicar o resultado.')
  const allRecorded = t.parts.every((p) => p.recorded)
  const reference = (part) => (part === 'palavras' ? a.words.join('   ') : part === 'pseudopalavras' ? a.pseudowords.join('   ') : a.text.content)

  return (
    <div className="module-page lit-young">
      <p className="lit-back">
        <Link to={href('/letramento/leitura')}>← Minhas leituras</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{a.text.title}</h1>
          <p className="page-head__subtitle">
            <Chip tone={t.status === 'published' ? 'teal' : t.status === 'failed' ? 'pink' : editing ? 'violet' : 'neutral'}>{STUDENT_STATUS[t.status]}</Chip>
          </p>
        </div>
      </header>
      {notice && (
        <Banner tone="info" onClose={() => setNotice('')}>
          {notice}
        </Banner>
      )}
      {(t.status === 'submitted' || t.status === 'completed') && !notice && (
        <Banner tone="info">Leitura enviada. O professor vai conferir e publicar o resultado. A gravação não pode mais ser trocada.</Banner>
      )}
      {t.rerecording && !notice && <Banner tone="info">Seu professor pediu outra gravação desta leitura. Grave de novo e envie.</Banner>}
      {t.status === 'rejected' && <Banner tone="info">O professor não aproveitou esta leitura. Fale com ele para saber o próximo passo.</Banner>}
      {t.status === 'failed' && <Banner tone="error">Não conseguimos medir a sua leitura. A gravação está guardada; avise o professor.</Banner>}
      {a.parts.map((part) => {
        const p = t.parts.find((x) => x.part === part)
        return (
          <section key={part} className="lit-prompt" aria-label={partLabel(part)}>
            <h2 className="lit-h3">{a.parts.length > 1 ? partLabel(part) : editing ? 'Leia em voz alta' : 'Texto lido'}</h2>
            {t.status === 'published' && p?.alignment ? <AlignedWords alignment={p.alignment} /> : <p className="lit-text">{reference(part)}</p>}
            {editing && (
              <>
                <p className="lit-muted">
                  Aperte para gravar e leia em voz alta, com calma. Você tem até {limit} segundos.{p?.recorded ? ' Já gravado: pode gravar de novo.' : ''}
                </p>
                <AudioRecorder limit={limit} onRecorded={upload(part)} disabled={busy} />
              </>
            )}
            {p?.recorded && (
              <div className="lit-own-audio">
                <span className="lit-muted">{editing ? 'Ouça antes de enviar:' : 'Sua gravação:'}</span>
                <PartAudio key={`${t.id}-${part}-${take}`} attemptId={t.id} part={part} />
              </div>
            )}
            {t.status === 'published' && p && <PartMetrics part={p} />}
          </section>
        )
      })}
      {a.questions.length > 0 && editing && (
        <section className="lit-prompt" aria-label="Compreensão">
          <h2 className="lit-h3">Responda</h2>
          {a.questions.map((q) => (
            <fieldset key={q.id} className="lit-fieldset">
              <legend className="field__label">{q.prompt}</legend>
              {q.choices.map((c, i) => (
                <label key={i} className="lit-check">
                  <input type="radio" name={q.id} checked={choice[q.id] === i} onChange={() => setChoice({ ...choice, [q.id]: i })} />
                  <span>{c}</span>
                </label>
              ))}
            </fieldset>
          ))}
        </section>
      )}
      {editing && (
        <div className="lit-actions">
          <button type="button" className="btn btn--primary" onClick={submit} disabled={busy || !allRecorded}>
            Enviar leitura
          </button>
          {!allRecorded && <span className="lit-muted">Grave todas as partes para enviar.</span>}
        </div>
      )}
      {t.status === 'published' && (
        <section className="lit-feedback">
          {t.student_message && <Banner tone="info">{t.student_message}</Banner>}
          {t.profile_label && (
            <p>
              Perfil de leitor: <span className="lit-mastery">{t.profile_label}</span>
            </p>
          )}
          {t.comprehension_score != null && <p>Compreensão: {percent(t.comprehension_score)} de acertos</p>}
          <p className="lit-ai-note">Leitura medida com apoio de reconhecimento de voz e conferida pelo professor.</p>
        </section>
      )}
    </div>
  )
}

function TeacherReading({ activityId }) {
  const { href, readOnly, isCoordinator } = useRole()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const wanted = params.get('leitura')
  const activity = useAsync((signal) => api.getReadingActivity(activityId, signal), { deps: [activityId] })
  const attempts = useAsync((signal) => api.listReadingAttempts(activityId, signal), { deps: [activityId] })
  const [open, setOpen] = useState(null)
  const [notice, setNotice] = useState('')
  const [done, setDone] = useState('') // a leitura do aviso, para não oferecer ela mesma
  const sample = useAsync((signal) => (isCoordinator ? api.readingSample(signal) : Promise.resolve(null)), { deps: [isCoordinator] })
  // A fila e o aviso abrem a leitura direto.
  const target = wanted && attempts.data?.items?.find((t) => t.id === wanted)
  useEffect(() => {
    if (!target) return
    setOpen(target)
    setParams({}, { replace: true })
  }, [target, setParams])
  const waiting = attempts.data?.items?.some((t) => t.status === 'submitted' || isPending(t)) ?? false
  const { reload, loading } = attempts
  // Quem revisa segue para a próxima da fila sem voltar à lista; a coordenação, para a próxima sorteada.
  const queue = useAsync((signal) => (readOnly ? Promise.resolve(null) : api.readingQueue(signal)), { deps: [readOnly] })
  const line = isCoordinator ? sample.data?.items.filter((it) => it.state === 'pendente') : queue.data?.items
  const goTo = (it) => {
    setOpen(null)
    setNotice('')
    if (it.activity_id === activityId) attempts.reload()
    navigate(href(`/letramento/leitura/${it.activity_id}?leitura=${it.attempt_id}`))
  }
  const refreshLine = () => (isCoordinator ? sample.reload() : queue.reload())
  useEffect(() => {
    if (!waiting || loading) return undefined
    const timer = setTimeout(reload, REFRESH_MS)
    return () => clearTimeout(timer)
  }, [waiting, loading, reload])
  useDocumentTitle(activity.data?.text?.title || 'Leitura')
  if (activity.error) return <PanelError error={activity.error} onRetry={activity.reload} />
  if (!activity.data) return <PanelLoading rows={4} />
  const a = activity.data
  const items = attempts.data?.items ?? []
  const textPart = (t) => t.parts.find((p) => p.part === 'texto')
  return (
    <div className="module-page">
      <p className="lit-back">
        <Link to={href('/letramento/leitura')}>← Fluência Leitora</Link>
      </p>
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{a.text.title}</h1>
          <p className="page-head__subtitle">{READING_KIND_LABEL[a.kind]}</p>
        </div>
      </header>
      {notice && (
        <Banner tone="info" onClose={() => setNotice('')}>
          {notice}
          {done && nextInQueue(line, done) && (
            <button type="button" className="btn btn--subtle" onClick={() => goTo(nextInQueue(line, done))}>
              Próxima leitura
            </button>
          )}
        </Banner>
      )}
      {!items.length ? (
        <PanelEmpty message="Nenhum aluno gravou ainda." />
      ) : (
        <div className="lit-table-wrap">
          <table className="lit-table lit-table--list">
            <thead>
              <tr>
                <th scope="col">Aluno</th>
                <th scope="col">Situação</th>
                <th scope="col">Diagnóstico</th>
                <th scope="col">Palavras/min</th>
                <th scope="col">Precisão</th>
                <th scope="col">Expressividade</th>
                <th scope="col">Confiança</th>
                {a.kind === 'teste_fluencia' && <th scope="col">Perfil</th>}
                <th scope="col">
                  <span className="sr-only">Ações</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {items.map((t) => (
                <tr key={t.id}>
                  <th scope="row">{t.student_name || 'Aluno'}</th>
                  <td>
                    {attemptStatus(t)}
                    {t.needs_review && t.status !== 'published' && ' · revisar'}
                  </td>
                  <td>{diagnosisCell(t)}</td>
                  <td>{textPart(t)?.words_per_minute ?? '—'}</td>
                  <td>{percent(textPart(t)?.accuracy)}</td>
                  <td>{PROSODY_LABEL[textPart(t)?.prosody_label] ?? '—'}</td>
                  <td>{lowestConfidence(t.parts) ?? '—'}</td>
                  {a.kind === 'teste_fluencia' && <td>{t.profile_label || '—'}</td>}
                  <td>
                    {(t.status === 'completed' || t.status === 'published' || t.status === 'rejected' || t.versions?.length > 0) && (
                      <button type="button" className="btn btn--subtle" onClick={() => setOpen(t)}>
                        {readOnly || t.status === 'in_progress' || t.status === 'submitted' ? 'Ver' : 'Revisar'}
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {open && (
        <ReadingReview
          key={open.id}
          attempt={open}
          line={line}
          onNext={goTo}
          activity={a}
          readOnly={readOnly}
          toCheck={sample.data?.items.some((it) => it.attempt_id === open.id && it.state === 'pendente') ?? false}
          onClose={() => setOpen(null)}
          onChanged={(t) => {
            setOpen(t)
            attempts.reload()
            refreshLine()
          }}
          onRestarted={(message) => {
            setDone(open.id)
            setOpen(null)
            setNotice(message)
            attempts.reload()
            refreshLine()
          }}
        />
      )}
    </div>
  )
}

function ReadingReview({ attempt, activity, readOnly, toCheck, line, onNext, onClose, onChanged, onRestarted }) {
  const [t, setT] = useState(attempt)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [edit, setEdit] = useState(null)
  const [ivOpen, setIvOpen] = useState(false)
  const [wordsOf, setWordsOf] = useState('')
  const [prosody, setProsody] = useState(null)
  const [rejecting, setRejecting] = useState(null)
  const [again, setAgain] = useState(null)
  const [returning, setReturning] = useState(null)
  const [level, setLevel] = useState(null)
  const pending = isPending(t)
  const attemptId = t.id
  useEffect(() => {
    if (!pending) return undefined
    const ctrl = new AbortController()
    let timer
    const check = async () => {
      try {
        const res = await api.getReadingAttempt(attemptId, ctrl.signal)
        if (ctrl.signal.aborted) return
        if (!isPending(res.attempt)) return setT(res.attempt)
      } catch {
        if (ctrl.signal.aborted) return // falha de rede: tenta de novo
      }
      timer = setTimeout(check, DIAGNOSIS_MS)
    }
    timer = setTimeout(check, DIAGNOSIS_MS)
    return () => {
      ctrl.abort()
      clearTimeout(timer)
    }
  }, [pending, attemptId])
  const measured = t.status !== 'in_progress' && t.status !== 'submitted'
  const editable = !readOnly && (t.status === 'completed' || t.status === 'published')
  // Aprovar com um formulário aberto perderia o que não foi salvo.
  const unsaved = !!(wordsOf || prosody || edit || level || again != null)
  const next = nextInQueue(line, t.id)
  const others = line?.filter((it) => it.attempt_id !== t.id).length ?? 0
  const writing = unsaved || rejecting != null || returning != null
  const decision = t.adjustments?.findLast((x) => x.field === 'decisao')
  const run = async (fn) => {
    setBusy(true)
    setError('')
    try {
      const res = await fn()
      setT(res.attempt)
      onChanged(res.attempt)
      setEdit(null)
      setWordsOf('')
      setProsody(null)
      setLevel(null)
      setRejecting(null)
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }
  // Nova análise e nova gravação tiram a leitura da revisão: a janela fecha.
  const restart = async (fn, message) => {
    setBusy(true)
    setError('')
    try {
      await fn()
      onRestarted(message)
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }
  // A intervenção troca a janela da leitura pelo cadastro (sem janela sobre janela).
  if (ivOpen) {
    return (
      <LiteracyInterventionDialog
        studentId={t.student_id}
        classId={t.class_id}
        initial={t.suggested_intervention ?? {}}
        origin={t.suggested_intervention ? 'recomendacao' : 'manual'}
        onClose={() => setIvOpen(false)}
        onSaved={onClose}
      />
    )
  }
  return (
    <Modal
      title={`Leitura de ${t.student_name || 'aluno'}`}
      onClose={onClose}
      wide
      footer={
        toCheck ? (
          returning == null && (
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setReturning('')} disabled={busy}>
                Devolver ao professor
              </button>
              <button type="button" className="btn btn--primary" onClick={() => restart(() => api.checkReadingSample(t.id, true), 'Leitura conferida.')} disabled={busy}>
                Confere
              </button>
            </>
          )
        ) : !readOnly && t.status === 'rejected' ? (
          <>
            <button type="button" className="btn btn--ghost" onClick={() => run(() => api.reopenReading(t.id))} disabled={busy}>
              Reabrir revisão
            </button>
            <button type="button" className="btn btn--primary" onClick={() => restart(() => api.rerecordReading(t.id), 'Nova gravação pedida. O aluno recebeu um aviso.')} disabled={busy}>
              Pedir nova gravação
            </button>
          </>
        ) : editable && (
          <>
            {again == null && rejecting == null && (
              <button type="button" className="btn btn--ghost" onClick={() => setAgain('')} disabled={busy || unsaved}>
                Analisar de novo
              </button>
            )}
            {rejecting == null && again == null && (
              <button type="button" className="btn btn--ghost" onClick={() => setRejecting('')} disabled={busy}>
                Rejeitar leitura
              </button>
            )}
            <button type="button" className="btn btn--ghost" onClick={() => setIvOpen(true)}>
              Criar intervenção
            </button>
            {t.status === 'completed' && (
              <button type="button" className="btn btn--primary" onClick={() => run(() => api.publishReading(t.id))} disabled={busy || unsaved || pending || t.profile_needs_confirm} title={unsaved ? 'Salve ou cancele a correção aberta' : pending ? 'Aguarde a análise da IA' : undefined}>
                Aprovar e publicar
              </button>
            )}
            {t.status === 'published' && next && (
              <button type="button" className="btn btn--primary" onClick={() => onNext(next)} disabled={busy || writing}>
                Próxima leitura
              </button>
            )}
          </>
        )
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      {t.status === 'published' && !toCheck && !readOnly && <Banner tone="info">Leitura publicada: o aluno já vê o resultado.</Banner>}
      {next && (t.status !== 'published' || toCheck) && (
        <div className="lit-next">
          <span className="lit-muted">
            {others === 1 ? 'Há mais 1 leitura' : `Há mais ${others} leituras`} {readOnly ? 'para conferir' : 'para revisar'}
          </span>
          <button type="button" className="btn btn--subtle" onClick={() => onNext(next)} disabled={busy || writing} title={writing ? 'Salve ou cancele o que está aberto' : undefined}>
            Próxima leitura
          </button>
        </div>
      )}
      {t.status === 'rejected' && (
        <Banner tone="info">Leitura rejeitada. Motivo: “{decision?.reason}”. O aluno não vê o resultado e ela não entra nos relatórios.</Banner>
      )}
      {editable && rejecting != null && (
        <section className="lit-crit" aria-label="Rejeitar leitura">
          <p className="lit-muted">O resultado sai do aluno e dos relatórios. A gravação fica guardada e você pode reabrir a revisão. O aluno não vê o motivo.</p>
          <label className="field">
            <span className="field__label">Motivo da rejeição</span>
            <input className="input" value={rejecting} onChange={(e) => setRejecting(e.target.value)} />
          </label>
          <div className="lit-actions">
            <button type="button" className="btn btn--primary" disabled={busy || !rejecting.trim()} onClick={() => run(() => api.rejectReading(t.id, rejecting))}>
              Confirmar rejeição
            </button>
            <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setRejecting(null)}>
              Cancelar
            </button>
          </div>
        </section>
      )}
      {editable && again != null && (
        <section className="lit-crit" aria-label="Analisar de novo">
          <p className="lit-muted">
            O sistema mede a mesma gravação outra vez. A versão atual, com as suas correções, fica guardada para consulta; a nova começa sem elas.
            {t.status === 'published' && ' O resultado sai do aluno até você aprovar de novo.'}
          </p>
          <label className="field">
            <span className="field__label">Motivo da nova análise</span>
            <input className="input" value={again} onChange={(e) => setAgain(e.target.value)} />
          </label>
          <div className="lit-actions">
            <button type="button" className="btn btn--primary" disabled={busy || !again.trim()} onClick={() => restart(() => api.reanalyzeReading(t.id, again), 'Nova análise pedida. A lista atualiza sozinha quando ela terminar.')}>
              Confirmar nova análise
            </button>
            <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setAgain(null)}>
              Cancelar
            </button>
          </div>
        </section>
      )}
      {toCheck && returning == null && <Banner tone="info">Leitura sorteada para conferência: ouça a gravação e compare com a marcação do professor.</Banner>}
      {toCheck && returning != null && (
        <section className="lit-crit" aria-label="Devolver ao professor">
          <p className="lit-muted">O resultado sai do aluno até o professor rever e aprovar de novo. Depois disso, a leitura volta para a sua conferência.</p>
          <label className="field">
            <span className="field__label">O que o professor precisa rever</span>
            <input className="input" value={returning} onChange={(e) => setReturning(e.target.value)} />
          </label>
          <div className="lit-actions">
            <button type="button" className="btn btn--primary" disabled={busy || !returning.trim()} onClick={() => restart(() => api.checkReadingSample(t.id, false, returning), 'Leitura devolvida. O professor recebeu um aviso.')}>
              Confirmar devolução
            </button>
            <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setReturning(null)}>
              Cancelar
            </button>
          </div>
        </section>
      )}
      {t.status === 'completed' && decision?.reason && <Banner tone="info">{decision.reason[0].toUpperCase() + decision.reason.slice(1)}</Banner>}
      {!measured && <Banner tone="info">{attemptStatus(t)}. Abaixo estão as versões anteriores.</Banner>}
      {measured && (
        <ReadingDiagnosis
          attempt={t}
          busy={busy}
          edit={level}
          onEdit={editable ? setLevel : undefined}
          onSave={(e) => run(() => api.setReadingLevel(t.id, e.level, e.reason))}
          onRetry={editable ? () => run(() => api.diagnoseReading(t.id)) : undefined}
        />
      )}
      {measured && t.parts.map((p) => (
        <section key={p.part} className="lit-crit">
          <h3 className="lit-h3">{partLabel(p.part)}</h3>
          <PartReading
            attemptId={t.id}
            part={p}
            review={
              editable && wordsOf === p.part
                ? { busy, onCancel: () => setWordsOf(''), onSave: (words, reason) => run(() => api.reviewReadingWords(t.id, { part: p.part, revision: t.revision, words, reason })) }
                : undefined
            }
          >
            {p.review_reasons?.length > 0 && <Banner tone="info">{p.review_reasons.join('; ')}</Banner>}
          </PartReading>
          <PartMetrics part={p} />
          <PartReliability part={p} />
          <PartAnalysis analysis={p.analysis} />
          {p.adjusted && <Chip tone="amber">Contagem ajustada pelo professor</Chip>}
          {p.words_reviewed && <Chip tone="amber">Palavras corrigidas pelo professor</Chip>}
          {editable &&
            wordsOf !== p.part &&
            (edit?.part === p.part ? (
              <div className="lit-crit__row">
                {['correct_words', 'omissions', 'substitutions', 'insertions'].map((k) => (
                  <label key={k} className="field lit-crit__weight">
                    <span className="field__label">{{ correct_words: 'Corretas', omissions: 'Omissões', substitutions: 'Trocas', insertions: 'Adições' }[k]}</span>
                    <input className="input" inputMode="numeric" value={edit[k]} onChange={(e) => setEdit({ ...edit, [k]: e.target.value.replace(/\D/g, '') })} />
                  </label>
                ))}
                <label className="field lit-crit__name">
                  <span className="field__label">Motivo</span>
                  <input className="input" value={edit.reason} onChange={(e) => setEdit({ ...edit, reason: e.target.value })} />
                </label>
                <button
                  type="button"
                  className="btn btn--ghost"
                  disabled={busy || !edit.reason.trim()}
                  onClick={() =>
                    run(() =>
                      api.adjustReading(t.id, {
                        part: p.part,
                        correct_words: Number(edit.correct_words) || 0,
                        omissions: Number(edit.omissions) || 0,
                        substitutions: Number(edit.substitutions) || 0,
                        insertions: Number(edit.insertions) || 0,
                        reason: edit.reason,
                      }),
                    )
                  }
                >
                  Salvar ajuste
                </button>
              </div>
            ) : (
              <div className="lit-actions">
                {p.alignment?.length > 0 && (
                  <button type="button" className="btn btn--ghost" onClick={() => setWordsOf(p.part)}>
                    Corrigir palavras
                  </button>
                )}
                {p.part === 'texto' && !prosody && (
                  <button type="button" className="btn btn--subtle" onClick={() => setProsody({ label: PROSODY_OPTIONS.includes(p.prosody_label) ? p.prosody_label : 'media', reason: '' })}>
                    Avaliar expressividade
                  </button>
                )}
                <button
                  type="button"
                  className="btn btn--subtle"
                  onClick={() =>
                    setEdit({
                      part: p.part,
                      correct_words: String(p.correct_words ?? 0),
                      omissions: String(p.omissions ?? 0),
                      substitutions: String(p.substitutions ?? 0),
                      insertions: String(p.insertions ?? 0),
                      reason: '',
                    })
                  }
                >
                  Ajustar contagem
                </button>
              </div>
            ))}
          {editable && p.part === 'texto' && prosody && (
            <div className="lit-crit__row">
              <label className="field lit-crit__weight">
                <span className="field__label">Expressividade</span>
                <select className="select" value={prosody.label} onChange={(e) => setProsody({ ...prosody, label: e.target.value })}>
                  {PROSODY_OPTIONS.map((v) => (
                    <option key={v} value={v}>
                      {PROSODY_LABEL[v]}
                    </option>
                  ))}
                </select>
              </label>
              <label className="field lit-crit__name">
                <span className="field__label">Motivo</span>
                <input className="input" value={prosody.reason} onChange={(e) => setProsody({ ...prosody, reason: e.target.value })} />
              </label>
              <button type="button" className="btn btn--ghost" disabled={busy || !prosody.reason.trim()} onClick={() => run(() => api.adjustReadingProsody(t.id, prosody.label, prosody.reason))}>
                Salvar expressividade
              </button>
            </div>
          )}
        </section>
      ))}
      {measured && t.profile_scale && (
        <section className="lit-crit">
          <h3 className="lit-h3">Perfil de leitor</h3>
          <p className="lit-muted">
            Sugestão do sistema: {PROFILE_OPTIONS.find(([v]) => v === t.profile_suggested)?.[1] ?? '—'}. Pré-leitor 1 a 3 dependem da sua observação. Cortes provisórios (CAEd, a confirmar).
          </p>
          <select className="select" value={t.profile} disabled={!editable || busy} onChange={(e) => run(() => api.confirmReadingProfile(t.id, e.target.value))}>
            {PROFILE_OPTIONS.map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
          {t.profile_needs_confirm && editable && (
            <button type="button" className="btn btn--ghost" onClick={() => run(() => api.confirmReadingProfile(t.id, t.profile))} disabled={busy}>
              Confirmar perfil
            </button>
          )}
        </section>
      )}
      {measured && activity.questions.length > 0 && <p>Compreensão: {percent(t.comprehension_score)} de acertos</p>}
      <ReadingVersions attempt={t} />
    </Modal>
  )
}
