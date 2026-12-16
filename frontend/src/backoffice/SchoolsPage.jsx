import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconPlus, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { listSchools } from './api.js'
import { FLUENCY_ADDON, MODULE_PACKAGES, SCHOOL_STATUS_LABEL, filterSchoolsByPlan, formatPercent, planLabel, teachersLabel, teachersTone } from './format.js'
import { PageHead } from './Page.jsx'
import { StatePill } from './ContractPanel.jsx'
import { FINANCE, ONBOARDING, ONBOARDING_ORDER, daysLabel, filterByContract } from './contracts.js'

/** Busca pelo nome, cidade ou ID da escola. */
function matches(s, text) {
  const t = text.trim().toLowerCase()
  if (!t) return true
  return [s.name, s.id, s.address?.city].some((v) => String(v ?? '').toLowerCase().includes(t))
}

/**
 * Lista de escolas (BO-04): achar uma escola e ver de relance módulos,
 * professores e ativação. A escola abre em Pessoas; desativar fica em Dados e
 * módulos, dentro dela.
 */
export default function SchoolsPage() {
  const [schools, setSchools] = useState(null)
  const [error, setError] = useState('')
  const [text, setText] = useState('')
  const [status, setStatus] = useState('')
  // Filtro por nível de módulos (SPEC-022 MD-44): '' todas.
  const [planFilter, setPlanFilter] = useState('')
  // Etapa do onboarding e situação financeira (SPEC-024 ON-03).
  const [onboarding, setOnboarding] = useState('')
  const [finance, setFinance] = useState('')

  useEffect(() => {
    listSchools()
      .then(setSchools)
      .catch((err) => setError(err.message))
  }, [])

  const shown = useMemo(
    () => filterByContract(filterSchoolsByPlan(schools ?? [], planFilter), { onboarding, finance }).filter((s) => matches(s, text) && (!status || s.status === status)),
    [schools, planFilter, text, status, onboarding, finance],
  )
  const pager = usePagination(shown, `${planFilter}|${text}|${status}|${onboarding}|${finance}`)
  const narrowed = Boolean(planFilter || text.trim() || status || onboarding || finance)

  return (
    <section className="bo-page">
      <PageHead
        title="Escolas"
        sub={schools ? `${schools.length} escola(s) cadastrada(s).` : 'Escolas cadastradas no Didax.'}
        actions={
          <Link to="/escolas/nova" className="btn btn--primary">
            <IconPlus aria-hidden="true" /> Nova escola
          </Link>
        }
      />
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {schools === null && !error && <p className="bo__muted">Carregando…</p>}
      {schools?.length === 0 && (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhuma escola cadastrada</p>
          <p className="bo-empty__desc">Cadastre a primeira escola em “Nova escola” e depois importe as turmas e as pessoas dela.</p>
        </div>
      )}
      {schools?.length > 0 && (
        <div className="bo-toolbar" role="search">
          <div className="bo-search">
            <IconSearch className="bo-search__icon" aria-hidden="true" />
            <input className="input bo-search__input" type="search" placeholder="Buscar por nome ou cidade" aria-label="Buscar escola" value={text} onChange={(e) => setText(e.target.value)} />
          </div>
          <select className="select" aria-label="Filtrar por módulos" value={planFilter} onChange={(e) => setPlanFilter(e.target.value)}>
            <option value="">Todos os módulos</option>
            {MODULE_PACKAGES.map((p) => (
              <option key={p.id} value={p.id}>
                {p.label}
              </option>
            ))}
            <option value={FLUENCY_ADDON.id}>Com {FLUENCY_ADDON.label}</option>
          </select>
          <select className="select" aria-label="Filtrar por etapa do onboarding" value={onboarding} onChange={(e) => setOnboarding(e.target.value)}>
            <option value="">Todas as etapas</option>
            {ONBOARDING_ORDER.map((k) => (
              <option key={k} value={k}>
                {ONBOARDING[k].label}
              </option>
            ))}
          </select>
          <select className="select" aria-label="Filtrar por situação financeira" value={finance} onChange={(e) => setFinance(e.target.value)}>
            <option value="">Todo o financeiro</option>
            {Object.entries(FINANCE).map(([k, f]) => (
              <option key={k} value={k}>
                {f.label}
              </option>
            ))}
          </select>
          <select className="select" aria-label="Filtrar por situação" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="">Ativas e desativadas</option>
            <option value="active">Só ativas</option>
            <option value="suspended">Só desativadas</option>
          </select>
        </div>
      )}
      {schools?.length > 0 && pager.total === 0 && (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhuma escola com esses filtros</p>
          {narrowed && (
            <button
              type="button"
              className="btn btn--ghost"
              onClick={() => {
                setText('')
                setStatus('')
                setPlanFilter('')
                setOnboarding('')
                setFinance('')
              }}
            >
              Limpar busca e filtros
            </button>
          )}
        </div>
      )}
      {schools?.length > 0 && pager.total > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Escolas">
            <thead>
              <tr>
                <th>Escola</th>
                <th>Onboarding</th>
                <th className="num">Professores</th>
                <th className="num">Contas ativas</th>
                <th>Financeiro</th>
                <th>Situação</th>
              </tr>
            </thead>
            <tbody>
              {pager.items.map((s) => {
                const people = s.active + s.pending
                return (
                  <tr key={s.id} className={s.status === 'active' ? undefined : 'bo__row--off'}>
                    <td data-primary>
                      <Link to={`/escolas/${s.id}/usuarios`} className="bo__strong bo__rowlink">
                        {s.name}
                      </Link>
                      <div className="bo__muted">
                        {[s.address?.city ? `${s.address.city}/${s.address.uf}` : 'Cadastro incompleto', planLabel(s.modules)].join(' · ')}
                      </div>
                    </td>
                    <td data-label="Onboarding">
                      {ONBOARDING[s.onboarding] ? (
                        <span className="bo-onb">
                          <StatePill tone={ONBOARDING[s.onboarding].tone}>{ONBOARDING[s.onboarding].label}</StatePill>
                          {s.onboarding !== 'em_uso' && <span className="bo__cell-sub">cadastrada {daysLabel(s.stalled_days)}</span>}
                        </span>
                      ) : (
                        <span className="bo__muted">—</span>
                      )}
                    </td>
                    <td className="num" data-label="Professores">
                      <span className={`bo__teachers bo__teachers--${teachersTone(s)}`}>{teachersLabel(s)}</span>
                    </td>
                    <td className="num" data-label="Contas ativas">
                      {people > 0 ? (
                        <>
                          {formatPercent(s.active / people)}
                          <span className="bo__cell-sub">
                            {s.active} de {people}
                          </span>
                        </>
                      ) : (
                        <span className="bo__muted">—</span>
                      )}
                    </td>
                    <td data-label="Financeiro">
                      <StatePill tone={(FINANCE[s.finance] ?? FINANCE.sem_contrato).tone}>{(FINANCE[s.finance] ?? FINANCE.sem_contrato).label}</StatePill>
                      {s.contract?.expired && <span className="bo__cell-sub">contrato vencido</span>}
                      {s.contract?.expiring && <span className="bo__cell-sub">vence em {s.contract.ends_on.split('-').reverse().join('/')}</span>}
                    </td>
                    <td data-label="Situação">
                      <StatusPill status={s.status} labels={SCHOOL_STATUS_LABEL} />
                    </td>
                  </tr>
                )
              })}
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
