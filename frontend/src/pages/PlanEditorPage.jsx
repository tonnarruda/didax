import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import {
  applyAI,
  archivePlan,
  diffVersions,
  duplicatePlan,
  exportPlan,
  getPlan,
  listVersions,
  publishPlan,
  restoreVersion,
  sharePlan,
  trashPlan,
  unarchivePlan,
  unsharePlan,
  updatePlan,
} from '../api/lessonPlans.js'
import { ErrorCode } from '../api/client.js'
import { useAsync } from '../hooks/useAsync.js'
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
import TucoPanel from '../components/TucoPanel.jsx'
import { PlanIcon } from '../components/PlanIcon.jsx'
import {
  IconBox,
  IconCalendarEvent,
  IconClasses,
  IconClipboardCheck,
  IconClock,
  IconClose,
  IconDownload,
  IconHistory,
  IconLessonPlan,
  IconLibrary,
  IconPencil,
  IconShare,
  IconSparkles,
  IconTarget,
} from '../components/icons/Icons.jsx'
import { classListLabel, completeness, durationLabel, relativeDate, timeAgo } from '../lib/format.js'
import './PlanEditorPage.css'

/** Ações de IA do PRD §10, agrupadas como no mockup. */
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

/** Espera antes de salvar. Curto o suficiente para não perder trabalho, longo o
 *  suficiente para não gerar uma versão por tecla digitada. */
const AUTOSAVE_MS = 1500

