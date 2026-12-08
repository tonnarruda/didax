import { useEffect, useState } from 'react'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { getHandoff } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { getTerm } from '../api/terms.js'
import GenerateExamForm, {
  blankGenerateForm,
  canSubmitGenerate,
  GenerateProgress,
  mergeProgress,
  GenerateSubmitLabel,
  toGeneratePayload,
} from '../components/GenerateExamForm.jsx'
import QuestionBankPicker, { bankQuestionToItem } from '../components/QuestionBankPicker.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import QuestionEditor from '../components/QuestionEditor.jsx'
import SkillResultsPanel from '../components/SkillResultsPanel.jsx'
import { acceptSuggestion, dismissSuggestion } from '../lib/questionEdit.js'
import { missingSkillsNotice } from '../lib/skillCoverage.js'
import { IconChevronLeft, IconDownload, IconPlus, IconQuestionBank, IconSparkles } from '../components/icons/Icons.jsx'
import ExportExamModal from '../components/ExportExamModal.jsx'
import AnswerSheetsModal from '../components/AnswerSheetsModal.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, ModalFeedback, Spinner, StatusBadge } from '../components/ui.jsx'
import RecoveryOrigin from '../components/RecoveryOrigin.jsx'
import TargetStudents from '../components/TargetStudents.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds, countsByDefault, countsForGrade, gradeHint } from '../lib/format.js'
import { pruneTargets } from '../lib/targeting.js'
import './ModulePages.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'

// counts_override: null segue o padrão do tipo; true/false é a escolha do professor.
const blank = { title: '', subject: '', grade: '', class_ids: [], student_ids: [], status: 'draft', items: [], rubric: '', kind: 'prova', counts_override: null, period_id: '' }

/** Resposta da API → estado do formulário. */
function fromApi(value) {
  return {
    ...value,
    student_ids: value.student_ids ?? [],
    kind: value.kind || 'prova',
    counts_override: value.counts_for_grade_default === false ? Boolean(value.counts_for_grade) : null,
  }
}
const blankItem = {
  prompt: '', type: 'open', choices: [], answer: '', points: 1, question_id: '',
  difficulty: 'medium', skill_codes: [],
}

