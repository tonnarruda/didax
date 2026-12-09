import { bySubject, uniqueById } from '../lib/classSubjects.js'
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import {
  applyAI,
  approvePlan,
  archivePlan,
  diffVersions,
  duplicatePlan,
  exportPlan,
  getPlan,
  listVersions,
  downloadPlanPDF,
  restoreVersion,
  returnPlan,
  sharePlan,
  submitPlanForReview,
  trashPlan,
  unarchivePlan,
  unsharePlan,
  updatePlan,
  completeLesson,
  createAdaptation,
  listAdaptations,
} from '../api/lessonPlans.js'
import { loadDismissed, planSuggestions, saveDismissed } from '../lib/planSuggestions.js'
import { list as listMaterials } from '../api/materials.js'
import { ErrorCode } from '../api/client.js'
import { listClasses } from '../api/classes.js'
import PlanLessons from '../components/PlanLessons.jsx'
import SequenceDialog from '../components/SequenceDialog.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { showApproveAction } from '../lib/rolePath.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import {
  Banner,
  Field,
  Menu,
  Modal,
  Spinner,
  StatusBadge,
} from '../components/ui.jsx'
import {
  IconDocRecent,
  IconPlus,
  IconShare,
  IconSparkles,
  IconTypeMaterial,
} from '../components/icons/Icons.jsx'
import {
  ActivityList,
  BnccBox,
  Button,
  Copilot,
  CriteriaList,
  EditableText,
  PlanSkillsContext,
  ReadOnlyContext,
  ResourceGrid,
  SectionCard,
  StageCard,
  Tag,
  TextList,
  Timeline,
  TucoBox,
} from '../components/planEditor/PlanEditorParts.jsx'
import { durationLabel, relativeDate } from '../lib/format.js'
import { ANNUAL_AI_ACTIONS, annualMeta } from '../lib/annual.js'
import AnnualPlanEditor from '../components/AnnualPlanEditor.jsx'
import './PlanEditorPage.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'
import { useConfirm } from '../components/Confirm.jsx'
import { TabPanel, Tabs } from '../components/Tabs.jsx'
import { isAwaitingReview, planStatus } from '../lib/planStatus.js'

/** Ações de IA do PRD §10. */
const AI_ACTIONS = [
  { action: 'rewrite', label: 'Reescrever' },
  { action: 'simplify', label: 'Simplificar linguagem' },
  { action: 'lengthen', label: 'Ampliar a aula' },
  { action: 'shorten', label: 'Encurtar a aula' },
  { action: 'harden', label: 'Aumentar dificuldade' },
  { action: 'adapt_asd', label: 'Adaptar para TEA' },
  { action: 'adapt_adhd', label: 'Adaptar para TDAH' },
  { action: 'adapt_low_literacy', label: 'Adaptar para baixa alfabetização' },
  { action: 'insert_dynamic', label: 'Criar dinâmica' },
  { action: 'insert_practical_activity', label: 'Inserir atividade prática' },
  { action: 'insert_group_activity', label: 'Inserir atividade em grupo' },
  { action: 'generate_exercises', label: 'Gerar exercícios' },
  { action: 'generate_rubric', label: 'Gerar rubrica' },
  { action: 'generate_materials_list', label: 'Gerar lista de materiais' },
  { action: 'generate_homework', label: 'Gerar dever de casa' },
  { action: 'generate_assessment', label: 'Gerar avaliação', handoff: true },
  { action: 'generate_slides', label: 'Gerar slides', handoff: true },
]

/** P2.5: avisa os códigos que a IA citou e não existem na BNCC. */
function bnccNote(removed) {
  if (!removed?.length) return ''
  return ` Retirei ${removed.length === 1 ? 'o código' : 'os códigos'} ${removed.join(', ')}: não ${
    removed.length === 1 ? 'existe' : 'existem'
  } na BNCC.`
}

/** Motivos de versão de IA que não são ações do rail (histórico). */
const AI_HISTORY_LABELS = { complete: 'Plano completo gerado a partir do rascunho' }

/**
 * Rail de IA do editor: cada botão é uma ação do backend (enums.go, AIAction),
 * com o rótulo dizendo o que ela faz de fato. O rótulo vem de AI_ACTIONS, que
 * também nomeia as ações no histórico de versões.
 */
const IE_AI_GROUPS = [
  { title: 'Ajustar', actions: ['rewrite', 'simplify', 'harden', 'shorten', 'lengthen'] },
  { title: 'Adaptar', actions: ['adapt_asd', 'adapt_adhd', 'adapt_low_literacy'] },
  {
    title: 'Acrescentar',
    actions: [
      'insert_dynamic',
      'insert_practical_activity',
      'insert_group_activity',
      'generate_exercises',
      'generate_rubric',
      'generate_materials_list',
      'generate_homework',
    ],
  },
  { title: 'Criar a partir do plano', actions: ['generate_slides', 'generate_assessment'] },
]

const AI_BY_ACTION = Object.fromEntries(AI_ACTIONS.map((a) => [a.action, a]))

/** Pedido livre ao rail: reescreve o plano seguindo a orientação do professor. */
const ASK_ITEM = { key: 'ask', action: 'rewrite', label: 'Pedir à IA' }
const MAX_INSTRUCTION = 2000

/** Rótulo curto do tipo de material, na lista de materiais do plano. */
const MATERIAL_TYPE_LABEL = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Material' }

/** Abas do editor, na ordem e com os nomes do didax-app. */
const IE_TABS = [
  { id: 'visao', label: 'Visão geral' },
  { id: 'roteiro', label: 'Roteiro da aula' },
  { id: 'avaliacao', label: 'Avaliação' },
  { id: 'materiais', label: 'Materiais e anexos' },
]

/** Ações rápidas de cada aba no Tuco Copilot (as do didax-app que o backend do legado tem). */
const TAB_QUICK = {
  visao: ['adapt_asd', 'adapt_adhd', 'simplify', 'insert_dynamic'],
  roteiro: ['adapt_asd', 'adapt_adhd', 'insert_dynamic', 'shorten'],
  avaliacao: ['generate_rubric', 'generate_exercises', 'generate_assessment'],
  materiais: ['generate_materials_list', 'generate_slides', 'generate_homework'],
}

/** "Só esta aba": a seção que a IA reescreve no backend do legado. */
const TAB_SECTION = { visao: 'objectives', roteiro: 'stages', avaliacao: 'assessment', materiais: 'resources' }

/** Espera antes de salvar. Curto o suficiente para não perder trabalho, longo o
 *  suficiente para não gerar uma versão por tecla digitada. */
const AUTOSAVE_MS = 1500

