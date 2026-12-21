import { http } from '@/services/http'
import type { UsageLine } from './ai'
import type { MonthValue } from './finance'

export interface DashAlert {
  kind: string
  severity: 'critico' | 'aviso' | 'info'
  title: string
  detail?: string
  school_id?: string
  organization_id?: string
  link?: string
}

export interface Overview {
  from: string
  to: string
  generated_at: string
  orgs_active: number
  schools_total: number
  schools_active: number
  schools_onboarding: number
  schools_suspended: number
  teachers_registered: number
  teachers_active: number
  students_registered: number
  mrr_cents: number
  ai_cost_cents: number
  ai_operations: number
  margin_cents: number
  ai_cost_30d_cents: number
  orgs_series: MonthValue[]
  schools_series: MonthValue[]
  mrr_series: MonthValue[]
  ai_cost_series: MonthValue[]
  features: UsageLine[]
  alerts: DashAlert[]
}

export interface OverviewQuery {
  days?: number
  organization_id?: string
  school_id?: string
  status?: string
  plan_id?: string
}

export const dashboardApi = {
  overview: (q: OverviewQuery = {}) => http.get<Overview>('/overview', { ...q }),
}
