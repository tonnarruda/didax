import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconPlus, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { getPriceTable, listProposals } from './api.js'
import { formatDate } from './format.js'
import { PageHead, PageTabs, TabBody, useTabParam } from './Page.jsx'
import PriceTableTab from './PriceTableTab.jsx'
import { PROPOSAL_STATUS, dateBR, filterProposals, formatBRL, planText, shownStatus } from './proposals.js'

const TABS = [
  { id: 'propostas', label: 'Propostas' },
  { id: 'precos', label: 'Tabela de preços' },
]

/**
 * Propostas comerciais: montar a proposta de uma escola (nova ou já
 * cadastrada), baixar o PDF e acompanhar se foi aceita. A tabela de preços,
 * de onde a proposta tira o valor por professor, fica na segunda aba.
 */
export default function ProposalsPage() {
  const [tab, setTab] = useTabParam(TABS)
  return (
    <section className="bo-page">
      <PageHead
        title="Propostas"
        sub="Monte a proposta comercial de uma escola, baixe o PDF e acompanhe a resposta."
        actions={
          tab === 'propostas' && (
            <Link to="/backoffice/propostas/nova" className="btn btn--primary">
              <IconPlus aria-hidden="true" /> Nova proposta
            </Link>
          )
        }
      />
      <PageTabs tabs={TABS} active={tab} onChange={setTab} idPrefix="prop" label="Seções de propostas" />
      <TabBody idPrefix="prop" id={tab}>
        {tab === 'propostas' && <ProposalList onOpenPrices={() => setTab('precos')} />}
        {tab === 'precos' && <PriceTableTab />}
      </TabBody>
    </section>
  )
}

function ProposalList({ onOpenPrices }) {
  const [list, setList] = useState(null)
  const [unpriced, setUnpriced] = useState(false)
  const [error, setError] = useState('')
  const [text, setText] = useState('')
  const [status, setStatus] = useState('')

  useEffect(() => {
    listProposals()
      .then(setList)
      .catch((err) => setError(err.message))
    getPriceTable()
      .then((t) => setUnpriced(Object.values(t.levels ?? {}).every((v) => !v)))
      .catch(() => {})
  }, [])

  const shown = useMemo(() => filterProposals(list ?? [], { text, status }), [list, text, status])
  const pager = usePagination(shown, `${text}|${status}`)

  if (error && !list)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!list) return <p className="bo__muted">Carregando…</p>

  return (
    <>
      {unpriced && (
        <div className="bo__warn bo__warn--flush bo-prop__notice" role="status">
          A tabela de preços ainda está vazia. Dá para montar o rascunho, mas a proposta por professor só pode ser enviada com o preço do nível definido.
          <div>
            <button type="button" className="btn btn--ghost" onClick={onOpenPrices}>
              Definir a tabela de preços
            </button>
          </div>
        </div>
      )}
      {list.length === 0 && (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhuma proposta ainda</p>
          <p className="bo-empty__desc">Crie a primeira em “Nova proposta”, para uma escola nova ou já cadastrada no Didax.</p>
        </div>
      )}
      {list.length > 0 && (
        <div className="bo-toolbar" role="search">
          <div className="bo-search">
            <IconSearch className="bo-search__icon" aria-hidden="true" />
            <input className="input bo-search__input" type="search" placeholder="Buscar por número, escola ou cidade" aria-label="Buscar proposta" value={text} onChange={(e) => setText(e.target.value)} />
          </div>
          <select className="select" aria-label="Filtrar por situação" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="">Todas as situações</option>
            {Object.entries(PROPOSAL_STATUS).map(([id, s]) => (
              <option key={id} value={id}>
                {s.label}
              </option>
            ))}
          </select>
        </div>
      )}
      {list.length > 0 && pager.total === 0 && (
        <div className="bo-empty">
          <p className="bo-empty__title">Nenhuma proposta com esses filtros</p>
          <button
            type="button"
            className="btn btn--ghost"
            onClick={() => {
              setText('')
              setStatus('')
            }}
          >
            Limpar busca e filtros
          </button>
        </div>
      )}
      {pager.total > 0 && (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Propostas">
            <thead>
              <tr>
                <th>Escola</th>
                <th>Módulos</th>
                <th className="num">Valor</th>
                <th>Situação</th>
                <th>Validade</th>
              </tr>
            </thead>
            <tbody>
              {pager.items.map((p) => {
                const st = shownStatus(p)
                return (
                  <tr key={p.id}>
                    <td data-primary>
                      <Link to={`/backoffice/propostas/${p.id}`} className="bo__strong bo__rowlink">
                        {p.customer.name}
                      </Link>
                      <div className="bo__muted">
                        Nº {String(p.number).padStart(4, '0')}
                        {p.customer.city ? ` · ${p.customer.city}/${p.customer.uf}` : ''}
                        {p.customer.school_id ? ' · cadastrada' : ''}
                      </div>
                    </td>
                    <td data-label="Módulos">
                      {planText(p.terms)}
                      <span className="bo__cell-sub">
                        {p.terms.teachers} professor{p.terms.teachers === 1 ? '' : 'es'}
                        {p.terms.mode === 'valor_fechado' ? ' · valor fechado' : ''}
                      </span>
                    </td>
                    <td className="num" data-label="Valor">
                      {formatBRL(p.totals.annual_cents || p.totals.monthly_cents)}
                      <span className="bo__cell-sub">
                        {p.totals.annual_cents ? 'por ano' : 'por mês'} · {p.terms.months} {p.terms.months === 1 ? 'mês' : 'meses'} · {formatBRL(p.totals.total_cents)}
                      </span>
                    </td>
                    <td data-label="Situação">
                      <span className={`bo__pill bo__pill--${PROPOSAL_STATUS[st].tone}`}>{PROPOSAL_STATUS[st].label}</span>
                    </td>
                    <td data-label="Validade">
                      {dateBR(p.terms.valid_until)}
                      <span className="bo__cell-sub">Atualizada em {formatDate(p.updated_at)}</span>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      <Pagination pager={pager} noun={['proposta', 'propostas']} label="Paginação das propostas" />
    </>
  )
}
