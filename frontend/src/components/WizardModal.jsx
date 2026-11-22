import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { generatePlan, searchBNCCSkills } from '../api/lessonPlans.js'
import { teacherOptions } from '../lib/teacherOptions.js'
import { Banner, Spinner } from './ui.jsx'
import Tuco from './Tuco.jsx'
import {
  IconArrowRight,
  IconChevronLeft,
  IconClose,
  IconPlus,
  IconSparkles,
  IconTrash,
} from './icons/Icons.jsx'
import './WizardModal.css'

/**
 * Criação assistida do plano — Briefing → Refinamento (Tuco) → Geração → Edição.
 *
 * Mantém o contrato FR-04 (subject, grade, theme, skills, knowledge_objects,
 * learning_objectives, duration, methodology, language, attachments, web_search).
 *
 * FR-38/FR-45: no topo do briefing o professor escolhe o tipo (plano de aula ou
 * plano anual) e a base (do zero ou resumo de livro). "Plano de aula + Do zero"
 * é exatamente o fluxo anterior. O plano anual pula o refinamento com o Tuco
 * (as perguntas são de uma aula) e vai direto à geração.
 */

/** Teto do PDF do livro: o mesmo da API (12 MB). */
export const MAX_BOOK_BYTES = 12 * 1024 * 1024

const STEPS = [
  { id: 'briefing', label: 'Briefing' },
  { id: 'refine', label: 'Refinamento com Tuco' },
  { id: 'generate', label: 'Geração' },
  { id: 'edit', label: 'Edição' },
]

const SUBJECTS = [
  'Matemática',
  'Português',
  'História',
  'Ciências',
  'Geografia',
  'Inglês',
  'Arte',
  'Educação Física',
  'Biologia',
  'Ensino Religioso',
]

const GRADES = [
  '1º ano',
  '2º ano',
  '3º ano',
  '4º ano',
  '5º ano',
  '6º ano',
  '7º ano',
  '8º ano',
  '9º ano',
  '1º ano EM',
  '2º ano EM',
  '3º ano EM',
]

const DURATIONS = [
  { value: 30, label: '30 minutos' },
  { value: 50, label: '50 minutos' },
  { value: 100, label: '100 minutos' },
  { value: 120, label: '120 minutos' },
  { value: 150, label: '150 minutos' },
]

const LANGUAGES = [
  { value: 'pt-BR', label: 'Português do Brasil' },
  { value: 'en', label: 'English' },
  { value: 'es', label: 'Español' },
]

const DEFAULT_FOCUS_OPTIONS = [
  'Compreender o conceito',
  'Resolver problemas',
  'Aplicações no cotidiano',
  'Praticar e consolidar',
]

const FOCUS_OPTIONS_BY_SUBJECT = {
  Matemática: [
    'Compreender o conceito',
    'Resolver problemas',
    'Operações e cálculos',
    'Aplicações no cotidiano',
  ],
  Português: [
    'Compreender o texto',
    'Produção textual',
    'Gramática e ortografia',
    'Leitura e interpretação',
  ],
  História: [
    'Compreender o contexto histórico',
    'Analisar fontes e documentos',
    'Relacionar passado e presente',
    'Construir linhas do tempo',
  ],
  Ciências: [
    'Compreender o conceito',
    'Investigar e experimentar',
    'Observar fenômenos',
    'Aplicações no cotidiano',
  ],
  Geografia: [
    'Compreender o espaço geográfico',
    'Ler mapas e gráficos',
    'Relacionar sociedade e natureza',
    'Aplicações no cotidiano',
  ],
  Inglês: [
    'Compreender o vocabulário',
    'Praticar conversação',
    'Leitura e interpretação',
    'Produção escrita',
  ],
  Arte: [
    'Explorar linguagens artísticas',
    'Criar e expressar',
    'Analisar obras e referências',
    'Apreciar e contextualizar',
  ],
  'Educação Física': [
    'Praticar movimentos e habilidades',
    'Compreender regras e estratégias',
    'Cooperar e jogar em equipe',
    'Cuidar do corpo e da saúde',
  ],
  Biologia: [
    'Compreender o conceito',
    'Analisar processos biológicos',
    'Investigar e experimentar',
    'Aplicações no cotidiano',
  ],
  'Ensino Religioso': [
    'Compreender valores e tradições',
    'Dialogar sobre diversidade',
    'Refletir sobre ética e convivência',
    'Relacionar fé e cotidiano',
  ],
}

function focusOptionsFor(subject) {
  return FOCUS_OPTIONS_BY_SUBJECT[subject] ?? DEFAULT_FOCUS_OPTIONS
}

const CONDUCT_OPTIONS = [
  {
    label: 'Aula expositiva dialogada',
    methodology: 'aula_expositiva',
  },
  {
    label: 'Aprendizagem baseada em problemas',
    methodology: 'abp',
  },
  {
    label: 'Sala de aula invertida',
    methodology: 'sala_invertida',
  },
  {
    label: 'Atividade prática / Mão na massa',
    methodology: 'gamificacao',
  },
]

