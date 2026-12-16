// Gastos de IA em reais (aba Gastos da página IA). Funções puras: a tela só
// desenha o que sai daqui. O servidor já converte cada linha pelo câmbio do
// contrato da escola; aqui só formatamos e dividimos.

import { ROLE_LABEL, aiFeatureLabel, formatCount, formatUSD, periodLabel } from './format.js'
import { formatBRL } from './proposals.js'

/**
 * Custo em reais. Gasto real abaixo de 1 centavo aparece como "< R$ 0,01",
 * nunca "R$ 0,00", para não esconder uso. Sem gasto, "R$ 0,00".
 */
export function spendBRL(cents, micro = 0) {
  if (!cents && Number(micro) > 0) return '< R$ 0,01'
  return formatBRL(cents)
}

/** Parte do total em %, inteiro; null sem total. */
export function sharePct(part, total) {
  if (!total) return null
  return Math.round((Number(part) * 100) / Number(total))
}

/** Custo médio por uso em centavos (com 2 casas de precisão); null sem uso. */
export function costPerUse(cents, calls) {
  if (!calls) return null
  return Number(cents) / Number(calls)
}

/** Custo por uso legível: frações de centavo aparecem com 3 casas. */
export function perUseLabel(cents, calls) {
  const c = costPerUse(cents, calls)
  if (c === null) return '—'
  if (c > 0 && c < 1) return `R$ ${(c / 100).toLocaleString('pt-BR', { minimumFractionDigits: 3, maximumFractionDigits: 3 })}`
  return formatBRL(Math.round(c))
}

/** Tokens: "850", "12,4 mil", "3,2 mi". */
export function formatTokens(n) {
  const v = Number(n ?? 0)
  if (v >= 1_000_000) return `${(v / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mi`
  if (v >= 1_000) return `${(v / 1_000).toLocaleString('pt-BR', { maximumFractionDigits: 1 })} mil`
  return formatCount(v)
}

/** Câmbio "R$ 6,00". */
export function rateLabel(brlPerUSDCents) {
  return formatBRL(brlPerUSDCents)
}

/** Nome da pessoa; chamada sem pessoa é do sistema (tarefa em segundo plano). */
export function personLabel(p) {
  if (!p.user_id) return 'Sem pessoa (tarefa do sistema)'
  return p.name || p.user_id
}

export const roleLabel = (role) => ROLE_LABEL[role] ?? role ?? ''

/** Linhas de "Falhas e estornos": só funcionalidades com falha ou devolução. */
export function failureRows(features = []) {
  return features.filter((f) => f.errors > 0 || f.refunds > 0).sort((a, b) => b.error_cost_micro_usd - a.error_cost_micro_usd || b.refunds - a.refunds)
}

/**
 * Os números do topo. projection só no mês corrente com gasto; contract só
 * com contrato no recorte.
 */
export function spendHeadline(d) {
  const t = d.total
  const okCalls = t.calls - t.errors
  return {
    cost: spendBRL(t.cost_cents, t.cost_micro_usd),
    costSub: `${formatUSD(t.cost_micro_usd)} no câmbio de ${rateLabel(d.brl_per_usd_cents)} · ${formatCount(t.calls)} ${t.calls === 1 ? 'chamada' : 'chamadas'} ao modelo`,
    projection: d.current && t.cost_cents > 0 ? formatBRL(d.projection_cents) : null,
    projectionSub: d.current ? `ritmo de ${d.days_elapsed} de ${d.days_in_month} dias` : `mês fechado, ${d.days_in_month} dias`,
    perUse: perUseLabel(t.cost_cents, t.calls),
    perUseSub: `${formatCount(okCalls)} com sucesso · ${formatCount(t.errors)} com falha`,
    failures: spendBRL(t.error_cost_cents, t.error_cost_micro_usd),
    failuresSub: t.refunds
      ? `${formatCount(t.errors)} ${t.errors === 1 ? 'falha' : 'falhas'} · ${formatCount(t.refunds)} ${t.refunds === 1 ? 'uso devolvido' : 'usos devolvidos'} (${formatCount(t.refunded_credits)} créditos)`
      : `${formatCount(t.errors)} ${t.errors === 1 ? 'falha' : 'falhas'} · nenhum uso devolvido`,
    contractShare: d.revenue_cents > 0 ? sharePct(t.cost_cents, d.revenue_cents) : null,
  }
}

