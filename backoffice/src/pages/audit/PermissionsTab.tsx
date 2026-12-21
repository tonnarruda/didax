import { ROLE_MATRIX } from '@/permissions/permissions'
import { ROLE_LABELS, type Permission, type Role } from '@/types/auth'
import { Badge, type Tone } from '@/ui'

const ROLES = Object.keys(ROLE_LABELS) as Role[]

/** Áreas da matriz §3.2, com as permissões que dão leitura e edição. */
const AREAS: { label: string; read: Permission; write?: Permission; partial?: { perm: Permission; label: string } }[] = [
  { label: 'Dashboard', read: 'dashboard' },
  { label: 'Organizações e escolas', read: 'organizacoes.ler', write: 'organizacoes.editar' },
  { label: 'Usuários', read: 'usuarios.ler', write: 'usuarios.editar' },
  { label: 'Planos e contratos', read: 'contratos.ler', write: 'contratos.editar' },
  { label: 'Financeiro', read: 'financeiro.ler', write: 'financeiro.editar' },
  { label: 'IA e consumo', read: 'ia_consumo.ler', write: 'ia_consumo.editar' },
  { label: 'Provedores e modelos', read: 'ia_provedores.ler', write: 'ia_provedores.editar' },
  { label: 'Suporte', read: 'suporte.ler', write: 'suporte.editar' },
  { label: 'Analytics', read: 'analytics.ler' },
  { label: 'Monitoramento', read: 'monitoramento.ler' },
  { label: 'Auditoria', read: 'auditoria.ler' },
  { label: 'Administradores e permissões', read: 'administradores', write: 'administradores' },
  { label: 'Configurações globais', read: 'configuracoes.ler', write: 'configuracoes.editar', partial: { perm: 'configuracoes.tecnicas', label: 'Ler e editar técnicas' } },
]

function level(role: Role, area: (typeof AREAS)[number]): { text: string; tone: Tone } {
  const perms = ROLE_MATRIX[role]
  if (area.write && perms.includes(area.write)) return { text: 'Ler e editar', tone: 'ok' }
  if (area.partial && perms.includes(area.partial.perm)) return { text: area.partial.label, tone: 'warn' }
  if (perms.includes(area.read)) return { text: 'Só ler', tone: 'info' }
  return { text: 'Sem acesso', tone: 'neutral' }
}

/** Matriz perfis × áreas (§3.2), só leitura. Quem decide é o backend. */
export function PermissionsTab() {
  return (
    <div className="stack">
      <p className="muted small">
        Permissões de cada perfil. Os perfis são fixos nesta versão; para mudar o acesso de alguém, troque o perfil em Administradores. O servidor recusa (e audita) qualquer acesso fora desta matriz.
      </p>
      <div className="table-wrap">
        <table className="table perm-matrix">
          <caption className="sr-only">Permissões por perfil e área</caption>
          <thead>
            <tr>
              <th scope="col">Área</th>
              {ROLES.map((r) => (
                <th key={r} scope="col">
                  {ROLE_LABELS[r]}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {AREAS.map((a) => (
              <tr key={a.label}>
                <th scope="row">{a.label}</th>
                {ROLES.map((r) => {
                  const l = level(r, a)
                  return (
                    <td key={r} data-label={ROLE_LABELS[r]}>
                      <Badge tone={l.tone}>{l.text}</Badge>
                    </td>
                  )
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="muted small">"Ler e editar técnicas": o Admin Técnico altera só as configurações marcadas como técnicas; as gerais e comerciais ficam com o Super Admin.</p>
    </div>
  )
}
