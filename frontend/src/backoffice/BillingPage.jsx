import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconClipboardCheck, IconSearch } from '../components/icons/Icons.jsx'
import Pagination from '../components/Pagination.jsx'
import { usePagination } from '../hooks/usePagination.js'
import { clearChargePaid, getBilling } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { PayForm, StatePill } from './ContractPanel.jsx'
import { CHARGE_STATUS, dateLabel, filterCharges, monthLabel, sortCharges } from './contracts.js'
import { PageHead } from './Page.jsx'
import { formatBRL } from './proposals.js'
import './contracts.css'

/**
 * Financeiro (SPEC-024 BL-06): as cobranças de todas as escolas com
 * contrato, vencidas primeiro. A cobrança é emitida fora do sistema; aqui a
 * operação só registra o que foi pago.
 */
export default function BillingPage() {
  const confirm = useConfirm()
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [text, setText] = useState('')
  const [status, setStatus] = useState('')
  const [paying, setPaying] = useState('')
  const [busy, setBusy] = useState('')

  const load = useCallback(() => {
    getBilling()
      .then((d) => {
        setData(d)
        setError('')
      })
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  const shown = useMemo(() => sortCharges(filterCharges(data?.items ?? [], { status, text })), [data, status, text])
  const pager = usePagination(shown, `${status}|${text}`)
  const t = data?.totals

  const undo = async (ch) => {
    if (!(await confirm({ title: `Desfazer o pagamento de ${ch.school_name} (${monthLabel(ch.period)})?`, message: 'A cobrança volta a ficar em aberto, ou vencida se já passou do vencimento.', confirmLabel: 'Desfazer pagamento', tone: 'danger' }))) return
    setBusy(ch.id)
    try {
      await clearChargePaid(ch.school_id, ch.id)
      setNotice(`Pagamento de ${ch.school_name} (${monthLabel(ch.period)}) desfeito.`)
      load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy('')
    }
  }

  return (
    <section className="bo-page">
      <PageHead title="Financeiro" sub="Cobranças dos contratos das escolas. A cobrança é emitida fora do Didax; aqui você registra o que foi pago." />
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
        <ul className="bo-stats bo-stats--3" aria-label="Resumo do financeiro">
          <li>
            <span className="bo-stats__item">
              <span className="bo-stats__label">Recebido no mês</span>
              <span className="bo-stats__value">{formatBRL(t.paid_month_cents)}</span>
              <span className="bo-stats__sub">de {formatBRL(t.due_month_cents)} cobrados</span>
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
          <p className="bo-empty__title">Nenhuma cobrança ainda</p>
          <p className="bo-empty__desc">As cobranças aparecem quando uma proposta aceita é aplicada a uma escola.</p>
          <Link to="/propostas" className="btn btn--ghost">
            Ver propostas
          </Link>
        </div>
      )}
      {data && data.items.length > 0 && (
        <>
          <div className="bo-toolbar" role="search">
            <div className="bo-search">
              <IconSearch className="bo-search__icon" aria-hidden="true" />
              <input className="input bo-search__input" type="search" placeholder="Buscar pela escola" aria-label="Buscar pela escola" value={text} onChange={(e) => setText(e.target.value)} />
            </div>
            <select className="select" aria-label="Filtrar por situação da cobrança" value={status} onChange={(e) => setStatus(e.target.value)}>
              <option value="">Todas as cobranças</option>
              <option value="vencida">Vencidas</option>
              <option value="em_aberto">Em aberto</option>
              <option value="paga">Pagas</option>
            </select>
          </div>
          {pager.total === 0 ? (
            <div className="bo-empty">
              <p className="bo-empty__title">Nenhuma cobrança com esses filtros</p>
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
          ) : (
            <div className="bo__tablewrap">
              <table className="bo__table bo__table--cards" aria-label="Cobranças">
                <thead>
                  <tr>
                    <th>Escola</th>
                    <th>Mês</th>
                    <th>Vencimento</th>
                    <th className="num">Valor</th>
                    <th>Situação</th>
                    <th>
                      <span className="bo__sr-only">Ação</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {pager.items.map((ch) => {
                    const st = CHARGE_STATUS[ch.status] ?? CHARGE_STATUS.em_aberto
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
                          {formatBRL(ch.amount_cents)}
                        </td>
                        <td data-label="Situação">
                          <span className="bo-ct__state">
                            <StatePill tone={st.tone}>{st.label}</StatePill>
                            {ch.paid_on && (
                              <span className="bo__cell-sub">
                                em{'\u00a0'}{dateLabel(ch.paid_on)}
                                {ch.paid_note ? ` · ${ch.paid_note}` : ''}
                              </span>
                            )}
                          </span>
                        </td>
                        <td className="bo-ct__rowaction">
                          {paying === ch.id ? (
                            <PayForm
                              schoolId={ch.school_id}
                              charge={ch}
                              onCancel={() => setPaying('')}
                              onDone={() => {
                                setPaying('')
                                setNotice(`${ch.school_name} (${monthLabel(ch.period)}) marcado como pago.`)
                                load()
                              }}
                            />
                          ) : ch.paid_on ? (
                            <button type="button" className="btn btn--ghost" disabled={busy === ch.id} onClick={() => undo(ch)}>
                              Desfazer
                            </button>
                          ) : (
                            <button type="button" className="btn btn--ghost" onClick={() => setPaying(ch.id)}>
                              Marcar como paga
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
          <Pagination pager={pager} noun={['cobrança', 'cobranças']} label="Paginação das cobranças" />
        </>
      )}
    </section>
  )
}
