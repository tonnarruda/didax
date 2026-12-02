import { Fragment, useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'

import { IconClasses, IconClipboardCheck, IconHistory, IconLink, IconPlus, IconReports, IconSparkles, IconTrendUp } from '../components/icons/Icons.jsx'
import { getDashboard, issueInvite } from './api.js'
import { DailyColumns, Donut, RankBars, RateBars, ViewSwitch } from './Charts.jsx'
import { Tip, useConfirm } from './Confirm.jsx'
import {
  ROLE_LABEL,
  aiFeatureLabel,
  aiFeatureRows,
  aiShare,
  aiUserFeatureRows,
  aiUserName,
  aiUserRows,
  aiUserWhereSummary,
  costDelta,
  costPerCall,
  dayLabel,
  expiresIn,
  formatCount,
  formatPercent,
  formatTokens,
  formatUSD,
  inviteConfirm,
  monthCostLabel,
  relativeDays,
  schoolCostRows,
  tokenTotals,
} from './format.js'
import InviteBox from './InviteBox.jsx'
import { PageBar, TabPanel, Tabs } from './Tabs.jsx'

/**
 * Painel do operador (BO-15): onboarding (ativação, convites vencendo, escolas
 * atrasadas) e uso (acessos, chamadas e gasto estimado de IA por escola e por
 * pessoa). O gasto é estimado em dólar pelo preço de lista do provedor.
 */
export default function DashboardPage() {
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [invite, setInvite] = useState(null)
  const [busyId, setBusyId] = useState('')
  const [showTable, setShowTable] = useState(false)
  const [loadedAt, setLoadedAt] = useState(null)
  const [refreshing, setRefreshing] = useState(false)
  const [params, setParams] = useSearchParams()
  const tab = DASH_TABS.some((t) => t.id === params.get('aba')) ? params.get('aba') : DASH_TABS[0].id
  const setTab = (id) => setParams(id === DASH_TABS[0].id ? {} : { aba: id }, { replace: true })
  const confirm = useConfirm()

  const load = useCallback(() => {
    setRefreshing(true)
    getDashboard()
      .then((d) => {
        setData(d)
        setLoadedAt(new Date())
        setError('')
      })
      .catch((err) => setError(err.message))
      .finally(() => setRefreshing(false))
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
        <div>
          <h1 className="bo__title">Painel</h1>
          <div className="bo__subtitle">
            <span>
              Onboarding e uso de IA de {formatCount(data.schools)} escola(s)
              {loadedAt && ` · atualizado às ${loadedAt.toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}`}
            </span>
          </div>
        </div>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}

      <PageBar
        actions={
          <>
            <Link to="/backoffice/escolas/nova" className="btn btn--primary">
              <IconPlus aria-hidden="true" /> Nova escola
            </Link>
            <button type="button" className="btn btn--ghost" onClick={load} disabled={refreshing}>
              <IconHistory aria-hidden="true" /> {refreshing ? 'Atualizando…' : 'Atualizar'}
            </button>
          </>
        }
      >
        <Tabs tabs={dashTabs(data)} active={tab} onChange={setTab} idPrefix="dash" label="Seções do painel" />
      </PageBar>

      {tab === 'visao' && (
        <TabPanel idPrefix="dash" id="visao">
          <div className="bo__card bo__panel">
            <div className="bo__panel-head">
              <h2 className="bo__panel-title">Visão geral</h2>
              <span className={`bo__pill ${data.low_activation.length ? 'bo__pill--pending' : 'bo__pill--active'}`}>
                {data.low_activation.length ? `${data.low_activation.length} escola(s) abaixo de 50%` : 'Ativação em dia'}
              </span>
            </div>
            <div className="bo__kpi-tiles bo__kpi-tiles--3">
              <div className="bo__kpi bo__kpi--tile" data-testid="kpi-activation">
                <span className="bo__kpi-label">Taxa de ativação</span>
                <span className="bo__kpi-value">{formatPercent(data.activation_rate)}</span>
                <span className="bo__kpi-sub">
                  {formatCount(data.active_users)} de {formatCount(data.active_users + data.pending_users)} contas com senha definida
                </span>
              </div>
              <Kpi
                testid="kpi-schools"
                label="Escolas ativas"
                value={formatCount(data.active_schools)}
                sub={`de ${formatCount(data.schools)} cadastradas`}
              />
              <Kpi
                testid="kpi-pending"
                label="Aguardando senha"
                value={formatCount(data.pending_users)}
                sub={`${data.expiring_invites.length} convite(s) vencem em 3 dias`}
              />
              <Kpi
                testid="kpi-active7"
                label="Acessaram nos últimos 7 dias"
                value={formatCount(data.active_7d)}
                sub="login ou sessão renovada"
              />
              <Kpi
                testid="kpi-ai"
                label="Chamadas de IA em 7 dias"
                value={formatCount(data.ai_7d)}
                sub={`${formatCount(data.ai_30d)} em 30 dias`}
              />
              <Kpi
                testid="kpi-ai-cost"
                label="Gasto estimado de IA (30 dias)"
                value={formatUSD(data.cost_30d_micro_usd)}
                sub={
                  data.unpriced_30d > 0 ? `${formatCount(data.unpriced_30d)} chamada(s) sem preço fora da soma` : 'preço de lista, em dólar'
                }
              />
            </div>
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
                <RateBars
                  items={rateItems}
                  reference={0.5}
                  referenceLabel="50%: abaixo disso a escola entra em atenção"
                  label="Ativação por escola"
                />
              )}
            </div>
          </div>
        </TabPanel>
      )}

      {tab === 'gasto' && (
        <TabPanel idPrefix="dash" id="gasto">
          <AICostSection data={data} />
        </TabPanel>
      )}

      {tab === 'uso' && (
        <TabPanel idPrefix="dash" id="uso">
          <AIFeaturePanel data={data} />
          <AIUsersPanel data={data} />
        </TabPanel>
      )}

      {tab === 'onboarding' && (
        <TabPanel idPrefix="dash" id="onboarding">
          {invite && <InviteBox invite={invite} onClose={() => setInvite(null)} />}

          <div className="bo__dash-grid">
            <div className="bo__card bo__panel">
              <div className="bo__panel-head">
                <h2 className="bo__panel-title">Convites vencendo em 3 dias</h2>
                <span className={`bo__pill ${data.expiring_invites.length ? 'bo__pill--pending' : 'bo__pill--neutral'}`}>
                  {data.expiring_invites.length ? `${data.expiring_invites.length} convite(s)` : 'Nenhum'}
                </span>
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
                <span className={`bo__pill ${data.low_activation.length ? 'bo__pill--suspended' : 'bo__pill--neutral'}`}>
                  {data.low_activation.length ? `${data.low_activation.length} escola(s)` : 'Nenhuma'}
                </span>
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
        </TabPanel>
      )}

      {tab === 'escolas' && (
        <TabPanel idPrefix="dash" id="escolas">
          <div className="bo__card bo__panel">
            <div className="bo__panel-head">
              <h2 className="bo__panel-title">Uso por escola</h2>
              <span className="bo__pill bo__pill--neutral">
                {formatCount(data.active_schools)} ativa(s) de {formatCount(data.schools)}
              </span>
            </div>
            <div className="bo__tablewrap">
              <table className="bo__table bo__table--cards" aria-label="Uso por escola">
                <thead>
                  <tr>
                    <th>Escola</th>
                    <th>Situação</th>
                    <th className="num">Ativação</th>
                    <th className="num">Acessaram (7 dias)</th>
                    <th>Último acesso</th>
                    <th className="num">IA (7 dias)</th>
                    <th className="num">IA (30 dias)</th>
                    <th className="num">Gasto IA (30 dias)</th>
                  </tr>
                </thead>
                <tbody>
                  {data.per_school.map((s) => (
                    <tr key={s.id} className={s.status === 'active' ? undefined : 'bo__row--off'}>
                      <td data-primary>
                        <Link to={`/backoffice/escolas/${s.id}/usuarios`} className="bo__strong">
                          {s.name}
                        </Link>
                      </td>
                      <td data-label="Situação">
                        <span className={`bo__pill ${s.status === 'active' ? 'bo__pill--active' : 'bo__pill--suspended'}`}>
                          {s.status === 'active' ? 'Ativa' : 'Desativada'}
                        </span>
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
                      <td data-label="Gasto IA (30 dias)" className="num">
                        {formatUSD(s.cost_30d_micro_usd)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </TabPanel>
      )}
    </section>
  )
}

/** Abas do painel. A ativa fica na URL (?aba=), para link e recarga abrirem a mesma. */
const DASH_TABS = [
  { id: 'visao', label: 'Visão geral', Icon: IconReports },
  { id: 'gasto', label: 'Gasto de IA', Icon: IconTrendUp },
  { id: 'uso', label: 'Uso de IA', Icon: IconSparkles },
  { id: 'onboarding', label: 'Onboarding', Icon: IconClipboardCheck },
  { id: 'escolas', label: 'Escolas', Icon: IconClasses },
]

/** Abas com a contagem do que pede atenção (onboarding) ou do total (escolas). */
function dashTabs(data) {
  const counts = { onboarding: data.expiring_invites.length + data.low_activation.length, escolas: data.per_school.length }
  return DASH_TABS.map((t) => ({ ...t, count: counts[t.id] }))
}

function Kpi({ label, value, sub, testid }) {
  return (
    <div className="bo__kpi bo__kpi--tile" data-testid={testid}>
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value">{value}</span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
    </div>
  )
}

/**
 * "Onde a IA foi usada": chamadas reais ao modelo nos últimos 30 dias, por
 * funcionalidade, em todas as escolas ou numa escola (BO-15).
 */
function AIFeaturePanel({ data }) {
  const [schoolId, setSchoolId] = useState('')
  const rows = aiFeatureRows(data, schoolId)
  const schools = data.per_school.filter((s) => s.ai_30d > 0)
  const total = rows.reduce((n, r) => n + r.count, 0)

  return (
    <div className="bo__card bo__panel" data-testid="ai-by-feature">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Onde a IA foi usada</h2>
        <select className="select bo__panel-select" aria-label="Escola" value={schoolId} onChange={(e) => setSchoolId(e.target.value)}>
          <option value="">Todas as escolas</option>
          {schools.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
      <p className="bo__muted">
        Últimos 30 dias. Conta cada chamada ao modelo, inclusive as que falharam; uma ação do professor pode gerar mais de uma chamada.
      </p>
      {rows.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Sem uso de IA para detalhar por funcionalidade.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Chamadas de IA por funcionalidade">
            <thead>
              <tr>
                <th>Funcionalidade</th>
                <th className="num">Chamadas</th>
                <th className="num">% do total</th>
                <th className="num">Com erro</th>
                <th className="num">Gasto estimado</th>
                <th>Modelo</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.feature}>
                  <td data-primary>
                    <span className="bo__strong">{aiFeatureLabel(r.feature)}</span>
                  </td>
                  <td data-label="Chamadas" className="num">
                    {formatCount(r.count)}
                  </td>
                  <td data-label="% do total" className="num">
                    {aiShare(r.count, total)}
                  </td>
                  <td data-label="Com erro" className="num">
                    {formatCount(r.errors)}
                  </td>
                  <td data-label="Gasto estimado" className="num">
                    {formatUSD(r.cost_micro_usd)}
                  </td>
                  <td data-label="Modelo">
                    {r.models.length
                      ? r.models.map((m) => (
                          <div key={m} className="bo__mono bo__nowrap">
                            {m}
                          </div>
                        ))
                      : '—'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

/**
 * "Gasto de IA por pessoa": quem consumiu IA nos últimos 30 dias, do mais caro
 * para o mais barato, numa escola ou em todas. Inclui alunos (chat do Tuco).
 */
function AIUsersPanel({ data }) {
  const [schoolId, setSchoolId] = useState('')
  const [open, setOpen] = useState(() => new Set())
  const rows = aiUserRows(data, schoolId)
  const schools = data.per_school.filter((s) => (s.ai_users ?? []).length > 0)
  const columns = schoolId ? 6 : 7
  const toggle = (key) =>
    setOpen((prev) => {
      const next = new Set(prev)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      return next
    })

  return (
    <div className="bo__card bo__panel" data-testid="ai-by-user">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Gasto de IA por pessoa</h2>
        <select className="select bo__panel-select" aria-label="Escola" value={schoolId} onChange={(e) => setSchoolId(e.target.value)}>
          <option value="">Todas as escolas</option>
          {schools.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
      <p className="bo__muted">
        Últimos 30 dias. Gasto estimado em dólar pelo preço de lista do modelo, sem impostos nem câmbio. Chamadas que falharam também
        contam: o provedor cobra os tokens consumidos.
      </p>
      {rows.length === 0 ? (
        <p className="bo__empty bo__empty--inline">Ninguém usou IA nos últimos 30 dias.</p>
      ) : (
        <div className="bo__tablewrap">
          <table className="bo__table bo__table--cards" aria-label="Gasto de IA por pessoa">
            <thead>
              <tr>
                <th>Pessoa</th>
                {!schoolId && <th>Escola</th>}
                <th className="num">Chamadas</th>
                <th className="num">Tokens (entrada / saída)</th>
                <th className="num">Gasto estimado</th>
                <th>Onde usou</th>
                <th>
                  <span className="sr-only">Detalhe</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((u, i) => {
                const key = `${u.school_id}|${u.user_id}`
                const isOpen = open.has(key)
                const detailId = `ai-user-detail-${i}`
                const features = aiUserFeatureRows(u)
                return (
                <Fragment key={key}>
                <tr className={isOpen ? 'bo__row--open' : undefined}>
                  <td data-primary>
                    <span className={u.name ? 'bo__strong' : 'bo__muted'}>{aiUserName(u)}</span>
                    {u.role && <div className="bo__muted">{ROLE_LABEL[u.role] ?? u.role}</div>}
                  </td>
                  {!schoolId && <td data-label="Escola">{u.school_name}</td>}
                  <td data-label="Chamadas" className="num">
                    {/* Um só filho: no modo cartão a célula é flex e cada filho viraria uma coluna. */}
                    <span className="bo__stack">
                      {formatCount(u.count)}
                      {u.errors > 0 && <span className="bo__muted">{formatCount(u.errors)} com erro</span>}
                    </span>
                  </td>
                  <td data-label="Tokens (entrada / saída)" className="num bo__nowrap">
                    {formatTokens(u.tokens.input + u.tokens.cache_read + u.tokens.cache_write)} / {formatTokens(u.tokens.output)}
                  </td>
                  <td data-label="Gasto estimado" className="num">
                    <span className="bo__stack">
                      {formatUSD(u.cost_micro_usd)}
                      {u.unpriced > 0 && <span className="bo__muted">+ {formatCount(u.unpriced)} sem preço</span>}
                    </span>
                  </td>
                  <td data-label="Onde usou">{aiUserWhereSummary(u)}</td>
                  <td className="bo__actions">
                    {features.length > 0 && (
                      <button
                        type="button"
                        className="bo__linkbtn"
                        aria-expanded={isOpen}
                        aria-controls={detailId}
                        onClick={() => toggle(key)}
                      >
                        {isOpen ? 'Ocultar' : 'Detalhar'}
                        <span className="sr-only"> o uso de IA de {aiUserName(u)}</span>
                      </button>
                    )}
                  </td>
                </tr>
                {isOpen && (
                  <tr className="bo__ai-detail" id={detailId}>
                    <td colSpan={columns}>
                      <table className="bo__subtable" aria-label={`Onde ${aiUserName(u)} usou a IA`}>
                        <thead>
                          <tr>
                            <th>Funcionalidade</th>
                            <th className="num">Chamadas</th>
                            <th className="num">Gasto estimado</th>
                            <th className="num">% do gasto</th>
                            <th>Modelos</th>
                          </tr>
                        </thead>
                        <tbody>
                          {features.map((f) => (
                            <tr key={f.feature}>
                              <td data-primary>{f.label}</td>
                              <td data-label="Chamadas" className="num">
                                <span className="bo__stack">
                                  {formatCount(f.count)}
                                  {f.errors > 0 && <span className="bo__muted">{formatCount(f.errors)} com erro</span>}
                                </span>
                              </td>
                              <td data-label="Gasto estimado" className="num">{formatUSD(f.cost_micro_usd)}</td>
                              <td data-label="% do gasto" className="num">{f.share}</td>
                              <td data-label="Modelos" className="bo__muted">{f.models.join(', ') || '—'}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </td>
                  </tr>
                )}
                </Fragment>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

/**
 * "Gasto de IA": quanto, onde e com quem o dinheiro de IA foi gasto no mês
 * corrente e nos últimos 30 dias. Indicadores, gasto por dia, ranking de escolas e de
 * funcionalidades e o gasto por modelo. Tudo estimado pelo preço de lista.
 */
function AICostSection({ data }) {
  const [view, setView] = useState({
    day: 'chart',
    school: 'bars',
    feature: 'bars',
    model: 'table',
  })
  const toggle = (key) => setView((v) => ({ ...v, [key]: v[key] === 'chart' ? 'table' : 'chart' }))
  const pick = (key) => (value) => setView((v) => ({ ...v, [key]: value }))
  const schools = schoolCostRows(data)
  const total = data.cost_30d_micro_usd ?? 0
  const top = schools[0]
  const features = (data.ai_by_feature ?? []).filter((f) => f.count > 0)
  const models = data.ai_by_model ?? []
  const hasUse = data.ai_30d > 0
  const schoolItems = schools.map((sc) => ({
    id: sc.id,
    name: sc.name,
    value: sc.cost,
    valueLabel: `${formatUSD(sc.cost)} · ${aiShare(sc.cost, total)}`,
    detail: `${formatCount(sc.calls)} chamadas · ${formatTokens(sc.tokens.input)} tokens de entrada / ${formatTokens(sc.tokens.output)} de saída`,
  }))
  const featureItems = features.map((f) => ({
    id: f.feature,
    name: aiFeatureLabel(f.feature),
    value: f.cost_micro_usd ?? 0,
    valueLabel: `${formatUSD(f.cost_micro_usd)} · ${aiShare(f.cost_micro_usd ?? 0, total)}`,
    detail: `${formatCount(f.count)} chamadas${f.errors ? ` · ${formatCount(f.errors)} com erro` : ''} · média ${formatUSD(costPerCall(f.cost_micro_usd, f.count))} por chamada`,
  }))
  const modelItems = models.map((m) => ({
    id: m.model || '—',
    name: m.model || '—',
    value: m.cost_micro_usd ?? 0,
    detail: `${formatCount(m.count)} chamadas · ${formatTokens(tokenTotals(m.tokens).input)} tokens de entrada / ${formatTokens(tokenTotals(m.tokens).output)} de saída`,
  }))
  const threeViews = [
    { value: 'bars', label: 'Barras' },
    { value: 'pie', label: 'Pizza' },
    { value: 'table', label: 'Tabela' },
  ]

  return (
    <section className="bo__card bo__panel" data-testid="ai-cost" aria-labelledby="ai-cost-title">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title" id="ai-cost-title">
          Gasto de IA
        </h2>
      </div>
      <p className="bo__muted">
        Mês corrente (do dia 1 até hoje, horário de Brasília) e últimos 30 dias, todas as escolas. Estimado em dólar pelo preço de lista de cada modelo, sem impostos nem câmbio; chamadas que
        falharam também contam.
        {data.unpriced_30d > 0 && ` ${formatCount(data.unpriced_30d)} chamada(s) de modelo sem preço ficaram fora da soma.`}
      </p>

      <div className="bo__minikpis">
        <MiniKpi
          testid="cost-month"
          label={monthCostLabel(data.month_start)}
          value={formatUSD(data.cost_month_micro_usd)}
          sub={`${formatCount(data.ai_month ?? 0)} chamadas desde o dia 1`}
        />
        <MiniKpi testid="cost-30d" label="Gasto em 30 dias" value={formatUSD(total)} sub={`${formatCount(data.ai_30d)} chamadas`} />
        <MiniKpi
          testid="cost-7d"
          label="Gasto em 7 dias"
          value={formatUSD(data.cost_7d_micro_usd)}
          sub={costDelta(data.cost_7d_micro_usd, data.cost_prev_7d_micro_usd)}
        />
        <MiniKpi
          testid="cost-per-call"
          label="Custo médio por chamada"
          value={formatUSD(costPerCall(total, data.ai_30d))}
          sub="média de 30 dias"
        />
        <MiniKpi
          testid="cost-top-school"
          label="Escola que mais gastou"
          value={top ? top.name : '—'}
          sub={top ? `${formatUSD(top.cost)} · ${aiShare(top.cost, total)} do total` : 'sem uso no período'}
        />
      </div>

      {!hasUse ? (
        <p className="bo__empty bo__empty--inline">Sem gasto de IA nos últimos 30 dias.</p>
      ) : (
        <>
          <div className="bo__dash-grid bo__cost-grid">
            <div className="bo__cost-block">
              <div className="bo__panel-head">
                <h3 className="bo__panel-subtitle">Gasto por dia</h3>
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={() => toggle('day')}
                  aria-pressed={view.day === 'table'}
                  aria-label={`${view.day === 'table' ? 'Ver gráfico' : 'Ver tabela'} do gasto por dia`}
                >
                  {view.day === 'table' ? 'Ver gráfico' : 'Ver tabela'}
                </button>
              </div>
              {view.day === 'table' ? (
                <div className="bo__tablewrap bo__tablewrap--scroll">
                  <table className="bo__table" aria-label="Gasto de IA por dia">
                    <thead>
                      <tr>
                        <th>Dia</th>
                        <th className="num">Chamadas</th>
                        <th className="num">Gasto estimado</th>
                      </tr>
                    </thead>
                    <tbody>
                      {[...data.ai_by_day].reverse().map((d) => (
                        <tr key={d.day}>
                          <td>{dayLabel(d.day)}</td>
                          <td className="num">{formatCount(d.count)}</td>
                          <td className="num">{formatUSD(d.cost_micro_usd)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              ) : (
                <DailyColumns
                  data={data.ai_by_day}
                  label="Gasto de IA por dia nos últimos 30 dias"
                  getValue={(d) => d.cost_micro_usd ?? 0}
                  format={formatUSD}
                  tickFormat={formatUSD}
                  axisWidth={62}
                />
              )}
            </div>

            <div className="bo__cost-block">
              <div className="bo__panel-head">
                <h3 className="bo__panel-subtitle">Gasto por escola</h3>
                <ViewSwitch label="Visão do gasto por escola" value={view.school} options={threeViews} onChange={pick('school')} />
              </div>
              {view.school === 'table' ? (
                <div className="bo__tablewrap">
                  <table className="bo__table bo__table--cards" aria-label="Gasto de IA por escola">
                    <thead>
                      <tr>
                        <th>Escola</th>
                        <th className="num">Chamadas</th>
                        <th className="num">Tokens (entrada / saída)</th>
                        <th className="num">Gasto estimado</th>
                        <th className="num">% do total</th>
                      </tr>
                    </thead>
                    <tbody>
                      {schools.map((sc) => (
                        <tr key={sc.id}>
                          <td data-primary>
                            <span className="bo__strong">{sc.name}</span>
                          </td>
                          <td data-label="Chamadas" className="num">
                            {formatCount(sc.calls)}
                          </td>
                          <td data-label="Tokens (entrada / saída)" className="num bo__nowrap">
                            {formatTokens(sc.tokens.input)} / {formatTokens(sc.tokens.output)}
                          </td>
                          <td data-label="Gasto estimado" className="num">
                            {formatUSD(sc.cost)}
                          </td>
                          <td data-label="% do total" className="num">
                            {aiShare(sc.cost, total)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              ) : view.school === 'pie' ? (
                <Donut label="Gasto de IA por escola (pizza)" items={schoolItems} format={formatUSD} totalLabel={formatUSD(total)} />
              ) : (
                <RankBars label="Gasto de IA por escola" items={schoolItems} />
              )}
            </div>
          </div>

          <div className="bo__dash-grid bo__cost-grid">
            <div className="bo__cost-block">
              <div className="bo__panel-head">
                <h3 className="bo__panel-subtitle">Gasto por funcionalidade</h3>
                <ViewSwitch
                  label="Visão do gasto por funcionalidade"
                  value={view.feature}
                  options={threeViews.slice(0, 2)}
                  onChange={pick('feature')}
                />
              </div>
              {view.feature === 'pie' ? (
                <Donut
                  label="Gasto de IA por funcionalidade (pizza)"
                  items={featureItems}
                  format={formatUSD}
                  totalLabel={formatUSD(total)}
                />
              ) : (
                <RankBars label="Gasto de IA por funcionalidade" items={featureItems} />
              )}
            </div>

            <div className="bo__cost-block">
              <div className="bo__panel-head">
                <h3 className="bo__panel-subtitle">Gasto por modelo</h3>
                <ViewSwitch
                  label="Visão do gasto por modelo"
                  value={view.model}
                  options={[threeViews[2], threeViews[1]]}
                  onChange={pick('model')}
                />
              </div>
              {view.model === 'pie' ? (
                <Donut label="Gasto de IA por modelo (pizza)" items={modelItems} format={formatUSD} totalLabel={formatUSD(total)} />
              ) : (
                <div className="bo__tablewrap">
                  <table className="bo__table bo__table--cards" aria-label="Gasto de IA por modelo">
                    <thead>
                      <tr>
                        <th>Modelo</th>
                        <th className="num">Chamadas</th>
                        <th className="num">Tokens (entrada / saída)</th>
                        <th className="num">Gasto estimado</th>
                      </tr>
                    </thead>
                    <tbody>
                      {models.map((m) => {
                        const t = tokenTotals(m.tokens)
                        return (
                          <tr key={m.model}>
                            <td data-primary>
                              <span className="bo__mono bo__nowrap">{m.model || '—'}</span>
                            </td>
                            <td data-label="Chamadas" className="num">
                              {formatCount(m.count)}
                            </td>
                            <td data-label="Tokens (entrada / saída)" className="num bo__nowrap">
                              {formatTokens(t.input)} / {formatTokens(t.output)}
                            </td>
                            <td data-label="Gasto estimado" className="num">
                              <span className="bo__stack">
                                {formatUSD(m.cost_micro_usd)}
                                <span className="bo__muted">
                                  {m.unpriced > 0 ? 'sem preço na tabela' : `${aiShare(m.cost_micro_usd, total)} do total`}
                                </span>
                              </span>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        </>
      )}
    </section>
  )
}

function MiniKpi({ label, value, sub, testid }) {
  return (
    <div className="bo__minikpi" data-testid={testid}>
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value" title={value}>
        {value}
      </span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
    </div>
  )
}
