import { useCallback, useEffect, useRef, useState } from 'react'
import { useModules } from '../hooks/useModules.js'
import { Link, Navigate, useBlocker, useNavigate, useParams, useSearchParams } from 'react-router-dom'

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
import { sheetSupport } from '../lib/answerSheet.js'
import { IconChevronDown, IconDownload, IconPlus, IconQuestionBank, IconSparkles } from '../components/icons/Icons.jsx'
import { compositionLabel, pointsLabel, questionCountLabel } from '../lib/questionLabels.js'
import ExportExamModal from '../components/ExportExamModal.jsx'
import AnswerSheetsModal from '../components/AnswerSheetsModal.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import UndoToast from '../components/UndoToast.jsx'
import { Button, Field, SectionCard, Tag, TitleField } from '../components/planEditor/PlanEditorParts.jsx'
import { assessmentStatus } from '../lib/planStatus.js'
import RecoveryOrigin from '../components/RecoveryOrigin.jsx'
import TargetStudents from '../components/TargetStudents.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds, countsByDefault, countsForGrade, gradeHint } from '../lib/format.js'
import { pruneTargets } from '../lib/targeting.js'
import { draftBlocker, draftKey, draftPayload } from '../lib/assessmentDraft.js'
import { editingAfterRemove, editingAfterRestore, removeAt, removedLabel, undoLast } from '../lib/undoRemove.js'
import { Module } from '../lib/modules.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './AssessmentEditorPage.css'

// counts_override: null segue o padrão do tipo; true/false é a escolha do professor.
const blank = { title: '', subject: '', grade: '', class_ids: [], student_ids: [], status: 'draft', items: [], rubric: '', kind: 'prova', counts_override: null, period_id: '', shuffle_items: false }

/** Resposta da API → estado do formulário. */
function fromApi(value) {
  return {
    ...value,
    student_ids: value.student_ids ?? [],
    kind: value.kind || 'prova',
    shuffle_items: Boolean(value.shuffle_items),
    counts_override: value.counts_for_grade_default === false ? Boolean(value.counts_for_grade) : null,
  }
}
const AUTOSAVE_DELAY = 1500
const TIME_FMT = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })

const blankItem = {
  prompt: '', type: 'open', choices: [], answer: '', points: 1, question_id: '',
  difficulty: 'medium', skill_codes: [],
}

