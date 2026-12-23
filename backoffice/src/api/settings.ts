import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

export type SettingType = 'texto' | 'numero' | 'booleano' | 'pesos'

export interface SettingChange {
  at: string
  by: string
  before: unknown
  after: unknown
}

export interface Setting {
  key: string
  category: string
  label: string
  description: string
  type: SettingType
  value: unknown
  default: unknown
  technical: boolean
  changed: boolean
  version: number
  updated_at?: string
  updated_by?: string
  history: SettingChange[]
  min: number
  max: number
}

export type FlagMode = 'desligado' | 'todos' | 'organizacoes'

export interface FeatureFlag {
  key: string
  name: string
  description: string
  mode: FlagMode
  organizations: string[]
  updated_at: string
  updated_by: string
}

export const SETTING_CATEGORY_LABELS: Record<string, string> = {
  geral: 'Geral',
  comercial: 'Comercial',
  rentabilidade: 'Rentabilidade',
  analytics: 'Analytics',
  ia: 'IA',
  tecnica: 'Técnica',
  notificacoes: 'Notificações',
}

export const settingsApi = {
  list: () => http.get<ItemList<Setting>>('/settings'),
  set: (key: string, value: unknown) => http.put<Setting>(`/settings/${encodeURIComponent(key)}`, { value }),
  flags: () => http.get<ItemList<FeatureFlag>>('/feature-flags'),
  saveFlag: (key: string, f: Pick<FeatureFlag, 'name' | 'description' | 'mode' | 'organizations'>) =>
    http.put<FeatureFlag>(`/feature-flags/${encodeURIComponent(key)}`, f),
}
