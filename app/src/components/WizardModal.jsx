import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { request } from '../api/client.js'
import Tuco from './Tuco.jsx'
import { IconArrowRight, IconChevronLeft, IconChevronRight, IconClose, IconPlus, IconSparkles, IconTrash } from './icons/Icons.jsx'
import { Spinner } from './ui.jsx'
import { ALL_GRADES, gradesForStage, stageOfGrade, stagesFor } from '../lib/schoolStage.js'
import {
  WIZARD_DURATIONS,
  WIZARD_SCOPES,
  WIZARD_STEPS,
  WIZARD_SUBJECTS,
  wizardCanAdvance,
  wizardExample,
  wizardFileError,
  wizardGenerateBody,
} from '../lib/wizard.js'
import './WizardModal.css'

const GEN_STEPS = ['Objetivos', 'Habilidades BNCC', 'Roteiro da aula', 'Avaliação', 'Materiais']
const LANGUAGES = [
  { value: 'pt-BR', label: 'Português do Brasil' },
  { value: 'en', label: 'English' },
  { value: 'es', label: 'Español' },
]

const blankForm = {
  theme: '',
  subject: 'Matemática',
  grade: '5º ano',
  school_stage: 'EF',
  duration: 50,
  duration_custom: false,
  methodology: '',
  class_id: '',
  answers: [],
  scope: 'aula',
  base: 'zero',
  learning_objectives: '',
  class_context: '',
  knowledge_objects: '',
  language: 'pt-BR',
  skills: [],
  attachments: [],
  ref_file: null,
  book_title: '',
  book_summary: '',
  book_file: null,
}

