import { useEffect, useState } from 'react'
import { useModules } from '../hooks/useModules.js'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { getHandoff } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { getTerm } from '../api/terms.js'
import { blankGenerateForm, mergeProgress, toGeneratePayload } from '../components/GenerateExamForm.jsx'
import GenerateAssessmentWizard from '../components/GenerateAssessmentWizard.jsx'
import QuestionBankPicker, { bankQuestionToItem } from '../components/QuestionBankPicker.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import QuestionEditor from '../components/QuestionEditor.jsx'
import SkillResultsPanel from '../components/SkillResultsPanel.jsx'
import { acceptAllSuggestions, acceptSuggestion, dismissSuggestion, pendingSuggestionCount } from '../lib/questionEdit.js'
import { missingSkillsNotice } from '../lib/skillCoverage.js'
import { IconChevronDown, IconDownload, IconPlus, IconQuestionBank, IconSparkles } from '../components/icons/Icons.jsx'
import ExportExamModal from '../components/ExportExamModal.jsx'
import AnswerSheetsModal from '../components/AnswerSheetsModal.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { Button, Field, SectionCard, Tag, TitleField } from '../components/planEditor/PlanEditorParts.jsx'
import { assessmentStatus } from '../lib/planStatus.js'
import RecoveryOrigin from '../components/RecoveryOrigin.jsx'
import TargetStudents from '../components/TargetStudents.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds, countsByDefault, countsForGrade, gradeHint } from '../lib/format.js'
import { pruneTargets } from '../lib/targeting.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './AssessmentEditorPage.css'
import { useCreditCheck } from '../hooks/useAICredits.jsx'
import { APP_TARGET } from '../lib/native/platform.js'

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
  // Intervenções são do módulo Gestão (MD-03).
  const interventionsOn = useModules().hasModule('gestao')
  const [form, setForm] = useState(isNew ? blank : null)
  const [busy, setBusy] = useState(false)
  // App: os dados da avaliação ficam recolhidos num resumo no topo.
  const [dataOpen, setDataOpen] = useState(isNew)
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
    const short = await checkCredits([{ feature: 'prova', units: Number(generateForm.count) || 1 }])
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

  if (!isNew && loading) {
    return (
      <div className="pe ae">
        <p role="status" className="pe-loading">
          <Spinner /> Carregando a avaliação…
        </p>
      </div>
    )
  }
  if (!isNew && (error || !form)) {
    return (
      <div className="pe ae">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir a avaliação</h1>
          <p className="pe-fail__text">{error?.userMessage || 'Ela pode ter sido excluída ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/avaliacoes')}>Voltar às avaliações</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }

  const classItems = classes?.items ?? []
  const chosenClasses = classItems.filter((item) => form.class_ids.includes(item.id))
  const kindLabel = assessmentKinds.find((k) => k.value === form.kind)?.label ?? 'Prova'
  const totalPoints = form.items.reduce((sum, item) => sum + (Number(item.points) || 0), 0)
  const n = form.items.length
  const status = assessmentStatus(form)
  const hasObjective = form.items.some((item) => item.type === 'mcq' || item.type === 'true_false')
  const metaLine = [
    kindLabel,
    form.subject,
    form.grade,
    chosenClasses.length > 0 ? `Turma ${chosenClasses.map((c) => c.name).join(', ')}` : '',
  ].filter(Boolean).join(' · ')
  const skillsNotice = !readOnly && missingSkillsNotice(form.items)
  // Sugestões de habilidade da IA (F1-17): aceitar uma a uma vira 20 cliques
  // numa prova gerada; o professor confere a lista e aceita de uma vez.
  const pendingSuggestions = readOnly ? 0 : pendingSuggestionCount(form.items)
  const acceptAll = () => {
    setForm((value) => ({ ...value, items: value.items.map(acceptAllSuggestions) }))
    setFeedback({
      tone: 'success',
      text: `${pendingSuggestions} ${pendingSuggestions === 1 ? 'habilidade aceita' : 'habilidades aceitas'}. Salve para manter.`,
    })
  }
  const set = (patch) => setForm((value) => ({ ...value, ...patch }))

  return (
    <div className="pe ae">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/avaliacoes')}>Avaliações</Link> /{' '}
        <span className="pe-crumbs__here">{isNew ? 'Nova avaliação' : readOnly ? 'Ver avaliação' : 'Editar avaliação'}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField
            id="assessment-title"
            label="Título da avaliação"
            value={form.title}
            readOnly={readOnly}
            onChange={(title) => set({ title })}
          />
          <div className="pe-head__meta">
            <span>
              {[
                metaLine,
                `${n} ${n === 1 ? 'questão' : 'questões'}`,
                n > 0 ? `${totalPoints} ${totalPoints === 1 ? 'ponto' : 'pontos'}` : '',
              ].filter(Boolean).join(' · ')}
            </span>
            {!isNew && <Tag tone={status.tone}>{status.label}</Tag>}
          </div>
        </div>
        <div className="pe-head__actions">
          {!readOnly && isNew && (
            <Button variant="secondary" onClick={() => setGenerating(true)}>
              <IconSparkles /> Gerar com IA
            </Button>
          )}
          {!readOnly && (
            <Button
              type="submit"
              form="assessment-form"
              variant={!isNew && form.status === 'draft' ? 'secondary' : 'primary'}
              disabled={busy || !form.title.trim()}
            >
              {busy ? <Spinner /> : null} {isNew ? 'Criar avaliação' : 'Salvar'}
            </Button>
          )}
          {!readOnly && !isNew && form.status === 'draft' && (
            <Button disabled={busy || n === 0} onClick={publish} title={n === 0 ? 'Adicione ao menos uma questão para publicar.' : undefined}>
              Publicar
            </Button>
          )}
          {readOnly && !isNew && n > 0 && (
            <Button onClick={() => setExportOpen(true)}>
              <IconDownload /> Baixar
            </Button>
          )}
          {!readOnly && !isNew && n > 0 && (
            <Menu
              label="Mais ações da avaliação"
              items={[
                { label: 'Baixar a prova', onSelect: () => setExportOpen(true) },
                { label: 'Folhas de resposta', hidden: !hasObjective, onSelect: () => setSheetsOpen(true) },
              ]}
            />
          )}
        </div>
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {!form.recovery && form.intervention_id && interventionsOn && (
        <div className="pe-notice">
          <span className="pe-notice__text">
            Esta avaliação faz parte de uma <Link to={href(`/intervencoes/${form.intervention_id}`)}>intervenção pedagógica</Link>.
          </span>
        </div>
      )}
      {form.recovery && (
        <RecoveryOrigin recovery={form.recovery} classes={classItems} draft={form.status === 'draft'} interventionId={form.intervention_id}
          counts={countsForGrade(form.kind, form.counts_override)} />
      )}

      <form id="assessment-form" className={`ae-workspace${isNew ? ' ae-workspace--new' : ''}`} onSubmit={readOnly ? (e) => e.preventDefault() : save}>
        <aside
          className={`ae-aside${APP_TARGET && !dataOpen ? ' is-collapsed' : ''}`}
          aria-label="Dados da avaliação"
          onInvalidCapture={APP_TARGET ? () => setDataOpen(true) : undefined}
        >
          {APP_TARGET && (
            <button type="button" className="mapp-ae-summary" aria-expanded={dataOpen} onClick={() => setDataOpen((v) => !v)}>
              <span className="mapp-ae-summary__text">
                <strong>Dados da avaliação</strong>
                <span>{metaLine || 'Disciplina, série e turmas'}</span>
              </span>
              <span className="mapp-ae-summary__action">{dataOpen ? 'Fechar' : 'Editar'}</span>
            </button>
          )}
          <SectionCard title="Dados da avaliação">
            <div className="ae-fields">
              <div className="ae-fields__pair">
                <Field label="Disciplina" htmlFor="assessment-subject" required={!readOnly}>
                  <input id="assessment-subject" className="pe-input" value={form.subject} onChange={(e) => set({ subject: e.target.value })} required readOnly={readOnly} disabled={readOnly} />
                </Field>
                <Field label="Série" htmlFor="assessment-grade" required={!readOnly}>
                  <input id="assessment-grade" className="pe-input" value={form.grade} onChange={(e) => set({ grade: e.target.value })} required readOnly={readOnly} disabled={readOnly} />
                </Field>
              </div>
              <fieldset className="ae-group">
                <legend className="pe-field__label">Turmas</legend>
                {readOnly ? (
                  // Em leitura, só as turmas da avaliação: chips desmarcados pareciam clicáveis.
                  <p className="ae-readonly">{chosenClasses.map((c) => c.name).join(', ') || 'Nenhuma turma vinculada.'}</p>
                ) : classItems.length === 0 ? (
                  <p className="pe-field__hint">{classesLoading ? 'Carregando turmas…' : 'Você ainda não tem turmas.'}</p>
                ) : (
                  <div className="ae-chips">
                    {classItems.map((item) => (
                      <label className="ae-chip" key={item.id}>
                        <input type="checkbox" checked={form.class_ids.includes(item.id)} onChange={() => toggleClass(item.id)} disabled={readOnly} />
                        {item.name}
                      </label>
                    ))}
                  </div>
                )}
              </fieldset>
              <div className="target-field">
                <Field label="Quem recebe">
                  <TargetStudents label="a avaliação" disabled={readOnly}
                    classes={chosenClasses}
                    value={form.student_ids ?? []}
                    onChange={(ids) => set({ student_ids: ids })} />
                </Field>
              </div>
              <Field label="Tipo" htmlFor="assessment-kind">
                <div className="pe-select-wrap">
                  <select id="assessment-kind" className="pe-select" value={form.kind} disabled={readOnly}
                    onChange={(e) => set({ kind: e.target.value, counts_override: null })}>
                    {assessmentKinds.map((k) => <option key={k.value} value={k.value}>{k.label}</option>)}
                  </select>
                  <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
                </div>
              </Field>
              <Field label="Período" htmlFor="assessment-period" hint="Bimestre em que a nota entra no boletim.">
                <div className="pe-select-wrap">
                  <select id="assessment-period" className="pe-select" disabled={readOnly || !term?.periods}
                    value={form.period_id || term?.current_period_id || ''}
                    onChange={(e) => set({ period_id: e.target.value })}>
                    {form.period_id && term?.periods && !term.periods.some((p) => p.id === form.period_id) && (
                      <option value={form.period_id}>{form.period_id}</option>
                    )}
                    {(term?.periods ?? []).map((p) => (
                      <option key={p.id} value={p.id}>{p.name}{p.id === term.current_period_id ? ' (atual)' : ''}</option>
                    ))}
                  </select>
                  <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
                </div>
              </Field>
              <div className="pe-field">
                <label className="ae-switch">
                  <input type="checkbox" checked={countsForGrade(form.kind, form.counts_override)} disabled={readOnly}
                    onChange={(e) => setForm((value) => ({
                      ...value,
                      // Igual ao padrão do tipo volta a "sem escolha", para seguir o tipo se ele mudar.
                      counts_override: e.target.checked === countsByDefault(value.kind) ? null : e.target.checked,
                    }))} />
                  Conta para a média
                </label>
                <p className="pe-field__hint">{gradeHint(form.kind, form.counts_override)}</p>
              </div>
            </div>
          </SectionCard>
        </aside>

        <div className="pe-canvas ae-canvas">
          <SectionCard
            title="Questões"
            action={!readOnly && !gradingLocked && (
              <div className="pe-head__actions">
                <Button variant="secondary" onClick={() => setPickingFromBank(true)}>
                  <IconQuestionBank /> Adicionar do banco
                </Button>
                {/* App do professor: sem o editor de questão (montar a prova com o banco e a IA). */}
                {!APP_TARGET && (
                  <Button
                    variant="secondary"
                    onClick={() => {
                      setForm((value) => ({ ...value, items: [...value.items, { ...blankItem }] }))
                      setEditingIndex(form.items.length)
                    }}
                  >
                    <IconPlus /> Escrever questão
                  </Button>
                )}
              </div>
            )}
          >
            {!readOnly && gradingLocked && (
              <p className="ae-note ae-note--warn">
                {submissions === 1 ? '1 aluno já respondeu' : `${submissions} alunos já responderam`}: dá para corrigir
                enunciado, dificuldade e BNCC, mas não incluir ou tirar questões, nem mudar alternativas, gabarito ou peso.
              </p>
            )}
            {n > 0 && (
              <p className="ae-note">
                A nota do aluno é convertida para a escala de 0 a 10, proporcional aos pesos.
              </p>
            )}
            {pendingSuggestions > 0 && (
              <div className="ae-suggest">
                <p className="ae-suggest__text">
                  A IA sugeriu {pendingSuggestions === 1 ? '1 habilidade BNCC' : `${pendingSuggestions} habilidades BNCC`}.
                  Confira em cada questão: só a habilidade aceita conta no resultado por habilidade.
                </p>
                <Button variant="secondary" onClick={acceptAll}>Aceitar todas as sugestões</Button>
              </div>
            )}
            {skillsNotice && <p className="ae-note ae-note--warn">{skillsNotice}</p>}
            {n === 0 ? (
              <div className="ae-empty">
                <p className="ae-empty__title">{readOnly ? 'Nenhuma questão nesta avaliação.' : 'Nenhuma questão ainda'}</p>
                {!readOnly && (
                  <p className="ae-empty__desc">
                    {APP_TARGET
                      ? 'Adicione do banco de questões. É preciso ao menos uma questão para publicar.'
                      : 'Adicione do banco de questões ou escreva a sua. É preciso ao menos uma questão para publicar.'}
                  </p>
                )}
              </div>
            ) : (
              <div className="qcard-list">
                {form.items.map((item, index) => (
                  !readOnly && !APP_TARGET && (editingIndex === index || !item.prompt.trim()) ? (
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
                      onEdit={readOnly || APP_TARGET ? undefined : () => setEditingIndex(index)}
                      onRemove={readOnly || gradingLocked ? undefined : () => removeItem(index)}
                    />
                  )
                ))}
              </div>
            )}
          </SectionCard>

          <SectionCard title="Rubrica de correção">
            <Field
              label="Critérios"
              htmlFor="assessment-rubric"
              optional={!readOnly}
              hint="O que você vai usar para corrigir, com o que vale cada nível. Fica salva com a avaliação para consulta."
            >
              <textarea id="assessment-rubric" className="pe-textarea" rows="4" placeholder="Ex.: Argumentação: insuficiente (0), parcial (1), completa (2)" value={form.rubric} onChange={(e) => set({ rubric: e.target.value })} readOnly={readOnly} disabled={readOnly} />
            </Field>
          </SectionCard>

          {!isNew && submissions > 0 && (
            <SkillResultsPanel assessmentId={id} classes={chosenClasses} />
          )}
        </div>
      </form>
      {generating && (
        <GenerateAssessmentWizard
          form={generateForm}
          setForm={setGenerateForm}
          classes={classItems}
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
            const count = picked.length
            setFeedback({ tone: 'success', text: `${count} ${count === 1 ? 'questão adicionada' : 'questões adicionadas'} do banco. Salve para manter.` })
          }}
        />
      )}
      {sheetsOpen && !isNew && (
        <AnswerSheetsModal
          assessment={{ ...form, id }}
          classes={classItems}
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
