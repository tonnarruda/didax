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
