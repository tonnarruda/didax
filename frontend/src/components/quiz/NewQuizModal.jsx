import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { listClasses } from '../../api/classes.js'
import * as quizzes from '../../api/quizzes.js'
import { useAsync } from '../../hooks/useAsync.js'
import { bySubject } from '../../lib/classSubjects.js'
import { examScope } from '../../lib/teacherOptions.js'
import { GRADES, SUBJECTS } from '../GenerateExamForm.jsx'
import { useAIBlocked, useCreditCheck } from '../../hooks/useAICredits.jsx'
import { useRole } from '../../hooks/useRole.jsx'
import AICost from '../AICost.jsx'
import { IconPencil, IconSparkles } from '../icons/Icons.jsx'
import { Banner, Field, Modal } from '../ui.jsx'

const COUNTS = [5, 8, 10, 15, 20]
const DIFFICULTIES = [
  { value: 'easy', label: 'Fácil', hint: 'memória e reconhecimento' },
  { value: 'medium', label: 'Médio', hint: 'memória e aplicação' },
  { value: 'hard', label: 'Difícil', hint: 'aplicação e análise' },
]
const LANGUAGES = [
  { value: 'pt-BR', label: 'Português' },
  { value: 'en', label: 'Inglês' },
  { value: 'es', label: 'Espanhol' },
]
const ACCEPT = 'application/pdf,image/png,image/jpeg,image/webp'
const MAX_FILE = 12 * 1024 * 1024

/**
 * "Novo quiz" (QZ-03, QZ-06): começar do zero abre o editor sem gastar
 * crédito; gerar com IA pede o briefing e mostra o progresso por pergunta.
 */
