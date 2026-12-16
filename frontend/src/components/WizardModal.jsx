import { bySubject } from '../lib/classSubjects.js'
import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { listClasses } from '../api/classes.js'
import { clarifyPlan, generatePlan, searchBNCCSkills } from '../api/lessonPlans.js'
import { ALL_GRADES, gradesForStage, stageOfGrade, stagesFor } from '../lib/schoolStage.js'
import { examScope } from '../lib/teacherOptions.js'
import { Banner, Spinner } from './ui.jsx'
import Tuco from './Tuco.jsx'
import {
  IconArrowRight,
  IconChevronLeft,
  IconChevronRight,
  IconClose,
  IconPlus,
  IconSparkles,
  IconTrash,
} from './icons/Icons.jsx'
import './WizardModal.css'
import { useAICredits } from '../hooks/useAICredits.jsx'
import AICost from './AICost.jsx'

/**
 * Criação assistida do plano — Briefing → Refinamento (Tuco) → Geração → Edição.
 *
 * Mantém o contrato FR-04 (subject, grade, theme, skills, knowledge_objects,
 * learning_objectives, duration, methodology, language, attachments, class_ids).
 * Não há busca na web ligada à geração, por isso o wizard não oferece a opção.
 *
 * FR-38/FR-45: no topo do briefing o professor escolhe o tipo (plano de aula ou
 * plano anual) e a base (do zero ou resumo de livro). "Plano de aula + Do zero"
 * é exatamente o fluxo anterior. O plano anual pula o refinamento com o Tuco
 * (as perguntas são de uma aula) e vai direto à geração.
 */

/** Teto do PDF do livro: o mesmo da API (12 MB). */
export const MAX_BOOK_BYTES = 12 * 1024 * 1024
const REF_TYPES = ['application/pdf', 'image/png', 'image/jpeg', 'image/webp']