const csvCell = (v) => {
  const s = String(v ?? '')
  return /[";\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}
const reais = (cents) => (Number(cents ?? 0) / 100).toFixed(2).replace('.', ',')
const dolar = (micro) => (Number(micro ?? 0) / 1e6).toFixed(4).replace('.', ',')

/**
 * CSV dos gastos: uma linha por funcionalidade × recorte, para abrir no
 * Excel (BOM, ";", vírgula decimal). Três blocos: funcionalidade, modelo e
 * escola (ou pessoa, com escola filtrada).
 */
export function spendCsv(d) {
  const head = [
    'recorte',
    'nome',
    'chamadas',
    'falhas',
    'tokens_entrada',
    'tokens_saida',
    'tokens_cache_lido',
    'tokens_cache_gravado',
    'custo_brl',
    'custo_usd',
    'custo_falhas_brl',
    'usos_devolvidos',
    'creditos_devolvidos',
  ]
  const row = (kind, name, l) =>
    [
      kind,
      name,
      l.calls,
      l.errors,
      l.input_tokens,
      l.output_tokens,
      l.cache_read_tokens,
      l.cache_write_tokens,
      reais(l.cost_cents),
      dolar(l.cost_micro_usd),
      reais(l.error_cost_cents),
      l.refunds,
      l.refunded_credits,
    ]
      .map(csvCell)
      .join(';')
  const lines = [head.join(';')]
  lines.push(row('total', d.school_name || 'todas as escolas', d.total))
  for (const f of d.features) lines.push(row('funcionalidade', aiFeatureLabel(f.feature), f))
  for (const m of d.models) lines.push(row('modelo', m.model, m))
  if (d.school_id) for (const p of d.people) lines.push(row('pessoa', personLabel(p), p))
  else for (const s of d.schools) lines.push(row('escola', s.school_name, s))
  return `\ufeff${lines.join('\r\n')}\r\n`
}

/** Nome do arquivo: gastos-ia-2026-12.csv ou gastos-ia-2026-12-sch_a.csv. */
export const spendCsvName = (d) => `gastos-ia-${d.period}${d.school_id ? `-${d.school_id}` : ''}.csv`

/** "dez/2026 (atual)". */
export const periodOption = (p, current) => `${periodLabel(p)}${current ? ' (atual)' : ''}`

// ---------------------------------------------------------- gasto por dia --

/**
 * Um ponto por dia do mês, na ordem: dia sem uso vale 0; no mês corrente,
 * os dias depois de hoje vêm com `future` (sem barra, sem zero enganoso).
 */
export function dailySeries(d) {
  const byDay = new Map((d.days ?? []).map((x) => [x.day, x]))
  const out = []
  for (let n = 1; n <= d.days_in_month; n++) {
    const day = `${d.period}-${String(n).padStart(2, '0')}`
    const x = byDay.get(day)
    out.push({ day, n, cents: x?.cost_cents ?? 0, calls: x?.calls ?? 0, future: d.current && n > d.days_elapsed })
  }
  return out
}

const NICE = [1, 2, 2.5, 5, 10]

/**
 * Marcas do eixo em centavos, de 0 até o primeiro valor redondo que cobre o
 * máximo, em 4 passos no máximo (R$ 0 / 5 / 10 / 15 / 20). Sem gasto: 0 e R$ 1.
 */
export function dailyTicks(maxCents) {
  if (!(maxCents > 0)) return [0, 100]
  const raw = maxCents / 4
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = NICE.map((k) => k * mag).find((s) => s >= raw)
  const ticks = []
  for (let v = 0; v < maxCents + step; v += step) ticks.push(Math.round(v))
  return ticks
}

/** Rótulo do eixo: sem centavos quando o valor é redondo ("R$ 5", "R$ 2,50"). */
export function tickLabel(cents) {
  const v = cents / 100
  return `R$ ${v.toLocaleString('pt-BR', { minimumFractionDigits: Number.isInteger(v) ? 0 : 2, maximumFractionDigits: 2 })}`
}

/** Média por dia passado no mês (no mês fechado, todos os dias). */
export function dailyAverage(d) {
  const days = d.current ? d.days_elapsed : d.days_in_month
  return days ? Math.round(d.total.cost_cents / days) : 0
}

/** Dias em que aparece o número embaixo da barra: o 1º, os múltiplos de `every` e o último. */
export function axisDays(daysInMonth, every = 5) {
  const out = [1]
  for (let n = every; n < daysInMonth - 1; n += every) out.push(n)
  out.push(daysInMonth)
  return out
}