export default function NewQuizModal({ onClose }) {
  const navigate = useNavigate()
  const { href } = useRole()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const [mode, setMode] = useState('ai')
  const [form, setForm] = useState({ theme: '', grade: '', subject: '', difficulty: 'medium', count: 10, context: '', language: 'pt-BR' })
  const [file, setFile] = useState(null)
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState(null)
  const [error, setError] = useState('')
  const set = (key) => (value) => setForm((f) => ({ ...f, [key]: value }))

  // Disciplina e ano/série vêm das turmas da professora, com a mesma regra da
  // geração de avaliação (examScope). Sem turma, as listas completas.
  const { data: classesData, loading: classesLoading } = useAsync((signal) => listClasses(signal))
  const classes = useMemo(() => bySubject(classesData?.items ?? []), [classesData])
  const scope = useMemo(
    () => examScope(classes, form, { subjects: SUBJECTS, grades: GRADES }),
    [classes, form.subject, form.grade], // eslint-disable-line react-hooks/exhaustive-deps
  )
  useEffect(() => {
    if (classesLoading || !scope.restricted) return
    setForm((cur) => {
      const next = { ...cur }
      if (!scope.subjects.includes(next.subject)) next.subject = scope.subjects[0] ?? ''
      const again = examScope(classes, next, { subjects: SUBJECTS, grades: GRADES })
      if (!again.grades.includes(next.grade)) next.grade = again.grades[0] ?? ''
      return next.subject === cur.subject && next.grade === cur.grade ? cur : next
    })
  }, [scope, classesLoading, classes])

  const fromScratch = async () => {
    setBusy(true)
    setError('')
    try {
      const q = await quizzes.create({})
      navigate(href(`/quizzes/${q.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
    }
  }

  const pickFile = (e) => {
    const f = e.target.files?.[0] ?? null
    if (f && f.size > MAX_FILE) {
      setError('O arquivo passa de 12 MB.')
      e.target.value = ''
      return
    }
    setError('')
    setFile(f)
  }

  const generate = async (e) => {
    e.preventDefault()
    if (!form.theme.trim() || !form.grade) {
      setError('Informe o tema e o ano/série.')
      return
    }
    setBusy(true)
    setError('')
    const short = await checkCredits([{ feature: 'quiz' }])
    if (short) {
      setError(short)
      setBusy(false)
      return
    }
    setProgress({ done: 0, total: form.count })
    try {
      const q = await quizzes.generate(form, {
        file,
        onProgress: (p) => setProgress({ done: p.retry ? 0 : p.done, total: p.total, retry: p.retry }),
      })
      navigate(href(`/quizzes/${q.id}`))
    } catch (err) {
      setError(err.userMessage || err.message)
      setBusy(false)
      setProgress(null)
    }
  }

  const footer = mode === 'ai' ? (
    <>
      <AICost feature="quiz" />
      <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>Cancelar</button>
      <button type="submit" form="new-quiz-ai" className="btn btn--ai" disabled={busy || aiBlocked}>
        <IconSparkles /> {busy ? 'Gerando…' : 'Gerar quiz'}
      </button>
    </>
  ) : (
    <>
      <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>Cancelar</button>
      <button type="button" className="btn btn--primary" onClick={fromScratch} disabled={busy}>
        <IconPencil /> {busy ? 'Abrindo…' : 'Abrir o editor'}
      </button>
    </>
  )

  return (
    <Modal title="Novo quiz ao vivo" onClose={busy ? () => {} : onClose} footer={footer} wide>
      <div className="quiz-new__modes" role="radiogroup" aria-label="Como criar o quiz">
        <button type="button" role="radio" aria-checked={mode === 'ai'} className={`quiz-new__mode${mode === 'ai' ? ' is-on' : ''}`} onClick={() => setMode('ai')} disabled={busy}>
          <IconSparkles />
          <span><strong>Gerar com IA</strong><small>Você dá o tema; a IA escreve as perguntas e você revisa.</small></span>
        </button>
        <button type="button" role="radio" aria-checked={mode === 'blank'} className={`quiz-new__mode${mode === 'blank' ? ' is-on' : ''}`} onClick={() => setMode('blank')} disabled={busy}>
          <IconPencil />
          <span><strong>Começar do zero</strong><small>Abre o editor em branco. Não usa créditos.</small></span>
        </button>
      </div>

      {error && <Banner tone="error" onClose={() => setError('')}>{error}</Banner>}
      {aiBlocked && mode === 'ai' && <Banner tone="info">A IA está bloqueada para a escola este mês. Comece do zero ou fale com a coordenação.</Banner>}

      {mode === 'ai' && progress && (
        <div className="quiz-new__progress" role="status">
          <span>{progress.retry ? 'Ajustando o formato e tentando de novo…' : `Escrevendo a pergunta ${Math.min(progress.done + 1, progress.total)} de ${progress.total}…`}</span>
          <span className="quiz-countdown__bar"><span style={{ width: `${(progress.done / progress.total) * 100}%` }} /></span>
        </div>
      )}

      {mode === 'ai' && (
        <form id="new-quiz-ai" className="quiz-new__form" onSubmit={generate}>
          <Field label="Tema" htmlFor="qz-theme" hint="Ex.: Sistema Solar, frações equivalentes, Revolução Francesa">
            <input id="qz-theme" className="input" maxLength={200} value={form.theme} onChange={(e) => set('theme')(e.target.value)} disabled={busy} required />
          </Field>
          <div className="quiz-new__row">
            <Field label="Disciplina" htmlFor="qz-subject" hint={scope.restricted ? 'Das suas turmas' : 'Opcional'}>
              <select id="qz-subject" className="select" value={form.subject} onChange={(e) => set('subject')(e.target.value)} disabled={busy || classesLoading}>
                {!scope.restricted && <option value="">Sem disciplina</option>}
                {scope.subjects.map((subject) => <option key={subject} value={subject}>{subject}</option>)}
              </select>
            </Field>
            <Field label="Ano/série" htmlFor="qz-grade" hint={scope.restricted ? 'Das suas turmas' : undefined}>
              <select id="qz-grade" className="select" value={form.grade} onChange={(e) => set('grade')(e.target.value)} disabled={busy || classesLoading} required>
                {!scope.restricted && <option value="">Escolha o ano/série</option>}
                {scope.grades.map((grade) => <option key={grade} value={grade}>{grade}</option>)}
              </select>
            </Field>
          </div>
          <fieldset className="quiz-new__fieldset">
            <legend>Dificuldade</legend>
            <div className="quiz-chips">
              {DIFFICULTIES.map((d) => (
                <button key={d.value} type="button" className={`quiz-chip${form.difficulty === d.value ? ' is-on' : ''}`} aria-pressed={form.difficulty === d.value} onClick={() => set('difficulty')(d.value)} disabled={busy} title={d.hint}>
                  {d.label}
                </button>
              ))}
            </div>
          </fieldset>
          <fieldset className="quiz-new__fieldset">
            <legend>Quantidade de perguntas</legend>
            <div className="quiz-chips">
              {COUNTS.map((n) => (
                <button key={n} type="button" className={`quiz-chip${form.count === n ? ' is-on' : ''}`} aria-pressed={form.count === n} onClick={() => set('count')(n)} disabled={busy}>
                  {n}
                </button>
              ))}
            </div>
          </fieldset>
          <Field label="Contexto" htmlFor="qz-context" hint="Opcional. Ex.: focar nos planetas rochosos">
            <textarea id="qz-context" className="textarea" rows={2} maxLength={1000} value={form.context} onChange={(e) => set('context')(e.target.value)} disabled={busy} />
          </Field>
          <div className="quiz-new__row">
            <Field label="Idioma" htmlFor="qz-lang">
              <select id="qz-lang" className="select" value={form.language} onChange={(e) => set('language')(e.target.value)} disabled={busy}>
                {LANGUAGES.map((l) => <option key={l.value} value={l.value}>{l.label}</option>)}
              </select>
            </Field>
            <Field label="Arquivo de apoio" htmlFor="qz-file" hint="Opcional. PDF ou imagem, até 12 MB">
              <input id="qz-file" type="file" accept={ACCEPT} onChange={pickFile} disabled={busy} />
            </Field>
          </div>
          <p className="quiz-new__note">A IA pode errar. Revise as perguntas e as respostas antes de jogar.</p>
        </form>
      )}
    </Modal>
  )
}
