import { useEffect, useMemo, useRef, useState } from 'react'
import SkillChip from '../components/SkillChip.jsx'
import { useSkillDescriptions } from '../hooks/useSkillDescriptions.js'
import { useSearchParams } from 'react-router-dom'

import * as questions from '../api/questions.js'
import {
  acceptSuggestion, addChoice, addSkill, cleanItem, dismissSuggestion, editChoice, itemProblems, markAnswer,
  removeChoice, removeSkill, setType, tfValue,
} from '../lib/questionEdit.js'
import { authorLabel, isMine } from '../lib/questionOwner.js'
import { listClasses } from '../api/classes.js'
import { blankGenerateForm, GRADES, mergeProgress, SUBJECTS, toGeneratePayload } from '../components/GenerateExamForm.jsx'
import GenerateAssessmentWizard from '../components/GenerateAssessmentWizard.jsx'
import Pagination from '../components/Pagination.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconChevronDown, IconPlus, IconQuestionBank, IconSearch, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import { Field } from '../components/planEditor/PlanEditorParts.jsx'
import { Tabs } from '../components/Tabs.jsx'
import { Banner, FilterSelect, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import { useSeenValues } from '../hooks/useSeenValues.js'
import { filterOptions } from '../lib/filterOptions.js'
import { bySubject } from '../lib/classSubjects.js'
import { examScope } from '../lib/teacherOptions.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './PlansListPage.css'
import './AssessmentsListPage.css'
import './QuestionsListPage.css'
import { useCreditCheck } from '../hooks/useAICredits.jsx'
import { APP_TARGET } from '../lib/native/platform.js'
import { useConfirm } from '../components/Confirm.jsx'

/**
 * Banco de Questões no padrão das listas de Planos e Avaliações (cabeçalho,
 * faixa de filtros, abas e estados `pl-`). As questões seguem em lista de
 * cartões completos (QuestionCard), não em grade: no banco o professor lê o
 * enunciado e as alternativas para decidir se reaproveita. Os filtros vivem
 * na URL.
 */

// Questão nova começa como múltipla escolha, o tipo mais usado nas provas.
const blankQuestion = {
  prompt: '', type: 'mcq', choices: ['', '', '', ''], answer: '', difficulty: 'medium',
  subject: '', grade: '', skill_codes: [], tags: [],
}
const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
const typeLabel = { mcq: 'Múltipla escolha', open: 'Aberta', true_false: 'Verdadeiro ou falso' }
const difficultyLabel = { easy: 'Fácil', medium: 'Médio', hard: 'Difícil' }
const toOptions = (labels) => Object.entries(labels).map(([value, label]) => ({ value, label }))

const TABS = [
  { id: 'todas', label: 'Todas' },
  { id: 'sem-bncc', label: 'Sem habilidade BNCC' },
]

export default function QuestionsListPage() {
  const confirm = useConfirm()
  const checkCredits = useCreditCheck()
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const subject = params.get('subject') ?? ''
  const grade = params.get('grade') ?? ''
  const type = params.get('type') ?? ''
  const difficulty = params.get('difficulty') ?? ''
  const tab = TABS.find((t) => t.id === params.get('tab'))?.id ?? 'todas'
  const missingSkills = tab === 'sem-bncc' ? '1' : ''
  const update = (fn) => {
    const next = new URLSearchParams(params)
    fn(next)
    setParams(next, { replace: true })
  }
  const setParam = (key) => (value) => update((p) => (value ? p.set(key, value) : p.delete(key)))

  const [openQuestion, setOpenQuestion] = useState(null)
  const [editing, setEditing] = useState(null)
  const [generating, setGenerating] = useState(false)
  const [generateForm, setGenerateForm] = useState(() => blankGenerateForm())
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState(null)
  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita dentro de um modal: aparece no próprio modal, porque o
  // banner da página fica atrás do overlay e ninguém lê.
  const [modalError, setModalError] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => questions.list({ q, subject, grade, missing_skills: missingSkills }, signal),
    { deps: [q, subject, grade, missingSkills] },
  )
  // Disciplina e série da geração vêm das turmas do professor.
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))

  const save = async (item) => {
    setBusy(true)
    setModalError(null)
    try {
      // Só os campos que a API aceita: o item da listagem traz id e datas, e o
      // backend recusa campo desconhecido (DisallowUnknownFields) com 422.
      const payload = {
        prompt: item.prompt,
        type: item.type,
        answer: item.answer,
        difficulty: item.difficulty,
        subject: item.subject.trim(),
        grade: item.grade.trim(),
        choices: item.type === 'mcq' ? item.choices : [],
        skill_codes: item.skill_codes.filter(Boolean),
        tags: item.tags.filter(Boolean),
      }
      if (item.id) await questions.update(item.id, payload)
      else await questions.create(payload)
      setEditing(null)
      setFeedback({ tone: 'success', text: 'Questão salva.' })
      await reload()
    } catch (err) {
      setModalError({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (item) => {
    const ok = await confirm({
      title: 'Excluir questão?',
      message: 'A questão sai do banco. As avaliações que já usam esta questão não mudam. Não dá para desfazer.',
      confirmLabel: 'Excluir questão',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await questions.remove(item.id)
      setFeedback({ tone: 'success', text: 'Questão excluída.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const runGenerate = async (event) => {
    event.preventDefault()
    const payload = toGeneratePayload(generateForm)
    delete payload.class_ids
    delete payload.rubric
    setModalError(null)
    // Ocupado já na conferência: um segundo clique não dispara outra geração.
    setBusy(true)
    // Sem crédito para a ação, não chama a IA.
    const short = await checkCredits([{ feature: 'questoes', units: Number(generateForm.count) || 1 }])
    if (short) {
      setModalError({ tone: 'error', text: short })
      setBusy(false)
      return
    }
    setProgress(null)
    try {
      const result = await questions.generate(payload, undefined, (p) => setProgress((prev) => mergeProgress(prev, p)))
      const n = result.items?.length ?? 0
      setGenerating(false)
      setFeedback({ tone: 'success', text: `${n} ${n === 1 ? 'questão gerada e salva' : 'questões geradas e salvas'} no banco.` })
      await reload()
    } catch (err) {
      setModalError({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setProgress(null)
    }
  }

  const all = data?.items ?? []
  const seenSubjects = useSeenValues(all, 'subject')
  const seenGrades = useSeenValues(all, 'grade')
  // Tipo e dificuldade filtram no navegador: a API do banco só filtra por
  // texto, disciplina e série, e a lista já vem inteira (paginação local).
  const items = all.filter((item) => (!type || item.type === type) && (!difficulty || item.difficulty === difficulty))
  const filtering = Boolean(q || subject || grade || type || difficulty)
  const pager = usePagination(items, [q, subject, grade, missingSkills, type, difficulty].join('|'))
  const openNew = () => setEditing({ ...blankQuestion })
  // Aceitar ou descartar uma sugestão da IA salva na hora (F1-17).
  const reviewSuggestion = async (item, next) => {
    try {
      await questions.update(item.id, { skill_codes: next.skill_codes, suggested_skill_codes: next.suggested_skill_codes })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }
  const clearFilters = () => update((p) => ['q', 'subject', 'grade', 'type', 'difficulty'].forEach((k) => p.delete(k)))

  return (
    <div className="pe pl ql">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Banco de questões</h1>
          <p className="pl-head__sub">Suas questões e as dos colegas que dão as mesmas disciplinas, prontas para reaproveitar nas avaliações.</p>
        </div>
        <div className="al-create">
          <button type="button" className="pe-btn pe-btn--secondary" onClick={openNew}>
            <IconPlus /> Nova questão
          </button>
          <button type="button" className="pe-btn pe-btn--primary" onClick={() => setGenerating(true)}>
            <IconSparkles /> Gerar com IA
          </button>
        </div>
      </div>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <div className="pl-tools">
        <div className="pl-search">
          <IconSearch className="pl-search__icon" />
          <input
            className="pe-input pl-search__input"
            type="search"
            placeholder="Buscar por enunciado"
            aria-label="Buscar por enunciado"
            value={q}
            onChange={(e) => setParam('q')(e.target.value)}
          />
        </div>
        <div className="pl-filters">
          <FilterSelect label="Disciplina" value={subject} options={filterOptions(SUBJECTS, seenSubjects)} onChange={setParam('subject')} />
          <FilterSelect label="Série" value={grade} options={filterOptions(GRADES, seenGrades)} onChange={setParam('grade')} />
          <FilterSelect label="Tipo" value={type} options={toOptions(typeLabel)} onChange={setParam('type')} />
          <FilterSelect label="Dificuldade" value={difficulty} options={toOptions(difficultyLabel)} onChange={setParam('difficulty')} />
        </div>
      </div>

      <div className="pl-tabs-row">
        <Tabs
          tabs={TABS.map((t) => ({ id: t.id, label: t.label, count: t.id === tab && !loading ? items.length : undefined }))}
          active={tab}
          onChange={(id) => setParam('tab')(id === 'todas' ? '' : id)}
          idPrefix="banco"
          label="Filtrar por habilidade BNCC"
          panels={false}
          className="pe-tabs pl-tabs"
        />
      </div>

      {loading && (
        <p role="status" className="pe-loading pl-loading">
          <Spinner /> Carregando questões…
        </p>
      )}

      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar o banco de questões.'}{' '}
          <button type="button" className="banner__inline" onClick={reload}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && items.length === 0 && (
        <div className="pl-empty">
          <IconQuestionBank className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">
              {filtering
                ? 'Nenhuma questão com esses filtros'
                : tab === 'sem-bncc'
                  ? 'Nenhuma questão sem habilidade BNCC'
                  : 'Seu banco ainda não tem questões'}
            </h2>
            <p className="pl-empty__desc">
              {filtering
                ? 'Tente outro termo ou limpe os filtros.'
                : tab === 'sem-bncc'
                  ? 'Questão sem código fica fora do resultado por habilidade. Quando houver alguma, ela aparece aqui.'
                  : 'Gere com o Tuco a partir do tema e da BNCC, ou escreva a primeira.'}
            </p>
          </div>
          {filtering ? (
            <button type="button" className="pe-btn pe-btn--secondary" onClick={clearFilters}>Limpar filtros</button>
          ) : tab === 'todas' && (
            <button type="button" className="pe-btn pe-btn--primary" onClick={() => setGenerating(true)}>
              <IconSparkles /> Gerar questões com IA
            </button>
          )}
        </div>
      )}

      {!loading && !error && items.length > 0 && (
        <>
          <div className="qcard-list">
            {pager.items.map((item, index) => {
              // Banco por disciplina: a questão de um colega aparece com o
              // autor e sem editar, excluir ou revisar sugestões.
              const mine = isMine(item)
              const card = (
                <QuestionCard
                  key={item.id}
                  question={item}
                  index={pager.offset + index}
                  details={[item.subject, item.grade, typeLabel[item.type], authorLabel(item)]}
                  flagMissingSkills={mine}
                  onAcceptSuggestion={mine ? (code) => reviewSuggestion(item, acceptSuggestion(item, code)) : undefined}
                  onDismissSuggestion={mine ? (code) => reviewSuggestion(item, dismissSuggestion(item, code)) : undefined}
                  onEdit={mine ? () => setEditing({
                    ...item,
                    choices: [...(item.choices ?? [])],
                    skill_codes: [...(item.skill_codes ?? [])],
                    tags: [...(item.tags ?? [])],
                  }) : undefined}
                  onRemove={mine ? () => remove(item) : undefined}
                />
              )
              if (!APP_TARGET) return card
              // App do professor: lista compacta; um toque abre a questão inteira.
              const open = openQuestion === item.id
              return (
                <div
                  key={item.id}
                  className={`mapp-qitem${open ? ' is-open' : ''}`}
                  onClick={(e) => {
                    if (e.target.closest('button, a, input, label, summary')) return
                    setOpenQuestion(open ? null : item.id)
                  }}
                >
                  {card}
                  <button type="button" className="mapp-qitem__toggle" aria-expanded={open} onClick={() => setOpenQuestion(open ? null : item.id)}>
                    {open ? 'Recolher' : 'Ver alternativas e gabarito'}
                  </button>
                </div>
              )
            })}
          </div>
          <Pagination pager={pager} noun={['questão', 'questões']} label="Paginação do banco de questões" />
        </>
      )}

      {editing && (
        <QuestionModal
          question={editing}
          classes={classes?.items ?? []}
          classesLoading={classesLoading}
          onChange={setEditing}
          onClose={() => {
            if (busy) return
            setEditing(null)
            setModalError(null)
          }}
          onSubmit={save}
          busy={busy}
          error={modalError}
          onDismissError={() => setModalError(null)}
        />
      )}
      {generating && (
        <GenerateAssessmentWizard
          variant="questoes"
          form={generateForm}
          setForm={setGenerateForm}
          classes={classes?.items ?? []}
          classesLoading={classesLoading}
          busy={busy}
          progress={progress}
          onClose={() => {
            if (busy) return
            setGenerating(false)
            setModalError(null)
          }}
          onSubmit={runGenerate}
          feedback={modalError}
          onDismissFeedback={() => setModalError(null)}
        />
      )}
    </div>
  )
}

/**
 * Criar ou editar questão do banco. Mesma mecânica do editor de questão das
 * avaliações (lib/questionEdit.js): alternativas uma a uma com a correta
 * marcada no círculo, V/F por botão, habilidades em chips. O gabarito da
 * múltipla escolha nunca é digitado: é o texto da alternativa marcada.
 */
function QuestionModal({ question, classes, classesLoading, onChange, onClose, onSubmit, busy, error, onDismissError }) {
  const [tried, setTried] = useState(false)
  const [skillDraft, setSkillDraft] = useState('')
  const descriptions = useSkillDescriptions(question.skill_codes ?? [])
  const set = (next) => onChange(next)
  // Disciplina e série das turmas do professor, como no gerador (examScope):
  // as séries são as dele na disciplina escolhida, então não aparece
  // combinação que ele não leciona. Sem turmas, as listas completas.
  const classList = useMemo(() => bySubject(classes), [classes])
  const scopeOf = (q) => examScope(classList, q, { subjects: SUBJECTS, grades: GRADES })
  const scope = scopeOf(question)
  // Valor gravado fora das turmas atuais continua na lista, para não ser
  // trocado sem querer ao editar uma questão antiga.
  const withCurrent = (options, value) => (value && !options.includes(value) ? [value, ...options] : options)
  const subjectOptions = withCurrent(scope.subjects, question.subject)
  const gradeOptions = withCurrent(scope.grades, question.grade)
  // Questão nova começa numa disciplina e numa série do professor. Questão
  // salva não muda só por ter sido aberta.
  useEffect(() => {
    if (question.id || classesLoading || !scope.restricted) return
    onChange((current) => {
      const subject = scope.subjects.includes(current.subject) ? current.subject : scope.subjects[0]
      const grades = scopeOf({ ...current, subject }).grades
      const grade = grades.includes(current.grade) ? current.grade : grades[0]
      return subject === current.subject && grade === current.grade ? current : { ...current, subject, grade }
    })
  }, [classesLoading, scope.restricted]) // eslint-disable-line react-hooks/exhaustive-deps
  const changeSubject = (subject) => onChange((current) => {
    const grades = scopeOf({ ...current, subject }).grades
    return { ...current, subject, grade: grades.includes(current.grade) ? current.grade : grades[0] ?? '' }
  })
  // Alternativas e gabarito de cada tipo, guardados ao trocar: ir de múltipla
  // escolha para V/F e voltar não apaga o que o professor escreveu.
  const byType = useRef({})
  const changeType = (type) => {
    if (type === question.type) return
    byType.current[question.type] = { choices: question.choices, answer: question.answer }
    const saved = byType.current[type]
    set(saved ? { ...question, type, ...saved } : setType(question, type))
  }
  const field = (key) => (e) => onChange((current) => ({ ...current, [key]: e.target.value }))
  // O banco não tem peso: a regra de peso do editor de prova não se aplica.
  const problems = [
    ...itemProblems({ ...question, points: 1 }),
    ...(question.subject.trim() ? [] : ['Informe a disciplina.']),
    ...(question.grade.trim() ? [] : ['Informe a série.']),
  ]
  const commitSkill = () => {
    if (!skillDraft.trim()) return
    set(addSkill(question, skillDraft))
    setSkillDraft('')
  }
  const submit = (e) => {
    e.preventDefault()
    if (problems.length) {
      setTried(true)
      return
    }
    const withDraft = skillDraft.trim() ? addSkill(question, skillDraft) : question
    onSubmit(cleanItem(withDraft))
  }
  const segmented = (label, options, value, onPick) => (
    <div className="qm-seg" role="radiogroup" aria-label={label}>
      {options.map(([v, text]) => (
        <button key={v} type="button" role="radio" aria-checked={value === v} className={`qm-seg__opt${value === v ? ' is-on' : ''}`} onClick={() => onPick(v)}>
          {text}
        </button>
      ))}
    </div>
  )

  return (
    <Modal
      wide
      title={question.id ? 'Editar questão' : 'Nova questão'}
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button>
          <button className="btn btn--primary" type="submit" form="question-form" disabled={busy}>
            {busy ? <Spinner /> : null} Salvar questão
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={error} onDismiss={onDismissError} />
      <form id="question-form" className="qm-form" onSubmit={submit} noValidate>
        <div className="qm-wide">
          <Field label="Enunciado" htmlFor="question-prompt" required>
            <textarea id="question-prompt" className="pe-textarea" rows="4" autoFocus={!question.id} placeholder="Ex.: Ana comeu 2 das 8 fatias de uma pizza. Que fração da pizza ela comeu?" value={question.prompt} onChange={field('prompt')} />
          </Field>
        </div>

        <div className="pe-field qm-wide">
          <span className="pe-field__label">Tipo</span>
          {segmented('Tipo da questão', Object.entries(typeLabel), question.type, changeType)}
        </div>
        <div className="pe-field qm-wide">
          <span className="pe-field__label">Dificuldade</span>
          {segmented('Dificuldade', Object.entries(difficultyLabel), question.difficulty, (d) => set({ ...question, difficulty: d }))}
        </div>

        {question.type === 'mcq' && (
          <fieldset className="qm-wide qm-group">
            <legend className="pe-field__label">
              Alternativas <span className="pe-field__opt">marque a correta no círculo</span>
            </legend>
            <ol className="qm-choices">
              {question.choices.map((choice, i) => {
                const correct = question.answer !== '' && choice === question.answer
                return (
                  <li key={i} className={`qm-choice${correct ? ' is-correct' : ''}`}>
                    <button
                      type="button"
                      className="qm-choice__mark"
                      role="radio"
                      aria-checked={correct}
                      aria-label={`Marcar a alternativa ${LETTERS[i]} como correta`}
                      disabled={!String(choice).trim()}
                      onClick={() => set(markAnswer(question, i))}
                    >
                      <span className="qcard__radio" aria-hidden="true" />
                    </button>
                    <span className="qm-choice__letter" aria-hidden="true">{LETTERS[i]}</span>
                    <input
                      className="pe-input"
                      aria-label={`Alternativa ${LETTERS[i]}`}
                      value={choice}
                      onChange={(e) => set(editChoice(question, i, e.target.value))}
                    />
                    <button
                      type="button"
                      className="pe-icon-btn"
                      aria-label={`Remover alternativa ${LETTERS[i]}`}
                      disabled={question.choices.length <= 2}
                      onClick={() => set(removeChoice(question, i))}
                    >
                      <IconTrash />
                    </button>
                  </li>
                )
              })}
            </ol>
            {question.choices.length < LETTERS.length && (
              <button type="button" className="pe-btn pe-btn--ghost qm-add" onClick={() => set(addChoice(question))}>
                <IconPlus /> Adicionar alternativa
              </button>
            )}
          </fieldset>
        )}

        {question.type === 'true_false' && (
          <div className="pe-field qm-wide">
            <span className="pe-field__label">A afirmação é</span>
            {segmented('Gabarito', [['true', 'Verdadeira'], ['false', 'Falsa']], tfValue(question.answer), (v) => set({ ...question, answer: v }))}
          </div>
        )}

        {question.type === 'open' && (
          <div className="qm-wide">
            <Field label="Resposta esperada" htmlFor="question-answer" hint="Gabarito, só para quem corrige: o que a resposta precisa ter para ser considerada certa.">
              <textarea id="question-answer" className="pe-textarea" rows="3" value={question.answer} onChange={field('answer')} />
            </Field>
          </div>
        )}

        <Field label="Disciplina" htmlFor="question-subject" required hint={!classesLoading && !scope.restricted ? 'Você ainda não tem turmas: todas as disciplinas aparecem.' : undefined}>
          <div className="pe-select-wrap">
            <select id="question-subject" className="pe-select" value={question.subject} disabled={classesLoading} onChange={(e) => changeSubject(e.target.value)}>
              {(!question.subject || !scope.restricted) && <option value="">{classesLoading ? 'Carregando suas turmas…' : 'Selecione'}</option>}
              {subjectOptions.map((v) => <option key={v} value={v}>{v}</option>)}
            </select>
            <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
          </div>
        </Field>
        <Field label="Série" htmlFor="question-grade" required>
          <div className="pe-select-wrap">
            <select id="question-grade" className="pe-select" value={question.grade} disabled={classesLoading} onChange={field('grade')}>
              {(!question.grade || !scope.restricted) && <option value="">{classesLoading ? 'Carregando suas turmas…' : 'Selecione'}</option>}
              {gradeOptions.map((v) => <option key={v} value={v}>{v}</option>)}
            </select>
            <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
          </div>
        </Field>

        <div className="pe-field qm-wide">
          <label className="pe-field__label" htmlFor="question-skills">
            Habilidades BNCC <span className="pe-field__opt">opcional</span>
          </label>
          <div className="qm-skills">
            {(question.skill_codes ?? []).filter(Boolean).map((code) => (
              <SkillChip key={code} code={code} description={descriptions[code]}>
                <button type="button" className="qm-skills__remove" aria-label={`Remover ${code}`} onClick={() => set(removeSkill(question, code))}>×</button>
              </SkillChip>
            ))}
            <input
              id="question-skills"
              className="pe-input qm-skills__input"
              placeholder="Código, como EF05MA03"
              value={skillDraft}
              onChange={(e) => setSkillDraft(e.target.value)}
              onBlur={commitSkill}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ',') {
                  e.preventDefault()
                  commitSkill()
                }
              }}
            />
          </div>
          <p className="pe-field__hint">Sem habilidade, a questão fica fora do resultado por habilidade.</p>
        </div>

        <div className="qm-wide">
          <Field label="Tags" htmlFor="question-tags" optional hint="Separadas por vírgula, para achar a questão depois.">
            <input id="question-tags" className="pe-input" value={question.tags.join(', ')} onChange={(e) => set({ ...question, tags: e.target.value.split(',').map((v) => v.trim()) })} />
          </Field>
        </div>

        {tried && problems.length > 0 && (
          <ul className="qm-wide qm-problems" role="alert">
            {problems.map((p) => <li key={p}>{p}</li>)}
          </ul>
        )}
      </form>
    </Modal>
  )
}
