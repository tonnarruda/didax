import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'
import { request } from '../api/client.js'
import { Tabs, TabPanel } from '../components/Tabs.jsx'
import { Banner, Menu, Modal, Spinner } from '../components/ui.jsx'
import { IconPlus, IconSparkles } from '../components/icons/Icons.jsx'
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
  TitleField,
} from '../components/planEditor/PlanEditorParts.jsx'
import { PanelError } from '../components/PanelState.jsx'
import {
  canEditPlans,
  canExportPlans,
  canReadPlans,
  canReviewPlans,
  canScheduleLesson,
  emptyContent,
  planStatus,
} from '../lib/plans.js'
import {
  PLAN_AI_ACTIONS,
  PLAN_AI_GROUPS,
  PLAN_EDITOR_TABS,
  adaptKind,
  planEditorReadOnly,
  planMetaLine,
  planSaveBody,
  tabQuickActions,
} from '../lib/planEditor.js'

const AI_BY_ACTION = Object.fromEntries(PLAN_AI_ACTIONS.map((item) => [item.action, item]))
const AUTOSAVE_MS = 1500
const TIME_FMT = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' })

function fillDraft(data) {
  return {
    title: data.title ?? '',
    subject: data.subject ?? '',
    grade: data.grade ?? '',
    class_ids: data.class_ids ?? [],
    duration_minutes: data.duration_minutes ?? 50,
    status: data.status,
    awaiting_review: data.awaiting_review,
    review_comment: data.review_comment,
    favorite: data.favorite,
    shared: data.shared,
    content: { ...emptyContent(), ...(data.content ?? {}) },
  }
}

