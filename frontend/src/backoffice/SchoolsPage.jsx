import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconPencil, IconPower } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { listSchools, setSchoolStatus } from './api.js'
import { Tip, useConfirm } from './Confirm.jsx'
import { MODULES, SCHOOL_STATUS_LABEL, filterSchoolsByModule, formatCNPJ, modulesSummary, schoolStatusConfirm, teachersLabel, teachersTone } from './format.js'

/** Lista de escolas com contagens (BO-04). */
export default function SchoolsPage() {
  const [schools, setSchools] = useState(null)
  const [error, setError] = useState('')
  const [busyId, setBusyId] = useState('')
  // Filtro por módulo (SPEC-022 MD-44): '' todas, 'essencial' só o Essencial.
  const [moduleFilter, setModuleFilter] = useState('')
  const confirm = useConfirm()
  const pager = usePagination(useMemo(() => filterSchoolsByModule(schools ?? [], moduleFilter), [schools, moduleFilter]), moduleFilter)

  const load = useCallback(() => {
    listSchools()
      .then(setSchools)
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  const toggle = async (school) => {
    if (!(await confirm(schoolStatusConfirm(school)))) return
    setBusyId(school.id)
    setError('')
    try {
      await setSchoolStatus(school.id, school.status === 'active')
      load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  return (
    <section>
      <div className="bo__titlebar">
        <h1 className="bo__title">Escolas</h1>
        <Link to="/backoffice/escolas/nova" className="btn btn--primary">
          Nova escola
        </Link>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {schools === null && !error && <p className="bo__muted">Carregando…</p>}
      {schools?.length === 0 && <p className="bo__empty">Nenhuma escola cadastrada. Comece por “Nova escola”.</p>}
      {schools?.length > 0 && (
        <div className="bo__filters">
          <select className="select bo__panel-select" aria-label="Filtrar por módulo" value={moduleFilter} onChange={(e) => setModuleFilter(e.target.value)}>
            <option value="">Todos os módulos</option>
            {MODULES.map((m) => (
              <option key={m.id} value={m.id}>
                Com {m.label}
              </option>
            ))}
            <option value="essencial">Só o Essencial</option>
          </select>
        </div>
      )}
      {schools?.length > 0 && pager.total === 0 && <p className="bo__empty">Nenhuma escola com esse filtro.</p>}
      {schools?.length > 0 && pager.total > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Escolas">
            <thead>
              <tr>
                <th>Escola</th>
                <th>Cidade</th>
                <th>Status</th>
                <th>Módulos</th>
                <th className="num">Professores</th>
                <th className="num">Alunos</th>
                <th className="num">Ativos</th>
                <th className="num">Aguardando senha</th>
                <th className="num">Turmas</th>
                <th aria-label="Ações" />
              </tr>
            </thead>
            <tbody>
              {pager.items.map((s) => (
                <tr key={s.id} className={s.status === 'active' ? undefined : 'bo__row--off'}>
                  <td data-primary>
                    <Link to={`/backoffice/escolas/${s.id}/usuarios`} className="bo__strong">
                      {s.name}
                    </Link>
                    <div className="bo__mono bo__nowrap">{s.cnpj ? formatCNPJ(s.cnpj) : 'CNPJ pendente'}</div>
                  </td>
                  <td data-label="Cidade">{s.address?.city ? `${s.address.city}/${s.address.uf}` : <span className="bo__muted">—</span>}</td>
                  <td data-label="Status">
                    <StatusPill status={s.status} labels={SCHOOL_STATUS_LABEL} />
                  </td>
                  <td data-label="Módulos" className="bo__modules-cell">
                    {modulesSummary(s.modules)}
                  </td>
                  <td className="num" data-label="Professores">
                    <span className={`bo__teachers bo__teachers--${teachersTone(s)}`}>{teachersLabel(s)}</span>
                  </td>
                  <td className="num" data-label="Alunos">{s.students}</td>
                  <td className="num" data-label="Ativos">{s.active}</td>
                  <td className="num" data-label="Aguardando senha">{s.pending}</td>
                  <td className="num" data-label="Turmas">{s.classes}</td>
                  <td className="bo__actions">
                    <Tip label="Editar dados">
                      <Link to={`/backoffice/escolas/${s.id}/dados`} className="bo__iconbtn" aria-label={`Editar ${s.name}`}>
                        <IconPencil aria-hidden="true" />
                      </Link>
                    </Tip>
                    <Tip label={s.status === 'active' ? 'Desativar escola' : 'Reativar escola'}>
                      <button
                        type="button"
                        className={`bo__iconbtn ${s.status === 'active' ? 'bo__iconbtn--danger' : 'bo__iconbtn--positive'}`}
                        disabled={busyId === s.id}
                        onClick={() => toggle(s)}
                        aria-label={`${s.status === 'active' ? 'Desativar' : 'Reativar'} ${s.name}`}
                      >
                        <IconPower aria-hidden="true" />
                      </button>
                    </Tip>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <Pagination pager={pager} noun={['escola', 'escolas']} label="Paginação das escolas" />
    </section>
  )
}

export function StatusPill({ status, labels }) {
  return <span className={`bo__pill bo__pill--${status}`}>{labels[status] ?? status}</span>
}