const GEN_STEPS_ANNUAL = [
  'Lendo disciplina, série e calendário',
  'Distribuindo o conteúdo pelos períodos',
  'Selecionando habilidades da BNCC',
  'Prevendo aulas por unidade',
  'Definindo a avaliação de cada período',
  'Finalizando plano anual',
]

const GEN_STEPS = [
  'Analisando tema e contexto',
  'Selecionando habilidades da BNCC',
  'Definindo objetivos de aprendizagem',
  'Estruturando atividades',
  'Criando avaliação',
  'Adicionando adaptações',
  'Finalizando plano',
]

const initialForm = {
  subject: 'Matemática',
  grade: '5º ano',
  theme: '',
  knowledge_objects: '',
  learning_objectives: '',
  class_context: '',
  duration_minutes: 50,
  language: 'pt-BR',
  skills: [],
  attachments: [],
  web_search: true,
  focuses: [],
  conducts: [],
  differential: '',
  // FR-38/FR-45
  kind: 'aula',
  base: 'zero',
  book_title: '',
  book_summary: '',
  book_file: null,
  period_kind: 'bimestre',
  lessons_per_week: 2,
}

export default function WizardModal() {
  const navigate = useNavigate()
  const [step, setStep] = useState(0)
  const [form, setForm] = useState(initialForm)
  const [showErrors, setShowErrors] = useState(false)
  const [error, setError] = useState(null)
  const [resourceDraft, setResourceDraft] = useState('')
  const [bnccQuery, setBnccQuery] = useState('')
  const [bnccHits, setBnccHits] = useState([])
  const [bnccLoading, setBnccLoading] = useState(false)
  const [bnccOpen, setBnccOpen] = useState(false)
  const [chatInput, setChatInput] = useState('')
  const [genDone, setGenDone] = useState(0)
  const [genActive, setGenActive] = useState(false)
  const bnccRef = useRef(null)
  const genAbort = useRef(null)
  // Séries e disciplinas das turmas do professor. null = carregando; os
  // selects ficam travados até lá.
  const [gradeOptions, setGradeOptions] = useState(null)
  const [subjectOptions, setSubjectOptions] = useState(null)

  useEffect(() => {
    const ctrl = new AbortController()
    listClasses(ctrl.signal)
      .then((res) => {
        setGradeOptions(teacherOptions(res?.items, 'grade', GRADES).options)
        setSubjectOptions(teacherOptions(res?.items, 'subject', SUBJECTS).options)
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        // Sem as turmas, não dá para restringir: segue com as listas completas.
        setGradeOptions(GRADES)
        setSubjectOptions(SUBJECTS)
      })
    return () => ctrl.abort()
  }, [])

  // Os valores padrão do formulário podem não ser de nenhuma turma do professor.
  useEffect(() => {
    if (gradeOptions?.length && !gradeOptions.includes(form.grade)) {
      setForm((f) => ({ ...f, grade: gradeOptions[0] }))
    }
  }, [gradeOptions]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (subjectOptions?.length && !subjectOptions.includes(form.subject)) {
      setForm((f) => ({ ...f, subject: subjectOptions[0], focuses: [] }))
    }
  }, [subjectOptions]) // eslint-disable-line react-hooks/exhaustive-deps

  const close = () => navigate('/planos')
  const set = (patch) => setForm((f) => ({ ...f, ...patch }))

  const cancelGeneration = () => {
    genAbort.current?.abort()
    genAbort.current = null
    setGenActive(false)
  }

  useEffect(() => {
    const onKey = (e) => {
      if (e.key !== 'Escape') return
      if (genActive) {
        cancelGeneration()
        setStep(1)
        return
      }
      close()
    }
    document.addEventListener('keydown', onKey)
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = previous
    }
  }, [genActive]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!bnccOpen) return undefined
    const onDown = (e) => {
      if (bnccRef.current && !bnccRef.current.contains(e.target)) setBnccOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [bnccOpen])

  useEffect(() => {
    if (step !== 0) return undefined
    if (!form.subject.trim() || !form.grade.trim()) {
      setBnccHits([])
      return undefined
    }
    const q = bnccQuery.trim()
    if (q.length === 1) return undefined
    const ctrl = new AbortController()
    const timer = setTimeout(async () => {
      setBnccLoading(true)
      try {
        const res = await searchBNCCSkills(q, {
          subject: form.subject,
          grade: form.grade,
          limit: 40,
          signal: ctrl.signal,
        })
        setBnccHits(res.items ?? [])
      } catch {
        if (!ctrl.signal.aborted) setBnccHits([])
      } finally {
        if (!ctrl.signal.aborted) setBnccLoading(false)
      }
    }, q ? 250 : 0)
    return () => {
      clearTimeout(timer)
      ctrl.abort()
    }
  }, [bnccQuery, form.subject, form.grade, step])

  const annual = form.kind === 'anual'
  const fromBook = form.base === 'livro'
  const genSteps = annual ? GEN_STEPS_ANNUAL : GEN_STEPS
  const steps = annual ? STEPS.filter((s) => s.id !== 'refine') : STEPS

  const errors = useMemo(() => {
    const e = {}
    if (!form.theme.trim() && form.kind === 'aula' && form.base === 'zero') e.theme = 'Informe o assunto da aula.'
    if (form.base === 'livro') {
      if (!form.book_summary.trim() && !form.book_file) e.book = 'Cole o resumo do livro ou envie o PDF.'
      if (form.book_summary.length > 60000) e.book = 'O resumo passa de 60 mil caracteres: envie o PDF.'
      if (form.book_file) {
        const isPdf = form.book_file.type === 'application/pdf' || /\.pdf$/i.test(form.book_file.name)
        if (!isPdf) e.book_file = 'Envie um arquivo PDF.'
        else if (form.book_file.size > MAX_BOOK_BYTES) e.book_file = 'O PDF passa de 12 MB.'
      }
    }
    if (form.kind === 'anual') {
      const n = Number(form.lessons_per_week)
      if (!Number.isInteger(n) || n < 1 || n > 40) e.lessons_per_week = 'Entre 1 e 40 aulas por semana.'
    }
    if (!form.subject.trim()) e.subject = 'Escolha a disciplina.'
    else if (!subjectOptions) e.subject = 'Carregando as disciplinas das suas turmas…'
    else if (!subjectOptions.includes(form.subject)) e.subject = 'Escolha uma disciplina das suas turmas.'
    if (!form.grade.trim()) e.grade = 'Escolha o ano ou a série.'
    else if (!gradeOptions) e.grade = 'Carregando as séries das suas turmas…'
    else if (!gradeOptions.includes(form.grade)) e.grade = 'Escolha uma série das suas turmas.'
    return e
  }, [form, gradeOptions, subjectOptions])

  const selectedCodes = useMemo(
    () => new Set(form.skills.map((s) => s.code)),
    [form.skills],
  )

  const toggleSkill = (skill) => {
    if (!skill?.code) return
    if (selectedCodes.has(skill.code)) {
      set({ skills: form.skills.filter((s) => s.code !== skill.code) })
      return
    }
    set({
      skills: [...form.skills, { code: skill.code, description: skill.description || '' }],
    })
  }

  const removeSkill = (code) => set({ skills: form.skills.filter((s) => s.code !== code) })

  const addResource = () => {
    const name = resourceDraft.trim()
    if (!name) return
    if (form.attachments.some((a) => a.name === name)) {
      setResourceDraft('')
      return
    }
    set({ attachments: [...form.attachments, { name }] })
    setResourceDraft('')
  }

  const buildWizardPayload = () => {
    const parts = []
    if (form.knowledge_objects.trim()) parts.push(form.knowledge_objects.trim())
    if (form.class_context.trim()) {
      parts.push(`Contexto da turma: ${form.class_context.trim()}`)
    }
    if (form.differential.trim()) {
      parts.push(`Diferencial: ${form.differential.trim()}`)
    }
    if (form.conducts.length > 1) {
      const labels = CONDUCT_OPTIONS.filter((o) => form.conducts.includes(o.methodology)).map(
        (o) => o.label,
      )
      parts.push(`Condução preferida: ${labels.join('; ')}.`)
    }

    let objectives = form.learning_objectives.trim()
    if (form.focuses.length > 0) {
      const focusLine = `Foco principal: ${form.focuses.join('; ')}.`
      objectives = objectives ? `${objectives}\n${focusLine}` : focusLine
    }

    const payload = {
      subject: form.subject,
      grade: form.grade,
      theme: form.theme.trim(),
      knowledge_objects: parts.join('\n') || undefined,
      learning_objectives: objectives || undefined,
      duration_minutes: annual ? undefined : form.duration_minutes,
      methodology: form.conducts[0] || undefined,
      language: form.language,
      skills: form.skills,
      attachments: form.attachments,
      web_search: form.web_search,
      kind: form.kind,
      base: form.base,
    }
    if (fromBook) {
      payload.book_title = form.book_title.trim() || undefined
      payload.book_summary = form.book_summary.trim() || undefined
    }
    if (annual) {
      payload.period_kind = form.period_kind
      payload.lessons_per_week = Number(form.lessons_per_week)
    }
    return payload
  }

  const goRefine = () => {
    if (Object.keys(errors).length > 0) {
      setShowErrors(true)
      return
    }
    setShowErrors(false)
    setError(null)
    if (annual) {
      startGeneration()
      return
    }
    setStep(1)
  }

  const submitDifferential = () => {
    const text = chatInput.trim()
    if (!text) return
    set({ differential: text })
    setChatInput('')
  }

  const startGeneration = async () => {
    setStep(2)
    setGenActive(true)
    setGenDone(0)
    setError(null)

    const ctrl = new AbortController()
    genAbort.current = ctrl

    // Uma única chamada à IA gera o plano inteiro. A checklist acompanha a
    // espera: cada item fica ativo por alguns segundos enquanto a IA trabalha,
    // em vez de disparar tudo e travar só no último.
    let plan = null
    let genError = null
    let settled = false
    const bookFile = fromBook ? form.book_file : null
    const planPromise = generatePlan(buildWizardPayload(), ctrl.signal, bookFile).then(
      (p) => {
        settled = true
        plan = p
        return p
      },
      (err) => {
        settled = true
        genError = err
        throw err
      },
    )

    /** Tempo médio por etapa visual enquanto a IA ainda não respondeu. */
    const STEP_MS = 8500

    try {
      for (let i = 0; i < genSteps.length; i++) {
        if (ctrl.signal.aborted) return
        setGenDone(i)

        if (settled) {
          for (let j = i + 1; j < genSteps.length; j++) {
            await wait(160)
            if (ctrl.signal.aborted) return
            setGenDone(j)
          }
          break
        }

        const isLast = i === genSteps.length - 1
        if (isLast) {
          while (!settled && !ctrl.signal.aborted) {
            await wait(250)
          }
          break
        }

        const started = Date.now()
        while (!settled && !ctrl.signal.aborted && Date.now() - started < STEP_MS) {
          await wait(200)
        }
      }

      if (ctrl.signal.aborted) return
      if (genError) throw genError
      if (!plan) await planPromise
      if (ctrl.signal.aborted) return

      setGenDone(genSteps.length)
      await wait(320)
      navigate(`/planos/${plan.id}?novo=1`, { replace: true })
    } catch (err) {
      if (err?.name === 'AbortError') return
      setError(err)
      setGenActive(false)
      setGenDone(0)
    }
  }

  const progressPct =
    genDone >= genSteps.length
      ? 100
      : Math.min(
          96,
          Math.round(((genDone + (genActive ? 0.55 : 0)) / genSteps.length) * 100),
        )


  return (
    <div
      className="wz-overlay"
      onMouseDown={(e) => e.target === e.currentTarget && !genActive && close()}
    >
      <div
        className="ac"
        role="dialog"
        aria-modal="true"
        aria-labelledby="ac-title"
      >
        <header className="ac__head">
          <button
            type="button"
            className="ac__back"
            onClick={() => {
              if (genActive) {
                cancelGeneration()
                setStep(annual ? 0 : 1)
                return
              }
              if (step === 0) close()
              else setStep((s) => (annual ? 0 : Math.max(0, s - 1)))
            }}
            aria-label="Voltar"
          >
            <IconChevronLeft />
          </button>
          <h2 className="ac__title" id="ac-title">
            Criação do {annual ? 'Plano Anual' : 'Plano'} – Etapa {annual ? (step === 0 ? 1 : 2) : Math.min(step + 1, 3)} (
            {step === 0 && 'Briefing'}
            {step === 1 && 'Refinamento com o Tuco'}
            {step === 2 && 'Geração em tempo real'}
            )
          </h2>
          <button
            type="button"
            className="ac__close"
            onClick={() => {
              if (genActive) cancelGeneration()
              close()
            }}
            aria-label="Fechar"
          >
            <IconClose />
          </button>
        </header>

        <nav className="ac-stepper" aria-label="Etapas da criação">
          {steps.map((s, i) => {
            // No anual a etapa 1 (refinamento) não existe: o índice da tela
            // (0, 2) vira posição no stepper (0, 1).
            const pos = annual && step === 2 ? 1 : step
            const genIdx = annual ? 1 : 2
            const done = i < pos || (step === 2 && genDone >= genSteps.length && i === genIdx)
            const on = i === pos
            return (
              <div
                key={s.id}
                className={`ac-stepper__item${on ? ' ac-stepper__item--on' : ''}${
                  done && !on ? ' ac-stepper__item--done' : ''
                }`}
              >
                <span className="ac-stepper__dot" aria-hidden="true">
                  {done && !on ? '✓' : i + 1}
                </span>
                <span className="ac-stepper__label">{s.label}</span>
              </div>
            )
          })}
        </nav>

        <div className="ac__body">
          {error && (
            <Banner tone="error" onClose={() => setError(null)}>
              {error.userMessage || error.message || 'Não foi possível gerar o plano.'}
              {error.retryable && ' Você pode tentar novamente.'}
            </Banner>
          )}

          {step === 0 && (
            <BriefingStep
              form={form}
              set={set}
              gradeOptions={gradeOptions}
              subjectOptions={subjectOptions}
              showErrors={showErrors}
              errors={errors}
              resourceDraft={resourceDraft}
              setResourceDraft={setResourceDraft}
              addResource={addResource}
              bnccRef={bnccRef}
              bnccOpen={bnccOpen}
              setBnccOpen={setBnccOpen}
              bnccQuery={bnccQuery}
              setBnccQuery={setBnccQuery}
              bnccHits={bnccHits}
              bnccLoading={bnccLoading}
              selectedCodes={selectedCodes}
              toggleSkill={toggleSkill}
              removeSkill={removeSkill}
            />
          )}

          {step === 1 && (
            <RefineStep
              form={form}
              set={set}
              chatInput={chatInput}
              setChatInput={setChatInput}
              onSubmitDifferential={submitDifferential}
            />
          )}

          {step === 2 && (
            <GenerateStep done={genDone} pct={progressPct} waiting={genActive} steps={genSteps} />
          )}
        </div>

        {(step < 2 || (step === 2 && !genActive)) && (
          <footer className="ac__foot">
            {step === 0 ? (
              <>
                <button type="button" className="btn btn--ghost" onClick={close}>
                  Salvar rascunho
                </button>
                <button type="button" className="btn btn--primary" onClick={goRefine}>
                  {annual ? 'Gerar plano anual' : 'Continuar com o Tuco'}
                  <IconArrowRight />
                </button>
              </>
            ) : step === 1 ? (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => setStep(0)}>
                  Voltar ao briefing
                </button>
                <button
                  type="button"
                  className="btn btn--primary"
                  onClick={startGeneration}
                  disabled={form.focuses.length === 0 || form.conducts.length === 0}
                >
                  Gerar plano
                  <IconArrowRight />
                </button>
              </>
            ) : (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => setStep(annual ? 0 : 1)}>
                  {annual ? 'Voltar ao briefing' : 'Voltar ao refinamento'}
                </button>
                <button type="button" className="btn btn--primary" onClick={startGeneration}>
                  Tentar novamente
                  <IconArrowRight />
                </button>
              </>
            )}
          </footer>
        )}
      </div>
    </div>
  )
}

