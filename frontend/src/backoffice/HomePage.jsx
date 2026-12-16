import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconAlert, IconClipboardCheck, IconPlus } from '../components/icons/Icons.jsx'
import { getCredits, getDashboard, getFairUse, getOpsSummary, issueInvite } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { attentionItems, formatCount, formatUSD, inviteConfirm, monthCostLabel } from './format.js'
import InviteBox from './InviteBox.jsx'
import { PageHead } from './Page.jsx'
import { contractAttention } from './contracts.js'
import { formatBRL } from './proposals.js'

/** Carrega uma fonte sem derrubar as outras: erro vira null + mensagem. */
function useSource(fetcher) {
  const [state, setState] = useState({ data: null, error: '', loading: true })
  const load = useCallback(() => {
    setState((s) => ({ ...s, loading: true }))
    fetcher()
      .then((data) => setState({ data, error: '', loading: false }))
      .catch((err) => setState({ data: null, error: err.message, loading: false }))
  }, [fetcher])
  useEffect(load, [load])
  return { ...state, reload: load }
}

const fetchOps = () => getOpsSummary(24)

/**
 * Início do backoffice: o que precisa de ação hoje (falha da API, saldo da
 * Anthropic, uso justo, ativação baixa, convite vencendo) e quatro números de
 * contexto. Substitui o Painel de cinco abas: os detalhes ficam em Escolas, IA
 * e Sistema.
 */
export default function HomePage() {
  const dash = useSource(getDashboard)
  const credits = useSource(getCredits)
  const fair = useSource(getFairUse)
  const ops = useSource(fetchOps)
  const confirm = useConfirm()
  const [invite, setInvite] = useState(null)
  const [busyId, setBusyId] = useState('')
  const [error, setError] = useState('')

  const loading = [dash, credits, fair, ops].some((s) => s.loading && !s.data)
  const failed = [
    dash.error && 'escolas',
    credits.error && 'saldo da Anthropic',
    fair.error && 'uso justo',
    ops.error && 'saúde da API',
  ].filter(Boolean)
  // Escolas (cobrança, contrato, franquia, onboarding) vêm primeiro: pedem ação da operação (SPEC-024 PO-01).
  const items = [...contractAttention(dash.data), ...attentionItems({ dashboard: dash.data, anthropic: credits.data?.anthropic, fairUse: fair.data, ops: ops.data })]

  const reissue = async (it) => {
    if (!(await confirm(inviteConfirm({ name: it.name, status: 'pending' })))) return
    setBusyId(it.user_id)
    setError('')
    try {
      setInvite(await issueInvite(it.user_id))
      dash.reload()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  return (
    <section className="bo-page">
      <PageHead
        title="Início"
        sub="O que precisa da sua atenção nas escolas, no financeiro, na IA e na API."
        actions={
          <Link to="/escolas/nova" className="btn btn--primary">
            <IconPlus aria-hidden="true" /> Nova escola
          </Link>
        }
      />

      <Stats dash={dash.data} credits={credits.data} />

      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {invite && <InviteBox invite={invite} onClose={() => setInvite(null)} />}

      <section className="bo-section" aria-labelledby="home-attention">
        <h2 id="home-attention" className="bo-section__title">
          Precisa de atenção
        </h2>
        {loading ? (
          <p className="bo__muted" role="status">
            Carregando…
          </p>
        ) : items.length === 0 ? (
          <div className="bo-empty">
            <IconClipboardCheck className="bo-empty__icon" aria-hidden="true" />
            <p className="bo-empty__title">Tudo em dia</p>
            <p className="bo-empty__desc">Nenhuma mensalidade vencida, contrato vencendo, onboarding parado, falha da API, convite vencendo ou pessoa acima do uso justo.</p>
          </div>
        ) : (
          <ul className="bo-attn" aria-label="Precisa de atenção">
            {items.map((it) => (
              <li key={it.id} className={`bo-attn__item bo-attn__item--${it.tone}`}>
                <IconAlert className="bo-attn__icon" aria-hidden="true" />
                <div className="bo-attn__text">
                  <p className="bo-attn__title">{it.title}</p>
                  <p className="bo-attn__detail">{it.detail}</p>
                </div>
                {it.invite ? (
                  <button type="button" className="btn btn--ghost bo-attn__action" disabled={busyId === it.invite.user_id} onClick={() => reissue(it.invite)}>
                    {busyId === it.invite.user_id ? 'Gerando…' : it.action}
                  </button>
                ) : (
                  <Link to={it.to} className="btn btn--ghost bo-attn__action">
                    {it.action}
                  </Link>
                )}
              </li>
            ))}
          </ul>
        )}
        {failed.length > 0 && (
          <p className="bo__muted" role="status">
            Não foi possível conferir: {failed.join(', ')}. A lista pode estar incompleta.
          </p>
        )}
      </section>
    </section>
  )
}

/** Quatro números de contexto, numa faixa só. */
function Stats({ dash, credits }) {
  const a = credits?.anthropic
  const hasBalance = a && (Boolean(a.check) || a.topups.length > 0)
  const stats = [
    {
      label: 'Escolas ativas',
      value: dash ? formatCount(dash.active_schools) : '…',
      sub: dash ? `de ${formatCount(dash.schools)} cadastradas` : '',
      to: '/escolas',
    },
    {
      label: 'Recebido no mês',
      value: dash ? formatBRL(dash.billing?.paid_month_cents ?? 0) : '…',
      sub: dash
        ? dash.billing?.contracts
          ? `mensalidades do mês: ${formatBRL(dash.billing.due_month_cents)} · próximos 3 meses: ${formatBRL(dash.billing.forecast_cents ?? 0)}`
          : 'nenhum contrato ainda'
        : '',
      to: '/financeiro',
    },
    {
      label: dash ? monthCostLabel(dash.month_start) : 'Gasto no mês',
      value: dash ? formatUSD(dash.cost_month_micro_usd) : '…',
      sub: 'custo real de IA',
      to: '/ia',
    },
    {
      label: 'Saldo da Anthropic',
      value: !credits ? '…' : hasBalance ? formatUSD(a.available_micro_usd) : 'Não conferido',
      sub: !credits ? '' : hasBalance ? (a.check ? 'conferido' : 'comprado − gasto') : 'confira no Console',
      to: '/ia?aba=aportes',
    },
  ]
  return (
    <ul className="bo-stats" aria-label="Resumo">
      {stats.map((s) => (
        <li key={s.label}>
          <Link to={s.to} className="bo-stats__item">
            <span className="bo-stats__label">{s.label}</span>
            <span className="bo-stats__value">{s.value}</span>
            {s.sub && <span className="bo-stats__sub">{s.sub}</span>}
          </Link>
        </li>
      ))}
    </ul>
  )
}
