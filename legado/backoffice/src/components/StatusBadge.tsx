export type Tone = 'ok' | 'warn' | 'danger' | 'info' | 'neutral'

export function StatusBadge({ tone = 'neutral', children }: { tone?: Tone; children: React.ReactNode }) {
  return <span className={`badge badge--${tone}`}>{children}</span>
}
