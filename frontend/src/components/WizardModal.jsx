import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { generatePlan } from '../api/lessonPlans.js'
import { Banner, Spinner } from './ui.jsx'
import {
  IconArrowRight,
  IconBookText,
  IconChevronLeft,
  IconClose,
  IconColumn,
  IconDots,
  IconFlask,
  IconGlobe,
  IconLanguage,
  IconMath,
  IconPalette,
  IconPlanAi,
  IconSparkles,
} from './icons/Icons.jsx'
import './WizardModal.css'

/**
 * Wizard de criação — PRD §7, em modal de quatro abas.
 *
 * O PRD descreve nove etapas, uma por campo. Agrupamos em quatro porque uma
 * etapa por campo faz o professor clicar oito vezes para digitar oito coisas; os
 * campos foram reunidos por decisão que o professor toma junto (que aula é,
 * sobre o quê, como conduzir, revisar).
 */

const SUBJECTS = [
  { value: 'Matemática', Icon: IconMath, tone: 'violet' },
  { value: 'Português', Icon: IconBookText, tone: 'teal' },
  { value: 'História', Icon: IconColumn, tone: 'amber' },
  { value: 'Ciências', Icon: IconFlask, tone: 'green' },
  { value: 'Geografia', Icon: IconGlobe, tone: 'pink' },
  { value: 'Inglês', Icon: IconLanguage, tone: 'indigo' },
  { value: 'Arte', Icon: IconPalette, tone: 'violet' },
  { value: '__outra', Icon: IconDots, tone: 'neutral', label: 'Outra' },
]

const GRADES = [
  '1º ano', '2º ano', '3º ano', '4º ano', '5º ano',
  '6º ano', '7º ano', '8º ano', '9º ano',
  '1º ano EM', '2º ano EM', '3º ano EM',
]

const DURATIONS = [
  { value: 50, label: '1 aula', hint: '50 minutos' },
  { value: 100, label: '2 aulas', hint: '100 minutos' },
  { value: 150, label: '3 aulas', hint: '150 minutos' },
  { value: 200, label: '4 aulas', hint: '200 minutos' },
]

const METHODOLOGIES = [
  { value: 'aula_expositiva', label: 'Aula expositiva' },
  { value: 'sala_invertida', label: 'Sala invertida' },
  { value: 'abp', label: 'Projetos' },
  { value: 'gamificacao', label: 'Gamificação' },
  { value: 'ensino_hibrido', label: 'Ensino híbrido' },
]

const LEVELS = [
  { value: 'muito_abaixo', label: 'Muito abaixo' },
  { value: 'abaixo', label: 'Abaixo' },
  { value: 'adequado', label: 'Adequado' },
  { value: 'acima', label: 'Acima' },
]

const RESOURCES = [
  { value: 'projetor', label: 'Projetor' },
  { value: 'computador', label: 'Computador' },
  { value: 'tablets', label: 'Tablets' },
  { value: 'internet', label: 'Internet' },
  { value: 'laboratorio', label: 'Laboratório' },
  { value: 'material_impresso', label: 'Material impresso' },
]

const TABS = ['Aula', 'Tema', 'Personalização', 'Revisar']

const initialForm = {
  subject: '',
  grade: '',
  theme: '',
  objective: '',
  duration_minutes: 50,
  methodology: 'aula_expositiva',
  class_level: 'adequado',
  resources: [],
}

