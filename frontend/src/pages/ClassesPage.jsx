import { useCallback, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import * as schoolApi from '../api/school.js'
import * as team from '../api/team.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { ClassFormModal } from '../components/classes/ClassFormModal.jsx'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Button, DataTable, Field, PanelState } from '../components/ui'
import { subjectsSummary } from '../lib/classes.js'
import { describeError } from '../lib/errors.js'
import { shiftLabel } from '../lib/format.js'
import './ClassesPage.css'

const loadYears = (api, signal) => schoolApi.listYears(api, { signal })
const loadTeachers = (api, signal) => team.listMembers(api, { role: 'TEACHER', status: 'ACTIVE' }, { signal })

/** Quem cria e edita turmas (SPEC-003 FR-41, FR-46, FR-47). */
export const managesClasses = (role) => role === 'SCHOOL_ADMIN' || role === 'COORDINATOR'

/**
 * Turmas (SPEC-005 FR-82): o professor vê só as suas, com as suas
 * disciplinas; direção e coordenação veem todas, filtram por ano e situação e
 * criam turmas.
 */
export default function ClassesPage() {
  const s = useSession()
  const navigate = useNavigate()
  const manager = managesClasses(s.role)
  const [filters, setFilters] = useState({
    academicYearId: '',
    status: 'ACTIVE',
  })
  const [creating, setCreating] = useState(false)
  const years = useResource(loadYears)
  const teachers = useResource(loadTeachers, manager)
  const loadGroups = useCallback(
    (api, signal) => schoolApi.listClassGroups(api, { academicYearId: filters.academicYearId, status: filters.status }, { signal }),
    [filters.academicYearId, filters.status],
  )
  const groups = useResource(loadGroups)
  const activeYear = years.data?.items.find((y) => y.status === 'ACTIVE')

  const columns = [
    {
      key: 'name',
      label: 'Turma',
      primary: true,
      render: (g) => (
        <Link className="classes__link" to={`/turmas/${g.id}`}>
          {g.name}
        </Link>
      ),
    },
    { key: 'grade', label: 'Série', render: (g) => g.gradeLevel?.name },
    {
      key: 'shift',
      label: 'Turno',
      render: (g) => shiftLabel[g.shift] ?? g.shift,
    },
    {
      key: 'subjects',
      label: s.role === 'TEACHER' ? 'Suas disciplinas' : 'Disciplinas',
      render: (g) => <span className="classes__subjects">{s.role === 'TEACHER' ? g.subjects.map((x) => x.name).join(', ') : subjectsSummary(g.subjects)}</span>,
    },
  ]
  if (filters.status === 'ARCHIVED')
    columns.push({
      key: 'status',
      label: 'Situação',
      render: () => <Badge>Arquivada</Badge>,
    })

  return (
    <>
      <PageHeader
        title="Turmas"
        subtitle={s.role === 'TEACHER' ? 'As turmas em que você dá aula.' : activeYear ? `Ano letivo ${activeYear.year}` : undefined}
        actions={
          manager && (
            <Button variant="primary" icon="plus" onClick={() => setCreating(true)} disabled={!years.data}>
              Nova turma
            </Button>
          )
        }
      />
      {manager && years.data && (
        <div className="classes__filters">
          <Field
            label="Ano letivo"
            control="select"
            value={filters.academicYearId}
            onChange={(e) => setFilters({ ...filters, academicYearId: e.target.value })}
          >
            <option value="">{activeYear ? `${activeYear.year} (ativo)` : 'Ano ativo'}</option>
            {years.data.items
              .filter((y) => y.status !== 'ACTIVE')
              .map((y) => (
                <option key={y.id} value={y.id}>
                  {y.year}
                  {y.status === 'DRAFT' ? ' (em preparação)' : ' (encerrado)'}
                </option>
              ))}
          </Field>
          <Field label="Situação" control="select" value={filters.status} onChange={(e) => setFilters({ ...filters, status: e.target.value })}>
            <option value="ACTIVE">Ativas</option>
            <option value="ARCHIVED">Arquivadas</option>
          </Field>
        </div>
      )}
      {groups.loading && !groups.data ? (
        <PanelState kind="loading" title="Carregando as turmas" />
      ) : groups.error ? (
        <PanelState kind="error" title="Não deu para carregar as turmas." action={<Button onClick={groups.retry}>Tentar de novo</Button>}>
          {describeError(groups.error).title}
        </PanelState>
      ) : groups.data.items.length === 0 ? (
        <PanelState
          kind="empty"
          title={s.role === 'TEACHER' ? 'Nenhuma turma sua ainda' : filters.status === 'ARCHIVED' ? 'Nenhuma turma arquivada' : 'Nenhuma turma neste ano'}
          action={
            manager && filters.status === 'ACTIVE' ? (
              <Button variant="primary" onClick={() => setCreating(true)}>
                Criar a primeira turma
              </Button>
            ) : null
          }
        >
          {s.role === 'TEACHER' ? 'Quando a coordenação atribuir uma disciplina a você, a turma aparece aqui.' : null}
        </PanelState>
      ) : (
        <DataTable caption="Turmas" columns={columns} rows={groups.data.items} rowKey={(g) => g.id} />
      )}
      {manager && (
        <ClassFormModal
          open={creating}
          years={years.data?.items}
          teachers={teachers.data?.items ?? []}
          onClose={() => setCreating(false)}
          onCreated={(g) => {
            setCreating(false)
            navigate(`/turmas/${g.id}`, { state: { created: true } })
          }}
        />
      )}
    </>
  )
}
