import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as quizzes from '../api/quizzes.js'
import { ErrorCode } from '../api/client.js'
import AICost from '../components/AICost.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { IconChevronLeft, IconClose, IconDownload, IconEye, IconHistory, IconPlus, IconPresent, IconQuestionBank, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import QuestionBankPicker from '../components/QuestionBankPicker.jsx'
import { ChoiceMark, choiceLabel } from '../components/quiz/ChoiceMark.jsx'
import { PlayerQuestion } from '../components/quiz/PlayerScreens.jsx'
import { Banner, Modal } from '../components/ui.jsx'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { useRole } from '../hooks/useRole.jsx'
import { shortDate } from '../lib/format.js'
import {
  CHOICE_STYLES, MAX_CHOICE, MAX_CHOICES, MAX_PROMPT, MAX_QUESTIONS, MIN_CHOICES, QUESTION_TYPES, TIME_LIMITS,
  addChoice, applyTimeToAll, blankQuestion, changeType, duplicateQuestion, markCorrect, modeLabel, moveQuestion,
  problemText, problemsByQuestion, removeChoice, removeQuestion, setChoice, toPayload, typeChangeLosesText, typeLabel,
} from '../lib/quiz.js'
import '../components/quiz/Quiz.css'

const SAVE_DELAY = 800
const MAX_IMAGE = 1024 * 1024
const AI_SUGGESTIONS = [
  'Adicione mais 3 perguntas sobre o tema',
  'Deixe as perguntas mais difíceis',
  'Transforme a última em verdadeiro ou falso',
  'Revise o português e deixe os enunciados mais curtos',
]
const SKIP_REASON = {
  open_question: 'é aberta',
  too_many_choices: 'tem mais de 4 alternativas',
  answer_not_in_choices: 'está sem resposta certa',
}

/** Editor do quiz (SPEC-020 QZ-03 a QZ-08). Salva sozinho. */
export default function QuizEditorPage() {
  const { id } = useParams()
  const [quiz, setQuiz] = useState(null)
  const [error, setError] = useState(null)
  const load = useCallback(async (signal) => {
    setError(null)
    try {
      setQuiz(await quizzes.get(id, signal))
    } catch (err) {
      if (err?.name !== 'AbortError') setError(err)
    }
  }, [id])
  useEffect(() => {
    const c = new AbortController()
    load(c.signal)
    return () => c.abort()
  }, [load])
  useDocumentTitle(quiz ? `${quiz.title} · Quiz` : 'Quiz')
  if (error) return <section className="card module-card"><PanelError error={error} onRetry={() => load()} /></section>
  if (!quiz) return <section className="card module-card"><PanelLoading rows={6} /></section>
  return <Editor key={quiz.id} initial={quiz} onReload={() => load()} />
}

