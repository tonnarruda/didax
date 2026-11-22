import { useCallback, useEffect, useRef, useState } from 'react'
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
  printPlanPDF,
  restoreVersion,
  returnPlan,
  sharePlan,
  submitPlanForReview,
  trashPlan,
  unarchivePlan,
  unsharePlan,
  updatePlan,
} from '../api/lessonPlans.js'
import { ErrorCode } from '../api/client.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { showApproveAction } from '../lib/rolePath.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import {
  Banner,
  Chip,
  EditableList,
  Field,
  Menu,
  Modal,
  Spinner,
  StatusBadge,
} from '../components/ui.jsx'
import {
  IconClose,
  IconDownload,
  IconShare,
  IconSparkles,
} from '../components/icons/Icons.jsx'
import { durationLabel, relativeDate, timeAgo } from '../lib/format.js'
import { ANNUAL_AI_ACTIONS, annualMeta } from '../lib/annual.js'
import AnnualPlanEditor from '../components/AnnualPlanEditor.jsx'
import './PlanEditorPage.css'

/** Ações de IA do PRD §10. */
const AI_ACTIONS = [
  { action: 'rewrite', label: 'Reescrever' },
  { action: 'simplify', label: 'Simplificar' },
  { action: 'lengthen', label: 'Expandir' },
  { action: 'shorten', label: 'Reduzir tempo' },
  { action: 'harden', label: 'Tornar mais difícil' },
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

/** Ações em destaque no rail do editor inteligente (mock). */
const IE_AI_ACTIONS = [
  { key: 'improve', action: 'rewrite', label: 'Melhorar texto' },
  { key: 'summarize', action: 'simplify', label: 'Resumir' },
  { key: 'expand', action: 'lengthen', label: 'Expandir' },
  { key: 'fun', action: 'insert_dynamic', label: 'Tornar mais divertido' },
  { key: 'inclusion', action: 'adapt_asd', label: 'Adaptar para inclusão' },
  { key: 'harder', action: 'harden', label: 'Aumentar dificuldade' },
  { key: 'easier', action: 'adapt_low_literacy', label: 'Diminuir dificuldade' },
  { key: 'regen', action: 'rewrite', label: 'Gerar novamente', section: 'all' },
]

const IE_TABS = [
  { id: 'overview', label: 'Visão Geral' },
  { id: 'objectives', label: 'Objetivos' },
  { id: 'development', label: 'Desenvolvimento' },
  { id: 'assessment', label: 'Avaliação' },
  { id: 'resources', label: 'Recursos' },
  { id: 'attachments', label: 'Anexos' },
]

/** Espera antes de salvar. Curto o suficiente para não perder trabalho, longo o
 *  suficiente para não gerar uma versão por tecla digitada. */
const AUTOSAVE_MS = 1500

export default function PlanEditorPage() {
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
  const [dialog, setDialog] = useState(null)
  const [tab, setTab] = useState('overview')
  const dirtyRef = useRef(false)
  const draftRef = useRef(null)
  const versionRef = useRef(0)
  const inFlightRef = useRef(null) // promise do save em andamento (A8)
  const canvasRef = useRef(null)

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
      text: 'Plano gerado pela IA. Revise o conteúdo e ajuste o que precisar — tudo é editável.',
    })
    const next = new URLSearchParams(params)
    next.delete('novo')
    setParams(next, { replace: true })
  }, [params, loaded, setParams])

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

  const runAI = async (item, section = 'all') => {
    if (dirtyRef.current) await save()
    setAiBusy(item.action)
    setFeedback(null)
    try {
      const result = await applyAI(id, {
        action: item.action,
        section,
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
      setFeedback({ tone: 'success', text: result.summary })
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
      <div className="page">
        <div className="page__main">
          <section className="card" style={{ padding: 24 }}>
            <PanelLoading rows={5} label="Carregando plano" />
          </section>
        </div>
        <aside className="page__rail" />
      </div>
    )
  }

  if (loadError || !loaded || !draft) {
    return (
      <div className="page">
        <div className="page__main">
          <section className="card" style={{ padding: 24 }}>
            <PanelError error={loadError} onRetry={reload} />
            <div style={{ textAlign: 'center' }}>
              <Link to={href('/planos')} className="panel-head__link">
                Voltar para os planos
              </Link>
            </div>
          </section>
        </div>
        <aside className="page__rail" />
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
    .join(' • ')
  // FR-47: no plano anual ficam só as ações de reescrita e adaptação.
  const railActions = isAnnual ? IE_AI_ACTIONS.filter((a) => ANNUAL_AI_ACTIONS.has(a.action)) : IE_AI_ACTIONS

  const suggest = (section) => {
    if (readOnly || conflict) return
    runAI({ action: 'rewrite', label: 'Sugerir melhorias' }, section)
  }

  return (
    <div className="page page--ie">
      <div className="page__main">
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
          <Banner
            tone={feedback.tone}
            onClose={() => setFeedback(null)}
            autoCloseMs={feedback.tone === 'success' ? 6000 : undefined}
          >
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
        {!roleReadOnly && loaded.status === 'draft' && !conflict && (
          <Banner tone="info">
            {loaded.awaiting_review
              ? 'Plano enviado para aprovação — aguarde o coordenador.'
              : 'Rascunho em edição. Envie para aprovação quando estiver pronto.'}
          </Banner>
        )}
        {!roleReadOnly && readOnly && !conflict && (
          <Banner tone="info">
            {loaded.status === 'archived'
              ? 'Este plano está arquivado e é somente leitura. Desarquive para editar.'
              : 'Este plano está na lixeira. Restaure para editar.'}
          </Banner>
        )}

        <div className="ie">
          <header className="ie-head">
            <div className="ie-head__main">
              <input
                className="ie-head__title"
                value={draft.info.title}
                readOnly={readOnly}
                onChange={(e) => patch((d) => ((d.info.title = e.target.value), d))}
                placeholder="Título do plano"
                aria-label="Título do plano"
              />
              <p className="ie-head__meta">{metaLine || '—'}</p>
              <p className="ie-head__saved">
                {saving ? (
                  <>
                    <Spinner /> Salvando…
                  </>
                ) : conflict ? (
                  'Salvamento pausado'
                ) : savedAt ? (
                  `Salvo ${timeAgo(savedAt)}`
                ) : (
                  `Versão ${version}`
                )}
              </p>
            </div>
            <div className="ie-head__actions">
              {!roleReadOnly && loaded.status === 'draft' && !loaded.awaiting_review && (
                <button
                  type="button"
                  className="btn btn--primary"
                  disabled={conflict || saving || lifecycleBusy}
                  onClick={() =>
                    runLifecycle('Plano enviado para aprovação.', () => submitPlanForReview(id))
                  }
                >
                  {lifecycleBusy ? <Spinner /> : null}
                  Enviar para aprovação
                </button>
              )}
              {showApproveAction(isCoordinator, loaded.status) && (
                <button
                  type="button"
                  className="btn btn--primary"
                  disabled={conflict || saving || lifecycleBusy}
                  onClick={() => setDialog({ type: 'review' })}
                >
                  {lifecycleBusy ? <Spinner /> : null}
                  Aprovar
                </button>
              )}
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => setDialog({ type: 'share' })}
              >
                <IconShare /> Compartilhar
              </button>
              <button
                type="button"
                className="btn btn--ghost"
                onClick={async () => {
                  try {
                    if (dirtyRef.current) await save()
                    await printPlanPDF(id)
                  } catch (err) {
                    setFeedback({
                      tone: 'error',
                      text: err.userMessage || err.message || 'Não foi possível imprimir o plano.',
                    })
                  }
                }}
              >
                <IconDownload /> Imprimir PDF
              </button>
              <button
                type="button"
                className="btn btn--primary"
                disabled={readOnly || conflict || saving}
                onClick={() => {
                  void save({ manual: true })
                }}
              >
                {saving ? <Spinner /> : null}
                Salvar
              </button>
              <Menu
                items={[
                  {
                    label: 'Histórico',
                    onSelect: () => setDialog({ type: 'history' }),
                  },
                  {
                    label: 'Imprimir PDF',
                    onSelect: async () => {
                      try {
                        if (dirtyRef.current) await save()
                        await printPlanPDF(id)
                      } catch (err) {
                        setFeedback({
                          tone: 'error',
                          text:
                            err.userMessage ||
                            err.message ||
                            'Não foi possível imprimir o plano.',
                        })
                      }
                    },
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
                    label: 'Enviar para aprovação',
                    hidden: roleReadOnly || loaded.status !== 'draft' || loaded.awaiting_review,
                    disabled: lifecycleBusy,
                    onSelect: () =>
                      runLifecycle('Plano enviado para aprovação.', () => submitPlanForReview(id)),
                  },
                  {
                    label: 'Aprovar',
                    hidden: !showApproveAction(isCoordinator, loaded.status),
                    disabled: lifecycleBusy,
                    onSelect: () => setDialog({ type: 'review' }),
                  },
                  {
                    label: 'Duplicar',
                    hidden: roleReadOnly,
                    onSelect: guarded('Não foi possível duplicar o plano.', async () => {
                      const copy = await duplicatePlan(id)
                      navigate(href(`/planos/${copy.id}`), {
                        state: { flash: 'Plano duplicado.' },
                      })
                    }),
                  },
                  {
                    label: loaded.status === 'archived' ? 'Desarquivar' : 'Arquivar',
                    hidden: roleReadOnly || loaded.status === 'trashed',
                    onSelect: () =>
                      runLifecycle(
                        loaded.status === 'archived' ? 'Plano desarquivado.' : 'Plano arquivado.',
                        () =>
                          loaded.status === 'archived' ? unarchivePlan(id) : archivePlan(id),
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

          {!isAnnual && (
          <nav className="ie-tabs" aria-label="Abas do plano">
            {IE_TABS.map((t) => (
              <button
                key={t.id}
                type="button"
                className={`ie-tabs__item${tab === t.id ? ' ie-tabs__item--on' : ''}`}
                onClick={() => setTab(t.id)}
              >
                {t.label}
              </button>
            ))}
          </nav>
          )}

          <div className="ie-workspace">
            <div className="ie-canvas" ref={canvasRef}>
              {isAnnual ? (
                <AnnualPlanEditor draft={draft} patch={patch} readOnly={readOnly} />
              ) : (
              <>
              {(tab === 'overview' || tab === 'objectives') && (
                <IeCard
                  id="objectives"
                  title="Objetivos de Aprendizagem"
                  onSuggest={() => suggest('objectives')}
                  suggestBusy={aiBusy === 'rewrite'}
                  readOnly={readOnly}
                >
                  <EditableList
                    items={draft.content.objectives ?? []}
                    placeholder="Ex.: Compreender o conceito de frações equivalentes"
                    addLabel="Adicionar objetivo"
                    onChange={(objectives) =>
                      patch((d) => ((d.content.objectives = objectives), d))
                    }
                  />
                </IeCard>
              )}

              {(tab === 'overview' || tab === 'objectives') && (
                <IeCard
                  id="bncc"
                  title="Habilidades da BNCC"
                  action={
                    <button type="button" className="ie-card__link" disabled>
                      Ver na BNCC
                    </button>
                  }
                >
                  <div className="ie-bncc">
                    {bncc.length === 0 && (
                      <p className="ie-empty">Nenhuma habilidade neste plano.</p>
                    )}
                    {bncc.map((ref) => (
                      <Chip key={`${ref.code}-${ref.description}`} title={ref.description}>
                        {ref.code}
                      </Chip>
                    ))}
                  </div>
                  {tab === 'objectives' && (
                    <SkillsEditor
                      skills={draft.content.skills ?? []}
                      readOnly={readOnly}
                      onChange={(skills) => patch((d) => ((d.content.skills = skills), d))}
                    />
                  )}
                </IeCard>
              )}

              {(tab === 'overview' || tab === 'development') && (
                <IeCard
                  id="development"
                  title="Desenvolvimento da Aula"
                  onSuggest={() => suggest('stages')}
                  suggestBusy={aiBusy === 'rewrite'}
                  readOnly={readOnly}
                >
                  {tab === 'development' && (
                    <textarea
                      className="textarea ie-inline-field"
                      value={draft.content.methodology ?? ''}
                      readOnly={readOnly}
                      placeholder="Metodologia da aula"
                      onChange={(e) =>
                        patch((d) => ((d.content.methodology = e.target.value), d))
                      }
                    />
                  )}
                  <StageEditor
                    stages={draft.content.stages ?? []}
                    readOnly={readOnly}
                    onChange={(stages) => patch((d) => ((d.content.stages = stages), d))}
                  />
                </IeCard>
              )}

              {tab === 'development' && (
                <IeCard
                  id="syllabus"
                  title="Objetos de conhecimento"
                  onSuggest={() => suggest('syllabus')}
                  readOnly={readOnly}
                >
                  <textarea
                    className="textarea"
                    value={draft.content.syllabus ?? ''}
                    readOnly={readOnly}
                    placeholder="Conteúdos e tópicos"
                    onChange={(e) => patch((d) => ((d.content.syllabus = e.target.value), d))}
                  />
                </IeCard>
              )}

              {tab === 'assessment' && (
                <IeCard
                  id="assessment"
                  title="Avaliação"
                  onSuggest={() => suggest('assessment')}
                  readOnly={readOnly}
                >
                  <EditableList
                    items={draft.content.assessment ?? []}
                    placeholder="Ex.: Participação nas atividades"
                    addLabel="Adicionar critério"
                    onChange={(assessment) =>
                      patch((d) => ((d.content.assessment = assessment), d))
                    }
                  />
                </IeCard>
              )}

              {tab === 'resources' && (
                <>
                  <IeCard
                    id="materials"
                    title="Recursos / Materiais"
                    onSuggest={() => suggest('resources')}
                    readOnly={readOnly}
                  >
                    <EditableList
                      items={draft.content.resources ?? []}
                      placeholder="Ex.: Projetor, livro didático"
                      addLabel="Adicionar recurso"
                      onChange={(resources) =>
                        patch((d) => ((d.content.resources = resources), d))
                      }
                    />
                  </IeCard>
                  <IeCard
                    id="activities"
                    title="Atividades / Agenda"
                    onSuggest={() => suggest('activities')}
                    readOnly={readOnly}
                  >
                    <div className="agenda">
                      <div className="agenda__block">
                        <h3 className="agenda__label">Classe</h3>
                        <ActivityEditor
                          activities={draft.content.activities ?? []}
                          readOnly={readOnly}
                          onChange={(activities) =>
                            patch((d) => ((d.content.activities = activities), d))
                          }
                        />
                      </div>
                      <div className="agenda__block">
                        <h3 className="agenda__label">Casa</h3>
                        <textarea
                          className="textarea"
                          value={draft.content.homework ?? ''}
                          readOnly={readOnly}
                          placeholder="Tarefa para casa"
                          onChange={(e) =>
                            patch((d) => ((d.content.homework = e.target.value), d))
                          }
                        />
                      </div>
                    </div>
                  </IeCard>
                </>
              )}

              {tab === 'attachments' && (
                <IeCard id="references" title="Observações e anexos" readOnly={readOnly}>
                  <textarea
                    className="textarea"
                    value={draft.content.notes ?? ''}
                    readOnly={readOnly}
                    placeholder="Anotações, referências, links…"
                    onChange={(e) => patch((d) => ((d.content.notes = e.target.value), d))}
                  />
                  {loaded.wizard_input?.attachments?.length > 0 && (
                    <ul className="ie-attach-list">
                      {loaded.wizard_input.attachments.map((a) => (
                        <li key={a.name}>{a.name}</li>
                      ))}
                    </ul>
                  )}
                </IeCard>
              )}
              </>
              )}
            </div>

            <aside className="ie-ai" aria-label="Ações com IA">
              <h2 className="ie-ai__title">Ações com IA</h2>
              <ul className="ie-ai__list">
                {railActions.map((item) => (
                  <li key={item.key}>
                    <button
                      type="button"
                      className="ie-ai__btn"
                      disabled={readOnly || Boolean(aiBusy) || conflict}
                      onClick={() => runAI(item, item.section || 'all')}
                    >
                      {aiBusy === item.action ? <Spinner /> : <IconSparkles />}
                      {item.label}
                    </button>
                  </li>
                ))}
              </ul>
            </aside>
          </div>
        </div>
      </div>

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
          onReturn={(review) => {
            setDialog(null)
            return runLifecycle('Plano devolvido para revisão.', () => returnPlan(id, review))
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

function IeCard({ id, title, onSuggest, suggestBusy, readOnly, action, children }) {
  return (
    <section className="ie-card" id={id ? `ie-sec-${id}` : undefined}>
      <header className="ie-card__head">
        <h3 className="ie-card__title">{title}</h3>
        {action}
        {onSuggest && !readOnly && (
          <button
            type="button"
            className="ie-card__suggest"
            disabled={Boolean(suggestBusy)}
            onClick={onSuggest}
          >
            {suggestBusy ? <Spinner /> : null}
            Sugerir melhorias
          </button>
        )}
      </header>
      <div className="ie-card__body">{children}</div>
    </section>
  )
}

/** Habilidades BNCC — código + descrição, no formato do instrumental. */
function SkillsEditor({ skills, onChange, readOnly }) {
  const set = (index, patchSkill) =>
    onChange(skills.map((s, i) => (i === index ? { ...s, ...patchSkill } : s)))

  return (
    <div className="skills-editor">
      {skills.length === 0 && (
        <p className="skills-editor__empty">Nenhuma habilidade neste plano.</p>
      )}
      {skills.map((skill, index) => (
        <div className="skills-editor__row" key={`${skill.code}-${index}`}>
          <input
            className="skills-editor__code"
            value={skill.code}
            readOnly={readOnly}
            placeholder="Código"
            onChange={(e) => set(index, { code: e.target.value })}
            aria-label={`Código da habilidade ${index + 1}`}
          />
          <input
            className="skills-editor__desc"
            value={skill.description}
            readOnly={readOnly}
            placeholder="Descrição da habilidade"
            onChange={(e) => set(index, { description: e.target.value })}
            aria-label={`Descrição da habilidade ${index + 1}`}
          />
          {!readOnly && (
            <button
              type="button"
              className="skills-editor__remove"
              onClick={() => onChange(skills.filter((_, i) => i !== index))}
              aria-label={`Remover habilidade ${skill.code || index + 1}`}
            >
              <IconClose />
            </button>
          )}
        </div>
      ))}
      {!readOnly && (
        <button
          type="button"
          className="editable-list__add"
          onClick={() => onChange([...skills, { code: '', description: '' }])}
        >
          + Adicionar habilidade
        </button>
      )}
    </div>
  )
}

/** Etapas do desenvolvimento da aula — nome, duração e descrição. */
function StageEditor({ stages, onChange, readOnly }) {
  const set = (index, patchStage) => {
    const next = stages.map((s, i) => (i === index ? { ...s, ...patchStage } : s))
    onChange(next)
  }

  return (
    <div className="stages">
      {stages.map((stage, index) => (
        <div className="stage" key={index}>
          <div className="stage__head">
            <input
              className="stage__name"
              value={stage.name}
              readOnly={readOnly}
              placeholder="Nome da etapa"
              onChange={(e) => set(index, { name: e.target.value })}
              aria-label={`Nome da etapa ${index + 1}`}
            />
            <div className="stage__dur">
              <input
                className="stage__dur-input"
                type="number"
                min={0}
                value={stage.duration_minutes || ''}
                readOnly={readOnly}
                placeholder="0"
                onChange={(e) => set(index, { duration_minutes: Number(e.target.value) || 0 })}
                aria-label={`Duração da etapa ${index + 1}`}
              />
              <span>min</span>
            </div>
            {!readOnly && (
              <button
                type="button"
                className="stage__remove"
                onClick={() => onChange(stages.filter((_, i) => i !== index))}
                aria-label={`Remover etapa ${index + 1}`}
              >
                <IconClose />
              </button>
            )}
          </div>
          <textarea
            className="stage__text"
            value={stage.description}
            readOnly={readOnly}
            placeholder="O que o professor e os alunos fazem nesta etapa"
            onChange={(e) => set(index, { description: e.target.value })}
          />
        </div>
      ))}

      {!readOnly && (
        <button
          type="button"
          className="editable-list__add"
          onClick={() => onChange([...stages, { name: '', duration_minutes: 0, description: '' }])}
        >
          + Adicionar etapa
        </button>
      )}
    </div>
  )
}

function ActivityEditor({ activities, onChange, readOnly }) {
  const set = (index, patchActivity) =>
    onChange(activities.map((a, i) => (i === index ? { ...a, ...patchActivity } : a)))

  return (
    <div className="stages">
      {activities.map((activity, index) => (
        <div className="stage" key={index}>
          <div className="stage__head">
            <input
              className="stage__name"
              value={activity.title}
              readOnly={readOnly}
              placeholder="Título da atividade"
              onChange={(e) => set(index, { title: e.target.value })}
              aria-label={`Título da atividade ${index + 1}`}
            />
            <div className="stage__dur">
              <input
                className="stage__dur-input"
                type="number"
                min={0}
                value={activity.duration_minutes || ''}
                readOnly={readOnly}
                placeholder="0"
                onChange={(e) => set(index, { duration_minutes: Number(e.target.value) || 0 })}
                aria-label={`Duração da atividade ${index + 1}`}
              />
              <span>min</span>
            </div>
            {!readOnly && (
              <button
                type="button"
                className="stage__remove"
                onClick={() => onChange(activities.filter((_, i) => i !== index))}
                aria-label={`Remover atividade ${index + 1}`}
              >
                <IconClose />
              </button>
            )}
          </div>
          <textarea
            className="stage__text"
            value={activity.description}
            readOnly={readOnly}
            placeholder="Como a atividade funciona"
            onChange={(e) => set(index, { description: e.target.value })}
          />
        </div>
      ))}

      {!readOnly && (
        <button
          type="button"
          className="editable-list__add"
          onClick={() => onChange([...activities, { title: '', description: '', duration_minutes: 0 }])}
        >
          + Adicionar atividade
        </button>
      )}
    </div>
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
                {v.number === currentVersion && <StatusBadge status="published" />}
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
    return `IA — ${found?.label ?? action}`
  }
  return (
    {
      created: 'Plano criado',
      updated: 'Edição manual',
      published: 'Plano publicado',
      approved: 'Plano aprovado pelo coordenador',
      duplicated: 'Criado como cópia',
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
