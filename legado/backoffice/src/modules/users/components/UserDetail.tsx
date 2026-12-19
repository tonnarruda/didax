import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Button, Card, ConfirmDialog, PendingFeature, StatusBadge } from '@/components'
import { useMutation } from '@/hooks/useMutation'
import { formatDate, formatDateTime } from '@/utils/format'
import { usersApi } from '../services/api'
import type { UserItem } from '../types'
import { ROLE_LABEL, statusOf } from '../utils/labels'

/**
 * Detalhe do usuário montado com o item da busca (não há GET /users/{id}).
 * Nunca mostra senha nem hash: a API não devolve.
 */
export function UserDetail({ user, onClose, onChanged }: { user: UserItem; onClose: () => void; onChanged: (u: UserItem) => void }) {
  const [confirming, setConfirming] = useState(false)
  const disabled = user.status === 'disabled'
  const toggle = useMutation(() => (disabled ? usersApi.enable(user.id) : usersApi.disable(user.id)), {
    success: disabled ? 'Acesso reativado.' : 'Acesso desativado.',
    onDone: (r) => {
      setConfirming(false)
      onChanged({ ...user, status: r?.status ?? (disabled ? 'active' : 'disabled') })
    },
  })
  const st = statusOf(user.status)

  return (
    <Card
      title={user.name}
      actions={
        <>
          <Button variant={disabled ? 'primary' : 'danger'} onClick={() => setConfirming(true)}>
            {disabled ? 'Reativar acesso' : 'Desativar acesso'}
          </Button>
          <Button variant="ghost" onClick={onClose} aria-label="Fechar detalhe">
            Fechar
          </Button>
        </>
      }
    >
      <dl className="dl" aria-label="Dados do usuário">
        <div>
          <dt>Nome</dt>
          <dd>{user.name}</dd>
        </div>
        <div>
          <dt>E-mail</dt>
          <dd>{user.email || '—'}</dd>
        </div>
        {user.username && (
          <div>
            <dt>Usuário</dt>
            <dd>{user.username}</dd>
          </div>
        )}
        <div>
          <dt>Tipo</dt>
          <dd>{ROLE_LABEL[user.role] ?? user.role}</dd>
        </div>
        <div>
          <dt>Escola</dt>
          <dd>{user.school_id ? <Link to={`/escolas/${user.school_id}`}>{user.school_name || user.school_id}</Link> : '—'}</dd>
        </div>
        <div>
          <dt>Situação</dt>
          <dd>
            <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
          </dd>
        </div>
        <div>
          <dt>Cadastro</dt>
          <dd>{formatDate(user.created_at)}</dd>
        </div>
        <div>
          <dt>Último acesso</dt>
          <dd>{user.last_login_at ? formatDateTime(user.last_login_at) : 'Nunca entrou'}</dd>
        </div>
      </dl>
      <PendingFeature
        title="Histórico de atividades do usuário"
        reason="Não há API que devolva as ações de um usuário. O histórico da escola dele está na aba Histórico de atividades da escola."
      />
      <ConfirmDialog
        open={confirming}
        title={disabled ? 'Reativar acesso' : 'Desativar acesso'}
        message={
          disabled
            ? `${user.name} volta a ter acesso. Se ainda não definiu a senha, gere um convite na escola.`
            : `${user.name} não consegue mais entrar, e os convites dessa pessoa deixam de valer. Nenhum dado é excluído.`
        }
        confirmLabel={disabled ? 'Reativar' : 'Desativar'}
        danger={!disabled}
        busy={toggle.busy}
        onConfirm={() => void toggle.run()}
        onCancel={() => setConfirming(false)}
      />
    </Card>
  )
}
