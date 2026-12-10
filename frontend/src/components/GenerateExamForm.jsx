import { useEffect, useMemo, useRef, useState } from 'react'

import { bySubject } from '../lib/classSubjects.js'
import { searchBNCCSkills } from '../api/lessonPlans.js'
import { examScope } from '../lib/teacherOptions.js'
import { planIdsPayload } from '../lib/examPlans.js'
import { IconPlus, IconTrash } from './icons/Icons.jsx'
import PlanSourcePicker from './PlanSourcePicker.jsx'
import { Field, Spinner } from './ui.jsx'
import './GenerateExamForm.css'
import './WizardModal.css'

export const SUBJECTS = [
  'Matemática', 'Português', 'História', 'Ciências', 'Geografia',
  'Inglês', 'Arte', 'Educação Física', 'Biologia', 'Ensino Religioso',
]

export const GRADES = [
  '1º ano', '2º ano', '3º ano', '4º ano', '5º ano',
  '6º ano', '7º ano', '8º ano', '9º ano',
  '1º ano EM', '2º ano EM', '3º ano EM',
]

const COUNT_PRESETS = [5, 10, 15, 20]

const TYPE_OPTIONS = [
  { type: 'mcq', label: 'Objetiva', hint: 'Múltipla escolha' },
  { type: 'open', label: 'Discursiva', hint: 'Resposta aberta' },
  { type: 'true_false', label: 'Verdadeiro ou Falso', hint: 'V ou F' },
]

const DIFFICULTY = [
  { value: 'easy', label: 'Fácil' },
  { value: 'medium', label: 'Médio' },
  { value: 'hard', label: 'Difícil' },
]

const defaultTypes = () => ({
  mcq: { enabled: true, count: 5 },
  open: { enabled: true, count: 3 },
  true_false: { enabled: true, count: 2 },
})

export function blankGenerateForm(overrides = {}) {
  return {
    grade: '1º ano',
    subject: '',
    theme: '',
    count: 10,
    countMode: '10',
    difficulties: ['medium'],
    skills: [],
    showAdvanced: true,
    types: defaultTypes(),
    class_ids: [],
    rubric: '',
    // Planos de aula escolhidos como base da prova ({ id, title, updated_at }).
    plans: [],
    ...overrides,
  }
}