export default function PlanEditorPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()

  const { data: loaded, error: loadError, loading, reload } = useAsync(
    (signal) => getPlan(id, signal),
    { deps: [id] }
  )

  /** Rascunho local. O servidor é a verdade; isto é o que o professor digitou. */
  const [draft, setDraft] = useState(null)
  const [version, setVersion] = useState(0)
  const [savedAt, setSavedAt] = useState(null)
  const [saving, setSaving] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [conflict, setConflict] = useState(false)
  const [aiBusy, setAiBusy] = useState(null)
  const [dialog, setDialog] = useState(null)
  const dirtyRef = useRef(false)

  // Sincroniza o rascunho quando o plano chega (ou é recarregado).
  useEffect(() => {
    if (!loaded) return
    setDraft({ info: loaded.info, content: loaded.content })
    setVersion(loaded.version)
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

  const patch = useCallback((mutate) => {
    setDraft((current) => {
      if (!current) return current
      const next = mutate(structuredClone(current))
      dirtyRef.current = true
      return next
    })
  }, [])

  const save = useCallback(async () => {
    if (!dirtyRef.current || !draft || conflict) return
    setSaving(true)
    try {
      const updated = await updatePlan(id, {
        expectedVersion: version,
        info: draft.info,
        content: draft.content,
      })
      setVersion(updated.version)
      setSavedAt(new Date())
      dirtyRef.current = false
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
  }, [draft, id, version, conflict])

  // Salvamento automático com debounce.
  useEffect(() => {
    if (!dirtyRef.current) return undefined
    const timer = setTimeout(save, AUTOSAVE_MS)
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
        expectedVersion: version,
      })
      if (result.handoff) {
        setDialog({ type: 'handoff', handoff: result.handoff })
        return
      }
      setDraft({ info: result.plan.info, content: result.plan.content })
      setVersion(result.plan.version)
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
    if (dirtyRef.current) await save()
    try {
      await fn()
      await reload()
      setFeedback({ tone: 'success', text: label })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage })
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
              <Link to="/planos" className="panel-head__link">
                Voltar para os planos
              </Link>
            </div>
          </section>
        </div>
        <aside className="page__rail" />
      </div>
    )
  }

  const readOnly = loaded.status === 'archived' || loaded.status === 'trashed'
  const progress = completeness({ ...loaded, ...draft })
  const bncc = [...(draft.content.competencies ?? []), ...(draft.content.skills ?? [])]

  return (
    <div className="page">
      <div className="page__main">
        <nav className="breadcrumb" aria-label="Trilha de navegação">
          <Link to="/planos">Planos de Aula</Link>
          <span className="breadcrumb__sep">›</span>
          <span className="breadcrumb__current">{draft.info.title || 'Sem título'}</span>
        </nav>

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

        {readOnly && !conflict && (
          <Banner tone="info">
            {loaded.status === 'archived'
              ? 'Este plano está arquivado e é somente leitura. Desarquive para editar.'
              : 'Este plano está na lixeira. Restaure para editar.'}
          </Banner>
        )}

        {/* ------------------------------------------------- cabeçalho ---- */}
        <section className="card editor-head">
          <div className="editor-head__top">
            <div className="editor-head__title-wrap">
              <input
                className="editor-head__title"
                value={draft.info.title}
                readOnly={readOnly}
                onChange={(e) => patch((d) => ((d.info.title = e.target.value), d))}
                placeholder="Título do plano"
                aria-label="Título do plano"
              />
              {!readOnly && <IconPencil className="editor-head__pencil" />}
            </div>

            <div className="editor-head__actions">
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => setDialog({ type: 'history' })}
              >
                <IconHistory /> Histórico
              </button>
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => setDialog({ type: 'share' })}
              >
                <IconShare /> Compartilhar
              </button>
              <Menu
                label="Exportar"
                items={[
                  { label: 'Exportar Markdown', onSelect: () => exportPlan(id, 'markdown') },
                  { label: 'Exportar HTML', onSelect: () => exportPlan(id, 'html') },
                  { label: 'Exportar JSON', onSelect: () => exportPlan(id, 'json') },
                ]}
              />
              <Menu
                items={[
                  {
                    label: 'Publicar',
                    hidden: loaded.status !== 'draft',
                    onSelect: () => runLifecycle('Plano publicado.', () => publishPlan(id)),
                  },
                  {
                    label: 'Duplicar',
                    onSelect: async () => {
                      const copy = await duplicatePlan(id)
                      navigate(`/planos/${copy.id}`)
                    },
                  },
                  {
                    label: loaded.status === 'archived' ? 'Desarquivar' : 'Arquivar',
                    hidden: loaded.status === 'trashed',
                    onSelect: () =>
                      runLifecycle(
                        loaded.status === 'archived' ? 'Plano desarquivado.' : 'Plano arquivado.',
                        () =>
                          loaded.status === 'archived' ? unarchivePlan(id) : archivePlan(id)
                      ),
                  },
                  {
                    label: 'Mover para a lixeira',
                    danger: true,
                    hidden: loaded.status === 'trashed',
                    onSelect: async () => {
                      await trashPlan(id)
                      navigate('/planos')
                    },
                  },
                ]}
              />
            </div>
          </div>

          <div className="editor-head__status">
            <StatusBadge status={loaded.status} />
            <span className="editor-head__save">
              {saving ? (
                <>
                  <Spinner /> Salvando…
                </>
              ) : conflict ? (
                'Salvamento pausado'
              ) : savedAt ? (
                `Salvo automaticamente ${timeAgo(savedAt)}`
              ) : (
                `Versão ${version}`
              )}
            </span>

            <span className="editor-head__progress">
              <span className="editor-head__progress-label">{progress}% completo</span>
              <span className="progressbar" role="img" aria-label={`${progress} por cento completo`}>
                <span className="progressbar__fill" style={{ width: `${progress}%` }} />
              </span>
            </span>
          </div>

          {/* --------------------------------------------------- meta ---- */}
          <dl className="metastrip">
            <MetaItem icon={IconLessonPlan} label="Disciplina">
              <input
                className="metastrip__input"
                value={draft.info.subject}
                readOnly={readOnly}
                placeholder="—"
                onChange={(e) => patch((d) => ((d.info.subject = e.target.value), d))}
                aria-label="Disciplina"
              />
            </MetaItem>
            <MetaItem icon={IconLibrary} label="Série / Ano">
              <input
                className="metastrip__input"
                value={draft.info.grade}
                readOnly={readOnly}
                placeholder="—"
                onChange={(e) => patch((d) => ((d.info.grade = e.target.value), d))}
                aria-label="Série ou ano"
              />
            </MetaItem>
            <MetaItem icon={IconClasses} label="Turma">
              <span className="metastrip__value">
                {classListLabel(draft.info.class_ids) ?? '—'}
              </span>
            </MetaItem>
            <MetaItem icon={IconClock} label="Tempo previsto">
              <input
                className="metastrip__input"
                type="number"
                min={0}
                value={draft.info.duration_minutes || ''}
                readOnly={readOnly}
                placeholder="0"
                onChange={(e) =>
                  patch((d) => ((d.info.duration_minutes = Number(e.target.value) || 0), d))
                }
                aria-label="Tempo previsto em minutos"
              />
              <span className="metastrip__suffix">
                {durationLabel(draft.info.duration_minutes)}
              </span>
            </MetaItem>
            <MetaItem icon={IconCalendarEvent} label="Atualizado">
              <span className="metastrip__value">{relativeDate(loaded.updated_at)}</span>
            </MetaItem>
          </dl>

          <div className="editor-head__bncc">
            <span className="editor-head__bncc-label">BNCC</span>
            {bncc.length === 0 && <span className="editor-head__bncc-empty">Nenhum código</span>}
            {bncc.map((ref) => (
              <Chip key={ref.code} title={ref.description}>
                {ref.code}
              </Chip>
            ))}
          </div>
        </section>

        {/* --------------------------------------------------- seções ---- */}
        <SectionCard
          n={1}
          icon={IconTarget}
          title="Objetivos"
          section="objectives"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <EditableList
            items={draft.content.objectives ?? []}
            placeholder="Ex.: Compreender o conceito de fração"
            addLabel="Adicionar objetivo"
            onChange={(objectives) => patch((d) => ((d.content.objectives = objectives), d))}
          />
        </SectionCard>

        <SectionCard
          n={2}
          icon={IconLibrary}
          title="Conteúdo programático"
          section="syllabus"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <textarea
            className="textarea"
            value={draft.content.syllabus ?? ''}
            readOnly={readOnly}
            placeholder="O que será abordado nesta aula"
            onChange={(e) => patch((d) => ((d.content.syllabus = e.target.value), d))}
          />
        </SectionCard>

        <SectionCard
          n={3}
          icon={IconLessonPlan}
          title="Metodologia"
          section="methodology"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <textarea
            className="textarea"
            value={draft.content.methodology ?? ''}
            readOnly={readOnly}
            placeholder="Como a aula será conduzida"
            onChange={(e) => patch((d) => ((d.content.methodology = e.target.value), d))}
          />
        </SectionCard>

        <SectionCard
          n={4}
          icon={IconLibrary}
          title="Desenvolvimento da Aula"
          section="stages"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
          extra={
            draft.content.stages?.length ? (
              <span className="section__hint">
                {draft.content.stages.reduce((sum, s) => sum + (s.duration_minutes || 0), 0)} min
                somados
              </span>
            ) : null
          }
        >
          <StageEditor
            stages={draft.content.stages ?? []}
            readOnly={readOnly}
            onChange={(stages) => patch((d) => ((d.content.stages = stages), d))}
          />
        </SectionCard>

        <SectionCard
          n={5}
          icon={IconClipboardCheck}
          title="Avaliação"
          section="assessment"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <EditableList
            items={draft.content.assessment ?? []}
            placeholder="Ex.: Participação nas atividades em grupo"
            addLabel="Adicionar critério"
            onChange={(assessment) => patch((d) => ((d.content.assessment = assessment), d))}
          />
        </SectionCard>

        <SectionCard
          n={6}
          icon={IconClipboardCheck}
          title="Atividades"
          section="activities"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <ActivityEditor
            activities={draft.content.activities ?? []}
            readOnly={readOnly}
            onChange={(activities) => patch((d) => ((d.content.activities = activities), d))}
          />
        </SectionCard>

        <SectionCard
          n={7}
          icon={IconBox}
          title="Recursos"
          section="resources"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <EditableList
            items={draft.content.resources ?? []}
            placeholder="Ex.: Projetor"
            addLabel="Adicionar recurso"
            onChange={(resources) => patch((d) => ((d.content.resources = resources), d))}
          />
        </SectionCard>

        <SectionCard
          n={8}
          icon={IconLessonPlan}
          title="Tarefa de casa"
          section="homework"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <textarea
            className="textarea"
            value={draft.content.homework ?? ''}
            readOnly={readOnly}
            placeholder="Opcional"
            onChange={(e) => patch((d) => ((d.content.homework = e.target.value), d))}
          />
        </SectionCard>

        <SectionCard
          n={9}
          icon={IconPencil}
          title="Observações"
          section="notes"
          onAI={runAI}
          aiBusy={aiBusy}
          readOnly={readOnly}
        >
          <textarea
            className="textarea"
            value={draft.content.notes ?? ''}
            readOnly={readOnly}
            placeholder="Anotações para você"
            onChange={(e) => patch((d) => ((d.content.notes = e.target.value), d))}
          />
        </SectionCard>
      </div>

      {/* --------------------------------------------------------- trilha -- */}
      <aside className="page__rail">
        <section className="card ai-panel">
          <h2 className="insights__head">
            <IconSparkles /> Como posso ajudar?
          </h2>
          <p className="ai-panel__note">
            Cada ação gera uma nova versão do plano — nada é perdido.
          </p>
          <ul className="ai-panel__list">
            {AI_ACTIONS.map((item) => (
              <li key={item.action}>
                <button
                  type="button"
                  className={`ai-action${item.handoff ? ' ai-action--handoff' : ''}`}
                  disabled={readOnly || Boolean(aiBusy) || conflict}
                  onClick={() => runAI(item)}
                  title={
                    item.handoff
                      ? 'Produz material de outro módulo; o plano não é alterado'
                      : undefined
                  }
                >
                  {aiBusy === item.action ? <Spinner /> : <IconSparkles />}
                  {item.label}
                </button>
              </li>
            ))}
          </ul>
        </section>

        <TucoPanel>
          <p>Precisa de ajuda com este plano?</p>
          <p>Use as ações acima — eu reescrevo, adapto e gero material a partir dele.</p>
        </TucoPanel>
      </aside>

      {/* -------------------------------------------------------- diálogos -- */}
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

      {dialog?.type === 'handoff' && (
        <HandoffDialog handoff={dialog.handoff} onClose={() => setDialog(null)} />
      )}
    </div>
  )
}

