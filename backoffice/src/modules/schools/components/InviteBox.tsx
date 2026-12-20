import { useState } from 'react'
import { Button, Card } from '@/components'
import { formatDateTime } from '@/utils/format'
import type { InviteLink } from '../types'

/** Link de convite recém-gerado: aparece uma vez, com copiar. */
export function InviteBox({ invite, onClose }: { invite: InviteLink; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  async function copy() {
    try {
      await navigator.clipboard.writeText(invite.link)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }
  return (
    <Card title={`Link de ${invite.name} (${invite.login})`} actions={<Button variant="ghost" onClick={onClose}>Fechar</Button>}>
      <div role="status" style={{ display: 'flex', gap: 8 }}>
        <input className="input" readOnly value={invite.link} aria-label="Link de convite" onFocus={(e) => e.target.select()} style={{ flex: 1 }} />
        <Button variant="primary" onClick={() => void copy()}>
          {copied ? 'Copiado' : 'Copiar'}
        </Button>
      </div>
      <p className="muted">Vale até {formatDateTime(invite.expires_at)}, uma única vez. Entregue só à pessoa: o link dá acesso à conta.</p>
    </Card>
  )
}