function BriefingStep({
  form,
  set,
  gradeOptions,
  subjectOptions,
  showErrors,
  errors,
  resourceDraft,
  setResourceDraft,
  addResource,
  bnccRef,
  bnccOpen,
  setBnccOpen,
  bnccQuery,
  setBnccQuery,
  bnccHits,
  bnccLoading,
  selectedCodes,
  toggleSkill,
  removeSkill,
}) {
  const annual = form.kind === 'anual'
  const fromBook = form.base === 'livro'
  const themeRequired = !annual && !fromBook
  return (
    <div className="ac-brief">
      <div className="ac-brief__main">
        <div className="ac-choice" role="group" aria-label="Como criar o plano">
          <ChoiceGroup
            label="Tipo de plano"
            value={form.kind}
            onChange={(kind) => set({ kind })}
            options={[
              { value: 'aula', label: 'Plano de aula', hint: 'Uma aula, com etapas e atividades' },
              { value: 'anual', label: 'Plano anual', hint: 'O ano dividido em bimestres ou trimestres' },
            ]}
          />
          <ChoiceGroup
            label="Ponto de partida"
            value={form.base}
            onChange={(base) => set({ base })}
            options={[
              { value: 'zero', label: 'Do zero', hint: 'A partir do tema e da BNCC' },
              { value: 'livro', label: 'Resumo de livro', hint: 'A partir do resumo ou do PDF de um livro' },
            ]}
          />
        </div>

        <h3 className="ac-brief__title">{annual ? 'Conte-nos sobre o ano' : 'Conte-nos sobre sua aula'}</h3>
        <p className="ac-brief__sub">
          {annual
            ? 'Preencha as informações básicas para que o Tuco distribua o conteúdo pelos períodos do ano.'
            : 'Preencha as informações básicas para que o Tuco possa criar um plano incrível para você.'}
        </p>

        {fromBook && <BookFields form={form} set={set} showErrors={showErrors} errors={errors} />}

        <label className="ac-field">
          <span className="ac-field__label">
            {annual ? 'Foco do ano' : 'Assunto / Tema'}{' '}
            {themeRequired ? <em>*</em> : <span className="ac-field__opt">opcional</span>}
          </span>
          <input
            className="input"
            value={form.theme}
            onChange={(e) => set({ theme: e.target.value })}
            placeholder={annual ? 'Ex.: Resolução de problemas com números racionais' : 'Ex.: Frações Equivalentes'}
            autoFocus={!fromBook}
          />
          {showErrors && errors.theme && (
            <span className="ac-field__error">{errors.theme}</span>
          )}
        </label>

        <div className="ac-brief__row3">
          <label className="ac-field">
            <span className="ac-field__label">
              Disciplina <em>*</em>
            </span>
            <select
              className="select"
              value={form.subject}
              onChange={(e) => set({ subject: e.target.value, focuses: [] })}
              disabled={!subjectOptions}
            >
              {(subjectOptions ?? [form.subject]).map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
            {showErrors && errors.subject && (
              <span className="ac-field__error">{errors.subject}</span>
            )}
          </label>
          <label className="ac-field">
            <span className="ac-field__label">
              Série / Ano <em>*</em>
            </span>
            <select
              className="select"
              value={form.grade}
              onChange={(e) => set({ grade: e.target.value })}
              disabled={!gradeOptions}
            >
              {(gradeOptions ?? [form.grade]).map((g) => (
                <option key={g} value={g}>
                  {g}
                </option>
              ))}
            </select>
            {showErrors && errors.grade && (
              <span className="ac-field__error">{errors.grade}</span>
            )}
          </label>
          {annual ? (
            <label className="ac-field">
              <span className="ac-field__label">Divisão do ano</span>
              <select
                className="select"
                value={form.period_kind}
                onChange={(e) => set({ period_kind: e.target.value })}
              >
                <option value="bimestre">4 bimestres</option>
                <option value="trimestre">3 trimestres</option>
              </select>
            </label>
          ) : (
            <label className="ac-field">
              <span className="ac-field__label">Duração da aula</span>
              <select
                className="select"
                value={form.duration_minutes}
                onChange={(e) => set({ duration_minutes: Number(e.target.value) })}
              >
                {DURATIONS.map((d) => (
                  <option key={d.value} value={d.value}>
                    {d.label}
                  </option>
                ))}
              </select>
            </label>
          )}
        </div>

        {annual && (
          <label className="ac-field ac-field--narrow">
            <span className="ac-field__label">
              Aulas por semana <em>*</em>
            </span>
            <input
              className="input"
              type="number"
              min={1}
              max={40}
              value={form.lessons_per_week}
              onChange={(e) => set({ lessons_per_week: e.target.value === '' ? '' : Number(e.target.value) })}
            />
            <span className="ac-field__hint">
              Os períodos seguem o calendário escolar quando a escola tiver cadastrado o ano letivo.
            </span>
            {showErrors && errors.lessons_per_week && (
              <span className="ac-field__error">{errors.lessons_per_week}</span>
            )}
          </label>
        )}

        <label className="ac-field">
          <span className="ac-field__label">Objetivos de aprendizagem</span>
          <textarea
            className="textarea"
            value={form.learning_objectives}
            onChange={(e) => set({ learning_objectives: e.target.value })}
            placeholder={annual ? 'O que o aluno deve ser capaz de fazer ao final do ano' : 'O que o aluno deve ser capaz de fazer ao final da aula'}
            rows={3}
          />
        </label>

        <label className="ac-field">
          <span className="ac-field__label">Objetos de conhecimento</span>
          <textarea
            className="textarea"
            value={form.knowledge_objects}
            onChange={(e) => set({ knowledge_objects: e.target.value })}
            placeholder="Conteúdos e tópicos a abordar"
            rows={2}
          />
        </label>

        <label className="ac-field">
          <span className="ac-field__label">
            Dificuldades ou contexto da turma <span className="ac-field__opt">opcional</span>
          </span>
          <textarea
            className="textarea"
            value={form.class_context}
            onChange={(e) => set({ class_context: e.target.value })}
            placeholder="Ex.: Turma com alunos com TDAH; preferem atividades visuais"
            rows={2}
          />
        </label>

        <div className="ac-field">
          <span className="ac-field__label">
            Recursos disponíveis <span className="ac-field__opt">opcional</span>
          </span>
          <div className="ac-tags">
            {form.attachments.map((a) => (
              <span key={a.name} className="ac-tag">
                {a.name}
                <button
                  type="button"
                  aria-label={`Remover ${a.name}`}
                  onClick={() =>
                    set({
                      attachments: form.attachments.filter((x) => x.name !== a.name),
                    })
                  }
                >
                  ×
                </button>
              </span>
            ))}
            <input
              className="ac-tags__input"
              value={resourceDraft}
              onChange={(e) => setResourceDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  e.preventDefault()
                  addResource()
                }
              }}
              placeholder="Adicionar recurso…"
            />
            <button type="button" className="ac-tags__add" onClick={addResource} aria-label="Adicionar">
              <IconPlus />
            </button>
          </div>
        </div>

        <div className="ac-field" ref={bnccRef}>
          <div className="ac-bncc__head">
            <span className="ac-field__label">
              BNCC <span className="ac-field__opt">opcional</span>
            </span>
          </div>
          <div
            className="wz-bncc__panel"
            role="button"
            tabIndex={0}
            onClick={() => setBnccOpen((o) => !o)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault()
                setBnccOpen((o) => !o)
              }
            }}
            aria-label="Adicionar habilidade BNCC"
          >
            <ul className="wz-bncc__list">
              {form.skills.length === 0 && (
                <li className="wz-bncc__empty">Nenhuma habilidade selecionada</li>
              )}
              {form.skills.map((s) => (
                <li key={s.code} className="wz-bncc__item">
                  <span className="wz-bncc__text" title={s.description || s.code}>
                    <strong>{s.code}</strong>
                    {s.description ? ` ${s.description}` : ''}
                  </span>
                  <button
                    type="button"
                    className="wz-bncc__remove"
                    onClick={(e) => {
                      e.stopPropagation()
                      removeSkill(s.code)
                    }}
                    aria-label={`Remover ${s.code}`}
                  >
                    <IconTrash />
                  </button>
                </li>
              ))}
            </ul>
            <button
              type="button"
              className="wz-bncc__add"
              onClick={(e) => {
                e.stopPropagation()
                setBnccOpen((o) => !o)
              }}
              aria-label="Adicionar habilidade BNCC"
            >
              <IconPlus />
            </button>
          </div>
          {bnccOpen && (
            <div className="wz-bncc__picker">
              <input
                className="input wz-bncc__search"
                value={bnccQuery}
                onChange={(e) => setBnccQuery(e.target.value)}
                placeholder="Buscar por código ou palavra-chave…"
                autoFocus
              />
              {bnccLoading && <span className="wz-bncc__loading">Buscando…</span>}
              <ul className="wz-bncc__hits" role="listbox">
                {bnccHits.length === 0 && !bnccLoading && (
                  <li className="wz-bncc__hits-empty">Nenhuma habilidade neste recorte.</li>
                )}
                {bnccHits.map((hit) => {
                  const on = selectedCodes.has(hit.code)
                  return (
                    <li key={hit.code}>
                      <button
                        type="button"
                        className={`wz-bncc__hit${on ? ' wz-bncc__hit--on' : ''}`}
                        onClick={() => toggleSkill(hit)}
                      >
                        <span className="wz-bncc__check">{on ? '✓' : ''}</span>
                        <span className="wz-bncc__hit-text">
                          <strong>{hit.code}</strong>
                          <span>{hit.description}</span>
                        </span>
                      </button>
                    </li>
                  )
                })}
              </ul>
            </div>
          )}
        </div>

        <div className="ac-brief__row2">
          <label className="ac-field">
            <span className="ac-field__label">Idioma do material</span>
            <select
              className="select"
              value={form.language}
              onChange={(e) => set({ language: e.target.value })}
            >
              {LANGUAGES.map((l) => (
                <option key={l.value} value={l.value}>
                  {l.label}
                </option>
              ))}
            </select>
          </label>
          <div className="ac-field ac-field--toggle">
            <span className="ac-field__label">Permitir pesquisa na web</span>
            <button
              type="button"
              className="wz-toggle"
              role="switch"
              aria-checked={form.web_search}
              onClick={() => set({ web_search: !form.web_search })}
            >
              <span className="wz-toggle__track">
                <span className="wz-toggle__knob" />
              </span>
            </button>
          </div>
        </div>
      </div>

      <aside className="ac-tip">
        <h4 className="ac-tip__title">Dica do Tuco</h4>
        <p className="ac-tip__text">
          Quanto mais contexto você der (objetivos, BNCC, turma), melhor o plano fica. Depois a
          gente refina juntos.
        </p>
        <Tuco className="ac-tip__mascot" />
      </aside>
    </div>
  )
}

