import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { IconLink } from '../components/icons/Icons.jsx'
import { getDashboard, issueInvite } from './api.js'
import { DailyColumns, RateBars } from './Charts.jsx'
import { Tip, useConfirm } from './Confirm.jsx'
import {
  ROLE_LABEL,
  dayLabel,
  expiresIn,
  formatCount,
  formatPercent,
  inviteConfirm,
  relativeDays,
} from './format.js'
import InviteBox from './InviteBox.jsx'

/**
 * Painel do operador (BO-15): onboarding (ativação, convites vencendo, escolas
 * atrasadas) e uso (acessos e chamadas de IA). Chamadas de IA, não custo em R$.
 */
export default function DashboardPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [invite, setInvite] = useState(null)
  const [busyId, setBusyId] = useState('')
  const [showTable, setShowTable] = useState(false)
  const confirm = useConfirm()

  const load = useCallback(() => {
    getDashboard()
      .then(setData)
      .catch((err) => setError(err.message))
  }, [])
  useEffect(load, [load])

  const reissue = async (item) => {
    if (!(await confirm(inviteConfirm({ name: item.name, status: 'pending' })))) return
    setBusyId(item.user_id)
    try {
      setInvite(await issueInvite(item.user_id))
      load()
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId('')
    }
  }

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const rateItems = data.per_school
    .filter((s) => s.active + s.pending > 0)
    .map((s) => ({
      id: s.id,
      name: s.name,
      rate: s.activation_rate,
      detail: `${formatCount(s.active)} ativos de ${formatCount(s.active + s.pending)} · ${formatCount(s.pending)} aguardando senha`,
    }))

  return (
    <section className="bo__dash">
      <div className="bo__titlebar">
        <h1 className="bo__title">Painel</h1>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      <div className="bo__kpis">
        <div className="bo__card bo__kpi bo__kpi--hero" data-testid="kpi-activation">
          <span className="bo__kpi-label">Taxa de ativação</span>
          <span className="bo__kpi-hero">{formatPercent(data.activation_rate)}</span>
          <span className="bo__kpi-sub">
            {formatCount(data.active_users)} de {formatCount(data.active_users + data.pending_users)} contas com senha definida
          </span>
        </div>
        <Kpi testid="kpi-schools" label="Escolas ativas" value={formatCount(data.active_schools)} sub={`de ${formatCount(data.schools)} cadastradas`} />
        <Kpi testid="kpi-pending" label="Aguardando senha" value={formatCount(data.pending_users)} sub={`${data.expiring_invites.length} convite(s) vencem em 3 dias`} />
        <Kpi testid="kpi-active7" label="Acessaram nos últimos 7 dias" value={formatCount(data.active_7d)} sub="login ou sessão renovada" />
        <Kpi testid="kpi-ai" label="Chamadas de IA em 7 dias" value={formatCount(data.ai_7d)} sub={`${formatCount(data.ai_30d)} em 30 dias`} />
      </div>

      <div className="bo__dash-grid">
        <div className="bo__card bo__panel">
          <div className="bo__panel-head">
            <h2 className="bo__panel-title">Chamadas de IA por dia</h2>
            <button type="button" className="btn btn--ghost" onClick={() => setShowTable((v) => !v)} aria-pressed={showTable}>
              {showTable ? 'Ver gráfico' : 'Ver tabela'}
            </button>
          </div>
          <p className="bo__muted">Últimos 30 dias, todas as escolas. Conta chamadas, não custo.</p>
          {data.ai_30d === 0 ? (
            <p className="bo__empty bo__empty--inline">Nenhuma chamada de IA nos últimos 30 dias.</p>
          ) : showTable ? (
            <div className="bo__tablewrap bo__tablewrap--scroll">
              <table className="bo__table" aria-label="Chamadas de IA por dia">
                <thead>
                  <tr>
                    <th>Dia</th>
                    <th className="num">Chamadas</th>
                  </tr>
                </thead>
                <tbody>
                  {[...data.ai_by_day].reverse().map((d) => (
                    <tr key={d.day}>
                      <td>{dayLabel(d.day)}</td>
                      <td className="num">{formatCount(d.count)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <DailyColumns data={data.ai_by_day} unit="chamadas" label="Chamadas de IA por dia nos últimos 30 dias" />
          )}
        </div>

        <div className="bo__card bo__panel">
          <div className="bo__panel-head">
            <h2 className="bo__panel-title">Ativação por escola</h2>
          </div>
          <p className="bo__muted">Contas com senha definida sobre o total (desativados ficam de fora).</p>
          {rateItems.length === 0 ? (
            <p className="bo__empty bo__empty--inline">Nenhuma escola com usuários importados.</p>
          ) : (
            <RateBars items={rateItems} reference={0.5} referenceLabel="50%: abaixo disso a escola entra em atenção" label="Ativação por escola" />
          )}
        </div>
      </div>

      {invite && <InviteBox invite={invite} onClose={() => setInvite(null)} />}

      <div className="bo__dash-grid">
        <div className="bo__card bo__panel">
          <div className="bo__panel-head">
            <h2 className="bo__panel-title">Convites vencendo em 3 dias</h2>
          </div>
          {data.expiring_invites.length === 0 ? (
            <p className="bo__empty bo__empty--inline">Nenhum convite pendente vence nos próximos 3 dias.</p>
          ) : (
            <div className="bo__tablewrap">
              <table className="bo__table bo__table--cards" aria-label="Convites vencendo">
                <thead>
                  <tr>
                    <th>Pessoa</th>
                    <th>Escola</th>
                    <th>Prazo</th>
                    <th aria-label="Ações" />
                  </tr>
                </thead>
                <tbody>
                  {data.expiring_invites.map((it) => (
                    <tr key={it.user_id}>
                      <td data-primary>
                        <span className="bo__strong">{it.name}</span>
                        <div className="bo__mono">
                          {it.login} · {ROLE_LABEL[it.role] ?? it.role}
                        </div>
                      </td>
                      <td data-label="Escola">{it.school_name}</td>
                      <td data-label="Prazo">{expiresIn(it.expires_at)}</td>
                      <td className="bo__actions">
                        <Tip label="Gerar convite novo">
                          <button
                            type="button"
                            className="bo__iconbtn"
                            aria-label={`Gerar convite novo para ${it.name}`}
                            disabled={busyId === it.user_id}
                            onClick={() => reissue(it)}
                          >
                            <IconLink aria-hidden="true" />
                          </button>
                        </Tip>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="bo__card bo__panel">
          <div className="bo__panel-head">
            <h2 className="bo__panel-title">Escolas com ativação abaixo de 50%</h2>
          </div>
          {data.low_activation.length === 0 ? (
            <p className="bo__empty bo__empty--inline">Nenhuma escola ativa abaixo de 50%.</p>
          ) : (
            <ul className="bo__list" aria-label="Escolas com ativação baixa">
              {data.low_activation.map((s) => (
                <li key={s.id}>
                  <Link to={`/backoffice/escolas/${s.id}/usuarios`} className="bo__strong">
                    {s.name}
                  </Link>
                  <span className="bo__muted">
                    {formatPercent(s.activation_rate)} · {formatCount(s.pending)} aguardando senha
                  </span>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>

      <div className="bo__card bo__panel">
        <div className="bo__panel-head">
          <h2 className="bo__panel-title">Uso por escola</h2>
        </div>
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Uso por escola">
            <thead>
              <tr>
                <th>Escola</th>
                <th className="num">Ativação</th>
                <th className="num">Acessaram (7 dias)</th>
                <th>Último acesso</th>
                <th className="num">IA (7 dias)</th>
                <th className="num">IA (30 dias)</th>
              </tr>
            </thead>
            <tbody>
              {data.per_school.map((s) => (
                <tr key={s.id} className={s.status === 'active' ? undefined : 'bo__row--off'}>
                  <td data-primary>
                    <Link to={`/backoffice/escolas/${s.id}/usuarios`} className="bo__strong">
                      {s.name}
                    </Link>
                    {s.status !== 'active' && <div className="bo__muted">Desativada</div>}
                  </td>
                  <td data-label="Ativação" className="num">
                    {s.active + s.pending > 0 ? formatPercent(s.activation_rate) : '—'}
                  </td>
                  <td data-label="Acessaram (7 dias)" className="num">
                    {formatCount(s.active_7d)}
                  </td>
                  <td data-label="Último acesso">{relativeDays(s.last_access)}</td>
                  <td data-label="IA (7 dias)" className="num">
                    {formatCount(s.ai_7d)}
                  </td>
                  <td data-label="IA (30 dias)" className="num">
                    {formatCount(s.ai_30d)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </section>
  )
}

function Kpi({ label, value, sub, testid }) {
  return (
    <div className="bo__card bo__kpi" data-testid={testid}>
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value">{value}</span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
    </div>
  )
}