export default function PlanEditorPage({ role, support }) {
  const { id } = useParams()
  const navigate = useNavigate()
  const location = useLocation()
  const read = canReadPlans(role, support)
  const edit = canEditPlans(role, support)
  const review = canReviewPlans(role, support)
  const exportOk = canExportPlans(role, support)
  const lessonOk = canScheduleLesson(role, support)
  const [plan, setPlan] = useState(null)
  const [draft, setDraft] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [tab, setTab] = useState('visao')
  const [versions, setVersions] = useState([])
  const [lessons, setLessons] = useState([])
  const [classes, setClasses] = useState([])
  const [classId, setClassId] = useState('')
  const [date, setDate] = useState('2026-03-03')
  const [record, setRecord] = useState('')
  const [comment, setComment] = useState('')
  const [exported, setExported] = useState('')
  const [dialog, setDialog] = useState(null)
  const [copilotOpen, setCopilotOpen] = useState(false)
  const [instruction, setInstruction] = useState('')
  const [aiBusy, setAiBusy] = useState('')
  const [newStage, setNewStage] = useState(null)
  const [addingCriterion, setAddingCriterion] = useState(false)
  const [addingResource, setAddingResource] = useState(false)
  const [materials, setMaterials] = useState([])
  const [fromVersion, setFromVersion] = useState('')
  const [toVersion, setToVersion] = useState('')
  const [diff, setDiff] = useState(null)
  const [savedAt, setSavedAt] = useState(null)
  const [scope, setScope] = useState('plano')
  const dirtyRef = useRef(false)
  const draftRef = useRef(null)

  const readOnly = !edit || planEditorReadOnly({ role, support, status: draft?.status })

  function patch(mutate) {
    dirtyRef.current = true
    setDraft((current) => {
      const next = mutate({ ...current, content: { ...current.content } })
      draftRef.current = next
      return next
    })
  }

  const load = useCallback(async () => {
    const data = await request(`/v1/lesson-plans/${id}`)
    setPlan(data)
    const next = fillDraft(data)
    setDraft(next)
    draftRef.current = next
    dirtyRef.current = false
    const vers = await request(`/v1/lesson-plans/${id}/versions`)
    setVersions(vers.items ?? [])
    const taught = await request(`/v1/lesson-plans/${id}/lessons`)
    setLessons(taught.items ?? [])
    const list = await request('/v1/classes').catch(() => ({ items: [] }))
    setClasses(list.items ?? [])
    const mats = await request('/v1/materials').catch(() => ({ items: [] }))
    setMaterials((mats.items ?? []).filter((item) => item.source_plan_id === id))
  }, [id])

  useEffect(() => {
    const flash = location.state?.flash
    if (!flash) return
    setNotice(flash)
    navigate(location.pathname, { replace: true, state: {} })
  }, [location.pathname, location.state, navigate])

  useEffect(() => {
    if (!read) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(true)
      try {
        await load()
        if (!cancelled) setError('')
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [load, read])

  const save = useCallback(async ({ manual = false } = {}) => {
    const current = draftRef.current
    if (!current || readOnly) return
    setSaving(true)
    try {
      const data = await request(`/v1/lesson-plans/${id}`, { method: 'PATCH', body: planSaveBody(current) })
      setPlan(data)
      const next = fillDraft(data)
      setDraft(next)
      draftRef.current = next
      dirtyRef.current = false
      setSavedAt(new Date())
      if (manual) setNotice('Plano salvo.')
      setError('')
      const vers = await request(`/v1/lesson-plans/${id}/versions`)
      setVersions(vers.items ?? [])
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }, [id, readOnly])

  useEffect(() => {
    if (!draft || readOnly || !dirtyRef.current) return undefined
    const timer = setTimeout(() => { void save() }, AUTOSAVE_MS)
    return () => clearTimeout(timer)
  }, [draft, readOnly, save])

  async function act(path, method = 'POST', body = {}) {
    try {
      await request(path, { method, body })
      await load()
      setNotice('Pronto.')
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  async function runAI(action) {
    setAiBusy(action)
    try {
      if (dirtyRef.current) await save()
      const kind = adaptKind(action)
      if (kind) {
        const copy = await request(`/v1/lesson-plans/${id}/adaptations`, { method: 'POST', body: { kind } })
        navigate(`/planos/${copy.id}`, { state: { flash: 'Versão adaptada criada. O plano original continua igual.' } })
        return
      }
      if (action === 'complete') await request(`/v1/lesson-plans/${id}/complete`, { method: 'POST', body: {} })
      else await request(`/v1/lesson-plans/${id}/ai/${action}`, { method: 'POST', body: {} })
      await load()
      setNotice('O Tuco atualizou o plano.')
      setError('')
    } catch (err) {
      setError(err.message)
    } finally {
      setAiBusy('')
    }
  }

  async function doExport(format) {
    try {
      if (dirtyRef.current) await save()
      const data = await request(`/v1/lesson-plans/${id}/export?format=${format}`)
      setExported(data.body ?? '')
      setDialog('export')
    } catch (err) {
      setError(err.message)
    }
  }

  async function compare() {
    try {
      const data = await request(`/v1/lesson-plans/${id}/versions/diff?from=${fromVersion}&to=${toVersion}`)
      setDiff(data)
    } catch (err) {
      setError(err.message)
    }
  }

  if (!read) return <PanelError error={{ userMessage: 'Este plano não está disponível para o seu papel.', retryable: false }} />
  if (loading) {
    return (
      <p role="status" className="pe-loading">
        <Spinner /> Carregando o plano…
      </p>
    )
  }
  if (!plan || !draft) return <PanelError error={{ userMessage: error || 'Volte para a lista e escolha outro plano.' }} onRetry={load} />

  const stages = draft.content.stages ?? []
  const status = planStatus(draft)
  const classNames = (draft.class_ids ?? []).map((cid) => classes.find((item) => item.id === cid)?.name ?? cid).filter(Boolean)
  const metaLine = [planMetaLine(draft), classNames.length ? `Turma ${classNames.join(', ')}` : ''].filter((part) => part && part !== '—').join(' · ') || '—'
  const saveText = saving ? 'Salvando…' : savedAt ? `Salvo às ${TIME_FMT.format(savedAt)}` : 'Todas as mudanças são salvas automaticamente'
  const quickKeys = tabQuickActions(tab)
  const quick = quickKeys.map((action) => ({ key: action, ...AI_BY_ACTION[action] }))
  const more = PLAN_AI_GROUPS
    .map((group) => ({ title: group.title, items: group.actions.filter((action) => !quickKeys.includes(action)).map((action) => ({ key: action, ...AI_BY_ACTION[action] })) }))
    .filter((group) => group.items.length > 0)
  const copilotProps = {
    quick,
    more,
    scope,
    setScope,
    tabLabel: PLAN_EDITOR_TABS.find((item) => item.id === tab)?.label,
    aiBusy,
    busyLabel: aiBusy ? AI_BY_ACTION[aiBusy]?.label : '',
    disabled: Boolean(aiBusy) || readOnly,
    instruction,
    setInstruction,
    askKey: 'ask',
    maxInstruction: 2000,
  }

  return (
    <div className="pe">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/planos">Planos de aula</Link> / <span className="pe-crumbs__here">{readOnly ? 'Ver plano' : 'Editar plano'}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField
            label="Título do plano"
            value={draft.title}
            readOnly={readOnly}
            onChange={(value) => patch((current) => ({ ...current, title: value }))}
          />
          <div className="pe-head__meta">
            <span>{metaLine}</span>
            <Tag tone={status.tone}>{status.label}</Tag>
            {!readOnly ? (
              <span role="status" className="pe-head__save">
                {saving ? <Spinner /> : null} · {saveText}
              </span>
            ) : null}
          </div>
        </div>
        <div className="pe-head__actions ie-head__actions">
          {edit && draft.status === 'draft' && !draft.awaiting_review ? (
            <Button className="pe-head__primary" onClick={() => act(`/v1/lesson-plans/${id}/submit-review`)}>Enviar para aprovação</Button>
          ) : null}
          {review && draft.awaiting_review ? (
            <Button className="pe-head__primary" onClick={() => setDialog('review')}>Aprovar</Button>
          ) : null}
          <Menu
            label="Ações do plano"
            items={[
              { label: 'Compartilhar', hidden: !edit, onSelect: () => setDialog('share') },
              { label: 'Salvar agora', hidden: readOnly, disabled: saving, onSelect: () => save({ manual: true }) },
              { label: 'Histórico', onSelect: () => setDialog('history') },
              { label: 'Exportar Markdown', hidden: !exportOk, onSelect: () => doExport('markdown') },
              { label: 'Exportar HTML', hidden: !exportOk, onSelect: () => doExport('html') },
              { label: 'Duplicar', hidden: !edit, onSelect: async () => {
                try {
                  const copy = await request(`/v1/lesson-plans/${id}/duplicate`, { method: 'POST', body: {} })
                  navigate(`/planos/${copy.id}`, { state: { flash: 'Plano duplicado.' } })
                } catch (err) {
                  setError(err.message)
                }
              } },
              { label: draft.status === 'archived' ? 'Desarquivar' : 'Arquivar', hidden: !edit || draft.status === 'trashed', onSelect: () => act(`/v1/lesson-plans/${id}/${draft.status === 'archived' ? 'unarchive' : 'archive'}`) },
              { label: 'Mover para a lixeira', hidden: !edit || draft.status === 'trashed', danger: true, onSelect: async () => { await act(`/v1/lesson-plans/${id}`, 'DELETE'); navigate('/planos') } },
              { label: 'Restaurar da lixeira', hidden: !edit || draft.status !== 'trashed', onSelect: () => act(`/v1/lesson-plans/${id}/restore`) },
            ]}
          />
        </div>
      </header>

      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner tone="info">{notice}</Banner> : null}
      {draft.review_comment && draft.status === 'draft' ? <Banner tone="info">Devolutiva do coordenador: {draft.review_comment}</Banner> : null}
      {!edit && !support && role === 'diretor' ? (
        <Banner tone="info">
          {draft.status === 'draft'
            ? 'Rascunho do professor — revise e aprove para publicar.'
            : 'Visão da escola — somente leitura. Você pode compartilhar e exportar.'}
        </Banner>
      ) : null}
      {edit && draft.awaiting_review ? <Banner tone="info">Plano enviado para aprovação — aguarde o coordenador.</Banner> : null}
      {edit && (draft.status === 'archived' || draft.status === 'trashed') ? (
        <Banner tone="info">
          {draft.status === 'archived'
            ? 'Este plano está arquivado e é somente leitura. Desarquive para editar.'
            : 'Este plano está na lixeira. Restaure para editar.'}
        </Banner>
      ) : null}

      <div className="pe-workspace">
        <ReadOnlyContext.Provider value={readOnly}>
          <PlanSkillsContext.Provider value={draft.content.skills ?? []}>
            <div className="pe-canvas">
              <Tabs
                tabs={PLAN_EDITOR_TABS.map((item, index) => ({
                  id: item.id,
                  label: item.id === 'roteiro' ? <>{index + 1}. {item.label} <Tag>{draft.duration_minutes || 0} min</Tag></> : `${index + 1}. ${item.label}`,
                }))}
                active={tab}
                onChange={setTab}
                idPrefix="ie"
                label="Seções do plano"
                className="pe-tabs"
              />

              <TabPanel idPrefix="ie" id={tab} className="pe-panel">
                {tab === 'visao' ? (
                  <>
                    <SectionCard id="ie-sec-objectives" title="Objetivos de aprendizagem">
                      <TextList
                        items={draft.content.objectives ?? []}
                        itemLabel="objetivo"
                        addLabel="Adicionar objetivo"
                        placeholder="Ex.: Compreender o conceito de frações equivalentes"
                        emptyText="Nenhum objetivo. Adicione pelo menos um."
                        onChange={(objectives) => patch((current) => ({ ...current, content: { ...current.content, objectives } }))}
                      />
                    </SectionCard>
                    <SectionCard id="ie-sec-bncc" title="Habilidades BNCC relacionadas">
                      <BnccBox
                        skills={draft.content.skills ?? []}
                        onChange={(skills) => patch((current) => ({ ...current, content: { ...current.content, skills } }))}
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
                        onSave={(syllabus) => patch((current) => ({ ...current, content: { ...current.content, syllabus } }))}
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
                        onSave={(methodology) => patch((current) => ({ ...current, content: { ...current.content, methodology } }))}
                      />
                    </SectionCard>
                    {lessonOk ? (
                      <SectionCard title="Aulas desta turma">
                        <label className="field" htmlFor="lesson-class">
                          <span>Turma</span>
                          <select id="lesson-class" value={classId} onChange={(e) => setClassId(e.target.value)}>
                            <option value="">Escolha a turma</option>
                            {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                          </select>
                        </label>
                        <label className="field" htmlFor="lesson-date">
                          <span>Data</span>
                          <input id="lesson-date" type="date" value={date} onChange={(e) => setDate(e.target.value)} />
                        </label>
                        <Button variant="secondary" onClick={() => act(`/v1/lesson-plans/${id}/lessons`, 'POST', { class_id: classId, date })}>Agendar aula</Button>
                        {lessons.length === 0 ? <p className="pe-empty">Nenhuma aula marcada.</p> : (
                          <ul className="pe-divided">
                            {lessons.map((item) => (
                              <li key={item.id ?? item.ID}>
                                <p>{item.date ?? item.Date} · {item.done ?? item.Done ? 'Dada' : 'Agendada'}</p>
                                <EditableText label="registro" value={record} allowEmpty onSave={(value) => { setRecord(value); act(`/v1/lesson-plans/${id}/lessons/${item.id ?? item.ID}/record`, 'PUT', { record: value }) }} />
                              </li>
                            ))}
                          </ul>
                        )}
                      </SectionCard>
                    ) : null}
                  </>
                ) : null}

                {tab === 'roteiro' ? (
                  <>
                    <Timeline stages={stages} total={draft.duration_minutes} />
                    <ol className="pe-stack-4">
                      {stages.map((stage, index) => (
                        <StageCard
                          key={`${index}-${stage.name}`}
                          stage={stage}
                          index={index}
                          onSave={(next) => patch((current) => ({ ...current, content: { ...current.content, stages: stages.map((item, i) => (i === index ? next : item)) } }))}
                          onDelete={() => patch((current) => ({ ...current, content: { ...current.content, stages: stages.filter((_, i) => i !== index) } }))}
                        />
                      ))}
                      {newStage ? (
                        <StageCard
                          key="new"
                          stage={newStage}
                          index={stages.length}
                          startEditing
                          onCancelNew={() => setNewStage(null)}
                          onDelete={() => setNewStage(null)}
                          onSave={(stage) => {
                            patch((current) => ({ ...current, content: { ...current.content, stages: [...stages, stage] } }))
                            setNewStage(null)
                          }}
                        />
                      ) : null}
                    </ol>
                    {stages.length === 0 && !newStage ? <p className="pe-empty">O roteiro está vazio. Adicione a primeira etapa da aula.</p> : null}
                    {!readOnly && !newStage ? (
                      <div className="pe-row">
                        <Button variant="secondary" onClick={() => setNewStage({ name: '', duration_minutes: 10, description: '' })}>
                          <IconPlus /> Adicionar etapa
                        </Button>
                      </div>
                    ) : null}
                    <SectionCard id="ie-sec-activities" title="Atividades em classe">
                      <ActivityList
                        activities={draft.content.activities ?? []}
                        onChange={(activities) => patch((current) => ({ ...current, content: { ...current.content, activities } }))}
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
                        onSave={(homework) => patch((current) => ({ ...current, content: { ...current.content, homework } }))}
                      />
                    </SectionCard>
                  </>
                ) : null}

                {tab === 'avaliacao' ? (
                  <>
                    <div className="pe-section-head">
                      <h2 className="pe-section-head__title">Critérios e instrumentos de avaliação</h2>
                      {!readOnly && !addingCriterion ? (
                        <Button variant="secondary" onClick={() => setAddingCriterion(true)}><IconPlus /> Adicionar critério</Button>
                      ) : null}
                    </div>
                    <CriteriaList
                      items={draft.content.assessment ?? []}
                      adding={addingCriterion}
                      setAdding={setAddingCriterion}
                      onChange={(assessment) => patch((current) => ({ ...current, content: { ...current.content, assessment } }))}
                    />
                    {(draft.content.assessment ?? []).length === 0 && !addingCriterion ? (
                      <p className="pe-empty">Nenhum critério de avaliação. Adicione ao menos um para acompanhar a aprendizagem.</p>
                    ) : null}
                  </>
                ) : null}

                {tab === 'materiais' ? (
                  <>
                    <SectionCard
                      id="ie-sec-materials"
                      title="Materiais e recursos da aula"
                      action={!readOnly && !addingResource ? <Button variant="secondary" onClick={() => setAddingResource(true)}><IconPlus /> Adicionar recurso</Button> : null}
                    >
                      <ResourceGrid
                        items={draft.content.resources ?? []}
                        adding={addingResource}
                        setAdding={setAddingResource}
                        onChange={(resources) => patch((current) => ({ ...current, content: { ...current.content, resources } }))}
                      />
                    </SectionCard>
                    <SectionCard
                      title="Materiais desta aula"
                      action={!readOnly ? <Link className="pe-btn pe-btn--secondary" to={`/materiais/novo?plano=${encodeURIComponent(id)}`}><IconPlus /> Novo material</Link> : null}
                    >
                      {materials.length === 0 ? <p className="pe-empty">Nenhum material criado a partir deste plano ainda.</p> : (
                        <ul className="pe-divided" aria-label="Materiais desta aula">
                          {materials.map((item) => (
                            <li key={item.id} className="pe-file">
                              <div className="pe-file__main">
                                <Link className="pe-file__name" to={`/materiais/${item.id}`}>{item.title}</Link>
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
                        value={draft.content.notes ?? ''}
                        placeholder="Anotações, referências, links…"
                        emptyText="Sem notas."
                        onSave={(notes) => patch((current) => ({ ...current, content: { ...current.content, notes } }))}
                      />
                    </SectionCard>
                  </>
                ) : null}
              </TabPanel>
            </div>
          </PlanSkillsContext.Provider>
        </ReadOnlyContext.Provider>

        {!readOnly ? (
          <aside className="pe-aside" aria-label="Ações com IA">
            <Copilot {...copilotProps} onRun={(item) => runAI(item.action)} onAsk={() => runAI('rewrite')} />
          </aside>
        ) : null}
      </div>

      {!readOnly ? (
        <Button className="pe-fab" onClick={() => setCopilotOpen(true)}>
          <IconSparkles /> Tuco Copilot
        </Button>
      ) : null}
      {copilotOpen ? (
        <Modal title="Tuco Copilot" onClose={() => setCopilotOpen(false)}>
          <Copilot
            {...copilotProps}
            showTitle={false}
            idSuffix="-sheet"
            onRun={(item) => { setCopilotOpen(false); runAI(item.action) }}
            onAsk={() => { setCopilotOpen(false); runAI('rewrite') }}
          />
        </Modal>
      ) : null}

      {dialog === 'review' ? (
        <Modal
          title="Revisão pedagógica"
          onClose={() => setDialog(null)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setDialog(null)}>Cancelar</button>
              <button type="button" className="btn btn--ghost" disabled={!comment.trim()} onClick={() => { act(`/v1/lesson-plans/${id}/return`, 'POST', { comment }); setDialog(null) }}>Devolver</button>
              <button type="button" className="btn btn--primary" onClick={() => { act(`/v1/lesson-plans/${id}/approve`, 'POST', { comment }); setDialog(null) }}>Aprovar</button>
            </>
          )}
        >
          <label className="field" htmlFor="review-comment">
            <span>Comentário pedagógico</span>
            <textarea id="review-comment" value={comment} onChange={(e) => setComment(e.target.value)} />
          </label>
        </Modal>
      ) : null}

      {dialog === 'history' ? (
        <Modal title="Histórico" onClose={() => setDialog(null)}>
          {versions.length === 0 ? <p className="pe-empty">Salve o plano para guardar um retrato.</p> : (
            <ul className="pe-divided">
              {versions.map((item) => (
                <li key={item.Number ?? item.number}>
                  Versão {item.Number ?? item.number}
                  {edit ? <Button variant="ghost" onClick={() => act(`/v1/lesson-plans/${id}/versions/${item.Number ?? item.number}/restore`)}>Restaurar</Button> : null}
                </li>
              ))}
            </ul>
          )}
          <div className="filters">
            <label className="field" htmlFor="ver-from">
              <span>De</span>
              <select id="ver-from" value={fromVersion} onChange={(e) => setFromVersion(e.target.value)}>
                <option value="">Escolha</option>
                {versions.map((item) => <option key={`from-${item.Number ?? item.number}`} value={item.Number ?? item.number}>{item.Number ?? item.number}</option>)}
              </select>
            </label>
            <label className="field" htmlFor="ver-to">
              <span>Até</span>
              <select id="ver-to" value={toVersion} onChange={(e) => setToVersion(e.target.value)}>
                <option value="">Escolha</option>
                {versions.map((item) => <option key={`to-${item.Number ?? item.number}`} value={item.Number ?? item.number}>{item.Number ?? item.number}</option>)}
              </select>
            </label>
            <Button variant="secondary" onClick={compare}>Comparar</Button>
          </div>
          {diff ? <p className="pe-empty">{(diff.changes ?? []).length === 0 ? 'Nenhuma diferença entre essas versões.' : `${(diff.changes ?? []).length} diferença(s).`}</p> : null}
        </Modal>
      ) : null}

      {dialog === 'share' ? (
        <Modal
          title="Compartilhar plano"
          onClose={() => setDialog(null)}
          footer={(
            <>
              <button type="button" className="btn btn--ghost" onClick={() => setDialog(null)}>Cancelar</button>
              <button type="button" className="btn btn--primary" onClick={() => { act(`/v1/lesson-plans/${id}/share`, draft.shared ? 'DELETE' : 'POST'); setDialog(null) }}>
                {draft.shared ? 'Parar de compartilhar' : 'Compartilhar com a escola'}
              </button>
            </>
          )}
        >
          <p>{draft.shared ? 'Este plano está compartilhado com a escola.' : 'A escola poderá consultar este plano depois de compartilhado.'}</p>
        </Modal>
      ) : null}

      {dialog === 'export' ? (
        <Modal title="Exportar plano" onClose={() => setDialog(null)}>
          <pre className="export-box">{exported}</pre>
        </Modal>
      ) : null}
    </div>
  )
}
