import type { SchoolSpend } from '../types'
import { contributionMargin, share } from './money'
import { csvReais, csvUSD, toCsv } from './csv'
import { featureLabel } from './labels'

/** Linha de custo por escola: valores da API + margem de contribuição estimada. */
export interface SchoolCostRow extends SchoolSpend {
  /** Receita contratada − custo de IA; null sem contrato vigente. */
  margin_cents: number | null
  /** Margem ÷ receita contratada (0..1); null sem contrato. */
  margin_ratio: number | null
}

export function toSchoolRows(schools: SchoolSpend[]): SchoolCostRow[] {
  return schools.map((s) => {
    const margin = contributionMargin(s.revenue_cents, s.cost_cents)
    return { ...s, margin_cents: margin, margin_ratio: margin == null ? null : share(margin, s.revenue_cents) }
  })
}

/** CSV da tabela "Custos por escola", com os mesmos números da tela. */
export function schoolCostsCsv(period: string, rows: SchoolCostRow[]): string {
  return toCsv(
    [
      'Mês',
      'Escola (ID)',
      'Escola',
      'Receita contratada (R$)',
      'Custo de IA estimado (R$)',
      'Custo de IA (US$)',
      'Outros custos variáveis (R$)',
      'Custo variável total estimado (R$)',
      'Margem de contribuição estimada (R$)',
      'Chamadas',
      'Falhas',
      'Sem preço',
      'Funcionalidade de maior custo',
    ],
    rows.map((r) => [
      period,
      r.school_id,
      r.school_name,
      csvReais(r.revenue_cents),
      csvReais(r.cost_cents),
      csvUSD(r.cost_micro_usd),
      'não disponível',
      csvReais(r.cost_cents),
      r.margin_cents == null ? 'sem contrato' : csvReais(r.margin_cents),
      r.calls,
      r.errors,
      r.unpriced,
      r.top_feature ? featureLabel(r.top_feature) : '',
    ]),
  )
}