function Editor({ initial, onReload }) {
  const confirm = useConfirm()
  const { readOnly, href } = useRole()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const [title, setTitle] = useState(initial.title)
  const [questions, setQuestions] = useState(initial.questions)
  const [selected, setSelected] = useState(0)
  const [server, setServer] = useState(initial) // último estado gravado
  const [save, setSave] = useState({ status: 'saved' }) // saved | dirty | saving | error | conflict
  const [feedback, setFeedback] = useState(null)
  const [dialog, setDialog] = useState(null) // bank | preview | history | proposal
  const [aiOpen, setAiOpen] = useState(false)
  const timer = useRef(null)
  const inFlight = useRef(null)
  const latest = useRef({ title, questions })
  latest.current = { title, questions }
  const version = useRef(initial.version)

  const q = questions[Math.min(selected, questions.length - 1)]
  const problems = useMemo(() => problemsByQuestion(server.problems), [server.problems])

  // ---- salvamento automático (QZ-03) -----------------------------------
  const flush = useCallback(async () => {
    clearTimeout(timer.current)
    if (inFlight.current) await inFlight.current
    const body = {
      expected_version: version.current,
      title: latest.current.title,
      questions: latest.current.questions.map(toPayload),
    }
    setSave({ status: 'saving' })
    const run = quizzes.update(initial.id, body).then(
      (saved) => {
        version.current = saved.version
        setServer(saved)
        const unchanged = latest.current.title === body.title &&
          JSON.stringify(latest.current.questions.map(toPayload)) === JSON.stringify(body.questions)
        setSave({ status: unchanged ? 'saved' : 'dirty' })
        if (!unchanged) timer.current = setTimeout(flush, SAVE_DELAY)
        return saved
      },
      (err) => {
        setSave({ status: err.code === ErrorCode.versionConflict ? 'conflict' : 'error', message: err.userMessage || err.message })
        return null
      },
    )
    inFlight.current = run
    const out = await run
    inFlight.current = null
    return out
  }, [initial.id])

  const touch = useCallback(() => {
    if (readOnly) return
    setSave((s) => (s.status === 'conflict' ? s : { status: 'dirty' }))
    clearTimeout(timer.current)
    timer.current = setTimeout(flush, SAVE_DELAY)
  }, [flush, readOnly])

  useEffect(() => () => clearTimeout(timer.current), [])
  // Saída com alteração pendente: o navegador avisa.
  useEffect(() => {
    const warn = (e) => {
      if (save.status === 'dirty' || save.status === 'saving') {
        e.preventDefault()
        e.returnValue = ''
      }
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [save.status])

  const editQuestions = (fn) => {
    setQuestions((qs) => fn(qs))
    touch()
  }
  const editCurrent = (fn) => editQuestions((qs) => qs.map((item, i) => (i === selected ? fn(item) : item)))

  // ---- ações ---------------------------------------------------------------
  const addQuestion = () => {
    if (questions.length >= MAX_QUESTIONS) return
    editQuestions((qs) => [...qs, blankQuestion('quiz', q?.time_limit)])
    setSelected(questions.length)
  }

  const switchType = async (type) => {
    if (typeChangeLosesText(q, type)) {
      const ok = await confirm({
        title: 'Trocar o tipo da pergunta?',
        message: 'As alternativas que você escreveu serão apagadas.',
        confirmLabel: 'Trocar o tipo',
      })
      if (!ok) return
    }
    editCurrent((item) => changeType(item, type))
  }

  const deleteQuestion = async () => {
    if (questions.length <= 1) return
    const ok = await confirm({ title: 'Remover a pergunta?', message: q.prompt ? `“${q.prompt}”` : 'A pergunta será removida.', confirmLabel: 'Remover', tone: 'danger' })
    if (!ok) return
    editQuestions((qs) => removeQuestion(qs, selected))
    setSelected((s) => Math.max(0, s - 1))
  }

  const uploadImage = async (file) => {
    if (!file) return
    if (file.size > MAX_IMAGE) {
      setFeedback({ tone: 'error', text: 'A imagem passa de 1 MB. Reduza e tente de novo.' })
      return
    }
    try {
      const img = await quizzes.uploadImage(file)
      editCurrent((item) => ({ ...item, image_id: img.id }))
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const importFromBank = async (picked) => {
    setDialog(null)
    const saved = await flush()
    if (!saved) return
    try {
      const res = await quizzes.importQuestions(initial.id, saved.version, picked.map((p) => p.id))
      version.current = res.quiz.version
      setServer(res.quiz)
      setQuestions(res.quiz.questions)
      setSave({ status: 'saved' })
      const added = picked.length - res.skipped.length
      const skipped = res.skipped.map((s) => SKIP_REASON[s.reason] ?? s.reason)
      setFeedback({
        tone: res.skipped.length ? 'info' : 'success',
        text: `${added} ${added === 1 ? 'pergunta importada' : 'perguntas importadas'}.` +
          (skipped.length ? ` ${skipped.length} ${skipped.length === 1 ? 'ficou' : 'ficaram'} de fora (${[...new Set(skipped)].join(', ')}).` : ''),
      })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const askAI = async (instruction) => {
    const short = await checkCredits([{ feature: 'quiz_editar' }])
    if (short) return { error: short }
    const saved = await flush()
    if (!saved) return { error: 'Não foi possível salvar antes de pedir à IA.' }
    try {
      const res = await quizzes.aiEdit(initial.id, instruction)
      setDialog({ kind: 'proposal', proposal: res.proposal, base: res.base_version, instruction })
      return {}
    } catch (err) {
      return { error: err.userMessage || err.message }
    }
  }

  const applyProposal = async () => {
    const { proposal, base } = dialog
    setDialog(null)
    try {
      const saved = await quizzes.update(initial.id, { expected_version: base, title: proposal.title, questions: proposal.questions.map(toPayload) })
      version.current = saved.version
      setServer(saved)
      setTitle(saved.title)
      setQuestions(saved.questions)
      setSelected(0)
      setSave({ status: 'saved' })
      setFeedback({ tone: 'success', text: 'Mudança da IA aplicada.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.code === ErrorCode.versionConflict ? 'O quiz mudou enquanto a IA trabalhava. Peça de novo.' : err.userMessage || err.message })
    }
  }

  const [pdfBusy, setPdfBusy] = useState(false)
  // PDF baixa direto, no padrão do Didax (QZ-09); salva antes para o PDF sair
  // com o que está na tela.
  const downloadPDF = async () => {
    setPdfBusy(true)
    try {
      if (!readOnly) await flush()
      await quizzes.downloadPDF(initial.id)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setPdfBusy(false)
    }
  }

  const [opening, setOpening] = useState(false)
  // Um clique: salva o que está na tela e abre a sala direto no telão.
  const play = async () => {
    setOpening(true)
    const saved = await flush()
    if (!saved?.ready) {
      setOpening(false)
      return
    }
    try {
      await quizzes.playQuiz(initial.id)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
      setOpening(false)
    }
  }

  const ready = server.ready && save.status === 'saved'
  const playHint = !server.ready ? 'Complete as perguntas marcadas em vermelho para jogar.' : ''

  return (
    <div className="quiz-editor">
      <header className="quiz-editor__bar">
        <Link className="btn btn--ghost btn--icon" to={href('/materiais?aba=quiz')} aria-label="Voltar para os quizzes"><IconChevronLeft /></Link>
        <input
          className="quiz-editor__title"
          aria-label="Título do quiz"
          maxLength={120}
          value={title}
          readOnly={readOnly}
          onChange={(e) => { setTitle(e.target.value); touch() }}
        />
        <SaveStatus save={save} onRetry={flush} onReload={onReload} />
        <div className="quiz-editor__actions">
          {!readOnly && <button type="button" className="btn btn--ghost" onClick={() => setDialog({ kind: 'bank' })}><IconQuestionBank /> Banco de questões</button>}
          <button type="button" className="btn btn--ghost" onClick={() => setDialog({ kind: 'preview' })}><IconEye /> Visão do aluno</button>
          <button type="button" className="btn btn--ghost" onClick={() => setDialog({ kind: 'history' })}><IconHistory /> Partidas</button>
          <button type="button" className="btn btn--ghost" onClick={downloadPDF} disabled={pdfBusy}><IconDownload /> {pdfBusy ? 'Gerando PDF…' : 'Baixar PDF'}</button>
          {!readOnly && (
            <button type="button" className="btn btn--ghost" aria-pressed={aiOpen} onClick={() => setAiOpen((v) => !v)}><IconSparkles /> Pedir à IA</button>
          )}
          {!readOnly && (
            <button type="button" className="btn btn--primary" onClick={play} disabled={!server.ready || opening} title={playHint}>
              <IconPresent /> {opening ? 'Abrindo a sala…' : 'Jogar'}
            </button>
          )}
        </div>
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {!ready && !server.ready && problems.quiz && <Banner tone="info">{problemText(problems.quiz)}</Banner>}

      <div className={`quiz-editor__body${aiOpen ? ' with-ai' : ''}`}>
        <nav className="quiz-editor__list" aria-label="Perguntas do quiz">
          <ol>
            {questions.map((item, i) => (
              <li key={item.id || i}>
                <button
                  type="button"
                  className={`quiz-thumb${i === selected ? ' is-on' : ''}${problems[i] ? ' has-problem' : ''}`}
                  onClick={() => setSelected(i)}
                  aria-current={i === selected ? 'true' : undefined}
                >
                  <span className="quiz-thumb__head">{i + 1} · {typeLabel(item.type)} · {item.time_limit}s</span>
                  <span className="quiz-thumb__prompt">{item.prompt || <em>Sem enunciado</em>}</span>
                  {problems[i] && <span className="quiz-thumb__problem">{problemText(problems[i])}</span>}
                </button>
                {!readOnly && i === selected && (
                  <span className="quiz-thumb__move">
                    <button type="button" aria-label="Mover para cima" disabled={i === 0} onClick={() => { editQuestions((qs) => moveQuestion(qs, i, i - 1)); setSelected(i - 1) }}>↑</button>
                    <button type="button" aria-label="Mover para baixo" disabled={i === questions.length - 1} onClick={() => { editQuestions((qs) => moveQuestion(qs, i, i + 1)); setSelected(i + 1) }}>↓</button>
                  </span>
                )}
              </li>
            ))}
          </ol>
          {!readOnly && (
            <button type="button" className="quiz-editor__add" onClick={addQuestion} disabled={questions.length >= MAX_QUESTIONS}>
              <IconPlus /> Adicionar pergunta
            </button>
          )}
        </nav>

        {q && (
          <section className="quiz-editor__canvas" aria-label={`Pergunta ${selected + 1}`}>
            <textarea
              className="quiz-editor__prompt"
              aria-label="Enunciado"
              placeholder="Escreva a pergunta"
              maxLength={MAX_PROMPT}
              rows={3}
              value={q.prompt}
              readOnly={readOnly}
              onChange={(e) => editCurrent((item) => ({ ...item, prompt: e.target.value }))}
            />
            <QuestionImage imageId={q.image_id} readOnly={readOnly} onPick={uploadImage} onRemove={() => editCurrent((item) => ({ ...item, image_id: '' }))} />
            <div className="quiz-answers" role="group" aria-label="Alternativas">
              {q.choices.map((choice, i) => (
                <div key={i} className={`quiz-answer${q.correct === i ? ' is-correct' : ''}`} style={{ '--choice': CHOICE_STYLES[i].color }}>
                  <ChoiceMark index={i} />
                  <input
                    className="quiz-answer__input"
                    aria-label={choiceLabel(i)}
                    placeholder={`Alternativa ${CHOICE_STYLES[i].letter}`}
                    maxLength={MAX_CHOICE}
                    value={choice}
                    readOnly={readOnly || q.type === 'true_false'}
                    onChange={(e) => editCurrent((item) => setChoice(item, i, e.target.value))}
                  />
                  {q.type !== 'poll' && (
                    <label className="quiz-answer__correct">
                      <input type="radio" name={`correct-${q.id}`} checked={q.correct === i} disabled={readOnly} onChange={() => editCurrent((item) => markCorrect(item, i))} />
                      <span>{q.correct === i ? 'Correta' : 'Marcar como correta'}</span>
                    </label>
                  )}
                  {!readOnly && q.type !== 'true_false' && q.choices.length > MIN_CHOICES && (
                    <button type="button" className="quiz-answer__remove" aria-label={`Remover ${choiceLabel(i)}`} onClick={() => editCurrent((item) => removeChoice(item, i))}><IconClose /></button>
                  )}
                </div>
              ))}
            </div>
            {!readOnly && q.type !== 'true_false' && q.choices.length < MAX_CHOICES && (
              <button type="button" className="btn btn--subtle" onClick={() => editCurrent(addChoice)}><IconPlus /> Adicionar alternativa</button>
            )}
          </section>
        )}

        {q && (
          <aside className="quiz-editor__props" aria-label="Propriedades da pergunta">
            <fieldset disabled={readOnly}>
              <legend>Tipo de pergunta</legend>
              <div className="quiz-chips quiz-chips--column">
                {QUESTION_TYPES.map((t) => (
                  <button key={t.value} type="button" className={`quiz-chip${q.type === t.value ? ' is-on' : ''}`} aria-pressed={q.type === t.value} onClick={() => switchType(t.value)}>{t.label}</button>
                ))}
              </div>
            </fieldset>
            <fieldset disabled={readOnly}>
              <legend>Tempo para responder</legend>
              <div className="quiz-chips">
                {TIME_LIMITS.map((s) => (
                  <button key={s} type="button" className={`quiz-chip${q.time_limit === s ? ' is-on' : ''}`} aria-pressed={q.time_limit === s} onClick={() => editCurrent((item) => ({ ...item, time_limit: s }))}>{s}s</button>
                ))}
              </div>
              <button type="button" className="btn btn--subtle btn--sm" onClick={() => editQuestions((qs) => applyTimeToAll(qs, q.time_limit))}>Aplicar {q.time_limit}s a todas</button>
            </fieldset>
            {q.skill_codes?.length > 0 && (
              <div className="quiz-editor__skills">
                <span className="quiz-editor__label">Habilidades BNCC</span>
                <p>{q.skill_codes.join(', ')}</p>
              </div>
            )}
            {!readOnly && (
              <div className="quiz-editor__question-actions">
                <button type="button" className="btn btn--ghost btn--sm" disabled={questions.length >= MAX_QUESTIONS} onClick={() => { editQuestions((qs) => duplicateQuestion(qs, selected)); setSelected(selected + 1) }}>Duplicar</button>
                <button type="button" className="btn btn--danger btn--sm" disabled={questions.length <= 1} onClick={deleteQuestion}><IconTrash /> Remover</button>
              </div>
            )}
          </aside>
        )}

        {aiOpen && !readOnly && <AIPanel blocked={aiBlocked} onAsk={askAI} onClose={() => setAiOpen(false)} />}
      </div>

      {dialog?.kind === 'bank' && <QuestionBankPicker subject={server.subject} grade={server.grade} usedIds={[]} onAdd={importFromBank} onClose={() => setDialog(null)} />}
      {dialog?.kind === 'preview' && q && (
        <Modal title={`Como o aluno vê a pergunta ${selected + 1}`} onClose={() => setDialog(null)}>
          <div className="quiz-phone"><PlayerQuestion question={{ ...q, index: selected, total: questions.length }} preview /></div>
        </Modal>
      )}
      {dialog?.kind === 'history' && <HistoryDialog quizId={initial.id} onClose={() => setDialog(null)} />}
      {dialog?.kind === 'proposal' && (
        <ProposalDialog before={{ title, questions }} proposal={dialog.proposal} instruction={dialog.instruction} onApply={applyProposal} onClose={() => setDialog(null)} />
      )}
    </div>
  )
}

function SaveStatus({ save, onRetry, onReload }) {
  if (save.status === 'conflict') {
    return (
      <span className="quiz-save quiz-save--error" role="alert">
        Alterado em outra aba. <button type="button" className="link-button" onClick={onReload}>Recarregar</button>
      </span>
    )
  }
  if (save.status === 'error') {
    return <span className="quiz-save quiz-save--error" role="alert">Não salvou. <button type="button" className="link-button" onClick={onRetry}>Tentar de novo</button></span>
  }
  const text = { saved: 'Salvo', dirty: 'Alterações não salvas', saving: 'Salvando…' }[save.status]
  return <span className="quiz-save" aria-live="polite">{text}</span>
}

function QuestionImage({ imageId, readOnly, onPick, onRemove }) {
  const [src, setSrc] = useState('')
  const input = useRef(null)
  useEffect(() => {
    if (!imageId) {
      setSrc('')
      return undefined
    }
    const c = new AbortController()
    quizzes.imageDataURL(imageId, c.signal).then(setSrc).catch(() => setSrc(''))
    return () => c.abort()
  }, [imageId])
  if (imageId) {
    return (
      <figure className="quiz-editor__image">
        {src ? <img src={src} alt="Imagem da pergunta" /> : <span className="quiz-editor__image-loading">Carregando imagem…</span>}
        {!readOnly && <button type="button" className="btn btn--ghost btn--sm" onClick={onRemove}><IconTrash /> Tirar imagem</button>}
      </figure>
    )
  }
  if (readOnly) return null
  return (
    <>
      <button type="button" className="quiz-editor__add-image" onClick={() => input.current?.click()}>
        <IconPlus /> Adicionar imagem <small>(JPEG, PNG ou WebP até 1 MB)</small>
      </button>
      <input ref={input} type="file" accept="image/png,image/jpeg,image/webp" hidden onChange={(e) => { onPick(e.target.files?.[0]); e.target.value = '' }} />
    </>
  )
}

function AIPanel({ blocked, onAsk, onClose }) {
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const ask = async (instruction) => {
    if (!instruction.trim()) return
    setBusy(true)
    setError('')
    const res = await onAsk(instruction.trim())
    setBusy(false)
    if (res.error) setError(res.error)
    else setText('')
  }
  return (
    <aside className="quiz-ai" aria-label="Pedir uma mudança à IA">
      <header className="quiz-ai__head">
        <strong><IconSparkles /> Pedir à IA</strong>
        <button type="button" className="modal__close" aria-label="Fechar" onClick={onClose}><IconClose /></button>
      </header>
      <p className="quiz-ai__hint">A IA reescreve o quiz e você vê o antes e o depois antes de aplicar.</p>
      <div className="quiz-ai__chips">
        {AI_SUGGESTIONS.map((s) => (
          <button key={s} type="button" className="quiz-chip" disabled={busy || blocked} onClick={() => ask(s)}>{s}</button>
        ))}
      </div>
      <form onSubmit={(e) => { e.preventDefault(); ask(text) }}>
        <textarea className="textarea" rows={3} maxLength={500} placeholder="Peça uma mudança no quiz…" value={text} onChange={(e) => setText(e.target.value)} disabled={busy || blocked} aria-label="Pedido para a IA" />
        {error && <p className="quiz-ai__error" role="alert">{error}</p>}
        <div className="quiz-ai__foot">
          <AICost feature="quiz_editar" />
          <button type="submit" className="btn btn--ai btn--sm" disabled={busy || blocked || !text.trim()}>{busy ? 'A IA está escrevendo…' : 'Enviar'}</button>
        </div>
      </form>
    </aside>
  )
}

function ProposalDialog({ before, proposal, instruction, onApply, onClose }) {
  const rows = Math.max(before.questions.length, proposal.questions.length)
  const describe = (item) => (item ? `${typeLabel(item.type)} · ${item.prompt || '(sem enunciado)'}` : '—')
  const footer = (
    <>
      <button type="button" className="btn btn--ghost" onClick={onClose}>Descartar</button>
      <button type="button" className="btn btn--primary" onClick={onApply}>Aplicar a mudança</button>
    </>
  )
  return (
    <Modal title="Mudança proposta pela IA" onClose={onClose} footer={footer} wide>
      <p className="quiz-proposal__ask">Pedido: “{instruction}”</p>
      {proposal.title !== before.title && <p className="quiz-proposal__title">Título: <s>{before.title}</s> → <strong>{proposal.title}</strong></p>}
      <table className="quiz-proposal">
        <thead><tr><th scope="col">#</th><th scope="col">Antes</th><th scope="col">Depois</th></tr></thead>
        <tbody>
          {Array.from({ length: rows }, (_, i) => {
            const a = before.questions[i]
            const b = proposal.questions[i]
            const same = a && b && JSON.stringify(toPayload(a)) === JSON.stringify(toPayload(b))
            return (
              <tr key={i} className={same ? 'is-same' : 'is-changed'}>
                <td>{i + 1}</td>
                <td>{describe(a)}</td>
                <td>{same ? <span className="quiz-proposal__same">igual</span> : describe(b)}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
      <p className="quiz-new__note">Revise as respostas marcadas como certas depois de aplicar: a IA pode errar.</p>
    </Modal>
  )
}

function HistoryDialog({ quizId, onClose }) {
  const { href } = useRole()
  const [state, setState] = useState({ loading: true })
  useEffect(() => {
    const c = new AbortController()
    quizzes.sessions(quizId, c.signal).then((d) => setState({ items: d.items }), (error) => error?.name !== 'AbortError' && setState({ error }))
    return () => c.abort()
  }, [quizId])
  return (
    <Modal title="Partidas deste quiz" onClose={onClose}>
      {state.loading && <PanelLoading rows={3} />}
      {state.error && <PanelError error={state.error} />}
      {state.items?.length === 0 && <p>Este quiz ainda não foi jogado.</p>}
      {state.items?.length > 0 && (
        <ul className="quiz-history">
          {state.items.map((s) => (
            <li key={s.id}>
              <span>{shortDate(s.created_at)} · {modeLabel(s.mode)}</span>
              {s.finished_at
                ? <Link to={href(`/quizzes/${quizId}/partidas/${s.id}`)} onClick={onClose}>Ver relatório</Link>
                : <a href={`/telao/${s.id}`}>Voltar ao telão</a>}
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}