/** Etapas do assistente. O anual pula o alinhamento. */
const STEPS = [
  { id: 'briefing', label: 'Briefing essencial' },
  { id: 'refine', label: 'Alinhamento com Tuco' },
  { id: 'generate', label: 'Geração do plano' },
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

// Séries por etapa: Infantil, Fundamental e Médio (lib/schoolStage).
const GRADES = ALL_GRADES

const MIN_DURATION = 10
const MAX_DURATION = 300

const DURATIONS = [
  { value: 30, label: '30 minutos' },
  { value: 45, label: '45 minutos' },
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

/** Opção de resposta livre nas perguntas do Tuco (P2.1). */
const OTHER = 'Outro'

/** Metodologias do wizard (P2.6). O hint diz em uma linha como a aula fica. */
const CONDUCT_OPTIONS = [
  { label: 'Aula expositiva dialogada', methodology: 'aula_expositiva', hint: 'Você explica em blocos curtos e conversa com a turma.' },
  { label: 'Atividade prática / Mão na massa', methodology: 'mao_na_massa', hint: 'O conceito nasce da manipulação de material ou experimento.' },
  { label: 'Aprendizagem baseada em problemas', methodology: 'aprendizagem_problemas', hint: 'A aula parte de um problema real que a turma tenta resolver.' },
  { label: 'Aprendizagem por investigação', methodology: 'investigacao', hint: 'Uma pergunta guia hipóteses, evidências e conclusões.' },
  { label: 'Modelo 5E', methodology: 'modelo_5e', hint: 'Engajar, Explorar, Explicar, Elaborar e Avaliar.' },
  { label: 'Estudo de caso', methodology: 'estudo_caso', hint: 'A turma analisa um caso e decide com base nos conceitos.' },
  { label: 'Sala de aula invertida', methodology: 'sala_invertida', hint: 'Conteúdo antes da aula; em sala, dúvidas e aplicação.' },
  { label: 'Aprendizagem baseada em projetos', methodology: 'abp', hint: 'A aula avança um produto final concreto.' },
  { label: 'Gamificação', methodology: 'gamificacao', hint: 'Desafios, regras e pontos organizam a participação.' },
  { label: 'Ensino híbrido (rotação)', methodology: 'ensino_hibrido', hint: 'Estações alternando tecnologia e atividade presencial.' },
]

/** "Preencher exemplo" (P2.7): um briefing completo para quem quer ver o resultado antes de escrever. */
const EXAMPLES = {
  Matemática: {
    theme: 'Frações equivalentes',
    learning_objectives: 'Reconhecer que frações diferentes podem representar a mesma quantidade e comparar frações usando material concreto.',
    class_context: 'Turma participativa; parte dos alunos ainda confunde numerador e denominador.',
  },
  'Língua Portuguesa': {
    theme: 'Elementos da narrativa',
    learning_objectives: 'Identificar narrador, personagens, tempo, espaço e enredo em um conto curto.',
    class_context: 'Alunos leem bem em voz alta, mas têm dificuldade em produzir resumos.',
  },
  Ciências: {
    theme: 'Ciclo da água',
    learning_objectives: 'Explicar as etapas do ciclo da água e relacioná-las a fenômenos do cotidiano.',
    class_context: 'A escola tem pátio com plantas e uma pia disponível para experimentos simples.',
  },
  História: {
    theme: 'Revolução Industrial',
    learning_objectives: 'Relacionar as mudanças no trabalho durante a Revolução Industrial com o cotidiano atual.',
    class_context: 'Turma gosta de debates; há alunos com TDAH que se beneficiam de atividades curtas.',
  },
  Geografia: {
    theme: 'Leitura de mapas e escalas',
    learning_objectives: 'Ler a escala de um mapa e calcular distâncias reais entre dois pontos.',
    class_context: 'Sala com projetor; alunos têm acesso a mapas impressos do município.',
  },
}

function exampleFor(subject) {
  return (
    EXAMPLES[subject] ?? {
      theme: `Introdução a um tema central de ${subject}`,
      learning_objectives: `Compreender e aplicar um conceito fundamental de ${subject} em situações do cotidiano.`,
      class_context: 'Turma heterogênea; alguns alunos precisam de apoio visual.',
    }
  )
}

/*
 * Etapas da geração (P2.4): seguem a ordem em que a IA escreve o JSON do
 * plano, e cada seção que chega pelo stream ativa a etapa dela. Nada é
 * simulado: a etapa só avança quando a IA de fato começou aquela parte.
 */
// Tipos de plano na tela. Bimestre, trimestre e semestre são o plano de um
// período só; ano é o ano inteiro, dividido pelo calendário da escola.
const PLAN_SCOPES = [
  { value: 'aula', label: 'Aula', hint: 'Etapas e atividades' },
  { value: 'bimestre', label: 'Bimestre', hint: 'Unidades de um bimestre' },
  { value: 'trimestre', label: 'Trimestre', hint: 'Unidades de um trimestre' },
  { value: 'semestre', label: 'Semestre', hint: 'Unidades de um semestre' },
  { value: 'ano', label: 'Ano', hint: 'O ano letivo inteiro' },
]
const PERIOD_COUNT = { bimestre: 4, trimestre: 3, semestre: 2 }
const SCOPE_COPY = {
  aula: {
    title: 'Conte-nos sobre sua aula',
    sub: 'Preencha as informações básicas para que o Tuco possa criar um plano incrível para você.',
    theme: 'Assunto ou tema da aula',
  },
  ano: {
    title: 'Conte-nos sobre o ano',
    sub: 'Preencha as informações básicas para que o Tuco distribua o conteúdo pelos períodos do ano.',
    theme: 'Foco do ano',
  },
}
for (const k of Object.keys(PERIOD_COUNT)) {
  SCOPE_COPY[k] = {
    title: `Conte-nos sobre o ${k}`,
    sub: `Preencha as informações básicas para que o Tuco organize o ${k} em unidades.`,
    theme: `Foco do ${k}`,
  }
}

const GEN_STEPS_ANNUAL = [
  'Lendo disciplina, série e calendário',
  'Definindo os objetivos',
  'Selecionando competências da BNCC',
  'Distribuindo unidades e habilidades',
  'Finalizando o plano',
]
const SECTION_STEP_ANNUAL = { title: 0, summary: 0, objectives: 1, competencies: 2, periods: 3, resources: 4, notes: 4 }

const GEN_STEPS = [
  'Analisando tema e contexto',
  'Definindo objetivos de aprendizagem',
  'Selecionando habilidades da BNCC',
  'Estruturando as etapas da aula',
  'Criando avaliação e atividades',
  'Finalizando plano',
]
const SECTION_STEP = {
  title: 0,
  summary: 0,
  objectives: 1,
  competencies: 2,
  skills: 2,
  syllabus: 3,
  methodology: 3,
  stages: 3,
  resources: 4,
  assessment: 4,
  activities: 4,
  homework: 4,
  notes: 5,
}

const initialForm = {
  subject: 'Matemática',
  grade: '5º ano',
  school_stage: 'EF',
  theme: '',
  knowledge_objects: '',
  learning_objectives: '',
  class_context: '',
  duration_minutes: 50,
  duration_custom: false,
  language: 'pt-BR',
  skills: [],
  attachments: [],
  class_id: '',
  ref_file: null,
  focuses: [],
  conducts: [],
  differential: '',
  // FR-38/FR-45. scope é o tipo escolhido na tela (aula, bimestre, trimestre,
  // semestre ou ano); kind é o que a API recebe: aula ou anual (com períodos).
  scope: 'aula',
  kind: 'aula',
  base: 'zero',
  book_title: '',
  book_summary: '',
  book_file: null,
  period_number: 1,
  lessons_per_week: 2,
}

export default function WizardModal() {
  const { blocked: aiBlocked, reason: aiReason, checkCredits } = useAICredits()
  // Falta de crédito vista no clique: a IA nem é chamada.
  const [creditMsg, setCreditMsg] = useState('')
  // Trava durante a conferência: um segundo clique não dispara outra cobrança.
  const checkingRef = useRef(false)
  const confirmCredits = async (steps) => {
    if (checkingRef.current) return false
    checkingRef.current = true
    try {
      const short = await checkCredits(steps)
      setCreditMsg(short)
      return !short
    } finally {
      checkingRef.current = false
    }
  }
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
  // P2.1: perguntas da IA (key = briefing que as gerou, para não pedir de novo).
  const [clarify, setClarify] = useState({ key: null, loading: false, questions: null, failed: false })
  const [answers, setAnswers] = useState({})
  const [genDone, setGenDone] = useState(0)
  const [genActive, setGenActive] = useState(false)
  // A geração terminou em erro: a etapa 3 mostra a falha, não o progresso.
  const [genFailed, setGenFailed] = useState(false)
  const bnccRef = useRef(null)
  const genAbort = useRef(null)
  // Turmas do professor. classesState: loading → selects travados; error →
  // sem como restringir, segue com as listas completas.
  const [classes, setClasses] = useState([])
  const [classesState, setClassesState] = useState('loading')

  useEffect(() => {
    const ctrl = new AbortController()
    listClasses(ctrl.signal)
      .then((res) => {
        setClasses(bySubject(Array.isArray(res?.items) ? res.items : []))
        setClassesState('ok')
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        setClassesState('error')
      })
    return () => ctrl.abort()
  }, [])

  // Disciplinas do professor e, para a disciplina escolhida, só as séries em
  // que ele a leciona (Português no 1º ano + Matemática no 2º ano não vira
  // Português no 2º ano). null = carregando.
  const { gradeOptions, subjectOptions } = useMemo(() => {
    if (classesState === 'loading') return { gradeOptions: null, subjectOptions: null }
    if (classesState === 'error') return { gradeOptions: GRADES, subjectOptions: SUBJECTS }
    const scope = examScope(classes, { subject: form.subject, grade: form.grade }, { subjects: SUBJECTS, grades: GRADES })
    return { gradeOptions: scope.grades, subjectOptions: scope.subjects }
  }, [classes, classesState, form.subject]) // eslint-disable-line react-hooks/exhaustive-deps

  // Os valores padrão do formulário (ou a série da disciplina anterior) podem
  // não ser de nenhuma turma do professor naquela disciplina.
  useEffect(() => {
    if (gradeOptions?.length && !gradeOptions.includes(form.grade)) {
      const grade = gradeOptions[0]
      setForm((f) => {
        const school_stage = stageOfGrade(grade) || f.school_stage
        // Habilidade de outra etapa não serve: a BNCC muda de código.
        const skills = f.skills.filter((sk) => sk.code.toUpperCase().startsWith(school_stage))
        return { ...f, grade, school_stage, skills }
      })
    }
  }, [gradeOptions]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (subjectOptions?.length && !subjectOptions.includes(form.subject)) {
      setForm((f) => ({ ...f, subject: subjectOptions[0], focuses: [] }))
    }
  }, [subjectOptions]) // eslint-disable-line react-hooks/exhaustive-deps

  // Só as turmas da disciplina e série escolhidas: vincular a uma turma de
  // outra série deixaria o plano no lugar errado do relatório de cobertura.
  const classOptions = useMemo(() => {
    const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()
    return classes.filter((c) => same(c.subject, form.subject) && same(c.grade, form.grade))
  }, [classes, form.subject, form.grade])

  useEffect(() => {
    if (form.class_id && !classOptions.some((c) => c.id === form.class_id)) {
      setForm((f) => ({ ...f, class_id: '' }))
    }
  }, [classOptions]) // eslint-disable-line react-hooks/exhaustive-deps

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
          stage: form.school_stage,
          subject: form.subject,
          grade: form.grade,
          // Infantil: a etapa inteira (93 objetivos), não só os primeiros.
          limit: form.school_stage === 'EI' ? 100 : 40,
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
  }, [bnccQuery, form.subject, form.grade, form.school_stage, step])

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
    if (form.ref_file && form.kind !== 'anual' && form.base !== 'livro') {
      const okType = REF_TYPES.includes(form.ref_file.type) || /\.(pdf|png|jpe?g|webp)$/i.test(form.ref_file.name)
      if (!okType) e.ref_file = 'Envie PDF, PNG, JPEG ou WEBP.'
      else if (form.ref_file.size > MAX_BOOK_BYTES) e.ref_file = 'O arquivo passa de 12 MB.'
    }
    if (form.kind !== 'anual' && form.duration_custom) {
      const d = Number(form.duration_minutes)
      if (!Number.isInteger(d) || d < MIN_DURATION || d > MAX_DURATION) {
        e.duration = `Informe de ${MIN_DURATION} a ${MAX_DURATION} minutos.`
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
    const answered = (clarify.questions ?? [])
      .map((q, i) => {
        const a = answers[i]
        const value = a?.choice === OTHER ? a.other?.trim() : a?.choice
        return value ? `- ${q.question} ${value}` : null
      })
      .filter(Boolean)
    if (answered.length) {
      parts.push(`Respostas do professor às perguntas do Tuco:\n${answered.join('\n')}`)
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
      school_stage: form.school_stage,
      theme: form.theme.trim(),
      knowledge_objects: parts.join('\n') || undefined,
      learning_objectives: objectives || undefined,
      duration_minutes: annual ? undefined : Number(form.duration_minutes),
      methodology: form.conducts[0] || undefined,
      language: form.language,
      skills: form.skills,
      attachments: form.attachments,
      class_ids: form.class_id ? [form.class_id] : [],
      kind: form.kind,
      base: form.base,
    }
    if (fromBook) {
      payload.book_title = form.book_title.trim() || undefined
      payload.book_summary = form.book_summary.trim() || undefined
    }
    if (annual) {
      // Plano do ano: sem period_kind, a divisão é a do calendário da escola.
      if (form.scope !== 'ano') {
        payload.period_kind = form.scope
        payload.period_number = Number(form.period_number)
      }
      payload.lessons_per_week = Number(form.lessons_per_week)
    }
    return payload
  }

  const goRefine = async () => {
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
    // Confere o fluxo inteiro (perguntas + plano) antes da primeira cobrança:
    // com saldo só para as perguntas, o crédito seria gasto e o plano não sairia.
    const steps = questionsReused(buildWizardPayload()) ? [] : [{ feature: 'plano_perguntas' }]
    if (!(await confirmCredits([...steps, { feature: 'plano_gerar' }]))) return
    setStep(1)
    loadQuestions()
  }

  // Pede as perguntas uma vez por briefing. Mudou o briefing, pergunta de novo.
  const clarifyKey = (base) =>
    JSON.stringify([base.subject, base.grade, base.theme, form.knowledge_objects, form.learning_objectives, form.class_context, base.skills, base.duration_minutes])
  // Mesmo briefing de perguntas já feitas: continuar não chama a IA nem cobra.
  const questionsReused = (base) => clarify.key === clarifyKey(base) && !clarify.failed

  const loadQuestions = () => {
    const base = buildWizardPayload()
    const key = clarifyKey(base)
    if (questionsReused(base)) return
    setAnswers({})
    setClarify({ key, loading: true, questions: null, failed: false })
    clarifyPlan({ ...base, knowledge_objects: form.knowledge_objects || undefined, learning_objectives: form.learning_objectives || undefined })
      .then((res) => setClarify({ key, loading: false, questions: res?.questions ?? [], failed: false }))
      .catch(() => setClarify({ key, loading: false, questions: null, failed: true }))
  }

  const submitDifferential = () => {
    const text = chatInput.trim()
    if (!text) return
    set({ differential: text })
    setChatInput('')
  }

  const startGeneration = async () => {
    if (aiBlocked || genActive) return
    if (!(await confirmCredits([{ feature: annual ? 'plano_anual' : 'plano_gerar' }]))) return
    setStep(2)
    setGenActive(true)
    setGenFailed(false)
    setGenDone(0)
    setError(null)

    const ctrl = new AbortController()
    genAbort.current = ctrl

    // A lista anda conforme a IA escreve cada seção (stream, P2.4); a etapa
    // nunca volta, mesmo que uma seção chegue fora de ordem.
    const map = annual ? SECTION_STEP_ANNUAL : SECTION_STEP
    const onProgress = (section) => {
      const idx = map[section]
      if (idx !== undefined && !ctrl.signal.aborted) setGenDone((d) => Math.max(d, idx))
    }
    const bookFile = fromBook ? form.book_file : null
    const refFile = !annual && !fromBook ? form.ref_file : null

    try {
      const plan = await generatePlan(buildWizardPayload(), ctrl.signal, { book: bookFile, reference: refFile }, onProgress)
      if (ctrl.signal.aborted) return

      setGenDone(genSteps.length)
      await wait(320)
      navigate(`/planos/${plan.id}?novo=1`, { replace: true, state: { bnccRemoved: plan.bncc_removed ?? [] } })
    } catch (err) {
      if (err?.name === 'AbortError') return
      setError(err)
      setGenFailed(true)
      setGenActive(false)
      setGenDone(0)
    }
  }

  // A etapa ativa conta pela metade: começou, não terminou.
  const progressPct =
    genDone >= genSteps.length ? 100 : Math.min(96, Math.round(((genDone + 0.5) / genSteps.length) * 100))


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
          {step > 0 && (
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
          )}
          <div className="ac__heading">
            <h2 className="ac__title" id="ac-title">
              {form.scope === 'ano'
                ? 'Novo plano anual'
                : annual
                  ? `Novo plano do ${form.scope}`
                  : 'Novo plano de aula'}
            </h2>
            <p className="ac__step-mobile">
              Etapa {(annual && step === 2 ? 1 : step) + 1} de {steps.length} ·{' '}
              {steps[annual && step === 2 ? 1 : step]?.label}
            </p>
          </div>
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
                aria-current={on ? 'step' : undefined}
                className={`ac-stepper__item${on ? ' ac-stepper__item--on' : ''}${
                  done && !on ? ' ac-stepper__item--done' : ''
                }`}
              >
                {i > 0 && (
                  <span className="ac-stepper__sep" aria-hidden="true">
                    <span className="ac-stepper__line" />
                    <IconArrowRight />
                    <span className="ac-stepper__line" />
                  </span>
                )}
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
            // Fixo: fechando sozinho em 3 s, a etapa 3 ficava parecendo que
            // ainda gerava (QA IA-PROFESSOR A-06).
            <Banner tone="error" onClose={() => setError(null)} autoCloseMs={0}>
              {error.userMessage || error.message || 'Não foi possível gerar o plano.'}
              {/* Sem repetir: a mensagem de IA indisponível já diz "Tente novamente". */}
              {error.retryable && !/tent(e|ar) novamente/i.test(error.userMessage || error.message || '') && ' Você pode tentar novamente.'}
            </Banner>
          )}

          {step === 0 && (
            <BriefingStep
              form={form}
              set={set}
              gradeOptions={gradeOptions}
              subjectOptions={subjectOptions}
              classes={classes}
              classOptions={classOptions}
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
              clarify={clarify}
              answers={answers}
              setAnswer={(i, patch) => setAnswers((a) => ({ ...a, [i]: { ...a[i], ...patch } }))}
              chatInput={chatInput}
              setChatInput={setChatInput}
              onSubmitDifferential={submitDifferential}
            />
          )}

          {step === 2 && (
            <GenerateStep done={genDone} pct={progressPct} waiting={genActive} failed={genFailed} steps={genSteps}
              invalidTheme={error?.details?.some?.((d) => d?.field === 'theme' && d?.reason === 'not_a_topic')} />
          )}
        </div>

        {(step < 2 || (step === 2 && !genActive)) && (
          <footer className="ac__foot">
            {step === 0 ? (
              <>
                <button type="button" className="btn btn--secondary" onClick={close}>
                  Salvar rascunho
                </button>
                {aiBlocked && <span className="ai-quota-hint">{aiReason === 'teacher' ? 'Você atingiu o seu limite mensal de IA.' : 'A cota de IA da escola acabou este mês.'}</span>}
                {!aiBlocked && creditMsg && <span className="ai-quota-hint" role="alert">{creditMsg}</span>}
                {annual ? (
                  <AICost feature="plano_anual" className="ai-cost--push" />
                ) : (
                  <AICost
                    feature="plano_perguntas"
                    next="plano_gerar"
                    charged={!questionsReused(buildWizardPayload())}
                    className="ai-cost--push"
                  />
                )}
                <button type="button" className="btn btn--primary" onClick={goRefine} disabled={aiBlocked}>
                  {annual ? 'Gerar plano' : 'Avançar para o Tuco'}
                  <IconArrowRight />
                </button>
              </>
            ) : step === 1 ? (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => { setCreditMsg(''); setStep(0) }}>
                  <IconChevronLeft /> Voltar ao briefing
                </button>
                {!aiBlocked && creditMsg && <span className="ai-quota-hint" role="alert">{creditMsg}</span>}
                <AICost feature="plano_gerar" className="ai-cost--push" />
                <button
                  type="button"
                  className="btn btn--primary"
                  onClick={startGeneration}
                  disabled={
                    aiBlocked ||
                    form.conducts.length === 0 ||
                    clarify.loading ||
                    // O foco fixo só existe no modo de reserva (a IA não perguntou).
                    (clarify.failed && form.focuses.length === 0)
                  }
                >
                  Gerar plano de aula
                  <IconSparkles />
                </button>
              </>
            ) : (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => { setCreditMsg(''); setStep(annual ? 0 : 1) }}>
                  {annual ? 'Voltar ao briefing' : 'Voltar ao refinamento'}
                </button>
                {!aiBlocked && creditMsg && <span className="ai-quota-hint" role="alert">{creditMsg}</span>}
                <AICost feature={annual ? 'plano_anual' : 'plano_gerar'} className="ai-cost--push" />
                <button type="button" className="btn btn--primary" onClick={startGeneration} disabled={aiBlocked}>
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
  classes,
  classOptions,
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
      <div className="ac-hello">
        <Tuco className="ac-hello__img" />
        <div className="ac-hello__text">
          <p className="ac-hello__name">Tuco</p>
          <p className="ac-hello__msg">
            {form.scope === 'aula'
              ? 'Olá! Me conte o básico e eu preparo o rascunho pedagógico. Você pode refinar tudo depois.'
              : SCOPE_COPY[form.scope].sub}
          </p>
        </div>
        {!annual && !fromBook && (
          <button
            type="button"
            className="btn btn--ghost ac-hello__action"
            onClick={() => set({ ...exampleFor(form.subject) })}
          >
            Preencher exemplo
          </button>
        )}
      </div>

      <div className="ac-cols">
      <div className="ac-col">
        <div className="ac-choice" role="group" aria-label="Como criar o plano">
          <ChoiceGroup
            label="Tipo de plano"
            value={form.scope}
            onChange={(scope) => set({ scope, kind: scope === 'aula' ? 'aula' : 'anual', period_number: 1 })}
            options={PLAN_SCOPES}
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

        {fromBook && <BookFields form={form} set={set} showErrors={showErrors} errors={errors} />}

        <label className="ac-field">
          <span className="ac-field__label">
            {SCOPE_COPY[form.scope].theme}{' '}
            {themeRequired ? <em>*</em> : <span className="ac-field__opt">opcional</span>}
          </span>
          <input
            className="input"
            value={form.theme}
            onChange={(e) => set({ theme: e.target.value })}
            placeholder={annual ? 'Ex.: Resolução de problemas com números racionais' : 'Ex.: Frações Equivalentes'}
            autoFocus={!fromBook && window.matchMedia('(min-width: 640px)').matches}
          />
          {showErrors && errors.theme && (
            <span className="ac-field__error">{errors.theme}</span>
          )}
        </label>

        <ChoiceGroup
          className="ac-stage"
          label="Etapa de ensino"
          value={form.school_stage}
          onChange={(stage) => {
            if (stage === form.school_stage) return
            const grades = gradesForStage(stage, gradeOptions ?? GRADES)
            // Habilidade de outra etapa não serve: a BNCC muda de código.
            set({
              school_stage: stage,
              grade: grades.includes(form.grade) ? form.grade : grades[0] ?? '',
              skills: form.skills.filter((sk) => sk.code.toUpperCase().startsWith(stage)),
            })
          }}
          options={stagesFor(gradeOptions ?? GRADES)}
        />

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
              {(gradeOptions ? gradesForStage(form.school_stage, gradeOptions) : [form.grade]).map((g) => (
                <option key={g} value={g}>
                  {g}
                </option>
              ))}
            </select>
            {showErrors && errors.grade && (
              <span className="ac-field__error">{errors.grade}</span>
            )}
          </label>
          {annual && form.scope === 'ano' ? (
            <div className="ac-field">
              <span className="ac-field__label">Divisão do ano</span>
              <span className="ac-field__static">Calendário da escola</span>
              <span className="ac-field__hint">Bimestres ou trimestres, como a coordenação cadastrou.</span>
            </div>
          ) : annual ? (
            <label className="ac-field">
              <span className="ac-field__label">Qual {form.scope}</span>
              <select
                className="select"
                value={form.period_number}
                onChange={(e) => set({ period_number: Number(e.target.value) })}
              >
                {Array.from({ length: PERIOD_COUNT[form.scope] }, (_, i) => (
                  <option key={i + 1} value={i + 1}>
                    {i + 1}º {form.scope}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <label className="ac-field">
              <span className="ac-field__label">Duração da aula</span>
              <select
                className="select"
                value={form.duration_custom ? 'custom' : form.duration_minutes}
                onChange={(e) =>
                  e.target.value === 'custom'
                    ? set({ duration_custom: true })
                    : set({ duration_custom: false, duration_minutes: Number(e.target.value) })
                }
              >
                {DURATIONS.map((d) => (
                  <option key={d.value} value={d.value}>
                    {d.label}
                  </option>
                ))}
                <option value="custom">Outra…</option>
              </select>
              {form.duration_custom && (
                <span className="ac-duration">
                  <input
                    className="input"
                    type="number"
                    min={MIN_DURATION}
                    max={MAX_DURATION}
                    step={5}
                    aria-label="Duração em minutos"
                    value={form.duration_minutes}
                    onChange={(e) => set({ duration_minutes: e.target.value === '' ? '' : Number(e.target.value) })}
                  />
                  <span>min</span>
                </span>
              )}
              {showErrors && errors.duration && <span className="ac-field__error">{errors.duration}</span>}
            </label>
          )}
        </div>

        {classes.length > 0 && (
          <label className="ac-field">
            <span className="ac-field__label">
              Turma <span className="ac-field__opt">opcional</span>
            </span>
            <select
              className="select"
              value={form.class_id}
              onChange={(e) => set({ class_id: e.target.value })}
              disabled={classOptions.length === 0}
            >
              <option value="">
                {classOptions.length === 0 ? `Nenhuma turma de ${form.subject} no ${form.grade}` : 'Sem turma'}
              </option>
              {classOptions.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
            <span className="ac-field__hint">
              O plano entra no filtro e no relatório de cobertura BNCC da turma. Depois de aprovado,
              os alunos da turma também o veem.
            </span>
          </label>
        )}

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

      </div>

      <div className="ac-col">
        <label className="ac-field">
          <span className="ac-field__label">
            Objetivos de aprendizagem <span className="ac-field__opt">opcional</span>
          </span>
          <textarea
            className="textarea"
            value={form.learning_objectives}
            onChange={(e) => set({ learning_objectives: e.target.value })}
            placeholder={annual ? 'O que o aluno deve ser capaz de fazer ao final do ano' : 'O que o aluno deve ser capaz de fazer ao final da aula'}
            rows={3}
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

        {!annual && !fromBook && (
          <div className="ac-field">
            <span className="ac-field__label">
              Material de referência <span className="ac-field__opt">opcional</span>
            </span>
            {form.ref_file ? (
              <div className="ac-ref">
                <span className="ac-ref__name">{form.ref_file.name}</span>
                <span className="ac-ref__size">{Math.max(1, Math.round(form.ref_file.size / 1024))} KB</span>
                <button type="button" className="ac-ref__remove" onClick={() => set({ ref_file: null })} aria-label="Remover material de referência">
                  <IconTrash />
                </button>
              </div>
            ) : (
              <label className="ac-ref ac-ref--pick">
                <input
                  type="file"
                  accept=".pdf,.png,.jpg,.jpeg,.webp,application/pdf,image/png,image/jpeg,image/webp"
                  onChange={(e) => set({ ref_file: e.target.files?.[0] ?? null })}
                />
                <IconPlus /> Anexar PDF ou imagem (lista de exercícios, página do livro…)
              </label>
            )}
            <span className="ac-field__hint">A IA usa o arquivo como base do plano. Ele não fica guardado. Até 12 MB.</span>
            {showErrors && errors.ref_file && <span className="ac-field__error">{errors.ref_file}</span>}
          </div>
        )}

        <details className="ac-adv">
          <summary className="ac-adv__summary">
            <IconChevronRight className="ac-adv__chev" />
            <span className="ac-adv__title">Configurações avançadas</span>
            <span className="ac-adv__hint">A IA preenche o que ficar vazio</span>
          </summary>
          <div className="ac-adv__body">
        <label className="ac-field">
          <span className="ac-field__label">
            Objetos de conhecimento <span className="ac-field__opt">opcional</span>
          </span>
          <textarea
            className="textarea"
            value={form.knowledge_objects}
            onChange={(e) => set({ knowledge_objects: e.target.value })}
            placeholder="Conteúdos e tópicos a abordar"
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
              placeholder="Ex.: projetor, tablets, laboratório"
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
              {form.school_stage === 'EI' && (
                <span className="wz-bncc__scope">
                  Educação Infantil: todos os objetivos da etapa, começando pelo grupo etário da série.
                </span>
              )}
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
        </div>
          </div>
        </details>
      </div>
      </div>
    </div>
  )
}

function RefineStep({ form, set, clarify, answers, setAnswer, chatInput, setChatInput, onSubmitDifferential }) {
  // Com perguntas da IA (ou sem nenhuma), a metodologia aparece logo; no modo
  // de reserva (a IA falhou), depois do foco, como antes.
  const aiMode = !clarify.failed
  const showMethods = aiMode ? !clarify.loading : form.focuses.length > 0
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

        {aiMode && clarify.loading && (
          <div className="ac-chat__block">
            <p className="ac-chat__hint ac-clarify__loading">
              <Spinner /> Lendo seu pedido para ver se falta alguma informação…
            </p>
          </div>
        )}

        {aiMode && !clarify.loading && (clarify.questions ?? []).length === 0 && (
          <div className="ac-chat__block">
            <p className="ac-chat__hint">Seu pedido já está bem completo — nenhuma pergunta por aqui.</p>
          </div>
        )}

        {aiMode &&
          (clarify.questions ?? []).map((q, i) => {
            const a = answers[i] ?? {}
            return (
              <div className="ac-chat__block" key={q.question}>
                <p className="ac-chat__q">{q.question}</p>
                <div className="ac-choices">
                  {[...q.options, OTHER].map((opt) => (
                    <button
                      key={opt}
                      type="button"
                      className={`ac-choice${a.choice === opt ? ' ac-choice--on' : ''}`}
                      aria-pressed={a.choice === opt}
                      onClick={() => setAnswer(i, { choice: a.choice === opt ? '' : opt })}
                    >
                      {opt}
                    </button>
                  ))}
                </div>
                {a.choice === OTHER && (
                  <input
                    className="input ac-clarify__other"
                    value={a.other ?? ''}
                    onChange={(e) => setAnswer(i, { other: e.target.value })}
                    placeholder="Escreva sua resposta"
                    aria-label={`Outra resposta para: ${q.question}`}
                    autoFocus
                  />
                )}
              </div>
            )
          })}

        {!aiMode && (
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
        )}

        {showMethods && (
          <div className="ac-chat__block">
            <p className="ac-chat__q">Perfeito! Como você prefere conduzir a aula?</p>
            <p className="ac-chat__hint">Você pode selecionar mais de uma opção.</p>
            <div className="ac-choices">
              {CONDUCT_OPTIONS.map((opt) => (
                <button
                  key={opt.label}
                  type="button"
                  className={`ac-choice ac-choice--method${
                    form.conducts.includes(opt.methodology) ? ' ac-choice--on' : ''
                  }`}
                  aria-pressed={form.conducts.includes(opt.methodology)}
                  onClick={() => toggleConduct(opt.methodology)}
                >
                  <span className="ac-choice__label">{opt.label}</span>
                  <span className="ac-choice__hint">{opt.hint}</span>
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

function GenerateStep({ done, pct, waiting, failed = false, steps = GEN_STEPS, invalidTheme = false }) {
  if (failed) {
    return (
      <div className="ac-gen" data-testid="wizard-gen-failed">
        <div className="ac-gen__main">
          <h3 className="ac-gen__title">Não foi possível gerar o plano</h3>
          {/* Assunto que não é tema de aula (QA IA-PROFESSOR A-44): tentar de
              novo daria o mesmo resultado; o caminho é corrigir o assunto. */}
          <p className="ac-gen__sub">
            {invalidTheme
              ? 'O assunto informado não é um tema de aula. Nenhum crédito foi descontado. Volte ao briefing e escreva o conteúdo que a aula vai trabalhar.'
              : 'O Tuco não conseguiu montar um plano completo desta vez. Nenhum crédito foi descontado. Use Tentar novamente ou volte ao refinamento para ajustar o pedido.'}
          </p>
        </div>
        <aside className="ac-gen__tip">
          <Tuco className="ac-gen__mascot" />
        </aside>
      </div>
    )
  }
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
            ? 'A lista acompanha a IA em tempo real: cada etapa acende quando ela começa a escrever aquela parte do plano.'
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
function ChoiceGroup({ label, value, onChange, options, className = '' }) {
  const id = useId()
  const current = options.find((o) => o.value === value)
  return (
    <div className={`ac-field ac-choice__group ${className}`.trim()}>
      <label className="ac-field__label" htmlFor={id}>
        {label}
      </label>
      <select
        id={id}
        className="select"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        aria-describedby={current?.hint ? `${id}-hint` : undefined}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {current?.hint && (
        <span className="ac-field__hint" id={`${id}-hint`}>
          {current.hint}
        </span>
      )}
    </div>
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