export default function AssessmentEditorPage() {
  const checkCredits = useCreditCheck()
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { readOnly, href } = useRole()
  const [form, setForm] = useState(isNew ? blank : null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  // Resultado de ação feita dentro de um modal (gerar, exportar): aparece no
  // próprio modal, porque o banner da página fica atrás do overlay.
  const [modalFeedback, setModalFeedback] = useState(null)
  // ?gerar=1: a entrada foi "Gerar com IA" (lista ou Home), então o gerador já abre.
  const [generating, setGenerating] = useState(() => isNew && params.get('gerar') === '1')
  const [genProgress, setGenProgress] = useState(null)
  const [generateForm, setGenerateForm] = useState(() => blankGenerateForm())
  const [editingIndex, setEditingIndex] = useState(null)
  const [exportOpen, setExportOpen] = useState(false)
  const [sheetsOpen, setSheetsOpen] = useState(false)
  const [pickingFromBank, setPickingFromBank] = useState(false)
  const { data, error, loading, reload } = useAsync(
    (signal) => isNew ? Promise.resolve(null) : assessments.get(id, signal),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))
  // Com envio, o servidor recusa mudar o que afeta a correção (A7): a tela
  // trava antes, em vez de deixar editar e recusar no Salvar.
  const submissions = Number(data?.submission_count ?? 0)
  const gradingLocked = submissions > 0
  const { data: term } = useAsync((signal) => getTerm(undefined, signal))

  useEffect(() => {
    if (data) setForm(fromApi(data))
  }, [data])

  useEffect(() => {
    if (!isNew || params.get('handoff') !== '1' || readOnly) return
    const key = 'didax.assessment.handoff'
    let cancelled = false
    const load = async () => {
      let seed
      const raw = sessionStorage.getItem(key)
      if (raw) {
        try {
          seed = JSON.parse(raw)
        } catch {
          setFeedback({ tone: 'error', text: 'Não foi possível ler o conteúdo do plano.' })
          return
        }
      } else {
        try {
          const handoff = await getHandoff('avaliacoes')
          seed = { ...handoff.seed }
        } catch {
          setFeedback({
            tone: 'error',
            text: 'Não foi possível recuperar o conteúdo do plano. Volte ao plano e tente gerar novamente.',
          })
          return
        }
      }
      if (cancelled || !seed) return
      if (!seed.idempotency_key) seed.idempotency_key = crypto.randomUUID()
      const claim = JSON.stringify(seed)
      sessionStorage.removeItem(key)
      const payload = {
        source_plan_id: seed.source_plan_id,
        title: seed.title,
        subject: seed.subject,
        grade: seed.grade,
        objectives: seed.objectives ?? [],
        skills: (seed.skills ?? []).map((item) => (typeof item === 'string' ? item : item.code)).filter(Boolean),
        outline: seed.outline ?? [],
        idempotency_key: seed.idempotency_key,
      }
      setBusy(true)
      assessments.fromHandoff(payload)
        .then((created) => {
          if (!cancelled) navigate(href(`/avaliacoes/${created.id}`), { replace: true })
        })
        .catch((err) => {
          sessionStorage.setItem(key, claim)
          if (!cancelled) setFeedback({ tone: 'error', text: err.userMessage || err.message })
        })
        .finally(() => {
          if (!cancelled) setBusy(false)
        })
    }
    load()
    return () => {
      cancelled = true
    }
  }, [href, isNew, navigate, params, readOnly])

  const save = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    try {
      const payload = {
        title: form.title, subject: form.subject, grade: form.grade,
        class_ids: form.class_ids, student_ids: form.student_ids ?? [], rubric: form.rubric,
        kind: form.kind, counts_for_grade: form.counts_override,
        // Vazio na criação: o servidor usa o período de hoje.
        ...(form.period_id ? { period_id: form.period_id } : {}),
        items: form.items.map((item) => ({ ...item, points: Number(item.points) })),
      }
      if (isNew) {
        const created = await assessments.create(payload)
        navigate(href(`/avaliacoes/${created.id}`), { replace: true })
      } else {
        setForm(fromApi(await assessments.update(id, payload)))
        setFeedback({ tone: 'success', text: 'Avaliação salva.' })
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const publish = async () => {
    setBusy(true)
    try {
      setForm(fromApi(await assessments.publish(id)))
      setFeedback({ tone: 'success', text: 'Avaliação publicada.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runGenerate = async (event) => {
    event.preventDefault()
    setModalFeedback(null)
    // Ocupado já na conferência: um segundo clique não dispara outra geração.
    setBusy(true)
    // Sem crédito para a ação, não chama a IA.
    const short = await checkCredits([{ feature: 'prova' }])
    if (short) {
      setModalFeedback({ tone: 'error', text: short })
      setBusy(false)
      return
    }
    setGenProgress(null)
    try {
      const created = await assessments.generate(
        toGeneratePayload(generateForm),
        undefined,
        (p) => setGenProgress((prev) => mergeProgress(prev, p)),
      )
      // Fecha o gerador: a rota muda de /novo para /<id> sem desmontar a
      // página, e o modal ficava aberto e preenchido por cima da avaliação
      // criada. O professor achava que não tinha gerado e gerava de novo.
      setGenerating(false)
      navigate(href(`/avaliacoes/${created.id}`), { replace: true })
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setGenProgress(null)
    }
  }

  const runExportDocx = async (options) => {
    setBusy(true)
    setModalFeedback(null)
    try {
      await assessments.exportAssessment(id, 'docx', options)
      setModalFeedback({ tone: 'success', text: 'Prova baixada em DOCX.' })
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runExportPdf = async (options) => {
    setBusy(true)
    setModalFeedback(null)
    try {
      await assessments.exportAssessment(id, 'pdf', options)
      setModalFeedback({ tone: 'success', text: 'Prova baixada em PDF.' })
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const updateItem = (index, patch) => setForm((current) => ({
    ...current,
    items: current.items.map((item, itemIndex) => itemIndex === index ? { ...item, ...patch } : item),
  }))
  const removeItem = (index) => setForm((current) => ({ ...current, items: current.items.filter((_, itemIndex) => itemIndex !== index) }))
  const toggleClass = (classID) => setForm((current) => {
    const nextClasses = current.class_ids.includes(classID)
      ? current.class_ids.filter((value) => value !== classID)
      : [...current.class_ids, classID]
    // Desmarcar a turma tira os alunos dela da atividade direcionada (F2-06).
    const chosen = (classes?.items ?? []).filter((item) => nextClasses.includes(item.id))
    return { ...current, class_ids: nextClasses, student_ids: pruneTargets(current.student_ids ?? [], chosen) }
  })

  if (readOnly && isNew) {
    return <Navigate to={href('/avaliacoes')} replace />
  }

  if (!isNew && loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (!isNew && (error || !form)) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/avaliacoes')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div>
            <h1 className="page-head__title">{isNew ? 'Nova avaliação' : form.title}</h1>
            <p className="page-head__subtitle">{isNew ? 'Monte uma avaliação manualmente ou gere com IA.' : <StatusBadge status={form.status} />}</p>
          </div>
        </div>
        {!readOnly && (
          <div className="module-actions">
            {isNew && <button className="btn btn--ghost" type="button" onClick={() => setGenerating(true)}><IconSparkles /> Gerar com IA</button>}
            {!isNew && form.items.length > 0 && (
              <button className="btn btn--ghost" type="button" onClick={() => setExportOpen(true)}>
                <IconDownload /> Baixar
              </button>
            )}
            {!isNew && form.items.some((item) => item.type === 'mcq' || item.type === 'true_false') && (
              <button className="btn btn--ghost" type="button" onClick={() => setSheetsOpen(true)}>
                Folhas de resposta
              </button>
            )}
            {!isNew && form.status === 'draft' && <button className="btn btn--ghost" type="button" disabled={busy || form.items.length === 0} onClick={publish}>Publicar</button>}
            <button className="btn btn--primary" type="submit" form="assessment-form" disabled={busy || !form.title.trim()}>{busy ? <Spinner /> : null} Salvar</button>
          </div>
        )}
        {readOnly && !isNew && form.items.length > 0 && (
          <div className="module-actions">
            <button className="btn btn--primary" type="button" onClick={() => setExportOpen(true)}>
              <IconDownload /> Baixar
            </button>
          </div>
        )}
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {!form.recovery && form.intervention_id && (
        <Banner tone="info">
          Esta avaliação faz parte de uma <Link to={href(`/intervencoes/${form.intervention_id}`)}>intervenção pedagógica</Link>.
        </Banner>
      )}
      {form.recovery && (
        <RecoveryOrigin recovery={form.recovery} classes={classes?.items} draft={form.status === 'draft'} interventionId={form.intervention_id}
          counts={countsForGrade(form.kind, form.counts_override)} />
      )}
      <form id="assessment-form" className="module-form" onSubmit={readOnly ? (e) => e.preventDefault() : save}>
        <section className="card module-card module-form module-form--columns">
          <Field label="Título" htmlFor="assessment-title"><input id="assessment-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Disciplina" htmlFor="assessment-subject"><input id="assessment-subject" className="module-input" value={form.subject} onChange={(e) => setForm((value) => ({ ...value, subject: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Série" htmlFor="assessment-grade"><input id="assessment-grade" className="module-input" value={form.grade} onChange={(e) => setForm((value) => ({ ...value, grade: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Turmas"><div className="module-actions">{(classes?.items ?? []).map((item) => <label className="module-check" key={item.id}><input type="checkbox" checked={form.class_ids.includes(item.id)} onChange={() => toggleClass(item.id)} disabled={readOnly} />{item.name}</label>)}</div></Field>
          <div className="target-field">
            <Field label="Quem recebe">
              <TargetStudents label="a avaliação" disabled={readOnly}
                classes={(classes?.items ?? []).filter((item) => form.class_ids.includes(item.id))}
                value={form.student_ids ?? []}
                onChange={(ids) => setForm((value) => ({ ...value, student_ids: ids }))} />
            </Field>
          </div>
          <Field label="Tipo" htmlFor="assessment-kind">
            <select id="assessment-kind" className="module-select" value={form.kind} disabled={readOnly}
              onChange={(e) => setForm((value) => ({ ...value, kind: e.target.value, counts_override: null }))}>
              {assessmentKinds.map((k) => <option key={k.value} value={k.value}>{k.label}</option>)}
            </select>
          </Field>
          <Field label="Período" htmlFor="assessment-period" hint="Bimestre em que a nota entra no boletim.">
            <select id="assessment-period" className="module-select" disabled={readOnly || !term?.periods}
              value={form.period_id || term?.current_period_id || ''}
              onChange={(e) => setForm((value) => ({ ...value, period_id: e.target.value }))}>
              {form.period_id && term?.periods && !term.periods.some((p) => p.id === form.period_id) && (
                <option value={form.period_id}>{form.period_id}</option>
              )}
              {(term?.periods ?? []).map((p) => (
                <option key={p.id} value={p.id}>{p.name}{p.id === term.current_period_id ? ' (atual)' : ''}</option>
              ))}
            </select>
          </Field>
          <Field label="Nota" hint={gradeHint(form.kind, form.counts_override)}>
            <label className="module-check">
              <input type="checkbox" checked={countsForGrade(form.kind, form.counts_override)} disabled={readOnly}
                onChange={(e) => setForm((value) => ({
                  ...value,
                  // Igual ao padrão do tipo volta a "sem escolha", para seguir o tipo se ele mudar.
                  counts_override: e.target.checked === countsByDefault(value.kind) ? null : e.target.checked,
                }))} />
              Conta para a média
            </label>
          </Field>
          <Field label="Rubrica" htmlFor="assessment-rubric" className="module-form__wide" hint="Critérios que você vai usar para corrigir, com o que vale cada nível. Fica salva com a avaliação para consulta."><textarea id="assessment-rubric" className="module-textarea" rows="3" placeholder="Ex.: Argumentação: insuficiente (0), parcial (1), completa (2)" value={form.rubric} onChange={(e) => setForm((value) => ({ ...value, rubric: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
        </section>
        <section className="card module-card">
          <div className="class-panel__head">
            <h2 className="module-section-title">Questões</h2>
            {!readOnly && !gradingLocked && (
              <div className="module-actions">
                <button className="btn btn--ghost" type="button" onClick={() => setPickingFromBank(true)}>
                  <IconQuestionBank /> Adicionar do banco
                </button>
                <button
                  className="btn btn--ghost"
                  type="button"
                  onClick={() => {
                    setForm((value) => ({ ...value, items: [...value.items, { ...blankItem }] }))
                    setEditingIndex(form.items.length)
                  }}
                >
                  <IconPlus /> Escrever questão
                </button>
              </div>
            )}
          </div>
          {!readOnly && gradingLocked && (
            <p className="module-list__meta" style={{ marginBottom: 8 }}>
              {submissions === 1 ? '1 aluno já respondeu' : `${submissions} alunos já responderam`}: dá para corrigir
              enunciado, dificuldade e BNCC, mas não incluir ou tirar questões, nem mudar alternativas, gabarito ou peso.
            </p>
          )}
          {form.items.length > 0 && (
            <p className="module-list__meta" style={{ marginBottom: 12 }}>
              Soma dos pesos: {form.items.reduce((sum, item) => sum + (Number(item.points) || 0), 0)}
              {' '}• A nota do aluno será convertida para escala 0–10
            </p>
          )}
          {!readOnly && missingSkillsNotice(form.items) && (
            <p className="module-list__meta module-list__meta--warn" style={{ marginBottom: 12 }}>
              {missingSkillsNotice(form.items)}
            </p>
          )}
          <div className="qcard-list">
            {form.items.length === 0 && <p className="module-list__meta">{readOnly ? 'Nenhuma questão nesta avaliação.' : 'Adicione ao menos uma questão para publicar.'}</p>}
            {form.items.map((item, index) => (
              !readOnly && (editingIndex === index || !item.prompt.trim()) ? (
                <QuestionEditor
                  key={index}
                  item={item}
                  index={index}
                  onChange={(next) => updateItem(index, next)}
                  onDone={() => setEditingIndex(null)}
                  onRemove={() => { removeItem(index); setEditingIndex(null) }}
                  locked={gradingLocked}
                />
              ) : (
                <QuestionCard
                  key={index}
                  question={item}
                  index={index}
                  showPoints
                  flagMissingSkills={!readOnly}
                  onAcceptSuggestion={readOnly ? undefined : (code) => updateItem(index, acceptSuggestion(item, code))}
                  onDismissSuggestion={readOnly ? undefined : (code) => updateItem(index, dismissSuggestion(item, code))}
                  onEdit={readOnly ? undefined : () => setEditingIndex(index)}
                  onRemove={readOnly || gradingLocked ? undefined : () => removeItem(index)}
                />
              )
            ))}
          </div>
        </section>
      </form>
      {!isNew && submissions > 0 && (
        <SkillResultsPanel
          assessmentId={id}
          classes={(classes?.items ?? []).filter((item) => form.class_ids.includes(item.id))}
        />
      )}
      {generating && (
        <GenerateAssessmentModal
          form={generateForm}
          setForm={setGenerateForm}
          classes={classes?.items ?? []}
          classesLoading={classesLoading}
          busy={busy}
          progress={genProgress}
          onClose={() => {
            if (busy) return
            setGenerating(false)
            setModalFeedback(null)
          }}
          onSubmit={runGenerate}
          feedback={modalFeedback}
          onDismissFeedback={() => setModalFeedback(null)}
        />
      )}
      {pickingFromBank && (
        <QuestionBankPicker
          subject={form.subject}
          grade={form.grade}
          usedIds={form.items.map((item) => item.question_id)}
          onClose={() => setPickingFromBank(false)}
          onAdd={(picked) => {
            setForm((value) => ({ ...value, items: [...value.items, ...picked.map(bankQuestionToItem)] }))
            setPickingFromBank(false)
            const n = picked.length
            setFeedback({ tone: 'success', text: `${n} ${n === 1 ? 'questão adicionada' : 'questões adicionadas'} do banco. Salve para manter.` })
          }}
        />
      )}
      {sheetsOpen && !isNew && (
        <AnswerSheetsModal
          assessment={{ ...form, id }}
          classes={classes?.items ?? []}
          onClose={() => setSheetsOpen(false)}
        />
      )}
      {exportOpen && !isNew && (
        <ExportExamModal
          assessment={form}
          busy={busy}
          onClose={() => {
            if (busy) return
            setExportOpen(false)
            setModalFeedback(null)
          }}
          onDownloadDocx={runExportDocx}
          onDownloadPdf={runExportPdf}
          feedback={modalFeedback}
          onDismissFeedback={() => setModalFeedback(null)}
        />
      )}
    </div>
  )
}

function GenerateAssessmentModal({ form, setForm, classes, classesLoading, busy, progress, onClose, onSubmit, feedback, onDismissFeedback }) {
  const aiBlocked = useAIBlocked()
  return (
    <Modal
      wide
      title="Gerar avaliação com IA"
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button>
          <AICost feature="prova" />
          <button
            className="btn btn--primary"
            type="submit"
            form="generate-assessment"
            disabled={busy || aiBlocked || !canSubmitGenerate(form)}
          >
            <GenerateSubmitLabel busy={busy} label="Gerar" />
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={onDismissFeedback} />
      {busy && <GenerateProgress progress={progress} total={form.count} finishing="Montando a prova…" />}
      {/* Escondido, não desmontado: um erro devolve o formulário como estava. */}
      <div hidden={busy}>
        <GenerateExamForm
          id="generate-assessment"
          form={form}
          setForm={setForm}
          classes={classes}
          classesLoading={classesLoading}
          showClasses
          showRubric
          onSubmit={onSubmit}
        />
      </div>
    </Modal>
  )
}
