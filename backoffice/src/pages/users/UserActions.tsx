import { useState } from 'react'
import { schoolOpsApi, type InviteLink } from '@/api/schoolOps'
import { errorMessage } from '@/services/errors'
import { Button, ConfirmDialog, Field, Modal, useToast } from '@/ui'
import { formatDateTime } from '@/utils/format'

/**
 * Link de convite (ou de nova senha) gerado para a pessoa. A administração
 * nunca vê senha: o acesso é recuperado por este link, que expira.
 */
export function InviteLinkModal({ invite, onClose }: { invite: InviteLink; onClose: () => void }) {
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
    <Modal
      title="Link de acesso gerado"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Fechar
          </Button>
          <Button variant="primary" onClick={() => void copy()}>
            {copied ? 'Copiado' : 'Copiar link'}
          </Button>
        </>
      }
    >
      <div className="stack">
        <p>
          Envie este link para <strong className="strong">{invite.name}</strong>. Pelo link a pessoa define a própria senha; a equipe DIDAX nunca vê
          nem define senhas.
        </p>
        <Field label="Link de convite" hint={`Expira em ${formatDateTime(invite.expires_at)}. Gerar outro invalida este.`}>
          <input className="input" readOnly value={invite.link} onFocus={(e) => e.currentTarget.select()} />
        </Field>
        <dl className="dl">
          <dt>Acesso</dt>
          <dd>{invite.login || invite.username || '—'}</dd>
        </dl>
        {copied && (
          <p className="notice" role="status">
            Link copiado.
          </p>
        )}
      </div>
    </Modal>
  )
}

type Pending = 'disable' | 'enable' | 'invite' | null

/**
 * Ações sobre uma pessoa de escola: reenviar convite (ou link de nova senha),
 * desativar e reativar, sempre com confirmação. Quem chama confere a permissão.
 */
export function UserActions({ user, onChanged }: { user: { id: string; name: string; status: string }; onChanged: (status: string) => void }) {
  const toast = useToast()
  const [pending, setPending] = useState<Pending>(null)
  const [busy, setBusy] = useState(false)
  const [invite, setInvite] = useState<InviteLink>()

  async function run() {
    setBusy(true)
    try {
      if (pending === 'invite') {
        setInvite(await schoolOpsApi.invite(user.id))
      } else if (pending === 'disable') {
        const r = await schoolOpsApi.disableUser(user.id)
        onChanged(r?.status ?? 'disabled')
        toast.success(`${user.name} foi desativado(a).`)
      } else if (pending === 'enable') {
        const r = await schoolOpsApi.enableUser(user.id)
        onChanged(r?.status ?? 'active')
        toast.success(`${user.name} foi reativado(a).`)
      }
      setPending(null)
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  const disabled = user.status === 'disabled'
  const inviteLabel = user.status === 'pending' ? 'Reenviar convite' : 'Link de nova senha'

  return (
    <span className="row" onClick={(e) => e.stopPropagation()} onKeyDown={(e) => e.stopPropagation()}>
      {!disabled && (
        <Button size="sm" variant="ghost" onClick={() => setPending('invite')} aria-label={`${inviteLabel}: ${user.name}`}>
          {inviteLabel}
        </Button>
      )}
      {disabled ? (
        <Button size="sm" variant="ghost" onClick={() => setPending('enable')} aria-label={`Reativar ${user.name}`}>
          Reativar
        </Button>
      ) : (
        <Button size="sm" variant="ghost" onClick={() => setPending('disable')} aria-label={`Desativar ${user.name}`}>
          Desativar
        </Button>
      )}
      {pending === 'invite' && (
        <ConfirmDialog
          title={inviteLabel}
          message={
            <p>
              Gera um link novo para <strong className="strong">{user.name}</strong> definir a senha. O link anterior deixa de valer. A ação fica na
              auditoria.
            </p>
          }
          confirmLabel="Gerar link"
          busy={busy}
          onClose={() => setPending(null)}
          onConfirm={() => void run()}
        />
      )}
      {pending === 'disable' && (
        <ConfirmDialog
          danger
          title="Desativar acesso"
          message={
            <p>
              <strong className="strong">{user.name}</strong> perde o acesso à plataforma na hora. Nenhum dado é apagado e dá para reativar depois. Professor
              desativado libera a vaga do limite da escola.
            </p>
          }
          confirmLabel="Desativar"
          busy={busy}
          onClose={() => setPending(null)}
          onConfirm={() => void run()}
        />
      )}
      {pending === 'enable' && (
        <ConfirmDialog
          title="Reativar acesso"
          message={
            <p>
              <strong className="strong">{user.name}</strong> volta a entrar com a senha que já tinha. Professor reativado ocupa vaga: se a escola estiver no
              limite, a reativação é recusada.
            </p>
          }
          confirmLabel="Reativar"
          busy={busy}
          onClose={() => setPending(null)}
          onConfirm={() => void run()}
        />
      )}
      {invite && <InviteLinkModal invite={invite} onClose={() => setInvite(undefined)} />}
    </span>
  )
}