/* ------------------------------------------------------------- auxiliares --- */

function MetaItem({ icon: Icon, label, children }) {
  return (
    <div className="metastrip__item">
      <span className="metastrip__icon">
        <Icon />
      </span>
      <div className="metastrip__field">
        <dt>{label}</dt>
        <dd>{children}</dd>
      </div>
    </div>
  )
}

function SectionCard({ n, icon: Icon, title, section, onAI, aiBusy, readOnly, extra, children }) {
  const actions = AI_ACTIONS.filter((a) => !a.handoff)
  return (
    <section className="card section">
      <header className="section__head">
        <span className="section__icon">
          <Icon />
        </span>
        <h2 className="section__title">
          {n}. {title}
        </h2>
        {extra}
        <Menu
          label={`Ações de IA em ${title}`}
          items={actions.map((a) => ({
            label: a.label,
            disabled: readOnly || Boolean(aiBusy),
            onSelect: () => onAI(a, section),
          }))}
        />
      </header>
      <div className="section__body">{children}</div>
    </section>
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

/**
 * Handoff (FR-33). Os módulos de destino ainda não existem, então mostramos o
 * payload que já está pronto para eles — em vez de um botão que não leva a nada.
 */
function HandoffDialog({ handoff, onClose }) {
  const moduleLabel = handoff.module === 'slides' ? 'Slides' : 'Avaliações'
  return (
    <Modal
      title={`Material para o módulo ${moduleLabel}`}
      onClose={onClose}
      footer={
        <button type="button" className="btn btn--ghost" onClick={onClose}>
          Entendi
        </button>
      }
    >
      <Banner tone="info">
        O plano não foi alterado. Este é o conteúdo que será entregue ao módulo{' '}
        {moduleLabel} quando ele existir.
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