export default function PlanEditorPage() {
  const confirm = useConfirm()
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  // Confere o saldo antes de chamar a IA; sem crédito, avisa e não chama.
  // Fica ocupado durante a conferência: um segundo clique não dispara outra chamada.
  const creditsShort = async (feature) => {
    setAiBusy('credits')
    const short = await checkCredits([{ feature }])
    if (short) setFeedback({ tone: 'error', text: short })
    setAiBusy(null)
    return Boolean(short)
  }
  const { id } = useParams()
  const navigate = useNavigate()
  const location = useLocation()
  const [params, setParams] = useSearchParams()
  const { readOnly: roleReadOnly, href, isCoordinator } = useRole()

  const { data: loaded, error: loadError, loading, reload } = useAsync(
    (signal) => getPlan(id, signal),
    { deps: [id] }
  )

  /** Rascunho local. O servidor é a verdade; isto é o que o professor digitou. */
  const [draft, setDraft] = useState(null)
  const [version, setVersion] = useState(0)
  const [savedAt, setSavedAt] = useState(null)
  const [saving, setSaving] = useState(false)
  const [lifecycleBusy, setLifecycleBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [conflict, setConflict] = useState(false)
  const [aiBusy, setAiBusy] = useState(null)
  const [instruction, setInstruction] = useState('')
  const [classes, setClasses] = useState([])
  const [dialog, setDialog] = useState(null)
  const [tab, setTab] = useState('visao')
  const [copilotOpen, setCopilotOpen] = useState(false)
  const [addingCriterion, setAddingCriterion] = useState(false)
  const [addingResource, setAddingResource] = useState(false)
  const [scope, setScope] = useState('plano')
  const [newStage, setNewStage] = useState(null)
  const [dismissed, setDismissed] = useState([])
  const [adaptations, setAdaptations] = useState([])
  // Materiais associados ao plano de aula; null enquanto carregam.
  const [planMaterials, setPlanMaterials] = useState(null)
  const [source, setSource] = useState(null)
  const dirtyRef = useRef(false)
  const draftRef = useRef(null)
  const versionRef = useRef(0)
  const inFlightRef = useRef(null) // promise do save em andamento (A8)

  // Sincroniza o rascunho quando o plano chega (ou é recarregado).
  useEffect(() => {
    if (!loaded) return
    const next = { info: loaded.info, content: loaded.content }
    setDraft(next)
    draftRef.current = next
    setVersion(loaded.version)
    versionRef.current = loaded.version
    setConflict(false)
    dirtyRef.current = false
  }, [loaded])

  // Mensagem de boas-vindas depois da geração pelo wizard.
  useEffect(() => {
    if (params.get('novo') !== '1' || !loaded) return
    setFeedback({
      tone: 'success',
      text:
        'Plano gerado pela IA. Revise o conteúdo e ajuste o que precisar — tudo é editável.' +
        bnccNote(location.state?.bnccRemoved),
    })
    const next = new URLSearchParams(params)
    next.delete('novo')
    setParams(next, { replace: true })
  }, [params, loaded, setParams]) // eslint-disable-line react-hooks/exhaustive-deps

  // P3.2: sugestões dispensadas ficam por plano, neste navegador.
  useEffect(() => setDismissed(loadDismissed(id)), [id])

  // P3.3: o original lista as versões adaptadas; a versão adaptada carrega o
  // original (título no banner e comparação lado a lado).
  const sourceId = loaded?.adaptation?.source_plan_id
  useEffect(() => {
    setAdaptations([])
    setSource(null)
    if (!loaded || loaded.kind === 'anual') return
    const ctrl = new AbortController()
    if (sourceId) {
      getPlan(sourceId, ctrl.signal).then(setSource).catch(() => {})
    } else {
      listAdaptations(id, ctrl.signal)
        .then((res) => setAdaptations(Array.isArray(res?.items) ? res.items : []))
        .catch(() => {})
    }
    return () => ctrl.abort()
  }, [id, sourceId, loaded?.kind]) // eslint-disable-line react-hooks/exhaustive-deps

  // Materiais associados a este plano de aula (slides gerados pelo plano e os
  // que o professor associou em Materiais). Sem lista, não sugere slides.
  useEffect(() => {
    setPlanMaterials(null)
    if (!loaded || loaded.kind === 'anual') return
    const ctrl = new AbortController()
    listMaterials({ source_plan_id: id }, ctrl.signal)
      .then((res) => setPlanMaterials(Array.isArray(res?.items) ? res.items : []))
      .catch(() => {})
    return () => ctrl.abort()
  }, [id, loaded?.kind]) // eslint-disable-line react-hooks/exhaustive-deps

  // Flash após duplicar (ou outras navegações com state.flash).
  useEffect(() => {
    const flash = location.state?.flash
    if (!flash) return
    setFeedback({ tone: 'success', text: flash })
    navigate(location.pathname + location.search, { replace: true, state: {} })
  }, [location.pathname, location.search, location.state, navigate])

  const patch = useCallback((mutate) => {
    setDraft((current) => {
      if (!current) return current
      const next = mutate(structuredClone(current))
      draftRef.current = next
      dirtyRef.current = true
      return next
    })
  }, [])

  /**
   * Ação do menu com erro visível. Duplicar, lixeira e exportar não tinham
   * catch: em falha não acontecia nada na tela (M7) e a promise rejeitada só
   * aparecia no console.
   */
  const guarded = (fallback, action) => async () => {
    try {
      await action()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message || fallback })
    }
  }

  /** Persiste o rascunho. `manual` = clique em Salvar (sempre dá feedback). */
  const save = useCallback(async ({ manual = false } = {}) => {
    if (conflict) return
    // Um save por vez: o segundo espera o primeiro terminar, para sair com a
    // versão nova. Dois saves simultâneos davam falso "alterado em outro
    // lugar" (o segundo ia com expectedVersion velho) — A8.
    while (inFlightRef.current) {
      await inFlightRef.current
    }
    const current = draftRef.current
    if (!current) return

    if (!dirtyRef.current) {
      if (manual) {
        setSavedAt((prev) => prev ?? new Date())
        setFeedback({ tone: 'success', text: 'Plano já está salvo.' })
      }
      return
    }

    setSaving(true)
    const run = (async () => {
      try {
        const updated = await updatePlan(id, {
          expectedVersion: versionRef.current,
          info: current.info,
          content: current.content,
        })
        setVersion(updated.version)
        versionRef.current = updated.version
        setSavedAt(new Date())
        // Só fica "limpo" se nada mudou desde o snapshot enviado. Se a pessoa
        // digitou durante o save, o texto novo continua pendente e o debounce
        // salva de novo. Antes, essas letras se perdiam com "Salvo agora" (A8).
        if (draftRef.current === current) dirtyRef.current = false
        if (manual) {
          setFeedback({ tone: 'success', text: 'Plano salvo.' })
        }
      } catch (err) {
        if (err.code === ErrorCode.versionConflict) {
          // Escrita concorrente (FR-18): paramos de salvar e pedimos recarga, em
          // vez de sobrescrever o trabalho de quem chegou primeiro.
          setConflict(true)
          return
        }
        setFeedback({ tone: 'error', text: err.userMessage })
      } finally {
        setSaving(false)
      }
    })()
    inFlightRef.current = run
    try {
      await run
    } finally {
      inFlightRef.current = null
    }
  }, [id, conflict])

  // Salvamento automático com debounce.
  useEffect(() => {
    if (!dirtyRef.current) return undefined
    const timer = setTimeout(() => {
      void save()
    }, AUTOSAVE_MS)
    return () => clearTimeout(timer)
  }, [draft, save])

  // Salva o que estiver pendente ao sair da página.
  useEffect(() => {
    const onLeave = (e) => {
      if (!dirtyRef.current) return
      e.preventDefault()
      e.returnValue = ''
    }
    window.addEventListener('beforeunload', onLeave)
    return () => window.removeEventListener('beforeunload', onLeave)
  }, [])

  // Turmas do professor, para vincular o plano (filtro e cobertura BNCC).
  useEffect(() => {
    const ctrl = new AbortController()
    listClasses(ctrl.signal)
      .then((res) => setClasses(bySubject(Array.isArray(res?.items) ? res.items : [])))
      .catch(() => {})
    return () => ctrl.abort()
  }, [])

  const runAI = async (item, section = 'all', extra = '') => {
    // Gerar slides ou avaliação a partir do plano só repassa: não cobra aqui.
    const handoff = item.action === 'generate_slides' || item.action === 'generate_assessment'
    if (!handoff && (await creditsShort('plano_revisar'))) return
    if (dirtyRef.current) await save()
    setAiBusy(item.key ?? item.action)
    setFeedback(null)
    try {
      const result = await applyAI(id, {
        action: item.action,
        section,
        instruction: extra.trim() || undefined,
        expectedVersion: versionRef.current,
      })
      if (result.handoff) {
        setDialog({ type: 'handoff', handoff: result.handoff })
        return
      }
      const next = { info: result.plan.info, content: result.plan.content }
      setDraft(next)
      draftRef.current = next
      setVersion(result.plan.version)
      versionRef.current = result.plan.version
      setSavedAt(new Date())
      dirtyRef.current = false
      if (item.key === ASK_ITEM.key) setInstruction('')
      setFeedback({ tone: 'success', text: result.summary + bnccNote(result.plan.bncc_removed) })
    } catch (err) {
      if (err.code === ErrorCode.versionConflict) setConflict(true)
      else setFeedback({ tone: 'error', text: err.userMessage })
    } finally {
      setAiBusy(null)
    }
  }

  // P3.3: adaptar um plano de aula cria uma versão separada, ligada ao
  // original, em vez de sobrescrever o plano. Se já existe, só abre.
  const runAdapt = async (item) => {
    // Adaptação que já existe só abre, sem IA nem cobrança.
    if (!adaptations.some((a) => a.action === item.action) && (await creditsShort('plano_revisar'))) return
    if (dirtyRef.current) await save()
    setAiBusy(item.key ?? item.action)
    setFeedback(null)
    try {
      const existed = adaptations.some((a) => a.action === item.action)
      const plan = await createAdaptation(id, item.action)
      navigate(href(`/planos/${plan.id}`), {
        state: {
          flash: existed
            ? 'Esta versão adaptada já existia: abri a que está salva.'
            : 'Versão adaptada criada. O plano original continua igual.',
        },
      })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage })
    } finally {
      setAiBusy(null)
    }
  }

  const dismissSuggestion = (action) => {
    const next = [...dismissed, action]
    setDismissed(next)
    saveDismissed(id, next)
  }

  // P1.2: gera o plano completo sobre o rascunho que veio da sequência.
  const runComplete = async () => {
    if (aiBusy) return
    const hasStages = (draftRef.current?.content?.stages ?? []).length > 0
    if (
      hasStages &&
      !(await confirm({
        title: 'Gerar o plano de novo?',
        message: 'O conteúdo atual do plano será substituído. A versão atual fica guardada no histórico.',
        confirmLabel: 'Gerar de novo',
      }))
    ) {
      return
    }
    if (await creditsShort('plano_gerar')) return
    if (dirtyRef.current) await save()
    setAiBusy('complete')
    setFeedback(null)
    try {
      const p = await completeLesson(id, { expectedVersion: versionRef.current })
      const next = { info: p.info, content: p.content }
      setDraft(next)
      draftRef.current = next
      setVersion(p.version)
      versionRef.current = p.version
      setSavedAt(new Date())
      dirtyRef.current = false
      setFeedback({
        tone: 'success',
        text: 'Plano completo gerado. A versão anterior está no histórico.' + bnccNote(p.bncc_removed),
      })
    } catch (err) {
      if (err.code === ErrorCode.versionConflict) setConflict(true)
      else setFeedback({ tone: 'error', text: err.userMessage })
    } finally {
      setAiBusy(null)
    }
  }

  const runLifecycle = async (label, fn) => {
    if (lifecycleBusy) return
    setLifecycleBusy(true)
    try {
      if (dirtyRef.current && !roleReadOnly) await save()
      await fn()
      await reload()
      setFeedback({ tone: 'success', text: label })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage })
    } finally {
      setLifecycleBusy(false)
    }
  }

  if (loading) {
    return (
      <p role="status" className="pe-loading">
        <Spinner /> Carregando o plano…
      </p>
    )
  }

  if (loadError || !loaded || !draft) {
    const notFound = loadError?.status === 404
    return (
      <div className="pe-fail">
        <h1 className="pe-fail__title">{notFound ? 'Plano não encontrado' : 'Não foi possível abrir o plano'}</h1>
        <p className="pe-fail__text">
          {notFound
            ? 'Ele pode ter sido excluído ou o link está incompleto.'
            : loadError?.userMessage || 'Confira a conexão e tente de novo.'}
        </p>
        <div className="pe-actions">
          <Link to={href('/planos')} className="pe-btn pe-btn--secondary">
            Voltar aos planos
          </Link>
          {!notFound && (
            <Button onClick={reload}>Tentar de novo</Button>
          )}
        </div>
      </div>
    )
  }

  const readOnly = roleReadOnly || loaded.status === 'archived' || loaded.status === 'trashed'
  const bncc = [...(draft.content.competencies ?? []), ...(draft.content.skills ?? [])]
  const isAnnual = loaded.kind === 'anual' && Boolean(draft.content.annual)
  const metaLine = [
    draft.info.subject,
    draft.info.grade,
    isAnnual ? annualMeta(draft.content.annual) : durationLabel(draft.info.duration_minutes),
  ]
    .filter(Boolean)
    .join(' · ')
  // FR-47: no plano anual ficam só as ações de reescrita e adaptação.
  const railGroups = IE_AI_GROUPS.map((g) => ({
    title: g.title,
    items: g.actions
      .filter((a) => !isAnnual || ANNUAL_AI_ACTIONS.has(a))
      .map((a) => ({ key: a, ...AI_BY_ACTION[a] })),
  })).filter((g) => g.items.length > 0)
  const aiDisabled = readOnly || Boolean(aiBusy) || conflict || aiBlocked
  const isAdaptation = Boolean(loaded.adaptation)
  // Uma versão adaptada não é adaptada de novo: o servidor só adapta o original.
  const visibleGroups = isAdaptation ? railGroups.filter((g) => g.title !== 'Adaptar') : railGroups
  const tabSection = scope === 'aba' && !isAnnual ? TAB_SECTION[tab] : 'all'
  const runRail = (item) =>
    !isAnnual && item.action.startsWith('adapt_') ? runAdapt(item) : runAI(item, tabSection)
  // Ações rápidas da aba (didax-app); as demais ficam em "Mais ações".
  const available = new Set(visibleGroups.flatMap((g) => g.items.map((i) => i.key)))
  const quickKeys = isAnnual ? [...available] : (TAB_QUICK[tab] ?? []).filter((a) => available.has(a))
  const quick = quickKeys.map((a) => ({ key: a, ...AI_BY_ACTION[a] }))
  const more = isAnnual
    ? []
    : visibleGroups
        .map((g) => ({ ...g, items: g.items.filter((i) => !quickKeys.includes(i.key)) }))
        .filter((g) => g.items.length > 0)
  const suggestions = readOnly || isAnnual ? [] : planSuggestions(draft.content, dismissed, planMaterials)

  const classIDs = draft.info.class_ids ?? []
  const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()
  const classChoices = uniqueById(classes.filter(
    (c) => (same(c.subject, draft.info.subject) && same(c.grade, draft.info.grade)) || classIDs.includes(c.id),
  ))
  const className = (cid) => classes.find((c) => c.id === cid)?.name ?? cid
  const canPickClass = !readOnly && classIDs.length <= 1 && (classChoices.length > 0 || classIDs.length > 0)
  const lifecycleAction = !roleReadOnly && loaded.status === 'draft' && !isAwaitingReview(loaded)
    ? 'submit'
    : showApproveAction(isCoordinator, loaded.status)
      ? 'approve'
      : null

  const busyLabel = !aiBusy || aiBusy === 'credits'
    ? null
    : aiBusy === ASK_ITEM.key
      ? 'Pedido livre'
      : aiBusy === 'complete'
        ? 'Plano completo'
        : AI_BY_ACTION[aiBusy]?.label

  const status = planStatus(loaded)
  const saveText = saving
    ? 'Salvando…'
    : conflict
      ? 'Salvamento pausado'
      : savedAt
        ? `Salvo às ${TIME_FMT.format(savedAt)}`
        : 'Todas as mudanças são salvas automaticamente'

  const copilotProps = {
    quick,
    more,
    scope,
    setScope: isAnnual ? null : setScope,
    tabLabel: IE_TABS.find((t) => t.id === tab)?.label,
    aiBusy,
    busyLabel,
    disabled: aiDisabled,
    instruction,
    setInstruction,
    askKey: ASK_ITEM.key,
    maxInstruction: MAX_INSTRUCTION,
    chatHref: isAnnual ? null : href(`/ia-didax?plano=${encodeURIComponent(id)}`),
    ChatLink: Link,
  }
  const stages = draft.content.stages ?? []
  const setStages = (next) => patch((d) => ((d.content.stages = next), d))

  return (
    <div className="pe">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/planos')}>Planos de aula</Link> /{' '}
        <span className="pe-crumbs__here">{isAnnual ? 'Plano anual' : readOnly ? 'Ver plano' : 'Editar plano'}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField
            value={draft.info.title}
            readOnly={readOnly}
            onChange={(v) => patch((d) => ((d.info.title = v), d))}
          />
          <div className="pe-head__meta">
            <span>
              {metaLine || '—'}
              {isAnnual ? '' : classIDs.length > 0 ? ` · Turma ${classIDs.map(className).join(', ')}` : ''}
            </span>
            <Tag tone={status.tone}>{status.label}</Tag>
            {!readOnly && (
              <span role="status" className={conflict ? 'pe-head__save pe-head__save--error' : 'pe-head__save'}>
                {saving && <Spinner />} · {saveText}
              </span>
            )}
          </div>
        </div>
        <div className="pe-head__actions ie-head__actions">
          {lifecycleAction === 'submit' && (
            <Button
              className="pe-head__primary"
              disabled={conflict || saving || lifecycleBusy}
              onClick={() => runLifecycle('Plano enviado para aprovação.', () => submitPlanForReview(id))}
            >
              {lifecycleBusy ? <Spinner /> : null}
              Enviar para aprovação
            </Button>
          )}
          {lifecycleAction === 'approve' && (
            <Button className="pe-head__primary" disabled={conflict || saving || lifecycleBusy} onClick={() => setDialog({ type: 'review' })}>
              {lifecycleBusy ? <Spinner /> : null}
              Aprovar
            </Button>
          )}
          <Menu
            items={[
              { label: 'Compartilhar', onSelect: () => setDialog({ type: 'share' }) },
              {
                label: 'Trocar turma',
                hidden: !canPickClass || isAnnual,
                onSelect: () => setDialog({ type: 'class' }),
              },
              {
                label: 'Salvar agora',
                hidden: readOnly,
                disabled: conflict || saving,
                onSelect: () => void save({ manual: true }),
              },
              { label: 'Histórico', onSelect: () => setDialog({ type: 'history' }) },
              {
                label: 'Baixar PDF',
                onSelect: guarded('Não foi possível baixar o PDF do plano.', async () => {
                  if (dirtyRef.current) await save()
                  await downloadPlanPDF(id)
                }),
              },
              {
                label: 'Exportar Markdown',
                onSelect: guarded('Não foi possível exportar o plano.', () => exportPlan(id, 'markdown')),
              },
              {
                label: 'Exportar HTML',
                onSelect: guarded('Não foi possível exportar o plano.', () => exportPlan(id, 'html')),
              },
              {
                label: 'Exportar JSON',
                onSelect: guarded('Não foi possível exportar o plano.', () => exportPlan(id, 'json')),
              },
              {
                label: 'Duplicar',
                hidden: roleReadOnly,
                onSelect: guarded('Não foi possível duplicar o plano.', async () => {
                  const copy = await duplicatePlan(id)
                  navigate(href(`/planos/${copy.id}`), { state: { flash: 'Plano duplicado.' } })
                }),
              },
              {
                label: loaded.status === 'archived' ? 'Desarquivar' : 'Arquivar',
                hidden: roleReadOnly || loaded.status === 'trashed',
                onSelect: () =>
                  runLifecycle(
                    loaded.status === 'archived' ? 'Plano desarquivado.' : 'Plano arquivado.',
                    () => (loaded.status === 'archived' ? unarchivePlan(id) : archivePlan(id)),
                  ),
              },
              {
                label: 'Mover para a lixeira',
                danger: true,
                hidden: roleReadOnly || loaded.status === 'trashed',
                onSelect: guarded('Não foi possível mover o plano para a lixeira.', async () => {
                  await trashPlan(id)
                  navigate(href('/planos'))
                }),
              },
            ]}
          />
        </div>
      </header>

      {conflict && (
        <Banner tone="error">
          Este plano foi alterado em outro lugar. Recarregue para ver a versão atual — o
          salvamento automático está pausado para não sobrescrever o trabalho de ninguém.{' '}
          <button type="button" className="banner__inline" onClick={reload}>
            Recarregar agora
          </button>
        </Banner>
      )}
      {feedback && (
        <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>
          {feedback.text}
        </Banner>
      )}
      {loaded?.review_comment && loaded?.status === 'draft' && (
        <Banner tone="info">
          Devolutiva do coordenador: {loaded.review_comment}
          {loaded.review_due_at ? ` · prazo ${new Date(loaded.review_due_at).toLocaleDateString('pt-BR')}` : ''}
        </Banner>
      )}
      {roleReadOnly && !conflict && (
        <Banner tone="info">
          {loaded.status === 'draft'
            ? 'Rascunho do professor — revise e aprove para publicar.'
            : 'Visão da escola — somente leitura. Você pode compartilhar e exportar.'}
        </Banner>
      )}
      {!roleReadOnly && isAwaitingReview(loaded) && !conflict && (
        <Banner tone="info">Plano enviado para aprovação — aguarde o coordenador.</Banner>
      )}
      {!roleReadOnly && readOnly && !conflict && (
        <Banner tone="info">
          {loaded.status === 'archived'
            ? 'Este plano está arquivado e é somente leitura. Desarquive para editar.'
            : 'Este plano está na lixeira. Restaure para editar.'}
        </Banner>
      )}

      {loaded.sequence && !isAnnual && (
        <div className="pe-notice">
          <span className="pe-notice__text">
            Aula {loaded.sequence.position} de {loaded.sequence.total} da unidade{' '}
            <strong>“{loaded.sequence.unit_title}”</strong> ·{' '}
            <Link to={href(`/planos/${loaded.sequence.annual_plan_id}`)}>ver plano anual</Link>
          </span>
          {!readOnly && (
            <span className="pe-notice__actions">
              <AICost feature="plano_gerar" />
              <Button
                variant={stages.length ? 'secondary' : 'primary'}
                disabled={Boolean(aiBusy) || conflict || aiBlocked}
                onClick={runComplete}
              >
                {aiBusy === 'complete' ? <Spinner /> : <IconSparkles />}
                {stages.length ? 'Gerar de novo' : 'Gerar plano completo com IA'}
              </Button>
            </span>
          )}
        </div>
      )}

      <div className="pe-workspace">
        <ReadOnlyContext.Provider value={readOnly}>
          <PlanSkillsContext.Provider value={bncc}>
            <div className="pe-canvas">
              {isAnnual ? (
                <AnnualPlanEditor
                  draft={draft}
                  patch={patch}
                  readOnly={readOnly}
                  onGenerateLessons={
                    roleReadOnly || conflict ? undefined : (periodIndex, unitIndex) => setDialog({ type: 'sequence', periodIndex, unitIndex })
                  }
                />
              ) : (
                <>
                  <Tabs
                    tabs={IE_TABS.map((t, i) => ({
                      id: t.id,
                      label:
                        t.id === 'roteiro' ? (
                          <>
                            {i + 1}. {t.label} <Tag>{draft.info.duration_minutes || 0} min</Tag>
                          </>
                        ) : (
                          `${i + 1}. ${t.label}`
                        ),
                    }))}
                    active={tab}
                    onChange={setTab}
                    idPrefix="ie"
                    label="Seções do plano"
                    className="pe-tabs"
                  />

                  <TabPanel idPrefix="ie" id={tab} className="pe-panel">
                    {tab === 'visao' && (
                      <>
                        {isAdaptation && (
                          <div className="pe-notice">
                            <span className="pe-notice__text">
                              <Tag tone="positive">Versão adaptada ({loaded.adaptation.label})</Tag> de{' '}
                              <Link to={href(`/planos/${loaded.adaptation.source_plan_id}`)}>
                                {source?.info?.title || 'plano original'}
                              </Link>
                            </span>
                            {source && (
                              <Button variant="secondary" onClick={() => setDialog({ type: 'compare' })}>
                                Comparar com o original
                              </Button>
                            )}
                          </div>
                        )}
                        {adaptations.length > 0 && (
                          <div className="pe-notice">
                            <span className="pe-notice__text">
                              Versões adaptadas:{' '}
                              {adaptations.map((a) => (
                                <Link key={a.id} className="pe-chip-link" to={href(`/planos/${a.id}`)}>
                                  {a.label}
                                </Link>
                              ))}
                            </span>
                          </div>
                        )}
                        {suggestions.length > 0 && (
                          <TucoBox title="Próximos passos sugeridos pelo Tuco">
                            <ul className="pe-tuco__list" aria-label="Próximos passos sugeridos">
                              {suggestions.map((sg) => (
                                <li key={sg.action} className="pe-tuco__item">
                                  <span className="pe-tuco__text">{sg.text}</span>
                                  <span className="pe-tuco__actions">
                                    <Button
                                      variant="secondary"
                                      disabled={aiDisabled}
                                      onClick={() => runAI({ key: sg.action, ...AI_BY_ACTION[sg.action] }, 'all')}
                                    >
                                      {aiBusy === sg.action ? <Spinner /> : null}
                                      {AI_BY_ACTION[sg.action].label}
                                    </Button>
                                    <button
                                      type="button"
                                      className="pe-link-btn"
                                      aria-label={`Dispensar: ${AI_BY_ACTION[sg.action].label}`}
                                      onClick={() => dismissSuggestion(sg.action)}
                                    >
                                      Ocultar
                                    </button>
                                  </span>
                                </li>
                              ))}
                            </ul>
                          </TucoBox>
                        )}

                        <SectionCard id="ie-sec-objectives" title="Objetivos de aprendizagem">
                          <TextList
                            items={draft.content.objectives ?? []}
                            itemLabel="objetivo"
                            addLabel="Adicionar objetivo"
                            placeholder="Ex.: Compreender o conceito de frações equivalentes"
                            emptyText="Nenhum objetivo. Adicione pelo menos um."
                            onChange={(objectives) => patch((d) => ((d.content.objectives = objectives), d))}
                          />
                        </SectionCard>

                        <SectionCard id="ie-sec-bncc" title="Habilidades BNCC relacionadas">
                          <BnccBox
                            locked={draft.content.competencies ?? []}
                            skills={draft.content.skills ?? []}
                            onChange={(skills) => patch((d) => ((d.content.skills = skills), d))}
                          />
                        </SectionCard>

                        <SectionCard id="ie-sec-syllabus" title="Objetos de conhecimento">
                          <EditableText
                            label="objetos de conhecimento"
                            rows={3}
                            allowEmpty
                            value={draft.content.syllabus ?? ''}
                            placeholder="Conteúdos e tópicos"
                            emptyText="Nenhum objeto de conhecimento descrito."
                            onSave={(v) => patch((d) => ((d.content.syllabus = v), d))}
                          />
                        </SectionCard>

                        <SectionCard id="ie-sec-methodology" title="Metodologia">
                          <EditableText
                            label="metodologia"
                            rows={3}
                            allowEmpty
                            value={draft.content.methodology ?? ''}
                            placeholder="Metodologia da aula"
                            emptyText="Nenhuma metodologia descrita."
                            onSave={(v) => patch((d) => ((d.content.methodology = v), d))}
                          />
                        </SectionCard>

                        <PlanLessons
                          planId={id}
                          classes={classes}
                          subject={draft.info.subject}
                          grade={draft.info.grade}
                          planClassIds={draft.info.class_ids ?? []}
                          readOnly={readOnly || conflict}
                          beforeChange={async () => {
                            if (dirtyRef.current) await save()
                          }}
                          onLinkedClass={reload}
                          onError={(err) => setFeedback({ tone: 'error', text: err.userMessage || err.message })}
                        />
                      </>
                    )}

                    {tab === 'roteiro' && (
                      <>
                        <Timeline stages={stages} total={draft.info.duration_minutes} />

                        <ol className="pe-stack-4">
                          {stages.map((s, i) => (
                            <StageCard
                              key={`${i}-${s.name}`}
                              stage={s}
                              index={i}
                              onSave={(next) => setStages(stages.map((y, j) => (j === i ? next : y)))}
                              onDelete={() => setStages(stages.filter((_, j) => j !== i))}
                            />
                          ))}
                          {newStage && (
                            <StageCard
                              key="new"
                              stage={newStage}
                              index={stages.length}
                              startEditing
                              onCancelNew={() => setNewStage(null)}
                              onDelete={() => setNewStage(null)}
                              onSave={(s) => {
                                setStages([...stages, s])
                                setNewStage(null)
                              }}
                            />
                          )}
                        </ol>

                        {stages.length === 0 && !newStage && (
                          <p className="pe-empty">O roteiro está vazio. Adicione a primeira etapa da aula.</p>
                        )}

                        {!readOnly && !newStage && (
                          <div className="pe-row">
                            <Button
                              variant="secondary"
                              onClick={() =>
                                setNewStage({ name: '', duration_minutes: 10, description: '', teacher_script: '', student_action: '', skills: [] })
                              }
                            >
                              <IconPlus /> Adicionar etapa
                            </Button>
                          </div>
                        )}

                        <SectionCard id="ie-sec-activities" title="Atividades em classe">
                          <ActivityList
                            activities={draft.content.activities ?? []}
                            onChange={(activities) => patch((d) => ((d.content.activities = activities), d))}
                          />
                        </SectionCard>

                        <SectionCard id="ie-sec-homework" title="Tarefa de casa">
                          <EditableText
                            label="tarefa de casa"
                            rows={3}
                            allowEmpty
                            value={draft.content.homework ?? ''}
                            placeholder="Tarefa para casa"
                            emptyText="Sem tarefa de casa."
                            onSave={(v) => patch((d) => ((d.content.homework = v), d))}
                          />
                        </SectionCard>
                      </>
                    )}

                    {tab === 'avaliacao' && (
                      <>
                        <div className="pe-section-head">
                          <h2 className="pe-section-head__title">Critérios e instrumentos de avaliação</h2>
                          {!readOnly && !addingCriterion && (
                            <Button variant="secondary" onClick={() => setAddingCriterion(true)}>
                              <IconPlus /> Adicionar critério
                            </Button>
                          )}
                        </div>
                        <CriteriaList
                          items={draft.content.assessment ?? []}
                          adding={addingCriterion}
                          setAdding={setAddingCriterion}
                          onChange={(assessment) => patch((d) => ((d.content.assessment = assessment), d))}
                        />
                        {(draft.content.assessment ?? []).length === 0 && !addingCriterion && (
                          <p className="pe-empty">Nenhum critério de avaliação. Adicione ao menos um para acompanhar a aprendizagem.</p>
                        )}
                      </>
                    )}

                    {tab === 'materiais' && (
                      <>
                        <SectionCard
                          id="ie-sec-materials"
                          title="Materiais e recursos da aula"
                          action={
                            !readOnly && !addingResource ? (
                              <Button variant="secondary" onClick={() => setAddingResource(true)}>
                                <IconPlus /> Adicionar recurso
                              </Button>
                            ) : null
                          }
                        >
                          <ResourceGrid
                            items={draft.content.resources ?? []}
                            adding={addingResource}
                            setAdding={setAddingResource}
                            onChange={(resources) => patch((d) => ((d.content.resources = resources), d))}
                          />
                        </SectionCard>

                        {planMaterials && (planMaterials.length > 0 || !readOnly) && (
                          <SectionCard
                            title="Materiais desta aula"
                            action={
                              !readOnly ? (
                                <Link className="pe-btn pe-btn--secondary" to={href(`/materiais/novo?plano=${encodeURIComponent(id)}`)}>
                                  <IconPlus /> Novo material
                                </Link>
                              ) : null
                            }
                          >
                            {planMaterials.length === 0 ? (
                              <p className="pe-empty">Nenhum material criado a partir deste plano ainda.</p>
                            ) : (
                              <ul className="pe-divided" aria-label="Materiais desta aula">
                                {planMaterials.map((m) => (
                                  <li key={m.id} className="pe-file">
                                    <IconTypeMaterial className="pe-file__icon" />
                                    <div className="pe-file__main">
                                      <Link className="pe-file__name" to={href(`/materiais/${m.id}`)}>
                                        {m.title}
                                      </Link>
                                      <p className="pe-file__detail">{MATERIAL_TYPE_LABEL[m.type] ?? 'Material'}</p>
                                    </div>
                                  </li>
                                ))}
                              </ul>
                            )}
                          </SectionCard>
                        )}

                        <SectionCard title="Arquivos anexados">
                          {!(loaded.wizard_input?.attachments?.length > 0) ? (
                            <p className="pe-empty">Nenhum arquivo anexado.</p>
                          ) : (
                            <ul className="pe-divided">
                              {loaded.wizard_input.attachments.map((a) => (
                                <li key={a.name} className="pe-file">
                                  <IconDocRecent className="pe-file__icon" />
                                  <div className="pe-file__main">
                                    <p className="pe-file__name" title={a.name}>
                                      {a.name}
                                    </p>
                                    <p className="pe-file__detail">Enviado na criação do plano</p>
                                  </div>
                                </li>
                              ))}
                            </ul>
                          )}
                        </SectionCard>

                        <SectionCard id="ie-sec-references" title="Notas pedagógicas e orientações do Tuco">
                          <EditableText
                            label="notas e referências"
                            rows={4}
                            allowEmpty
                            onDelete={draft.content.notes ? () => patch((d) => ((d.content.notes = ''), d)) : undefined}
                            value={draft.content.notes ?? ''}
                            placeholder="Anotações, referências, links…"
                            emptyText="Sem notas."
                            onSave={(v) => patch((d) => ((d.content.notes = v), d))}
                          />
                        </SectionCard>
                      </>
                    )}
                  </TabPanel>
                </>
              )}
            </div>
          </PlanSkillsContext.Provider>
        </ReadOnlyContext.Provider>

        {/* Desktop: painel fixo ao lado das abas. Somente leitura não recebe ação da IA. */}
        {!readOnly && (
          <aside className="pe-aside" aria-label="Ações com IA">
            <Copilot {...copilotProps} onRun={runRail} onAsk={() => runAI(ASK_ITEM, 'all', instruction)} />
          </aside>
        )}
      </div>

      {/* Celular e tablet: botão fixo que abre o Tuco num modal. */}
      {!readOnly && (
        <Button className="pe-fab" onClick={() => setCopilotOpen(true)}>
          <IconSparkles /> Tuco Copilot
        </Button>
      )}
      {copilotOpen && (
        <Modal title="Tuco Copilot" onClose={() => setCopilotOpen(false)}>
          <Copilot
            {...copilotProps}
            showTitle={false}
            idSuffix="-sheet"
            onRun={(item) => {
              setCopilotOpen(false)
              runRail(item)
            }}
            onAsk={() => {
              setCopilotOpen(false)
              runAI(ASK_ITEM, 'all', instruction)
            }}
          />
        </Modal>
      )}

      {dialog?.type === 'sequence' && isAnnual && (
        <SequenceDialog
          annualId={id}
          info={draft.info}
          period={draft.content.annual.periods[dialog.periodIndex]}
          periodIndex={dialog.periodIndex}
          unit={draft.content.annual.periods[dialog.periodIndex].units[dialog.unitIndex]}
          unitIndex={dialog.unitIndex}
          classes={classes}
          beforeGenerate={async () => {
            // O servidor lê a unidade do plano salvo: salva antes o que foi editado.
            if (dirtyRef.current) await save()
          }}
          onClose={() => setDialog(null)}
        />
      )}

      {dialog?.type === 'compare' && source && (
        <CompareDialog
          original={source}
          adapted={{ info: draft.info, content: draft.content }}
          label={loaded.adaptation?.label}
          onClose={() => setDialog(null)}
        />
      )}

      {dialog?.type === 'history' && (
        <HistoryDialog
          planId={id}
          currentVersion={version}
          readOnly={readOnly}
          onClose={() => setDialog(null)}
          onRestored={async (n) => {
            setDialog(null)
            await reload()
            setFeedback({ tone: 'success', text: `Versão ${n} restaurada como nova versão.` })
          }}
        />
      )}

      {dialog?.type === 'class' && (
        <Modal
          title="Turma do plano"
          onClose={() => setDialog(null)}
          footer={
            <Button onClick={() => setDialog(null)}>Concluir</Button>
          }
        >
          <Field
            label="Turma"
            htmlFor="pe-class"
            hint="O plano entra no filtro e no relatório de cobertura BNCC da turma. Depois de aprovado, os alunos da turma também o veem."
          >
            <select
              id="pe-class"
              className="select"
              value={classIDs[0] ?? ''}
              onChange={(e) => patch((d) => ((d.info.class_ids = e.target.value ? [e.target.value] : []), d))}
            >
              <option value="">Sem turma</option>
              {classChoices.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
              {classIDs[0] && !classChoices.some((c) => c.id === classIDs[0]) && (
                <option value={classIDs[0]}>{className(classIDs[0])}</option>
              )}
            </select>
          </Field>
        </Modal>
      )}

      {dialog?.type === 'share' && (
        <ShareDialog
          planId={id}
          shares={loaded.shares ?? []}
          onClose={() => setDialog(null)}
          onChanged={async (text) => {
            await reload()
            setFeedback({ tone: 'success', text })
          }}
        />
      )}

      {dialog?.type === 'review' && (
        <ReviewDialog
          busy={lifecycleBusy}
          onClose={() => setDialog(null)}
          onApprove={(review) => {
            setDialog(null)
            return runLifecycle('Plano aprovado e publicado.', () => approvePlan(id, review))
          }}
          onReturn={async (review) => {
            setDialog(null)
            if (!isCoordinator) {
              return runLifecycle('Plano devolvido para revisão.', () => returnPlan(id, review))
            }
            // Devolvido, o plano volta a ser rascunho do professor e some para a
            // coordenação: recarregar daria "não encontrado". Volta para a lista.
            if (lifecycleBusy) return
            setLifecycleBusy(true)
            try {
              await returnPlan(id, review)
              navigate(href('/planos'), { state: { flash: 'Plano devolvido para revisão.' } })
            } catch (err) {
              setFeedback({ tone: 'error', text: err.userMessage })
              setLifecycleBusy(false)
            }
          }}
        />
      )}

      {dialog?.type === 'handoff' && (
        <HandoffDialog
          handoff={dialog.handoff}
          onClose={() => setDialog(null)}
          onAssessment={() => {
            const seed = {
              ...dialog.handoff.seed,
              idempotency_key: crypto.randomUUID(),
            }
            sessionStorage.setItem('didax.assessment.handoff', JSON.stringify(seed))
            navigate('/avaliacoes/novo?handoff=1')
          }}
          onMaterial={() => {
            const seed = {
              ...dialog.handoff.seed,
              type: 'slides',
              idempotency_key: crypto.randomUUID(),
            }
            sessionStorage.setItem('didax.material.handoff', JSON.stringify(seed))
            navigate('/materiais/novo?handoff=1')
          }}
        />
      )}
    </div>
  )
}

