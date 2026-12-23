import { http } from '@/services/http'

export interface MonthValue {
  month: string
  cents: number
}

export interface FinanceOverview {
  mrr_cents: number
  arr_cents: number
  overdue_cents: number
  overdue_count: number
  overdue_schools: number
  paying_orgs: number
  ticket_cents: number
  churn_percent: number
  churn_cents: number
  billed_month_cents: number
  received_month_cents: number
  upcoming_cents: number
  upcoming_count: number
  expiring_contracts: number
  expired_contracts: number
  mrr_series: MonthValue[]
}

export const financeApi = {
  overview: () => http.get<FinanceOverview>('/finance/overview'),
}

/** Comissão de um contrato no mês de recebimento (DIDAX-COM-005 §8). */
export interface CommissionLine {
  school_id: string
  school_name: string
  contract_id: string
  sales_rep: string
  pct: number
  months: number
  /** Pago no mês nas mensalidades elegíveis, sem a implantação. */
  received_cents: number
  tax_cents: number
  base_cents: number
  commission_cents: number
}

export interface CommissionReport {
  period: string
  tax_pct: number
  lines: CommissionLine[]
  by_rep: { sales_rep: string; commission_cents: number }[]
  total_cents: number
}

/** Conta de uma escola no mês (DIDAX-COM-005 §10). */
export interface SchoolProfit {
  school_id: string
  school_name: string
  plan_name: string
  mrr_cents: number
  billed_cents: number
  received_cents: number
  literacy_revenue_cents: number
  revenue_cents: number
  tax_cents: number
  payment_fee_cents: number
  default_cents: number
  ai_cost_cents: number
  literacy_ai_cost_cents: number
  support_cents: number
  commission_cents: number
  setup_cost_cents: number
  contribution_cents: number
  contribution_pct: number
  fixed_allocated_cents: number
  operating_cents: number
  ai_share_pct: number
}

export interface ProfitReport {
  period: string
  schools: SchoolProfit[]
  total: SchoolProfit
  result_after_pro_labore_cents: number
  unallocated_fixed_cents: number
  params: {
    tax_pct: number
    payment_fee_pct: number
    default_pct: number
    support_cents: number
    setup_cost_cents: number
    fixed_costs_cents: number
    pro_labore_cents: number
  }
}

export const monetizationApi = {
  commissions: (period: string) => http.get<CommissionReport>('/finance/commissions', period ? { period } : undefined),
  profitability: (period: string) => http.get<ProfitReport>('/finance/profitability', period ? { period } : undefined),
}
