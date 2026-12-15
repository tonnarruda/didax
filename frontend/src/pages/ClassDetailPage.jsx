import { useCallback, useEffect, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'

import * as curriculum from '../api/curriculum.js'
import * as schoolApi from '../api/school.js'
import * as team from '../api/team.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { SubjectsEditor } from '../components/classes/SubjectsEditor.jsx'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Banner, Button, Confirm, DataTable, Field, Menu, Modal, PanelState } from '../components/ui'
import { initialSelection, rowErrors, SHIFTS, subjectErrorsFromDetails, subjectsPayload } from '../lib/classes.js'
import { describeError, reasonText } from '../lib/errors.js'
import { shiftLabel } from '../lib/format.js'
import { managesClasses } from './ClassesPage.jsx'
import '../components/classes/ClassForm.css'
import './ClassesPage.css'

const loadTeachers = (api, signal) => team.listMembers(api, { role: 'TEACHER', status: 'ACTIVE' }, { signal })

/**
 * Turma (SPEC-005 FR-83): série, turno, disciplinas com professor e aulas.
 * Direção e coordenação editam nome, turno e disciplinas; arquivar é só da
 * direção (SPEC-003 AC-56). Professor vê só as próprias disciplinas.
 */
export default function ClassDetailPage() {
  const { id } = useParams()
  const s = useSession()
  const location = useLocation()
  const navigate = useNavigate()
  const manager = managesClasses(s.role)
  const load = useCallback((api, signal) => schoolApi.getClassGroup(api, id, { signal }), [id])
  const group = useResource(load)
  const teachers = useResource(loadTeachers, manager)
  const [editing, setEditing] = useState(null) // 'data' | 'subjects'
  const [archiving, setArchiving] = useState(false)
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState(location.state?.created ? { tone: 'success', title: 'Turma criada.' } : null)
  // O aviso de criada vem pelo state da navegação; limpa para não voltar ao recarregar.
  useEffect(() => {
    if (location.state?.created) navigate(location.pathname, { replace: true, state: null })
  }, [location.state, location.pathname, navigate])

  if (group.loading && !group.data) return <PanelState kind="loading" title="Carregando a turma" />
  if (group.error) {
    const d = describeError(group.error)
    return d.kind === 'notFound' ? (
      <PanelState kind="forbidden" title="Turma não encontrada" action={<Link to="/turmas">Ver as turmas</Link>}>
        Ela pode não existir ou não estar entre as suas.
      </PanelState>
    ) : (
      <PanelState kind="error" title="Não deu para carregar a turma." action={<Button onClick={group.retry}>Tentar de novo</Button>}>
        {d.title}
      </PanelState>
    )
  }

  const g = group.data
  const archived = g.status === 'ARCHIVED'
  const admin = s.role === 'SCHOOL_ADMIN'

  const toggleArchive = async () => {
    setBusy(true)
    try {
      const updated = await schoolApi.updateClassGroup(s.api, g.id, {
        status: archived ? 'ACTIVE' : 'ARCHIVED',
      })
      group.setData(updated)
      setNotice({
        tone: 'success',
        title: archived ? 'Turma reativada.' : 'Turma arquivada.',
      })
    } catch (err) {
      const d = describeError(err)
      setNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusy(false)
      setArchiving(false)
    }
  }

  const menu = []
  if (manager && !archived) {
    menu.push({
      label: 'Editar nome e turno',
      onSelect: () => setEditing('data'),
    })
    menu.push({
      label: 'Editar disciplinas',
      onSelect: () => setEditing('subjects'),
    })
  }
  if (admin)
    menu.push({
      label: archived ? 'Reativar turma' : 'Arquivar turma',
      danger: !archived,
      onSelect: () => setArchiving(true),
    })

  const columns = [
    { key: 'name', label: 'Disciplina', primary: true, render: (x) => x.name },
    {
      key: 'teacher',
      label: 'Professor',
      render: (x) => x.teacher?.name ?? <span className="classes__muted">Sem professor</span>,
    },
    {
      key: 'lessons',
      label: 'Aulas por semana',
      render: (x) => x.weeklyLessons,
    },
  ]

  return (
    <>
      <p className="classes__back">
        <Link to="/turmas">
          <span aria-hidden="true">←</span> Turmas
        </Link>
      </p>
      <PageHeader
        title={g.name}
        subtitle={`${g.gradeLevel?.name} · ${shiftLabel[g.shift] ?? g.shift}`}
        actions={
          <>
            {archived && (
              <span className="classes__status">
                <Badge tone="warning">Arquivada</Badge>
              </span>
            )}
            {manager && !archived && (
              <Button variant="primary" onClick={() => setEditing('subjects')}>
                Editar disciplinas
              </Button>
            )}
            {menu.length > 0 && <Menu label="Mais ações da turma" items={menu} />}
          </>
        }
      />
      {notice && (
        <div className="classes__notice">
          <Banner
            tone={notice.tone}
            title={notice.title}
            action={
              <Button size="sm" variant="ghost" onClick={() => setNotice(null)}>
                Fechar
              </Button>
            }
          >
            {notice.message}
          </Banner>
        </div>
      )}
      {archived && (
        <div className="classes__notice">
          <Banner tone="info" title="Somente consulta.">
            Ela não aparece nas listas do dia a dia e não pode ser alterada. {admin ? 'Reative pelo menu para mudar algo.' : ''}
          </Banner>
        </div>
      )}
      <h2 className="classes__section">{s.role === 'TEACHER' ? 'Suas disciplinas nesta turma' : 'Disciplinas'}</h2>
      {g.subjects.length ? (
        <DataTable caption="Disciplinas da turma" columns={columns} rows={g.subjects} rowKey={(x) => x.subjectId} />
      ) : (
        <PanelState kind="empty" title="Nenhuma disciplina ainda">
          {manager ? 'Adicione as disciplinas da matriz da série.' : null}
        </PanelState>
      )}
      <EditDataModal
        open={editing === 'data'}
        group={g}
        onClose={() => setEditing(null)}
        onSaved={(u) => (group.setData(u), setEditing(null), setNotice({ tone: 'success', title: 'Turma atualizada.' }))}
      />
      <EditSubjectsModal
        open={editing === 'subjects'}
        group={g}
        teachers={teachers.data?.items ?? []}
        onClose={() => setEditing(null)}
        onSaved={(u) => (group.setData(u), setEditing(null), setNotice({ tone: 'success', title: 'Disciplinas atualizadas.' }))}
      />
      <Confirm
        open={archiving}
        title={archived ? `Reativar ${g.name}?` : `Arquivar ${g.name}?`}
        confirmLabel={archived ? 'Reativar turma' : 'Arquivar turma'}
        danger={!archived}
        busy={busy}
        onCancel={() => setArchiving(false)}
        onConfirm={toggleArchive}
      >
        {archived
          ? 'A turma volta para as listas e pode ser editada de novo.'
          : 'A turma sai das listas do dia a dia e fica só para consulta. Os planos de aula dela continuam guardados.'}
      </Confirm>
    </>
  )
}

function EditDataModal({ open, group, onClose, onSaved }) {
  const s = useSession()
  const [form, setForm] = useState({ name: group.name, shift: group.shift })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (open) {
      setForm({ name: group.name, shift: group.shift })
      setError(null)
    }
  }, [open, group.name, group.shift])

  const submit = async (e) => {
    e.preventDefault()
    if (!form.name.trim()) {
      setError({ kind: 'invalid', fields: { name: 'Dê um nome à turma.' } })
      return
    }
    setBusy(true)
    setError(null)
    try {
      onSaved(
        await schoolApi.updateClassGroup(s.api, group.id, {
          name: form.name.trim(),
          shift: form.shift,
        }),
      )
    } catch (err) {
      setError(describeError(err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <Modal
      open={open}
      title="Editar turma"
      size="sm"
      onClose={onClose}
      dismissable={!busy}
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="class-data" loading={busy}>
            Salvar
          </Button>
        </>
      }
    >
      <form id="class-data" className="class-form" onSubmit={submit} noValidate>
        {error?.title && error.kind !== 'invalid' && (
          <Banner tone={error.tone} title={error.title}>
            {error.message}
          </Banner>
        )}
        <Field label="Nome da turma" value={form.name} error={error?.fields?.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        <Field label="Turno" control="select" value={form.shift} error={error?.fields?.shift} onChange={(e) => setForm({ ...form, shift: e.target.value })}>
          {SHIFTS.map((sh) => (
            <option key={sh} value={sh}>
              {shiftLabel[sh]}
            </option>
          ))}
        </Field>
      </form>
    </Modal>
  )
}

function EditSubjectsModal({ open, group, teachers, onClose, onSaved }) {
  const s = useSession()
  const [rows, setRows] = useState(null)
  const [loadError, setLoadError] = useState(null)
  const [error, setError] = useState(null)
  const [subjectErrors, setSubjectErrors] = useState({})
  const [touched, setTouched] = useState(false)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!open) return undefined
    const ctrl = new AbortController()
    setRows(null)
    setLoadError(null)
    setError(null)
    setSubjectErrors({})
    setTouched(false)
    curriculum
      .gradeSubjects(s.api, group.gradeLevel.id, { signal: ctrl.signal })
      .then((r) => setRows(initialSelection(r.items, group.subjects)))
      .catch((err) => err.code !== 'ABORTED' && setLoadError(describeError(err)))
    return () => ctrl.abort()
  }, [open, s.api, group.gradeLevel.id, group.subjects])

  const lessons = rows ? rowErrors(rows) : {}
  const submit = async (e) => {
    e.preventDefault()
    setTouched(true)
    if (Object.keys(lessons).length) return
    const subjects = subjectsPayload(rows)
    setBusy(true)
    setError(null)
    setSubjectErrors({})
    try {
      onSaved(await schoolApi.replaceSubjects(s.api, group.id, subjects))
    } catch (err) {
      setError(describeError(err))
      setSubjectErrors(subjectErrorsFromDetails(err.details, subjects, reasonText))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      title={`Disciplinas de ${group.name}`}
      description="Desmarcar tira a disciplina da turma; marcar de novo a traz de volta com o histórico."
      size="lg"
      onClose={onClose}
      dismissable={!busy}
      footer={
        <>
          <Button onClick={onClose} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" form="class-subjects" loading={busy} disabled={!rows?.length}>
            Salvar disciplinas
          </Button>
        </>
      }
    >
      <form id="class-subjects" className="class-form" onSubmit={submit} noValidate>
        {loadError && <Banner tone="danger" title="Não deu para carregar a matriz da série." />}
        {error && error.kind !== 'invalid' && (
          <Banner tone={error.tone} title={error.title}>
            {error.message}
          </Banner>
        )}
        {error?.kind === 'invalid' && <Banner tone="danger" title="Confira as disciplinas marcadas." />}
        {loadError ? null : !rows ? (
          <PanelState kind="loading" title="Carregando a matriz" />
        ) : rows.length ? (
          <SubjectsEditor rows={rows} onChange={setRows} teachers={teachers} errors={{ ...(touched ? lessons : {}), ...subjectErrors }} />
        ) : (
          <PanelState kind="empty" title="A série não tem disciplinas na matriz" />
        )}
      </form>
    </Modal>
  )
}
