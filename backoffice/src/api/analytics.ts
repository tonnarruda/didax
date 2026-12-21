import { http } from '@/services/http'
import type { UsageLine } from './ai'

export type HealthClass = 'excelente' | 'saudavel' | 'atencao' | 'critico' | 'implantacao' | 'sem_dados'

export const HEALTH_LABELS: Record<HealthClass, string> = {
  excelente: 'Excelente',
  saudavel: 'Saudável',
  atencao: 'Atenção',
  critico: 'Crítico',
  implantacao: 'Em implantação',
  sem_dados: 'Sem dados',
}

export interface HealthFactor {
  key: string
  label: string
  weight: number
  score: number
  detail: string
}

export interface SchoolHealth {
  school_id: string
  school_name: string
  organization_id: string
  organization_name: string
  status: string
  score: number
  class: HealthClass
  factors: HealthFactor[]
  teachers_total: number
  teachers_active: number
  students: number
  days_active: number
  operations: number
  operations_prev: number
  features: number
  top_features: string[]
  last_activity_day: string
  created_days_ago: number
}

export interface Analytics {
  from: string
  to: string
  teachers_registered: number
  teachers_active: number
  teachers_active_prev: number
  students_registered: number
  assessments: number
  questions: number
  lesson_plans: number
  essays_corrected: number
  adapted: number
  corrections: number
  ai_operations: number
  ai_operations_prev: number
  schools: SchoolHealth[]
  feature_ranking: UsageLine[]
  distribution: Partial<Record<HealthClass, number>>
  weights: { professores: number; frequencia: number; diversidade: number; evolucao: number }
}

export const analyticsApi = {
  get: (q: { days?: number; organization_id?: string } = {}) => http.get<Analytics>('/analytics', q),
}
