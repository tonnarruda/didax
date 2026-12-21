import { http } from '@/services/http'

export type TicketStatus = 'open' | 'in_progress' | 'waiting_customer' | 'resolved' | 'closed'
export type TicketPriority = 'low' | 'medium' | 'high' | 'critical'

export const TICKET_STATUS_LABELS: Record<TicketStatus, string> = {
  open: 'Aberto',
  in_progress: 'Em andamento',
  waiting_customer: 'Aguardando a escola',
  resolved: 'Resolvido',
  closed: 'Fechado',
}

export const TICKET_PRIORITY_LABELS: Record<TicketPriority, string> = {
  low: 'Baixa',
  medium: 'Média',
  high: 'Alta',
  critical: 'Crítica',
}

export const TICKET_CATEGORY_LABELS: Record<string, string> = {
  acesso: 'Acesso',
  uso_da_plataforma: 'Uso da plataforma',
  ia: 'IA',
  correcao: 'Correção',
  financeiro: 'Financeiro',
  cadastro: 'Cadastro',
  integracao: 'Integração',
  outro: 'Outro',
}

export interface TicketEvent {
  at: string
  by: string
  kind: string
  detail: string
}

export interface Ticket {
  id: string
  number: number
  title: string
  description: string
  category: string
  organization_id: string
  school_id: string
  user_id: string
  user_name: string
  assignee: string
  priority: TicketPriority
  status: TicketStatus
  opened_at: string
  opened_by: string
  resolved_at?: string
  updated_at: string
  events?: TicketEvent[]
}

export interface TicketInput {
  title: string
  description: string
  category: string
  organization_id: string
  school_id: string
  user_id: string
  assignee: string
  priority: TicketPriority
}

export interface TicketUpdate {
  status?: TicketStatus
  priority?: TicketPriority
  assignee?: string
  edit?: TicketInput
  note?: string
}

export const supportApi = {
  list: () => http.get<{ items: Ticket[]; categories: string[] }>('/tickets'),
  get: (id: string) => http.get<Ticket>(`/tickets/${id}`),
  create: (t: TicketInput) => http.post<Ticket>('/tickets', t),
  update: (id: string, u: TicketUpdate) => http.patch<Ticket>(`/tickets/${id}`, u),
}
