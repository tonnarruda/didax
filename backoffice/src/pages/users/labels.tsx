import { Badge, type Tone } from '@/ui'

/** Rótulos de pessoas das escolas (mesmos termos do app da escola). */

export const ROLE_LABELS: Record<string, string> = {
  administrador: 'Administrador',
  diretor: 'Diretor',
  coordenador: 'Coordenador',
  professor: 'Professor',
  aluno: 'Aluno',
}

/** O backoffice cadastra só a gestão da escola (SPEC-025 BO-02). */
export const STAFF_ROLES = ['administrador', 'diretor', 'coordenador']

const STATUS: Record<string, { label: string; tone: Tone }> = {
  pending: { label: 'Aguardando senha', tone: 'warn' },
  active: { label: 'Ativo', tone: 'ok' },
  disabled: { label: 'Desativado', tone: 'neutral' },
}

export const USER_STATUS_LABELS: Record<string, string> = Object.fromEntries(Object.entries(STATUS).map(([k, v]) => [k, v.label]))

export const roleLabel = (r: string) => ROLE_LABELS[r] ?? r ?? '—'
export const userStatusLabel = (s: string) => STATUS[s]?.label ?? s ?? '—'

export function UserStatusBadge({ status }: { status: string }) {
  const s = STATUS[status] ?? { label: status || '—', tone: 'neutral' as Tone }
  return <Badge tone={s.tone}>{s.label}</Badge>
}