export default function AssessmentEditorPage() {
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { readOnly, href } = useRole()
  const confirm = useConfirm()
  // Intervenções são um recurso do Gestão (DIDAX-COM-004).
  const interventionsOn = useModules().hasModule(Module.intervencoes)
  const [form, setForm] = useState(isNew ? { ...blank, subject: params.get('disciplina') ?? '' } : null)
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
  // Questões removidas que ainda dá para desfazer (pilha), e a versão do aviso.
  const [removedStack, setRemovedStack] = useState([])
  const [toastVersion, setToastVersion] = useState(0)
  // Ordem das questões já gravada: mudar no modal de impressão salva na hora,
  // sem salvar o resto do formulário (que pode ter edição pendente).
  const [savedShuffle, setSavedShuffle] = useState(null)
  const [shuffleBusy, setShuffleBusy] = useState(false)
  const { data, error, loading, reload } = useAsync(
    (signal) => isNew ? Promise.resolve(null) : assessments.get(id, signal),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))
  // ?turma=&disciplina=: a avaliação nova já vem da turma escolhida (F-03), no
  // formulário e no gerador. Só enquanto a pessoa não escolheu outra.
  const fromClass = isNew ? (classes?.items ?? []).find((c) => c.id === params.get('turma')) : null
  useEffect(() => {
    if (!fromClass) return
    const subject = params.get('disciplina') ?? ''
    const fill = (f) => (f.class_ids.length > 0 ? f : { ...f, class_ids: [fromClass.id], grade: fromClass.grade || f.grade, subject: f.subject || subject })
    setForm(fill)
    setGenerateForm(fill)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fromClass?.id])
  // Com envio, o servidor recusa mudar o que afeta a correção (A7): a tela
  // trava antes, em vez de deixar editar e recusar no Salvar.
  const submissions = Number(data?.submission_count ?? 0)
  const gradingLocked = submissions > 0
  const { data: term } = useAsync((signal) => getTerm(undefined, signal))

  // Salvamento automático do rascunho. savedKey é o que o servidor tem (o
  // corpo do último PUT aceito); a tela fica "com alterações" quando difere.
  const [savedKey, setSavedKey] = useState('')
  // idle | saving | error (key: o que falhou, para não repetir o mesmo PUT).
  const [autoState, setAutoState] = useState({ status: 'idle' })
  const formRef = useRef(form)
  const inFlight = useRef(null)

  useEffect(() => {
    if (!data) return
    const loadedForm = fromApi(data)
    setForm(loadedForm)
    setSavedKey(draftKey(loadedForm))
  }, [data])

  useEffect(() => {
    formRef.current = form
  }, [form])

  const currentKey = draftKey(form)
  const dirty = !isNew && !readOnly && Boolean(form) && savedKey !== '' && currentKey !== savedKey
  // Só rascunho salva sozinho: publicada já está com os alunos, e meia edição
  // não deve chegar a eles. Nela, a tela avisa e o Salvar continua manual.
  const autoOn = !isNew && !readOnly && form?.status === 'draft'
  const waitReason = autoOn && dirty ? draftBlocker(form) : ''
  const autoFailed = autoState.status === 'error' && autoState.key === currentKey

  const autosave = useCallback(async () => {
    const current = formRef.current
    if (!current) return
    const key = draftKey(current)
    setAutoState({ status: 'saving' })
    const run = assessments.update(id, draftPayload(current))
    inFlight.current = run.catch(() => {})
    try {
      await run
      setSavedKey(key)
      setAutoState({ status: 'idle', at: new Date() })
    } catch (err) {
      setAutoState({ status: 'error', key, text: err.userMessage || err.message })
    } finally {
      inFlight.current = null
    }
  }, [id])

  useEffect(() => {
    if (!autoOn || !dirty || waitReason || busy || autoFailed || autoState.status === 'saving') return undefined
    const timer = setTimeout(autosave, AUTOSAVE_DELAY)
    return () => clearTimeout(timer)
  }, [autoOn, dirty, waitReason, busy, autoFailed, autoState.status, currentKey, autosave])

  // Saindo da página com o rascunho pendente (antes do debounce): grava.
  const pendingRef = useRef(null)
  useEffect(() => {
    pendingRef.current = autoOn && dirty && !waitReason && form ? { id, body: draftPayload(form) } : null
  })
  useEffect(() => () => {
    const pending = pendingRef.current
    if (pending) assessments.update(pending.id, pending.body).catch(() => {})
  }, [])

  // O que não vai ser salvo sozinho (publicada, questão incompleta, erro)
  // pede confirmação antes de sair: fechando a aba ou navegando no app.
  const unsavedOnLeave = dirty && (!autoOn || Boolean(waitReason) || autoFailed)
  useEffect(() => {
    if (!dirty && autoState.status !== 'saving') return undefined
    const warn = (e) => {
      e.preventDefault()
      e.returnValue = ''
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [dirty, autoState.status])
  const leaveGuard = useBlocker(({ currentLocation, nextLocation }) =>
    unsavedOnLeave && currentLocation.pathname !== nextLocation.pathname)
  // Diálogo do Didax (não o confirm do navegador). asking evita abrir dois
  // enquanto o primeiro está na tela.
  const asking = useRef(false)
  useEffect(() => {
    if (leaveGuard.state !== 'blocked' || asking.current) return
    asking.current = true
    confirm({
      title: 'Sair sem salvar?',
      message: 'Esta avaliação tem alterações que ainda não foram salvas. Se sair agora, elas se perdem.',
      confirmLabel: 'Sair sem salvar',
      cancelLabel: 'Continuar editando',
      tone: 'danger',
    }).then((leave) => {
      asking.current = false
      if (leave) leaveGuard.proceed()
      else leaveGuard.reset()
    })
  }, [leaveGuard, confirm])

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

  const payload = () => draftPayload(form)

  // Grava o que está na tela e devolve a avaliação salva. Espera o
  // salvamento automático em curso, para os dois PUTs não se cruzarem.
  const persist = async () => {
    if (inFlight.current) await inFlight.current
    const updated = await assessments.update(id, payload())
    const next = fromApi(updated)
    setForm(next)
    setSavedKey(draftKey(next))
    setAutoState({ status: 'idle', at: new Date() })
    setSavedShuffle(Boolean(updated.shuffle_items))
    return updated
  }

  const save = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    try {
      if (isNew) {
        const created = await assessments.create(payload())
        navigate(href(`/avaliacoes/${created.id}`), { replace: true })
      } else {
        await persist()
        setFeedback({ tone: 'success', text: 'Avaliação salva.' })
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  // Publicar salva antes: sem isso, a turma marcada e qualquer edição ainda
  // não salva ficavam de fora, e a tela voltava ao que estava no servidor.
  // Se salvar falhar, não publica.
  const publish = async () => {
    if (readOnly) return
    setBusy(true)
    try {
      await persist()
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
    // Ocupado já no clique: um segundo clique não dispara outra geração.
    setBusy(true)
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

  // Imprimir salva antes: a prova e as folhas de resposta saem com o que
  // está na tela. Folha impressa com a versão antiga deixa de ser lida
  // depois que a edição for salva (layout mudou).
  const runExportDocx = async (options) => {
    setBusy(true)
    setModalFeedback(null)
    try {
      if (!readOnly) await persist()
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
      if (!readOnly) await persist()
      await assessments.exportAssessment(id, 'pdf', options)
      setModalFeedback({ tone: 'success', text: options.with_sheets ? 'Prova baixada com a folha de resposta de cada aluno.' : 'Prova baixada em PDF.' })
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const changeShuffle = async (value) => {
    setShuffleBusy(true)
    setModalFeedback(null)
    try {
      const updated = await assessments.update(id, { shuffle_items: value })
      setSavedShuffle(Boolean(updated.shuffle_items))
      setForm((current) => ({ ...current, shuffle_items: Boolean(updated.shuffle_items) }))
    } catch (err) {
      setModalFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setShuffleBusy(false)
    }
  }

  const updateItem = (index, patch) => setForm((current) => ({
    ...current,
    items: current.items.map((item, itemIndex) => itemIndex === index ? { ...item, ...patch } : item),
  }))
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
  const metaLine = [
    kindLabel,
    form.subject,
    form.grade,
    chosenClasses.length > 0 ? `Turma ${chosenClasses.map((c) => c.name).join(', ')}` : '',
  ].filter(Boolean).join(' · ')
  // Prova gerada pela IA: diz por que a questão ficou sem BNCC (A-19/A-21).
  const skillsNotice = !readOnly && missingSkillsNotice(form.items) &&
    `${missingSkillsNotice(form.items)}${form.origin === 'ai'
      ? ` A IA só associa habilidade quando a BNCC${form.subject && form.grade ? ` de ${form.subject} do ${form.grade}` : ''} trata do assunto da questão; vincule uma, se fizer sentido.`
      : ''}`
  // Sugestões de habilidade da IA (F1-17): aceitar uma a uma vira 20 cliques
  // numa prova gerada; o professor confere a lista e aceita de uma vez.
  const pendingSuggestions = readOnly ? 0 : pendingSuggestionCount(form.items)
  const acceptAll = () => {
    setForm((value) => ({ ...value, items: value.items.map(acceptAllSuggestions) }))
    setFeedback({
      tone: 'success',
      text: `${pendingSuggestions} ${pendingSuggestions === 1 ? 'habilidade aceita' : 'habilidades aceitas'}.${autoOn ? '' : ' Salve para manter.'}`,
    })
  }
  const set = (patch) => setForm((value) => ({ ...value, ...patch }))
  // Remover questão: sai na hora, com Desfazer no rodapé (sem diálogo, para
  // apagar várias seguidas). Questão ainda vazia sai sem aviso.
  const removeQuestion = (index) => {
    const item = form.items[index]
    const hasContent = String(item?.prompt ?? '').trim() || (item?.choices ?? []).some((c) => String(c).trim())
    const { items, removed } = removeAt(form.items, index)
    if (!removed) return
    setForm((current) => ({ ...current, items }))
    setEditingIndex((current) => editingAfterRemove(current, index))
    if (!hasContent) return
    setRemovedStack((stack) => [...stack, removed])
    setToastVersion((v) => v + 1)
  }
  const undoRemove = () => {
    const { items, stack, restored } = undoLast(form.items, removedStack)
    if (!restored) return
    setForm((current) => ({ ...current, items }))
    setEditingIndex((current) => editingAfterRestore(current, restored.index))
    setRemovedStack(stack)
    setToastVersion((v) => v + 1)
  }
  const lastRemoved = removedStack[removedStack.length - 1]
  const saveState = isNew || readOnly ? null
    : autoState.status === 'saving' ? { text: 'Salvando…' }
      : autoFailed ? { text: `Não salvou: ${autoState.text}`, tone: 'error', retry: true }
        : waitReason ? { text: waitReason, tone: 'warn' }
          : dirty ? { text: autoOn ? 'Alterações não salvas' : 'Alterações não salvas: clique em Salvar', tone: autoOn ? undefined : 'warn' }
            : autoOn ? { text: autoState.at ? `Salvo às ${TIME_FMT.format(autoState.at)}` : 'Salvo automaticamente' }
              : null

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
                questionCountLabel(n),
                n > 0 ? pointsLabel(totalPoints) : '',
              ].filter(Boolean).join(' · ')}
            </span>
            {!isNew && <Tag tone={status.tone}>{status.label}</Tag>}
            {saveState && (
              <span className={`ae-save${saveState.tone ? ` ae-save--${saveState.tone}` : ''}`} role={saveState.tone === 'error' ? 'alert' : undefined} aria-live="polite">
                {autoState.status === 'saving' && <Spinner />} {saveState.text}
                {saveState.retry && (
                  <> <button type="button" className="ae-save__retry" onClick={() => setAutoState({ status: 'idle' })}>Tentar de novo</button></>
                )}
              </span>
            )}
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
              <IconDownload /> Imprimir
            </Button>
          )}
          {!readOnly && !isNew && n > 0 && (
            <Button variant="secondary" onClick={() => setExportOpen(true)}>
              <IconDownload /> Imprimir
            </Button>
          )}
          {!readOnly && !isNew && n > 0 && sheetSupport(form.items).ok && (
            <Menu
              label="Mais ações da avaliação"
              items={[
                { label: 'Baixar só as folhas de resposta', onSelect: () => setSheetsOpen(true) },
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
        <aside className="ae-aside" aria-label="Dados da avaliação">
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

          <SectionCard title="Aplicação">
            <fieldset className="ae-order" disabled={readOnly}>
              <legend className="pe-field__label">Ordem das questões</legend>
              {[
                { value: false, title: 'Mesma ordem para todos', desc: 'Todos recebem a prova na ordem desta tela.' },
                { value: true, title: 'Embaralhar por aluno', desc: 'Mesmas questões, em ordem diferente para cada aluno.' },
              ].map((opt) => (
                <label key={String(opt.value)} className={`ae-order__opt${Boolean(form.shuffle_items) === opt.value ? ' is-on' : ''}`}>
                  <input
                    type="radio"
                    name="assessment-order"
                    checked={Boolean(form.shuffle_items) === opt.value}
                    onChange={() => set({ shuffle_items: opt.value })}
                  />
                  <span className="ae-order__text">
                    <span className="ae-order__title">{opt.title}</span>
                    <span className="ae-order__desc">{opt.desc}</span>
                  </span>
                </label>
              ))}
            </fieldset>
            <p className="pe-field__hint ae-order__hint">
              {form.shuffle_items
                ? 'Vale na prova digital e no caderno impresso de cada aluno, com folha de respostas própria. A correção acompanha a ordem de cada um. As alternativas não mudam de lugar.'
                : 'O caderno impresso e a prova digital seguem a ordem desta tela.'}
            </p>
            {!isNew && Boolean(savedShuffle ?? data?.shuffle_items) !== Boolean(form.shuffle_items) && (
              <p className="ae-note ae-note--warn" role="status">
                Se você já imprimiu os cadernos, imprima de novo depois de salvar: os impressos antes deixam de ser lidos na correção.
              </p>
            )}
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
                <Button
                  variant="secondary"
                  onClick={() => {
                    setForm((value) => ({ ...value, items: [...value.items, { ...blankItem }] }))
                    setEditingIndex(form.items.length)
                  }}
                >
                  <IconPlus /> Escrever questão
                </Button>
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
              <div className="ae-summary" aria-label="Resumo da prova">
                <p className="ae-summary__main">
                  <strong>{questionCountLabel(n)}</strong>
                  <span aria-hidden="true"> · </span>
                  <strong>{pointsLabel(totalPoints)}</strong>
                </p>
                <p className="ae-summary__sub">
                  {compositionLabel(form.items)}
                  {form.shuffle_items ? ' · ordem embaralhada por aluno' : ''}
                </p>
                <p className="ae-summary__sub">A nota vai para a escala de 0 a 10, proporcional aos pontos de cada questão.</p>
              </div>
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
                    Adicione do banco de questões ou escreva a sua. É preciso ao menos uma questão para publicar.
                  </p>
                )}
              </div>
            ) : (
              <div className="qcard-list">
                {form.items.map((item, index) => (
                  !readOnly && (editingIndex === index || !item.prompt.trim()) ? (
                    <QuestionEditor
                      key={index}
                      item={item}
                      index={index}
                      onChange={(next) => updateItem(index, next)}
                      onDone={() => setEditingIndex(null)}
                      onRemove={() => removeQuestion(index)}
                      locked={gradingLocked}
                      subject={form.subject}
                      grade={form.grade}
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
                      onRemove={readOnly || gradingLocked ? undefined : () => removeQuestion(index)}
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
            setFeedback({ tone: 'success', text: `${count} ${count === 1 ? 'questão adicionada' : 'questões adicionadas'} do banco.${autoOn ? '' : ' Salve para manter.'}` })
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
          assessment={{ ...form, id }}
          classes={classItems}
          onOpenSheets={() => {
            if (busy) return
            setExportOpen(false)
            setModalFeedback(null)
            setSheetsOpen(true)
          }}
          busy={busy}
          onClose={() => {
            if (busy) return
            setExportOpen(false)
            setModalFeedback(null)
          }}
          onShuffleChange={readOnly ? undefined : changeShuffle}
          shuffleBusy={shuffleBusy}
          onDownloadDocx={runExportDocx}
          onDownloadPdf={runExportPdf}
          feedback={modalFeedback}
          onDismissFeedback={() => setModalFeedback(null)}
        />
      )}
      {lastRemoved && (
        <UndoToast
          version={toastVersion}
          message={removedLabel(removedStack).title}
          detail={removedLabel(removedStack).detail}
          onUndo={undoRemove}
          onClose={() => setRemovedStack([])}
        />
      )}
    </div>
  )
}
