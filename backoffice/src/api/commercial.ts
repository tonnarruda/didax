import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

/** por_correcao: plano do Letramento cobrado por correção, com mínimo por mês. */
export type Pricing = 'por_aluno' | 'fixo' | 'por_correcao'
export type Periodicity = 'mensal' | 'trimestral' | 'semestral' | 'anual'

export interface PlanTerms {
  pricing: Pricing
  price_per_student_cents: number
  minimum_cents: number
  fixed_cents: number
  /** Plano por correção: preço de cada correção e mínimo de correções por mês. */
  price_per_correction_cents?: number
  min_corrections?: number
  periodicity: Periodicity
  student_limit: number
}

export interface PlanVersion extends PlanTerms {
  version: number
  at: string
  by: string
}

export interface Plan extends PlanTerms {
  id: string
  name: string
  description: string
  /** Recursos do plano (DIDAX-COM-004). Plano antigo vem com os do nível + adicionais. */
  modules: string[]
  /** Principal (no máximo um por proposta) ou adicional. */
  kind: 'principal' | 'adicional'
  package: '' | 'core' | 'gestao'
  addons: string[]
  features: string[]
  status: 'active' | 'inactive'
  version: number
  versions: PlanVersion[]
  created_at: string
  updated_at: string
}

export type PlanInput = Omit<Plan, 'id' | 'version' | 'versions' | 'created_at' | 'updated_at'>

export interface TermsChange {
  at: string
  by: string
  detail: string
}

export interface ContractTerms {
  plan_id: string
  plan_version: number
  licensed_students: number
  discount_cents: number
  conditions: string
  updated_at?: string
  updated_by?: string
  history: TermsChange[]
}

export type ContractStatus2 = 'draft' | 'pending' | 'active' | 'expired' | 'suspended' | 'canceled' | 'none'

export const CONTRACT_STATUS_LABELS: Record<ContractStatus2, string> = {
  draft: 'Rascunho',
  pending: 'Proposta enviada',
  active: 'Ativo',
  expired: 'Vencido',
  suspended: 'Suspenso',
  canceled: 'Encerrado',
  none: 'Sem contrato',
}

/** Contrato da SPEC-024 (versão vigente ou última). */
export interface ContractBrief {
  id: string
  school_id: string
  version: number
  status: string
  mode: string
  package: string
  students: number
  monthly_cents: number
  starts_on: string
  ends_on: string
  billing_day: number
  [k: string]: unknown
}

export interface ContractRow {
  school_id: string
  school_name: string
  school_status: string
  organization_id: string
  organization_name: string
  status: ContractStatus2
  contract: ContractBrief | null
  terms: ContractTerms
  plan_name: string
  reference_cents: number
  licensing: { licensed: number; registered: number; active: number; percent: number; over: boolean }
  proposal_id?: string
  proposal_number?: number
}

export const commercialApi = {
  plans: () => http.get<ItemList<Plan>>('/plans'),
  plan: (id: string) => http.get<Plan>(`/plans/${id}`),
  createPlan: (p: PlanInput) => http.post<Plan>('/plans', p),
  updatePlan: (id: string, p: PlanInput) => http.put<Plan>(`/plans/${id}`, p),
  contracts: () => http.get<ItemList<ContractRow>>('/contracts'),
  terms: (schoolId: string) => http.get<ContractTerms>(`/schools/${schoolId}/terms`),
  setTerms: (schoolId: string, t: Pick<ContractTerms, 'plan_id' | 'licensed_students' | 'discount_cents' | 'conditions'>) =>
    http.put<ContractTerms>(`/schools/${schoolId}/terms`, t),
}