export default function WizardModal() {
  const navigate = useNavigate()
  const [tab, setTab] = useState(0)
  const [form, setForm] = useState(initialForm)
  const [otherSubject, setOtherSubject] = useState(false)
  const [generating, setGenerating] = useState(false)
  const [error, setError] = useState(null)
  const [showErrors, setShowErrors] = useState(false)

  const close = () => navigate('/planos')
  const set = (patch) => setForm((f) => ({ ...f, ...patch }))

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape' && !generating) close()
    }
    document.addEventListener('keydown', onKey)
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = previous
    }
  }, [generating]) // eslint-disable-line react-hooks/exhaustive-deps

  /** Só disciplina, série e tema são obrigatórios (FR-04). */
  const errors = useMemo(() => {
    const e = {}
    if (!form.subject.trim()) e.subject = 'Escolha a disciplina.'
    if (!form.grade.trim()) e.grade = 'Escolha o ano ou a série.'
    if (!form.theme.trim()) e.theme = 'Informe o tema da aula.'
    return e
  }, [form])

  const tabInvalid = [
    Boolean(errors.subject || errors.grade),
    Boolean(errors.theme),
    false,
    Object.keys(errors).length > 0,
  ]

  const isLast = tab === TABS.length - 1

  const next = () => {
    if (tabInvalid[tab]) {
      setShowErrors(true)
      return
    }
    setShowErrors(false)
    setTab((t) => Math.min(t + 1, TABS.length - 1))
  }

  const back = () => {
    setShowErrors(false)
    setTab((t) => t - 1)
  }

  const create = async () => {
    if (Object.keys(errors).length > 0) {
      setShowErrors(true)
      setTab(errors.theme && !errors.subject && !errors.grade ? 1 : 0)
      return
    }
    setGenerating(true)
    setError(null)
    try {
      const plan = await generatePlan(form)
      navigate(`/planos/${plan.id}?novo=1`, { replace: true })
    } catch (err) {
      setError(err)
    } finally {
      setGenerating(false)
    }
  }

  const progress = ((tab + 1) / TABS.length) * 100

  return (
    <div
      className="wz-overlay"
      onMouseDown={(e) => e.target === e.currentTarget && !generating && close()}
    >
      <div className="wz" role="dialog" aria-modal="true" aria-labelledby="wz-title">
        {/* ------------------------------------------------------ topo ---- */}
        <header className="wz__head">
          {tab > 0 && (
            <button type="button" className="wz__back" onClick={back} aria-label="Voltar">
              <IconChevronLeft />
            </button>
          )}
          <span className="wz__logo">
            <IconPlanAi />
          </span>
          <h2 className="wz__title" id="wz-title">
            Novo plano de aula
          </h2>
          <button type="button" className="wz__close" onClick={close} aria-label="Fechar">
            <IconClose />
          </button>
        </header>

        {/* ------------------------------------------------------ abas ---- */}
        <nav className="wz__tabs" aria-label="Etapas">
          {TABS.map((label, i) => (
            <button
              key={label}
              type="button"
              className={`wz__tab${i === tab ? ' wz__tab--on' : ''}`}
              // Só permite voltar: avançar tem de passar pela validação.
              disabled={i > tab}
              onClick={() => setTab(i)}
              aria-current={i === tab ? 'step' : undefined}
            >
              {label}
            </button>
          ))}
        </nav>
        <div className="wz__progress">
          <span className="wz__progress-fill" style={{ width: `${progress}%` }} />
        </div>

        {/* --------------------------------------------------- conteúdo --- */}
        <div className="wz__body">
          {tab === 0 && (
            <>
              <Group label="Qual disciplina?" required error={showErrors && errors.subject}>
                <div className="wz__grid">
                  {SUBJECTS.map(({ value, Icon, tone, label }) => {
                    const isOther = value === '__outra'
                    const on = isOther ? otherSubject : form.subject === value && !otherSubject
                    return (
                      <button
                        key={value}
                        type="button"
                        className={`wz-card${on ? ' wz-card--on' : ''}`}
                        onClick={() => {
                          setOtherSubject(isOther)
                          set({ subject: isOther ? '' : value })
                        }}
                      >
                        <span className={`wz-card__icon wz-card__icon--${tone}`}>
                          <Icon />
                        </span>
                        <strong>{label ?? value}</strong>
                      </button>
                    )
                  })}
                </div>
                {otherSubject && (
                  <input
                    className="input wz__other"
                    value={form.subject}
                    onChange={(e) => set({ subject: e.target.value })}
                    placeholder="Ex.: Educação Física"
                    autoFocus
                  />
                )}
              </Group>

              <Group label="Para qual ano ou série?" required error={showErrors && errors.grade}>
                <div className="wz__pills">
                  {GRADES.map((grade) => (
                    <button
                      key={grade}
                      type="button"
                      className={`wz-pill${form.grade === grade ? ' wz-pill--on' : ''}`}
                      onClick={() => set({ grade })}
                    >
                      {grade}
                    </button>
                  ))}
                </div>
              </Group>
            </>
          )}

          {tab === 1 && (
            <>
              <Group
                label="Qual o tema da aula?"
                required
                hint="Seja específico — é o que mais influencia a qualidade do plano."
                error={showErrors && errors.theme}
              >
                <input
                  className="input"
                  value={form.theme}
                  onChange={(e) => set({ theme: e.target.value })}
                  placeholder="Ex.: Frações equivalentes"
                  autoFocus
                />
              </Group>

              <Group
                label="Objetivo da aula"
                hint="Opcional. Se preencher, a IA organiza o plano em torno disso."
              >
                <textarea
                  className="textarea"
                  value={form.objective}
                  onChange={(e) => set({ objective: e.target.value })}
                  placeholder="Ex.: Que os alunos saibam somar frações com denominadores diferentes"
                />
              </Group>

              <div className="wz__info">
                <IconSparkles />
                <span>
                  A IA sempre inclui competências e habilidades da BNCC compatíveis com a
                  disciplina e o ano escolhidos.
                </span>
              </div>
            </>
          )}

          {tab === 2 && (
            <>
              <Group label="Carga horária">
                <div className="wz__grid wz__grid--four">
                  {DURATIONS.map((d) => (
                    <button
                      key={d.value}
                      type="button"
                      className={`wz-card wz-card--plain${
                        form.duration_minutes === d.value ? ' wz-card--on' : ''
                      }`}
                      onClick={() => set({ duration_minutes: d.value })}
                    >
                      <strong>{d.label}</strong>
                      <span>{d.hint}</span>
                    </button>
                  ))}
                </div>
              </Group>

              <div className="wz__two">
                <Group label="Metodologia">
                  <select
                    className="select"
                    value={form.methodology}
                    onChange={(e) => set({ methodology: e.target.value })}
                  >
                    {METHODOLOGIES.map((m) => (
                      <option key={m.value} value={m.value}>
                        {m.label}
                      </option>
                    ))}
                  </select>
                </Group>

                <Group label="Nível da turma">
                  <select
                    className="select"
                    value={form.class_level}
                    onChange={(e) => set({ class_level: e.target.value })}
                  >
                    {LEVELS.map((l) => (
                      <option key={l.value} value={l.value}>
                        {l.label}
                      </option>
                    ))}
                  </select>
                </Group>
              </div>

              <Group
                label="Recursos disponíveis"
                hint="A IA só sugere atividades compatíveis. Nada marcado? Ela planeja sem tecnologia."
              >
                <div className="wz__toggles">
                  {RESOURCES.map((r) => {
                    const on = form.resources.includes(r.value)
                    return (
                      <button
                        key={r.value}
                        type="button"
                        className="wz-toggle"
                        role="switch"
                        aria-checked={on}
                        onClick={() =>
                          set({
                            resources: on
                              ? form.resources.filter((v) => v !== r.value)
                              : [...form.resources, r.value],
                          })
                        }
                      >
                        <span className="wz-toggle__track" aria-hidden="true">
                          <span className="wz-toggle__knob" />
                        </span>
                        {r.label}
                      </button>
                    )
                  })}
                </div>
              </Group>
            </>
          )}

          {tab === 3 && (
            <>
              {error && (
                <Banner tone="error" onClose={() => setError(null)}>
                  {error.userMessage}
                  {error.retryable && ' Você pode tentar novamente.'}
                </Banner>
              )}

              <Group label="Revise antes de criar">
                <dl className="wz__review">
                  {[
                    ['Disciplina', form.subject || '—'],
                    ['Ano / Série', form.grade || '—'],
                    ['Tema', form.theme || '—'],
                    ['Objetivo', form.objective || 'não informado'],
                    ['Carga horária', `${form.duration_minutes} minutos`],
                    ['Metodologia', METHODOLOGIES.find((m) => m.value === form.methodology)?.label],
                    ['Nível da turma', LEVELS.find((l) => l.value === form.class_level)?.label],
                    [
                      'Recursos',
                      form.resources.length
                        ? form.resources
                            .map((v) => RESOURCES.find((r) => r.value === v)?.label)
                            .join(', ')
                        : 'nenhum informado',
                    ],
                  ].map(([label, value]) => (
                    <div key={label}>
                      <dt>{label}</dt>
                      <dd>{value}</dd>
                    </div>
                  ))}
                </dl>
              </Group>

              <div className="wz__info">
                <IconSparkles />
                <span>
                  Criamos um rascunho completo, alinhado à BNCC. Você revisa e edita tudo
                  depois — nada é publicado automaticamente.
                </span>
              </div>
            </>
          )}
        </div>

        {/* ---------------------------------------------------- rodapé ---- */}
        <footer className="wz__foot">
          <button
            type="button"
            className="wz__cta"
            onClick={isLast ? create : next}
            disabled={generating}
          >
            {generating ? (
              <>
                <Spinner /> Criando plano…
              </>
            ) : isLast ? (
              <>
                <IconSparkles /> Criar com IA
              </>
            ) : (
              <>
                Próximo <IconArrowRight />
              </>
            )}
          </button>
        </footer>
      </div>
    </div>
  )
}

function Group({ label, hint, required, error, children }) {
  return (
    <div className="wz-group">
      <span className="wz-group__label">
        {label}
        {required && <em aria-hidden="true"> *</em>}
      </span>
      {hint && <span className="wz-group__hint">{hint}</span>}
      {children}
      {error && (
        <span className="wz-group__error" role="alert">
          {error}
        </span>
      )}
    </div>
  )
}