/** Formulário de geração no estilo “Prova automática”. */
export default function GenerateExamForm({
  id = 'generate-exam',
  form,
  setForm,
  classes: rawClasses = [],
  // true enquanto as turmas do professor carregam: disciplina e série travam.
  classesLoading = false,
  showClasses = false,
  showRubric = false,
  // Prova a partir de planos de aula (só na avaliação; o Banco de Questões não usa).
  showPlans = false,
  onSubmit,
}) {
  // Disciplina, série e turmas vêm das turmas do professor (examScope).
  // Uma linha por disciplina do usuário na turma (my_subjects), para a
  // disciplina escolhida casar com a turma que tem outros professores.
  const classes = useMemo(() => bySubject(rawClasses), [rawClasses])
  const scope = useMemo(
    () => examScope(classes, form, { subjects: SUBJECTS, grades: GRADES }),
    [classes, form.subject, form.grade], // eslint-disable-line react-hooks/exhaustive-deps
  )

  // Mantém a seleção dentro do escopo: disciplina e série de uma turma do
  // professor, e só turmas que batem com as duas.
  useEffect(() => {
    if (classesLoading || !scope.restricted) return
    setForm((current) => {
      const next = { ...current }
      if (!scope.subjects.includes(next.subject)) next.subject = scope.subjects[0]
      const again = examScope(classes, next, { subjects: SUBJECTS, grades: GRADES })
      if (!again.grades.includes(next.grade)) next.grade = again.grades[0]
      const allowed = new Set(examScope(classes, next, { subjects: SUBJECTS, grades: GRADES }).classes.map((c) => c.id))
      const kept = (next.class_ids ?? []).filter((value) => allowed.has(value))
      if (kept.length !== (next.class_ids ?? []).length) next.class_ids = kept
      const changed = next.subject !== current.subject || next.grade !== current.grade || next.class_ids !== current.class_ids
      return changed ? next : current
    })
  }, [scope, classesLoading]) // eslint-disable-line react-hooks/exhaustive-deps

  const [customCount, setCustomCount] = useState(String(form.count))
  const [bnccQuery, setBnccQuery] = useState('')
  const [bnccHits, setBnccHits] = useState([])
  const [bnccLoading, setBnccLoading] = useState(false)
  const [bnccOpen, setBnccOpen] = useState(false)
  const bnccRef = useRef(null)

  const skills = form.skills ?? []

  const typeTotal = useMemo(() => (
    TYPE_OPTIONS.reduce((sum, option) => {
      const item = form.types[option.type]
      return sum + (item?.enabled ? Number(item.count) || 0 : 0)
    }, 0)
  ), [form.types])

  const selectedCodes = useMemo(
    () => new Set(skills.map((item) => item.code)),
    [skills],
  )

  const set = (patch) => setForm((current) => ({ ...current, ...patch }))
  const withPlans = showPlans && (form.plans ?? []).length > 0

  useEffect(() => {
    if (!bnccOpen) return undefined
    const onDown = (event) => {
      if (bnccRef.current && !bnccRef.current.contains(event.target)) setBnccOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [bnccOpen])

  useEffect(() => {
    if (!bnccOpen) return undefined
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
  }, [bnccQuery, form.subject, form.grade, bnccOpen])

  const toggleSkill = (skill) => {
    if (!skill?.code) return
    if (selectedCodes.has(skill.code)) {
      set({ skills: skills.filter((item) => item.code !== skill.code) })
      return
    }
    set({
      skills: [...skills, { code: skill.code, description: skill.description || '' }],
    })
  }

  const removeSkill = (code) => set({ skills: skills.filter((item) => item.code !== code) })

  const toggleDifficulty = (value) => {
    const current = form.difficulties ?? []
    const on = current.includes(value)
    if (on && current.length === 1) return
    set({
      difficulties: on
        ? current.filter((item) => item !== value)
        : [...current, value],
    })
  }

  const applyCount = (total, countMode) => {
    setCustomCount(String(total))
    setForm((current) => {
      const enabled = TYPE_OPTIONS.filter((option) => current.types[option.type]?.enabled)
      if (!enabled.length) return { ...current, count: total, countMode }
      const base = Math.floor(total / enabled.length)
      let rest = total - base * enabled.length
      const types = { ...current.types }
      enabled.forEach((option) => {
        const extra = rest > 0 ? 1 : 0
        if (rest > 0) rest -= 1
        types[option.type] = { ...types[option.type], count: base + extra }
      })
      return { ...current, count: total, countMode, types }
    })
  }

  const setCountPreset = (count) => applyCount(count, String(count))

  const toggleType = (type) => {
    setForm((current) => {
      const item = current.types[type]
      const next = {
        ...current.types,
        [type]: { ...item, enabled: !item.enabled, count: item.enabled ? 0 : Math.max(1, item.count || 1) },
      }
      const count = TYPE_OPTIONS.reduce((sum, option) => {
        const value = next[option.type]
        return sum + (value?.enabled ? Number(value.count) || 0 : 0)
      }, 0)
      return { ...current, types: next, count, countMode: 'custom' }
    })
  }

  const bumpType = (type, delta) => {
    setForm((current) => {
      const item = current.types[type]
      if (!item?.enabled) return current
      const count = Math.max(0, (Number(item.count) || 0) + delta)
      const types = { ...current.types, [type]: { ...item, count } }
      const total = TYPE_OPTIONS.reduce((sum, option) => {
        const value = types[option.type]
        return sum + (value?.enabled ? Number(value.count) || 0 : 0)
      }, 0)
      return { ...current, types, count: total, countMode: 'custom' }
    })
  }

  const toggleClass = (idValue) => {
    setForm((current) => ({
      ...current,
      class_ids: current.class_ids.includes(idValue)
        ? current.class_ids.filter((value) => value !== idValue)
        : [...current.class_ids, idValue],
    }))
  }

  const handleSubmit = (event) => {
    event.preventDefault()
    onSubmit?.(event, toGeneratePayload(form))
  }

  return (
    <form id={id} className="gen-exam" onSubmit={handleSubmit}>
      <div className="gen-exam__grid">
        <Field label="Disciplina" htmlFor={`${id}-subject`} required>
          <select
            id={`${id}-subject`}
            className="module-select"
            value={form.subject}
            onChange={(e) => set({ subject: e.target.value })}
            disabled={classesLoading}
            required
          >
            {!scope.restricted && <option value="">Disciplina</option>}
            {scope.subjects.map((subject) => <option key={subject} value={subject}>{subject}</option>)}
          </select>
        </Field>
        <Field label="Ano escolar" htmlFor={`${id}-grade`} required>
          <select
            id={`${id}-grade`}
            className="module-select"
            value={form.grade}
            onChange={(e) => set({ grade: e.target.value })}
            disabled={classesLoading}
            required
          >
            {scope.grades.map((grade) => <option key={grade} value={grade}>{grade}</option>)}
          </select>
        </Field>
      </div>

      {showPlans && (
        <PlanSourcePicker
          subject={form.subject}
          grade={form.grade}
          plans={form.plans ?? []}
          count={form.count}
          onChange={(plans) => set({ plans })}
        />
      )}

      <Field
        label={withPlans ? 'Assunto (opcional)' : 'Assunto'}
        htmlFor={`${id}-theme`}
        hint={withPlans ? 'Sem assunto, a prova é montada a partir dos planos e leva o nome do primeiro. Você renomeia no editor.' : undefined}
      >
        <input
          id={`${id}-theme`}
          className="module-input"
          placeholder={withPlans ? 'Ex.: Prova do 2º bimestre' : 'Digite o assunto'}
          value={form.theme}
          onChange={(e) => set({ theme: e.target.value })}
          required={!withPlans}
        />
      </Field>

      <fieldset className="gen-exam__fieldset">
        <legend>Nº de questões</legend>
        <div className="gen-exam__chips" role="group" aria-label="Quantidade de questões">
          {COUNT_PRESETS.map((count) => (
            <button
              key={count}
              type="button"
              className={`gen-exam__chip${form.countMode === String(count) ? ' is-active' : ''}`}
              onClick={() => setCountPreset(count)}
            >
              {count}
            </button>
          ))}
          <label className={`gen-exam__chip gen-exam__chip--custom${form.countMode === 'custom' ? ' is-active' : ''}`}>
            Personalizado
            <input
              type="number"
              min="1"
              max="50"
              value={customCount}
              aria-label="Quantidade personalizada"
              onFocus={() => set({ countMode: 'custom' })}
              onChange={(e) => {
                const value = Math.max(1, Number(e.target.value) || 1)
                applyCount(value, 'custom')
              }}
            />
          </label>
        </div>
      </fieldset>

      <fieldset className="gen-exam__fieldset">
        <legend>Nível de dificuldade</legend>
        <p className="gen-exam__hint">Você pode selecionar mais de uma opção.</p>
        <div className="gen-exam__difficulty" role="group" aria-label="Dificuldade">
          {DIFFICULTY.map((item) => {
            const on = (form.difficulties ?? []).includes(item.value)
            return (
              <button
                key={item.value}
                type="button"
                aria-pressed={on}
                className={`gen-exam__diff-btn gen-exam__diff-btn--${item.value}${on ? ' is-active' : ''}`}
                onClick={() => toggleDifficulty(item.value)}
              >
                {item.label}
              </button>
            )
          })}
        </div>
      </fieldset>

      <button
        type="button"
        className="gen-exam__advanced-toggle"
        onClick={() => set({ showAdvanced: !form.showAdvanced })}
      >
        {form.showAdvanced ? 'Ocultar opções avançadas' : 'Mostrar opções avançadas'}
      </button>

      {form.showAdvanced && (
        <div className="gen-exam__advanced">
          <div className="gen-exam__bncc" ref={bnccRef}>
            <span className="gen-exam__bncc-label">
              Base Nacional Comum Curricular (BNCC)
              {' '}
              <span className="ac-field__opt">opcional</span>
            </span>
            <div className="wz-bncc__panel">
              <ul className="wz-bncc__list">
                {skills.length === 0 && (
                  <li className="wz-bncc__empty">Nenhuma habilidade selecionada</li>
                )}
                {skills.map((skill) => (
                  <li key={skill.code} className="wz-bncc__item">
                    <span className="wz-bncc__text" title={skill.description || skill.code}>
                      <strong>{skill.code}</strong>
                      {skill.description ? ` ${skill.description}` : ''}
                    </span>
                    <button
                      type="button"
                      className="wz-bncc__remove"
                      onClick={() => removeSkill(skill.code)}
                      aria-label={`Remover ${skill.code}`}
                    >
                      <IconTrash />
                    </button>
                  </li>
                ))}
              </ul>
              <button
                type="button"
                className="wz-bncc__add"
                onClick={() => setBnccOpen((open) => !open)}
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
                  placeholder={
                    form.subject && form.grade
                      ? 'Buscar por código ou palavra-chave…'
                      : 'Selecione disciplina e ano para buscar'
                  }
                  disabled={!form.subject.trim() || !form.grade.trim()}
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
          {showClasses && (
            <Field label="Turmas">
              <div className="module-actions">
                {classesLoading && <span className="module-list__meta">Carregando suas turmas…</span>}
                {!classesLoading && scope.classes.length === 0 && (
                  <span className="module-list__meta">
                    {scope.restricted ? 'Nenhuma turma sua nesta disciplina e série.' : 'Você ainda não tem turmas.'}
                  </span>
                )}
                {scope.classes.map((item) => (
                  <label className="module-check" key={item.id}>
                    <input
                      type="checkbox"
                      checked={form.class_ids.includes(item.id)}
                      onChange={() => toggleClass(item.id)}
                    />
                    {item.name}
                  </label>
                ))}
              </div>
            </Field>
          )}
          {showRubric && (
            <Field
              label="Rubrica"
              htmlFor={`${id}-rubric`}
              hint="Critérios que você vai usar para corrigir, com o que vale cada nível. Fica salva com a avaliação para consulta e não altera as questões geradas."
            >
              <textarea
                id={`${id}-rubric`}
                className="module-textarea"
                rows="3"
                placeholder="Ex.: Argumentação: insuficiente (0), parcial (1), completa (2)"
                value={form.rubric}
                onChange={(e) => set({ rubric: e.target.value })}
              />
            </Field>
          )}
        </div>
      )}

      <fieldset className="gen-exam__fieldset">
        <legend>Tipo de questões</legend>
        <p className="gen-exam__hint">Total selecionado: {typeTotal} (deve bater com {form.count})</p>
        <ul className="gen-exam__types">
          {TYPE_OPTIONS.map((option) => {
            const item = form.types[option.type]
            return (
              <li key={option.type} className={`gen-exam__type${item.enabled ? ' is-on' : ''}`}>
                <label className="gen-exam__type-check">
                  <input
                    type="checkbox"
                    checked={item.enabled}
                    onChange={() => toggleType(option.type)}
                  />
                  <span>
                    <strong>{option.label}</strong>
                    <small>{option.hint}</small>
                  </span>
                </label>
                <div className="gen-exam__stepper">
                  <button type="button" aria-label={`Diminuir ${option.label}`} disabled={!item.enabled} onClick={() => bumpType(option.type, -1)}>−</button>
                  <span aria-live="polite">{item.count}</span>
                  <button type="button" aria-label={`Aumentar ${option.label}`} disabled={!item.enabled} onClick={() => bumpType(option.type, 1)}>+</button>
                </div>
              </li>
            )
          })}
        </ul>
        {typeTotal !== Number(form.count) && (
          <p className="gen-exam__warn" role="status">
            Ajuste os tipos para somar {form.count} questões.
          </p>
        )}
      </fieldset>
    </form>
  )
}

export function toGeneratePayload(form) {
  const types = TYPE_OPTIONS
    .filter((option) => form.types[option.type]?.enabled && Number(form.types[option.type].count) > 0)
    .map((option) => ({
      type: option.type,
      count: Number(form.types[option.type].count) || 0,
    }))
  const count = types.reduce((sum, item) => sum + item.count, 0) || Number(form.count) || 0
  const difficulties = (form.difficulties ?? []).filter((value) =>
    DIFFICULTY.some((item) => item.value === value),
  )
  return {
    theme: form.theme.trim(),
    subject: form.subject,
    grade: form.grade,
    count,
    difficulties,
    difficulty: difficulties[0] || 'medium',
    skill_codes: (form.skills ?? [])
      .map((item) => String(item.code || '').trim())
      .filter(Boolean),
    types,
    class_ids: form.class_ids ?? [],
    rubric: form.rubric ?? '',
    ...planIdsPayload(form.plans),
  }
}

export function canSubmitGenerate(form) {
  const payload = toGeneratePayload(form)
  // Com planos, o assunto é opcional: o backend usa os títulos deles.
  if ((!payload.theme && !payload.plan_ids) || !payload.subject || !payload.grade || payload.count < 1) return false
  if (!payload.difficulties?.length) return false
  if (payload.types.length && payload.types.reduce((sum, item) => sum + item.count, 0) !== payload.count) {
    return false
  }
  return true
}

export function GenerateSubmitLabel({ busy, label = 'Gerar prova' }) {
  return busy ? <><Spinner /> Gerando…</> : label
}

/**
 * Junta os avisos do stream ({ done, total, retry }) num estado só. `retried`
 * fica marcado depois da primeira repetição, para o texto explicar por que a
 * barra voltou.
 */
export function mergeProgress(previous, next) {
  return {
    done: next?.done ?? 0,
    total: next?.total ?? previous?.total ?? 0,
    retried: Boolean(previous?.retried || next?.retry),
  }
}

/** Progresso da geração com IA: N de total questões escritas. */
export function GenerateProgress({ progress, total, finishing = 'Revisando e salvando…' }) {
  const all = progress?.total || total || 0
  const done = Math.min(progress?.done ?? 0, all)
  const pct = all ? Math.round((done / all) * 100) : 0
  let label = 'Preparando o pedido para a IA…'
  if (progress && all && done >= all) label = finishing
  else if (progress && all) label = `Escrevendo questão ${done + 1} de ${all}`
  return (
    <div className="gen-progress" role="status" aria-live="polite">
      <p className="gen-progress__label">
        <Spinner /> {label}
      </p>
      <div
        className="ac-gen__bar"
        role="progressbar"
        aria-label="Progresso da geração"
        aria-valuemin={0}
        aria-valuemax={all || 100}
        aria-valuenow={done}
      >
        <div className="ac-gen__bar-fill" style={{ width: `${pct}%` }} />
      </div>
      <p className="gen-progress__meta">
        {all ? `${done} de ${all} questões prontas (${pct}%)` : 'Isso costuma levar menos de 1 minuto.'}
      </p>
      {progress?.retried && (
        <p className="gen-progress__note">
          A IA está refazendo as questões para seguir exatamente o formato pedido.
        </p>
      )}
    </div>
  )
}
