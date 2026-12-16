import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconClipboardCheck } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { getBilling } from './api.js'
import { PaymentModal, StatePill } from './ContractPanel.jsx'
import { CHARGE_STATUS, billingSchools, dateLabel, filterCharges, monthLabel, sortCharges } from './contracts.js'
import { PageHead } from './Page.jsx'
import { formatBRL } from './proposals.js'
import './contracts.css'

/**
 * Financeiro (SPEC-026 TL-06): as mensalidades de todas as escolas, vencidas
 * primeiro. A cobrança é emitida fora do sistema; aqui a operação registra o
 * que foi pago. Ajuste e estorno ficam na aba Contrato da escola.
 */
export default function BillingPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [school, setSchool] = useState('')
  const [status, setStatus] = useState('')
  const [period, setPeriod] = useState('')
  const [paying, setPaying] = useState(null)

  const load = useCallback(() => {
    getBilling()
      .then((d) => {
        setData(d)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  const shown = useMemo(() => sortCharges(filterCharges(data?.items ?? [], { status, period, school })), [data, status, period, school])
  const schools = useMemo(() => billingSchools(data?.items ?? []), [data])
  const periods = useMemo(() => [...new Set((data?.items ?? []).map((ch) => ch.period))].sort(), [data])
  const pager = usePagination(shown, `${status}|${period}|${school}`)
  const t = data?.totals

  return (
    <section className="bo-page">
      <PageHead title="Financeiro" sub="Mensalidades dos contratos das escolas. A cobrança é emitida fora do Didax; aqui você registra o que foi pago." />
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {!data && !error && <p className="bo__muted">Carregando…</p>}
      {data && (
        <ul className="bo-stats" aria-label="Resumo do financeiro">
          <li>
            <span className="bo-stats__item">
              <span className="bo-stats__label">Recebido no mês</span>
              <span className="bo-stats__value">{formatBRL(t.paid_month_cents)}</span>
              <span className="bo-stats__sub">entrou neste mês · as mensalidades do mês somam {formatBRL(t.due_month_cents)}</span>
            </span>
          </li>
          <li>
            <span className="bo-stats__item">
              <span className="bo-stats__label">Previsto</span>
              <span className="bo-stats__value">{formatBRL(t.forecast_cents)}</span>
              <span className="bo-stats__sub">nos próximos 3 meses</span>
            </span>
          </li>
          <li>
            <span className="bo-stats__item">
              <span className="bo-stats__label">Vencido em aberto</span>
              <span className={`bo-stats__value${t.overdue_cents > 0 ? ' bo-stats__value--bad' : ''}`}>{formatBRL(t.overdue_cents)}</span>
              <span className="bo-stats__sub">de todos os meses</span>
            </span>
          </li>
          <li>
            <span className="bo-stats__item">
              <span className="bo-stats__label">Contratos vigentes</span>
              <span className="bo-stats__value">{t.contracts}</span>
              <span className="bo-stats__sub">escolas com contrato</span>
            </span>
          </li>
        </ul>
      )}
      {data && data.items.length === 0 && (
        <div className="bo-empty">
          <IconClipboardCheck className="bo-empty__icon" aria-hidden="true" />
          <p className="bo-empty__title">Nenhuma mensalidade ainda</p>
          <p className="bo-empty__desc">As mensalidades aparecem quando uma escola ganha contrato: pela proposta aceita ou pelo cadastro direto na escola.</p>
          <Link to="/propostas" className="btn btn--ghost">
            Ver propostas
          </Link>
        </div>
      )}
      {data && data.items.length > 0 && (
        <>
          <div className="bo-toolbar" role="group" aria-label="Filtros das mensalidades">
            <select className="select" aria-label="Filtrar por escola" value={school} onChange={(e) => setSchool(e.target.value)}>
              <option value="">Todas as escolas</option>
              {schools.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
            <select className="select" aria-label="Filtrar por situação da mensalidade" value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="">Todas as situações</option>
              <option value="vencida">Vencidas</option>
              <option value="a_vencer">A vencer</option>
              <option value="parcial">Pagas em parte</option>
              <option value="paga">Pagas</option>
              <option value="isenta">Isentas</option>
            </select>
            <select className="select" aria-label="Filtrar por mês" value={period} onChange={(e) => setPeriod(e.target.value)}>
              <option value="">Todos os meses</option>
              {periods.map((p) => (
                <option key={p} value={p}>
                  {monthLabel(p)}
                </option>
              ))}
            </select>
          </div>
          {pager.total === 0 ? (
            <div className="bo-empty">
              <p className="bo-empty__title">Nenhuma mensalidade com esses filtros</p>
              <button
                type="button"
                className="btn btn--ghost"
                onClick={() => {
                  setSchool('')
                  setStatus('')
                  setPeriod('')
                }}
              >
                Limpar filtros
              </button>
            </div>
          ) : (
            <div className="bo__tablewrap">
              <table className="bo__table bo__table--cards bo-ct__cards-md" aria-label="Mensalidades">
                <thead>
                  <tr>
                    <th>Escola</th>
                    <th>Mês</th>
                    <th>Vencimento</th>
                    <th className="num">Valor</th>
                    <th className="num">Falta</th>
                    <th>Situação</th>
                    <th>
                      <span className="bo__sr-only">Ação</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {pager.items.map((ch) => {
                    const st = CHARGE_STATUS[ch.status] ?? CHARGE_STATUS.a_vencer
                    return (
                      <tr key={ch.id}>
                        <td data-primary>
                          <Link to={`/escolas/${ch.school_id}/contrato`} className="bo__strong bo__rowlink">
                            {ch.school_name || ch.school_id}
                          </Link>
                        </td>
                        <td data-label="Mês">{monthLabel(ch.period)}</td>
                        <td data-label="Vencimento">{dateLabel(ch.due_on)}</td>
                        <td className="num bo-ct__nowrap" data-label="Valor">
                          {formatBRL(ch.amount_cents - ch.adjusted_cents)}
                          {ch.adjusted_cents > 0 && <span className="bo__cell-sub">com desconto</span>}
                        </td>
                        <td className="num bo-ct__nowrap" data-label="Falta">
                          {ch.balance_cents > 0 ? formatBRL(ch.balance_cents) : <span className="bo__muted">—</span>}
                        </td>
                        <td data-label="Situação">
                          <span className="bo-ct__pills">
                            <StatePill tone={st.tone}>{st.label}</StatePill>
                            {ch.partial && <StatePill tone="warn">Parcial</StatePill>}
                          </span>
                        </td>
                        <td className="bo-ct__rowaction">
                          {ch.balance_cents > 0 && (
                            <button
                              type="button"
                              className="btn btn--ghost"
                              aria-label={`Registrar pagamento de ${ch.school_name} (${monthLabel(ch.period)})`}
                              onClick={() => setPaying(ch)}
                            >
                              Registrar pagamento
                            </button>
                          )}
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}
          <Pagination pager={pager} noun={['mensalidade', 'mensalidades']} label="Paginação das mensalidades" />
        </>
      )}
      {paying && (
        <PaymentModal
          schoolId={paying.school_id}
          charges={(data?.items ?? []).filter((ch) => ch.school_id === paying.school_id)}
          ledgerVersion={paying.ledger_version}
          initial={[paying.id]}
          onClose={() => setPaying(null)}
          onDone={(_, msg) => {
            setPaying(null)
            setNotice(`${paying.school_name}: ${msg}`)
            setError('')
            load()
          }}
          onConflict={() => {
            setPaying(null)
            setError('Outra pessoa lançou um pagamento nesta escola antes. A lista foi atualizada: confira e registre de novo.')
            load()
          }}
        />
      )}
    </section>
  )
}