function RefineStep({ form, set, chatInput, setChatInput, onSubmitDifferential }) {
  const focusOptions = focusOptionsFor(form.subject)

  const toggleFocus = (opt) => {
    const on = form.focuses.includes(opt)
    set({
      focuses: on ? form.focuses.filter((f) => f !== opt) : [...form.focuses, opt],
    })
  }

  const toggleConduct = (methodology) => {
    const on = form.conducts.includes(methodology)
    set({
      conducts: on
        ? form.conducts.filter((c) => c !== methodology)
        : [...form.conducts, methodology],
    })
  }

  return (
    <div className="ac-refine">
      <div className="ac-chat">
        <div className="ac-chat__msg">
          <Tuco className="ac-chat__avatar" />
          <div className="ac-chat__bubble">
            Legal, entendi! Vamos refinar alguns pontos para deixar seu plano ainda melhor. 🪄
          </div>
        </div>

        <div className="ac-chat__block">
          <p className="ac-chat__q">Qual será o foco principal desta aula?</p>
          <p className="ac-chat__hint">Você pode selecionar mais de uma opção.</p>
          <div className="ac-choices">
            {focusOptions.map((opt) => (
              <button
                key={opt}
                type="button"
                className={`ac-choice${form.focuses.includes(opt) ? ' ac-choice--on' : ''}`}
                aria-pressed={form.focuses.includes(opt)}
                onClick={() => toggleFocus(opt)}
              >
                {opt}
              </button>
            ))}
          </div>
        </div>

        {form.focuses.length > 0 && (
          <div className="ac-chat__block">
            <p className="ac-chat__q">Perfeito! Como você prefere conduzir a aula?</p>
            <p className="ac-chat__hint">Você pode selecionar mais de uma opção.</p>
            <div className="ac-choices">
              {CONDUCT_OPTIONS.map((opt) => (
                <button
                  key={opt.label}
                  type="button"
                  className={`ac-choice${
                    form.conducts.includes(opt.methodology) ? ' ac-choice--on' : ''
                  }`}
                  aria-pressed={form.conducts.includes(opt.methodology)}
                  onClick={() => toggleConduct(opt.methodology)}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          </div>
        )}

        {form.conducts.length > 0 && (
          <div className="ac-chat__block">
            <p className="ac-chat__q">
              Ótimo! Algum diferencial importante que o Tuco deve considerar?
            </p>
            {form.differential ? (
              <div className="ac-chat__user">{form.differential}</div>
            ) : (
              <p className="ac-chat__hint">Digite abaixo ou pule direto para gerar o plano.</p>
            )}
          </div>
        )}
      </div>

      <form
        className="ac-compose"
        onSubmit={(e) => {
          e.preventDefault()
          onSubmitDifferential()
        }}
      >
        <input
          className="input ac-compose__input"
          value={chatInput}
          onChange={(e) => setChatInput(e.target.value)}
          placeholder="Digite sua resposta para o Tuco..."
          disabled={form.conducts.length === 0}
        />
        <button
          type="submit"
          className="ac-compose__send"
          aria-label="Enviar"
          disabled={form.conducts.length === 0 || !chatInput.trim()}
        >
          <IconArrowRight />
        </button>
      </form>
    </div>
  )
}

function GenerateStep({ done, pct, waiting, steps = GEN_STEPS }) {
  return (
    <div className="ac-gen">
      <div className="ac-gen__main">
        <h3 className="ac-gen__title">Gerando seu plano de aula...</h3>
        <p className="ac-gen__sub">
          O Tuco está criando cada parte do plano com base nas informações fornecidas.
        </p>
        <ul className="ac-gen__list">
          {steps.map((label, i) => {
            let state = 'pending'
            if (i < done) state = 'done'
            else if (i === done) state = 'active'
            return (
              <li key={label} className={`ac-gen__item ac-gen__item--${state}`}>
                <span className="ac-gen__icon" aria-hidden="true">
                  {state === 'done' && '✓'}
                  {state === 'active' && <Spinner />}
                  {state === 'pending' && '⏳'}
                </span>
                {label}
              </li>
            )
          })}
        </ul>
        <div className="ac-gen__bar">
          <div className="ac-gen__bar-fill" style={{ width: `${pct}%` }} />
        </div>
        <p className="ac-gen__pct">
          {done >= steps.length ? '100% concluído' : `${pct}% concluído`}
        </p>
      </div>
      <aside className="ac-gen__tip">
        <Tuco className="ac-gen__mascot" />
        <div className="ac-gen__bubble">
          {waiting
            ? 'A IA está montando o plano completo — a lista acompanha cada fase desse trabalho.'
            : 'Estou caprichando aqui! ✨ Seu plano vai ficar incrível.'}
        </div>
        <p className="ac-gen__eta">
          {waiting ? 'Isso costuma levar cerca de 1 minuto.' : 'Tempo estimado: ~1 min'}
        </p>
      </aside>
    </div>
  )
}

function wait(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

/** Grupo de opções em cartões (tipo de plano, ponto de partida). */
function ChoiceGroup({ label, value, onChange, options }) {
  return (
    <fieldset className="ac-choice__group">
      <legend className="ac-field__label">{label}</legend>
      <div className="ac-choice__opts" role="radiogroup" aria-label={label}>
        {options.map((o) => (
          <button
            key={o.value}
            type="button"
            role="radio"
            aria-checked={value === o.value}
            className={`ac-choice__opt${value === o.value ? ' ac-choice__opt--on' : ''}`}
            onClick={() => onChange(o.value)}
          >
            <span className="ac-choice__name">{o.label}</span>
            <span className="ac-choice__hint">{o.hint}</span>
          </button>
        ))}
      </div>
    </fieldset>
  )
}

/** Campos da base livro (FR-45): título, resumo colado e PDF opcional. */
function BookFields({ form, set, showErrors, errors }) {
  const inputRef = useRef(null)
  const file = form.book_file
  const sizeLabel = file ? `${(file.size / (1024 * 1024)).toFixed(1).replace('.', ',')} MB` : ''
  return (
    <section className="ac-book" aria-label="Livro de referência">
      <label className="ac-field">
        <span className="ac-field__label">
          Título do livro <span className="ac-field__opt">opcional</span>
        </span>
        <input
          className="input"
          value={form.book_title}
          onChange={(e) => set({ book_title: e.target.value })}
          placeholder="Ex.: Matemática Viva – 5º ano"
          autoFocus
        />
      </label>
      <label className="ac-field">
        <span className="ac-field__label">
          Resumo do livro <em>*</em>
        </span>
        <textarea
          className="textarea"
          value={form.book_summary}
          onChange={(e) => set({ book_summary: e.target.value })}
          placeholder="Cole aqui o resumo, o sumário ou os capítulos que a aula deve seguir"
          rows={6}
        />
        <span className="ac-field__hint">
          {form.book_summary.length.toLocaleString('pt-BR')} de 60.000 caracteres. Pode colar o texto, enviar o PDF ou os dois.
        </span>
      </label>
      <div className="ac-field">
        <span className="ac-field__label">
          PDF do livro <span className="ac-field__opt">opcional · até 12 MB</span>
        </span>
        <input
          ref={inputRef}
          type="file"
          accept="application/pdf,.pdf"
          className="ac-book__file"
          aria-label="PDF do livro"
          onChange={(e) => set({ book_file: e.target.files?.[0] ?? null })}
        />
        {file ? (
          <div className="ac-book__picked">
            <span className="ac-book__name" title={file.name}>
              {file.name}
            </span>
            <span className="ac-field__opt">{sizeLabel}</span>
            <button
              type="button"
              className="btn btn--ghost btn--sm"
              onClick={() => {
                set({ book_file: null })
                if (inputRef.current) inputRef.current.value = ''
              }}
            >
              Remover
            </button>
          </div>
        ) : (
          <button type="button" className="btn btn--ghost btn--sm ac-book__pick" onClick={() => inputRef.current?.click()}>
            Escolher PDF
          </button>
        )}
        {showErrors && errors.book_file && <span className="ac-field__error">{errors.book_file}</span>}
      </div>
      {showErrors && errors.book && <span className="ac-field__error">{errors.book}</span>}
    </section>
  )
}