function ChoiceGroup({ label, value, onChange, options, className = '' }) {
  const current = options.find((item) => item.value === value)
  return (
    <label className={`ac-field ac-choice__group ${className}`.trim()}>
      <span className="ac-field__label">{label}</span>
      <select className="select" value={value} onChange={(e) => onChange(e.target.value)}>
        {options.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
      </select>
      {current?.hint ? <span className="ac-field__hint">{current.hint}</span> : null}
    </label>
  )
}

/** Criação assistida do plano: Briefing → Alinhamento com o Tuco → Geração. */
export default function WizardModal({ onClose }) {
  const navigate = useNavigate()
  const [step, setStep] = useState(0)
  const [form, setForm] = useState(blankForm)
  const [questions, setQuestions] = useState([])
  const [classes, setClasses] = useState([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showErrors, setShowErrors] = useState(false)
  const [resourceDraft, setResourceDraft] = useState('')
  const [bnccOpen, setBnccOpen] = useState(false)
  const [bnccQuery, setBnccQuery] = useState('')
  const [bnccHits, setBnccHits] = useState([])
  const [bnccLoading, setBnccLoading] = useState(false)
  const [credits, setCredits] = useState(null)
  const set = (patch) => setForm((current) => ({ ...current, ...patch }))
  const stages = stagesFor(ALL_GRADES)
  const grades = gradesForStage(form.school_stage, ALL_GRADES)
  const annual = form.scope !== 'aula'
  const fromBook = form.base === 'livro'
  const remaining = credits ? Math.max(Number(credits.quota ?? 0) - Number(credits.used ?? 0), 0) : null
  const quotaGone = Boolean(credits && credits.mode === 'active' && remaining === 0)
  const classOptions = useMemo(
    () => classes.filter((item) => (!item.subject || item.subject === form.subject) && (!item.grade || item.grade === form.grade)),
    [classes, form.subject, form.grade],
  )

  useEffect(() => {
    request('/v1/classes').then((data) => setClasses(data.items ?? [])).catch(() => setClasses([]))
    request('/v1/ai/credits').then(setCredits).catch(() => setCredits(null))
  }, [])

  useEffect(() => {
    if (!bnccOpen) return undefined
    let cancelled = false
    setBnccLoading(true)
    const params = new URLSearchParams({ q: bnccQuery, subject: form.subject, grade: form.grade })
    request(`/v1/bncc/skills?${params}`)
      .then((data) => { if (!cancelled) setBnccHits(data.items ?? []) })
      .catch(() => { if (!cancelled) setBnccHits([]) })
      .finally(() => { if (!cancelled) setBnccLoading(false) })
    return () => { cancelled = true }
  }, [bnccOpen, bnccQuery, form.subject, form.grade])

  function addResource() {
    const name = resourceDraft.trim()
    if (!name) return
    set({ attachments: [...form.attachments, { name }] })
    setResourceDraft('')
  }

  function toggleSkill(skill) {
    const on = form.skills.some((item) => item.code === skill.code)
    set({ skills: on ? form.skills.filter((item) => item.code !== skill.code) : [...form.skills, skill] })
  }

  async function clarify() {
    setShowErrors(true)
    const fileError = wizardFileError(form.ref_file) || wizardFileError(form.book_file)
    if (fileError) {
      setError(fileError)
      return
    }
    if (!wizardCanAdvance(0, form)) {
      setError(fromBook ? 'Cole o resumo do livro ou envie o PDF.' : 'Informe o tema, a disciplina e a série.')
      return
    }
    if (annual) {
      setError('O plano de bimestre, trimestre, semestre ou ano ainda não está disponível.')
      return
    }
    setBusy(true)
    setError('')
    try {
      const body = wizardGenerateBody(form)
      const data = await request('/v1/lesson-plans/clarify', { method: 'POST', body })
      const list = data.questions ?? []
      setQuestions(list)
      set({ answers: list.map(() => '') })
      setStep(1)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function attachClass(plan) {
    if (!form.class_id || !plan?.id) return plan
    return request(`/v1/lesson-plans/${plan.id}`, {
      method: 'PATCH',
      body: {
        title: plan.title,
        subject: plan.subject,
        grade: plan.grade,
        class_ids: [form.class_id],
        duration_minutes: plan.duration_minutes,
        content: plan.content,
      },
    })
  }

  async function generate() {
    setBusy(true)
    setError('')
    setStep(2)
    try {
      const plan = await attachClass(await request('/v1/lesson-plans/generate', { method: 'POST', body: wizardGenerateBody(form) }))
      navigate(`/planos/${plan.id}`)
    } catch (err) {
      setError(err.message)
      setStep(1)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="wz-overlay" onMouseDown={(event) => event.target === event.currentTarget && !busy && onClose()}>
      <div className="ac" role="dialog" aria-modal="true" aria-labelledby="ac-title">
        <header className="ac__head">
          {step > 0 ? (
            <button type="button" className="ac__back" onClick={() => setStep((current) => Math.max(0, current - 1))} aria-label="Voltar">
              <IconChevronLeft />
            </button>
          ) : null}
          <div className="ac__heading">
            <h2 className="ac__title" id="ac-title">{annual ? (form.scope === 'ano' ? 'Novo plano anual' : `Novo plano do ${form.scope}`) : 'Novo plano de aula'}</h2>
            <p className="ac__step-mobile">Etapa {step + 1} de {WIZARD_STEPS.length} · {WIZARD_STEPS[step].label}</p>
          </div>
          <button type="button" className="ac__close" onClick={onClose} aria-label="Fechar">
            <IconClose />
          </button>
        </header>

        <nav className="ac-stepper" aria-label="Etapas da criação">
          {WIZARD_STEPS.map((item, index) => (
            <div
              key={item.id}
              aria-current={index === step ? 'step' : undefined}
              className={`ac-stepper__item${index === step ? ' ac-stepper__item--on' : ''}${index < step ? ' ac-stepper__item--done' : ''}`}
            >
              {index > 0 ? (
                <span className="ac-stepper__sep" aria-hidden="true">
                  <span className="ac-stepper__line" />
                  <IconArrowRight />
                  <span className="ac-stepper__line" />
                </span>
              ) : null}
              <span className="ac-stepper__dot" aria-hidden="true">{index < step ? '✓' : index + 1}</span>
              <span className="ac-stepper__label">{item.label}</span>
            </div>
          ))}
        </nav>

        <div className="ac__body">
          {error ? <p className="ac-field__error" role="alert">{error}</p> : null}

          {step === 0 ? (
            <div className="ac-brief">
              <div className="ac-hello">
                <Tuco className="ac-hello__img" />
                <div className="ac-hello__text">
                  <p className="ac-hello__name">Tuco</p>
                  <p className="ac-hello__msg">Olá! Me conte o básico e eu preparo o rascunho pedagógico. Você pode refinar tudo depois.</p>
                </div>
                {!annual && !fromBook ? (
                  <button type="button" className="btn btn--ghost ac-hello__action" onClick={() => set(wizardExample(form.subject))}>
                    Preencher exemplo
                  </button>
                ) : null}
              </div>

              <div className="ac-cols">
                <div className="ac-col">
                  <div className="ac-choice" role="group" aria-label="Como criar o plano">
                    <ChoiceGroup
                      label="Tipo de plano"
                      value={form.scope}
                      onChange={(scope) => set({ scope })}
                      options={WIZARD_SCOPES}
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

                  {fromBook ? (
                    <section className="ac-book" aria-label="Livro de referência">
                      <label className="ac-field">
                        <span className="ac-field__label">Título do livro <span className="ac-field__opt">opcional</span></span>
                        <input className="input" value={form.book_title} onChange={(e) => set({ book_title: e.target.value })} placeholder="Ex.: Matemática Viva – 5º ano" />
                      </label>
                      <label className="ac-field">
                        <span className="ac-field__label">Resumo do livro <em>*</em></span>
                        <textarea className="textarea" rows={6} value={form.book_summary} onChange={(e) => set({ book_summary: e.target.value })} placeholder="Cole aqui o resumo, o sumário ou os capítulos que a aula deve seguir" />
                      </label>
                      <label className="ac-field">
                        <span className="ac-field__label">PDF do livro <span className="ac-field__opt">opcional · até 12 MB</span></span>
                        <input type="file" accept="application/pdf,.pdf" aria-label="PDF do livro" onChange={(e) => set({ book_file: e.target.files?.[0] ?? null })} />
                      </label>
                    </section>
                  ) : null}

                  <label className="ac-field">
                    <span className="ac-field__label">
                      {form.scope === 'aula' ? 'Assunto ou tema da aula' : form.scope === 'ano' ? 'Foco do ano' : `Foco do ${form.scope}`}
                      {' '}
                      {!annual && !fromBook ? <em>*</em> : <span className="ac-field__opt">opcional</span>}
                    </span>
                    <input className="input" value={form.theme} onChange={(e) => set({ theme: e.target.value })} placeholder={annual ? 'Ex.: Resolução de problemas com números racionais' : 'Ex.: Frações Equivalentes'} />
                    {showErrors && !wizardCanAdvance(0, form) && !fromBook ? <span className="ac-field__error">Informe o tema da aula.</span> : null}
                  </label>

                  <ChoiceGroup
                    className="ac-stage"
                    label="Etapa de ensino"
                    value={form.school_stage}
                    onChange={(stage) => {
                      const nextGrades = gradesForStage(stage, ALL_GRADES)
                      set({
                        school_stage: stage,
                        grade: nextGrades.includes(form.grade) ? form.grade : nextGrades[0] ?? '',
                        skills: form.skills.filter((skill) => skill.code.toUpperCase().startsWith(stage)),
                      })
                    }}
                    options={stages}
                  />

                  <div className="ac-brief__row3">
                    <label className="ac-field">
                      <span className="ac-field__label">Disciplina <em>*</em></span>
                      <select className="select" value={form.subject} onChange={(e) => set({ subject: e.target.value })}>
                        {WIZARD_SUBJECTS.map((item) => <option key={item} value={item}>{item}</option>)}
                      </select>
                    </label>
                    <label className="ac-field">
                      <span className="ac-field__label">Série / Ano <em>*</em></span>
                      <select className="select" value={form.grade} onChange={(e) => set({ grade: e.target.value, school_stage: stageOfGrade(e.target.value) || form.school_stage })}>
                        {grades.map((item) => <option key={item} value={item}>{item}</option>)}
                      </select>
                    </label>
                    <label className="ac-field">
                      <span className="ac-field__label">Duração da aula</span>
                      <select
                        className="select"
                        value={form.duration_custom ? 'custom' : form.duration}
                        onChange={(e) => (e.target.value === 'custom' ? set({ duration_custom: true }) : set({ duration_custom: false, duration: Number(e.target.value) }))}
                      >
                        {WIZARD_DURATIONS.map((item) => <option key={item} value={item}>{item} minutos</option>)}
                        <option value="custom">Outra…</option>
                      </select>
                      {form.duration_custom ? (
                        <span className="ac-duration">
                          <input
                            className="input"
                            type="number"
                            min={10}
                            max={300}
                            step={5}
                            aria-label="Duração em minutos"
                            value={form.duration}
                            onChange={(e) => set({ duration: e.target.value === '' ? '' : Number(e.target.value) })}
                          />
                          <span>min</span>
                        </span>
                      ) : null}
                    </label>
                  </div>

                  {classes.length > 0 ? (
                    <label className="ac-field">
                      <span className="ac-field__label">Turma <span className="ac-field__opt">opcional</span></span>
                      <select className="select" value={form.class_id} onChange={(e) => set({ class_id: e.target.value })}>
                        <option value="">{classOptions.length === 0 ? `Nenhuma turma de ${form.subject} no ${form.grade}` : 'Sem turma'}</option>
                        {classOptions.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                      </select>
                    </label>
                  ) : null}
                </div>

                <div className="ac-col">
                  <label className="ac-field">
                    <span className="ac-field__label">Objetivos de aprendizagem <span className="ac-field__opt">opcional</span></span>
                    <textarea className="textarea" rows={3} value={form.learning_objectives} onChange={(e) => set({ learning_objectives: e.target.value })} placeholder="O que o aluno deve ser capaz de fazer ao final da aula" />
                  </label>
                  <label className="ac-field">
                    <span className="ac-field__label">Dificuldades ou contexto da turma <span className="ac-field__opt">opcional</span></span>
                    <textarea className="textarea" rows={2} value={form.class_context} onChange={(e) => set({ class_context: e.target.value })} placeholder="Ex.: Turma com alunos com TDAH; preferem atividades visuais" />
                  </label>
                  {!annual && !fromBook ? (
                    <div className="ac-field">
                      <span className="ac-field__label">Material de referência <span className="ac-field__opt">opcional</span></span>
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
                          <input type="file" accept=".pdf,.png,.jpg,.jpeg,.webp,application/pdf,image/png,image/jpeg,image/webp" onChange={(e) => set({ ref_file: e.target.files?.[0] ?? null })} />
                          <IconPlus /> Anexar PDF ou imagem (lista de exercícios, página do livro…)
                        </label>
                      )}
                      <span className="ac-field__hint">A IA usa o arquivo como base do plano. Ele não fica guardado. Até 12 MB.</span>
                    </div>
                  ) : null}

                  <details className="ac-adv">
                    <summary className="ac-adv__summary">
                      <IconChevronRight className="ac-adv__chev" />
                      <span className="ac-adv__title">Configurações avançadas</span>
                      <span className="ac-adv__hint">A IA preenche o que ficar vazio</span>
                    </summary>
                    <div className="ac-adv__body">
                      <label className="ac-field">
                        <span className="ac-field__label">Objetos de conhecimento <span className="ac-field__opt">opcional</span></span>
                        <textarea className="textarea" rows={2} value={form.knowledge_objects} onChange={(e) => set({ knowledge_objects: e.target.value })} placeholder="Conteúdos e tópicos a abordar" />
                      </label>
                      <label className="ac-field">
                        <span className="ac-field__label">Metodologia <span className="ac-field__opt">opcional</span></span>
                        <input className="input" value={form.methodology} onChange={(e) => set({ methodology: e.target.value })} placeholder="Ex.: Aula dialogada com material concreto" />
                      </label>
                      <div className="ac-field">
                        <span className="ac-field__label">Recursos disponíveis <span className="ac-field__opt">opcional</span></span>
                        <div className="ac-tags">
                          {form.attachments.map((item) => (
                            <span key={item.name} className="ac-tag">
                              {item.name}
                              <button type="button" aria-label={`Remover ${item.name}`} onClick={() => set({ attachments: form.attachments.filter((entry) => entry.name !== item.name) })}>×</button>
                            </span>
                          ))}
                          <input
                            className="ac-tags__input"
                            value={resourceDraft}
                            onChange={(e) => setResourceDraft(e.target.value)}
                            onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); addResource() } }}
                            placeholder="Ex.: projetor, tablets, laboratório"
                          />
                          <button type="button" className="ac-tags__add" onClick={addResource} aria-label="Adicionar"><IconPlus /></button>
                        </div>
                      </div>
                      <div className="ac-field">
                        <span className="ac-field__label">BNCC <span className="ac-field__opt">opcional</span></span>
                        <div className="wz-bncc__panel" role="button" tabIndex={0} onClick={() => setBnccOpen((open) => !open)} onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); setBnccOpen((open) => !open) } }} aria-label="Adicionar habilidade BNCC">
                          <ul className="wz-bncc__list">
                            {form.skills.length === 0 ? <li className="wz-bncc__empty">Nenhuma habilidade selecionada</li> : null}
                            {form.skills.map((skill) => (
                              <li key={skill.code} className="wz-bncc__item">
                                <span className="wz-bncc__text"><strong>{skill.code}</strong>{skill.description ? ` ${skill.description}` : ''}</span>
                                <button type="button" className="wz-bncc__remove" onClick={(e) => { e.stopPropagation(); set({ skills: form.skills.filter((item) => item.code !== skill.code) }) }} aria-label={`Remover ${skill.code}`}>
                                  <IconTrash />
                                </button>
                              </li>
                            ))}
                          </ul>
                          <button type="button" className="wz-bncc__add" onClick={(e) => { e.stopPropagation(); setBnccOpen((open) => !open) }} aria-label="Adicionar habilidade BNCC"><IconPlus /></button>
                        </div>
                        {bnccOpen ? (
                          <div className="wz-bncc__picker">
                            <input className="input wz-bncc__search" value={bnccQuery} onChange={(e) => setBnccQuery(e.target.value)} placeholder="Buscar por código ou palavra-chave…" />
                            {bnccLoading ? <span className="wz-bncc__loading">Buscando…</span> : null}
                            <ul className="wz-bncc__hits" role="listbox">
                              {bnccHits.length === 0 && !bnccLoading ? <li className="wz-bncc__hits-empty">Nenhuma habilidade neste recorte.</li> : null}
                              {bnccHits.map((hit) => {
                                const on = form.skills.some((skill) => skill.code === hit.code)
                                return (
                                  <li key={hit.code}>
                                    <button type="button" className={`wz-bncc__hit${on ? ' wz-bncc__hit--on' : ''}`} onClick={() => toggleSkill(hit)}>
                                      <span className="wz-bncc__check">{on ? '✓' : ''}</span>
                                      <span className="wz-bncc__hit-text"><strong>{hit.code}</strong><span>{hit.description}</span></span>
                                    </button>
                                  </li>
                                )
                              })}
                            </ul>
                          </div>
                        ) : null}
                      </div>
                      <label className="ac-field">
                        <span className="ac-field__label">Idioma do material</span>
                        <select className="select" value={form.language} onChange={(e) => set({ language: e.target.value })}>
                          {LANGUAGES.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
                        </select>
                      </label>
                    </div>
                  </details>
                </div>
              </div>
            </div>
          ) : null}

          {step === 1 ? (
            <div className="ac-brief">
              <div className="ac-hello">
                <Tuco className="ac-hello__img" />
                <div className="ac-hello__text">
                  <p className="ac-hello__name">Tuco</p>
                  <p className="ac-hello__msg">Responda o que puder. Isso deixa o plano mais perto da sua turma.</p>
                </div>
              </div>
              {questions.map((question, index) => (
                <label key={question} className="ac-field">
                  <span className="ac-field__label">{question}</span>
                  <input
                    className="input"
                    value={form.answers[index] ?? ''}
                    onChange={(e) => set({ answers: form.answers.map((item, i) => (i === index ? e.target.value : item)) })}
                  />
                </label>
              ))}
            </div>
          ) : null}

          {step === 2 ? (
            <div className="ac-gen">
              <div className="ac-gen__main">
                <h3 className="ac-gen__title">Gerando seu plano de aula...</h3>
                <p className="ac-gen__sub">O Tuco está criando cada parte do plano com base nas informações fornecidas.</p>
                <ul className="ac-gen__list">
                  {GEN_STEPS.map((label, index) => (
                    <li key={label} className={`ac-gen__item ac-gen__item--${index === 0 ? 'active' : 'pending'}`}>
                      <span className="ac-gen__icon" aria-hidden="true">{index === 0 ? <Spinner /> : '⏳'}</span>
                      {label}
                    </li>
                  ))}
                </ul>
              </div>
              <aside className="ac-gen__tip">
                <Tuco className="ac-gen__mascot" />
                <div className="ac-gen__bubble">Estou caprichando aqui! Seu plano vai ficar incrível.</div>
              </aside>
            </div>
          ) : null}
        </div>

        {step < 2 ? (
          <footer className="ac__foot">
            {step === 0 ? (
              <>
                <button type="button" className="btn btn--secondary" onClick={onClose}>Salvar rascunho</button>
                {quotaGone ? <span className="ai-quota-hint">A cota de IA da escola acabou este mês.</span> : null}
                <button type="button" className="btn btn--primary" disabled={busy || quotaGone} onClick={clarify}>
                  {busy ? <Spinner /> : null} Avançar para o Tuco <IconArrowRight />
                </button>
              </>
            ) : (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => setStep(0)}><IconChevronLeft /> Voltar ao briefing</button>
                <button type="button" className="btn btn--primary" disabled={busy} onClick={generate}>
                  {busy ? <Spinner /> : null} Gerar plano de aula <IconSparkles />
                </button>
              </>
            )}
          </footer>
        ) : null}
      </div>
    </div>
  )
}
