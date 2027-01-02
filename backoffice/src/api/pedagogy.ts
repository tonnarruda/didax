import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

export type LinkStatus = 'suggested' | 'approved' | 'rejected'
export type LinkType = 'prerequisite' | 'related'

/** Ligação entre duas habilidades da BNCC (Radar): `skill` precisa de `requires`. */
export interface SkillLink {
  id: string
  skill: string
  skill_description: string
  requires: string
  requires_description: string
  type: LinkType
  justification: string
  status: LinkStatus
  origin: 'seed' | 'ai' | 'person'
  version: number
  reviewed_by?: string
  reviewed_at?: string
}

export interface BnccSkill {
  code: string
  description: string
}

export const pedagogyApi = {
  links: (status: LinkStatus | '' = '') => http.get<ItemList<SkillLink>>('/skill-links', status ? { status } : {}),
  skills: (q: string) => http.get<ItemList<BnccSkill>>('/skill-links/skills', { q }),
  create: (l: { skill: string; requires: string; type: LinkType; justification: string }) => http.post<SkillLink>('/skill-links', l),
  suggest: (skill: string) => http.post<{ added: number }>('/skill-links/suggest', { skill }),
  review: (id: string, r: { status: LinkStatus; type: LinkType; justification: string }) =>
    http.post<SkillLink>(`/skill-links/${encodeURIComponent(id)}/review`, r),
}