/* ------------------------------------------------------------- auxiliares --- */

const TIME_FMT = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })

/**
 * Título editável com cara de h1: quebra linha como o título do didax-app em
 * vez de cortar o texto. Enter não cria parágrafo (o título é uma linha só).
 */
function TitleField({ value, readOnly, onChange }) {
  const ref = useRef(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return undefined
    const fit = () => {
      el.style.height = 'auto'
      el.style.height = `${el.scrollHeight}px`
    }
    fit()
    window.addEventListener('resize', fit)
    return () => window.removeEventListener('resize', fit)
  }, [value])
  return (
    <textarea
      ref={ref}
      rows={1}
      className="pe-head__title"
      value={value}
      readOnly={readOnly}
      onChange={(e) => onChange(e.target.value.replace(/\n/g, ' '))}
      onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
      placeholder="Título do plano"
      aria-label="Título do plano"
    />
  )
}

/* ---------------------------------------------------------------- diálogos -- */

function HistoryDialog({ planId, currentVersion, readOnly, onClose, onRestored }) {
  const { data, error, loading, reload } = useAsync((signal) => listVersions(planId, signal))
  const [diff, setDiff] = useState(null)
  const [busy, setBusy] = useState(false)

  const versions = data?.items ?? []

  const compare = async (number) => {
    setDiff({ loading: true, from: number, to: currentVersion })
    try {
      const result = await diffVersions(planId, number, currentVersion)
      setDiff({ ...result, loading: false })
    } catch (err) {
      setDiff({ error: err, loading: false, from: number, to: currentVersion })
    }
  }

  const restore = async (number) => {
    setBusy(true)
    try {
      await restoreVersion(planId, number)
      onRestored(number)
    } catch (err) {
      setDiff({ error: err, loading: false })
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal title="Histórico de versões" onClose={onClose} wide>
      {loading && <PanelLoading rows={3} label="Carregando versões" />}
      {error && <PanelError error={error} onRetry={reload} />}

      {!loading && !error && (
        <ul className="history">
          {versions.map((v) => (
            <li key={v.number} className="history__row">
              <span className="history__num">v{v.number}</span>
              <div className="history__body">
                <strong>{reasonLabel(v.reason)}</strong>
                <span>
                  {v.author.name || v.author.user_id} <span className="dot">•</span>{' '}
                  {relativeDate(v.created_at)}
                </span>
              </div>
              <div className="history__actions">
                {v.number !== currentVersion && (
                  <button type="button" className="btn btn--subtle" onClick={() => compare(v.number)}>
                    Comparar
                  </button>
                )}
                {v.number !== currentVersion && !readOnly && (
                  <button
                    type="button"
                    className="btn btn--ghost"
                    disabled={busy}
                    onClick={() => restore(v.number)}
                  >
                    Restaurar
                  </button>
                )}
                {v.number === currentVersion && (
                  <>
                    <span className="history__current">Atual</span>
                    {v.status && <StatusBadge status={v.status} />}
                  </>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}

      {diff && (
        <div className="diff">
          <h3 className="diff__title">
            Diferenças entre v{diff.from} e v{diff.to}
          </h3>
          {diff.loading && <Spinner />}
          {diff.error && <PanelError error={diff.error} />}
          {!diff.loading && !diff.error && diff.changes?.length === 0 && (
            <p className="diff__empty">Nenhuma diferença entre essas versões.</p>
          )}
          {!diff.loading &&
            diff.changes?.map((change) => (
              <div className="diff__row" key={change.field}>
                <code>{change.field}</code>
                <div className="diff__values">
                  <span className="diff__before">{stringify(change.before)}</span>
                  <span className="diff__after">{stringify(change.after)}</span>
                </div>
              </div>
            ))}
        </div>
      )}
    </Modal>
  )
}

function ShareDialog({ planId, shares, onClose, onChanged }) {
  const [target, setTarget] = useState('user')
  const [targetId, setTargetId] = useState('')
  const [access, setAccess] = useState('view')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await sharePlan(planId, { target, targetId, access })
      await onChanged('Plano compartilhado.')
      setTargetId('')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  const revoke = async (shareId) => {
    setBusy(true)
    try {
      await unsharePlan(planId, shareId)
      await onChanged('Compartilhamento revogado.')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  const targetHint = {
    user: 'ID do professor, ex.: usr_bruno',
    class: 'ID da turma, ex.: cls_9a',
    school: 'Deixe vazio para usar a sua escola',
  }[target]

  return (
    <Modal title="Compartilhar plano" onClose={onClose}>
      <form className="share" onSubmit={submit}>
        <Field label="Compartilhar com" htmlFor="share-target">
          <select
            id="share-target"
            className="select"
            value={target}
            onChange={(e) => setTarget(e.target.value)}
          >
            <option value="user">Outro professor</option>
            <option value="class">Uma turma</option>
            <option value="school">Toda a escola</option>
          </select>
        </Field>

        <Field label="Destinatário" hint={targetHint} htmlFor="share-target-id">
          <input
            id="share-target-id"
            className="input"
            value={targetId}
            onChange={(e) => setTargetId(e.target.value)}
            placeholder={target === 'school' ? 'sch_a' : ''}
          />
        </Field>

        <Field label="Permissão" htmlFor="share-access">
          <select
            id="share-access"
            className="select"
            value={access}
            onChange={(e) => setAccess(e.target.value)}
          >
            <option value="view">Somente visualizar</option>
            <option value="edit">Visualizar e editar</option>
          </select>
        </Field>

        {error && <Banner tone="error">{error.userMessage}</Banner>}

        <button type="submit" className="btn btn--primary" disabled={busy}>
          {busy ? <Spinner /> : <IconShare />} Compartilhar
        </button>
      </form>

      {shares.length > 0 && (
        <>
          <h3 className="share__list-title">Compartilhamentos ativos</h3>
          <ul className="share__list">
            {shares.map((s) => (
              <li key={s.id}>
                <span>
                  <strong>{targetLabel(s.target)}</strong> {s.target_id}
                  <span className="dot">•</span>
                  {s.access === 'edit' ? 'pode editar' : 'somente leitura'}
                </span>
                <button
                  type="button"
                  className="btn btn--subtle"
                  disabled={busy}
                  onClick={() => revoke(s.id)}
                >
                  Revogar
                </button>
              </li>
            ))}
          </ul>
        </>
      )}
    </Modal>
  )
}

function ReviewDialog({ busy, onClose, onApprove, onReturn }) {
  const [comment, setComment] = useState('')
  const [dueAt, setDueAt] = useState('')
  const review = () => ({
    comment: comment.trim(),
    dueAt: dueAt ? new Date(dueAt).toISOString() : undefined,
  })
  return (
    <Modal
      title="Revisão pedagógica"
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={busy}>
            Cancelar
          </button>
          <button
            type="button"
            className="btn btn--ghost"
            disabled={busy || !comment.trim()}
            onClick={() => onReturn(review())}
          >
            Devolver
          </button>
          <button type="button" className="btn btn--primary" disabled={busy} onClick={() => onApprove(review())}>
            Aprovar
          </button>
        </>
      }
    >
      <Field label="Comentário pedagógico">
        <textarea
          className="input"
          rows={4}
          value={comment}
          onChange={(e) => setComment(e.target.value)}
          placeholder="Obrigatório na devolutiva; opcional na aprovação."
        />
      </Field>
      <Field label="Prazo">
        <input className="input" type="datetime-local" value={dueAt} onChange={(e) => setDueAt(e.target.value)} />
      </Field>
    </Modal>
  )
}

/**
 * Handoff (FR-33). Os módulos de destino ainda não existem, então mostramos o
 * payload que já está pronto para eles — em vez de um botão que não leva a nada.
 */
function HandoffDialog({ handoff, onClose, onAssessment, onMaterial }) {
  const isMaterial = handoff.module === 'slides' || handoff.module === 'materials'
  const moduleLabel = isMaterial ? 'Materiais' : 'Avaliações'
  return (
    <Modal
      title={`Material para o módulo ${moduleLabel}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Fechar
          </button>
          {handoff.module === 'avaliacoes' && (
            <button type="button" className="btn btn--primary" onClick={onAssessment}>
              Criar avaliação
            </button>
          )}
          {isMaterial && (
            <button type="button" className="btn btn--primary" onClick={onMaterial}>
              Criar material
            </button>
          )}
        </>
      }
    >
      <Banner tone="info">
        O plano não foi alterado. Este conteúdo está pronto para o módulo {moduleLabel}.
      </Banner>

      <dl className="review" style={{ marginTop: 14 }}>
        <div className="review__row">
          <dt>Título</dt>
          <dd>{handoff.seed.title}</dd>
        </div>
        <div className="review__row">
          <dt>Disciplina / Ano</dt>
          <dd>
            {handoff.seed.subject} · {handoff.seed.grade}
          </dd>
        </div>
        <div className="review__row">
          <dt>Roteiro</dt>
          <dd>{handoff.seed.outline.join(' → ') || '—'}</dd>
        </div>
        <div className="review__row">
          <dt>Objetivos</dt>
          <dd>
            <ul style={{ paddingLeft: 16 }}>
              {handoff.seed.objectives.map((o) => (
                <li key={o}>{o}</li>
              ))}
            </ul>
          </dd>
        </div>
        <div className="review__row">
          <dt>BNCC</dt>
          <dd>
            {[...handoff.seed.competencies, ...handoff.seed.skills]
              .map((r) => r.code)
              .join(', ') || '—'}
          </dd>
        </div>
      </dl>
    </Modal>
  )
}

function reasonLabel(reason = '') {
  if (reason.startsWith('restored:')) return `Restaurou a versão ${reason.split(':')[1]}`
  if (reason.startsWith('ai:')) {
    const action = reason.slice(3)
    const found = AI_ACTIONS.find((a) => a.action === action)
    return `IA — ${found?.label ?? AI_HISTORY_LABELS[action] ?? action}`
  }
  return (
    {
      created: 'Plano criado',
      updated: 'Edição manual',
      published: 'Plano publicado',
      approved: 'Plano aprovado pelo coordenador',
      duplicated: 'Criado como cópia',
      sequenced: 'Criado pela sequência da unidade do plano anual',
    }[reason] ?? reason
  )
}

function targetLabel(target) {
  return { user: 'Professor', class: 'Turma', school: 'Escola' }[target] ?? target
}

function stringify(value) {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'string') return value || '(vazio)'
  if (Array.isArray(value)) return value.map(stringify).join(' · ')
  if (typeof value === 'object') return JSON.stringify(value)
  return String(value)
}

/* ------------------------------------------------ comparação (P3.3) --- */

function CompareColumn({ title, plan }) {
  const c = plan.content ?? {}
  return (
    <div className="ie-compare__col">
      <h3 className="ie-compare__head">{title}</h3>
      <h4 className="ie-compare__sub">Objetivos</h4>
      <ul className="ie-compare__list">
        {(c.objectives ?? []).map((o, i) => (
          <li key={i}>{o}</li>
        ))}
      </ul>
      <h4 className="ie-compare__sub">Etapas</h4>
      <ol className="ie-compare__list">
        {(c.stages ?? []).map((st, i) => (
          <li key={i}>
            <strong>
              {st.name} · {st.duration_minutes} min
            </strong>
            <p>{st.description}</p>
            {st.student_action && <p className="ie-compare__muted">Alunos: {st.student_action}</p>}
          </li>
        ))}
      </ol>
    </div>
  )
}

function CompareDialog({ original, adapted, label, onClose }) {
  return (
    <Modal onClose={onClose} title="Comparar com o original" wide>
      <div className="ie-compare">
        <CompareColumn title={`Original — ${original.info?.title ?? ''}`} plan={original} />
        <CompareColumn title={`Adaptada (${label ?? ''})`} plan={adapted} />
      </div>
    </Modal>
  )
}
