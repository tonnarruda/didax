import { Card, PageHeader } from '@/components'
import { PERMISSION_LABELS, ROLE_MATRIX } from '@/permissions/permissions'
import { ROLE_LABELS, type Permission, type Role } from '@/types/auth'

const ROLES = Object.keys(ROLE_MATRIX) as Role[]
const AREAS = Object.keys(PERMISSION_LABELS) as Permission[]

/** Matriz perfil × área (§3.7), somente leitura. */
export function PermissionsPage() {
  return (
    <>
      <PageHeader title="Permissões" subtitle="Perfis de acesso da primeira versão e as áreas que cada um alcança." />
      <p className="notice" role="note">
        Esta tela é somente leitura. O controle é aplicado no backend: cada rota exige a permissão da área e recusa (com registro na auditoria) quem
        não a tem. Esconder um item do menu não é controle de segurança. Para mudar o perfil de alguém, use a tela de Administradores.
      </p>
      <Card>
        <div className="table-wrap">
          <table className="table" aria-label="Matriz de permissões">
            <thead>
              <tr>
                <th>Área</th>
                {ROLES.map((r) => (
                  <th key={r} style={{ textAlign: 'center' }}>
                    {ROLE_LABELS[r]}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {AREAS.map((p) => (
                <tr key={p}>
                  <td>{PERMISSION_LABELS[p]}</td>
                  {ROLES.map((r) => {
                    const ok = ROLE_MATRIX[r].includes(p)
                    return (
                      <td key={r} style={{ textAlign: 'center' }} data-testid={`perm-${r}-${p}`} data-allowed={ok}>
                        {ok ? <span aria-label="Permitido">✓</span> : <span className="muted" aria-label="Sem acesso">—</span>}
                      </td>
                    )
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </>
  )
}
