import { useSearchParams } from 'react-router-dom'
import { useCan } from '@/permissions/RequirePermission'
import { PageHeader, Tabs } from '@/ui'
import { AdministratorsTab } from './AdministratorsTab'
import { AuditLogTab } from './AuditLogTab'
import { PermissionsTab } from './PermissionsTab'
import './audit.css'

/** Auditoria e segurança (RF-011): trilha, administradores e permissões. */
export function AuditPage() {
  const canAdmins = useCan('administradores')
  const [params, setParams] = useSearchParams()
  const requested = params.get('aba') ?? 'auditoria'
  const tab = requested === 'administradores' && !canAdmins ? 'auditoria' : requested
  return (
    <>
      <PageHeader title="Auditoria e segurança" subtitle="Quem fez o quê, quando e de onde; quem acessa o backoffice e com qual perfil." />
      <Tabs
        label="Seções de auditoria e segurança"
        active={tab}
        onChange={(k) => setParams(k === 'auditoria' ? {} : { aba: k }, { replace: true })}
        items={[
          { key: 'auditoria', label: 'Auditoria' },
          { key: 'administradores', label: 'Administradores', hidden: !canAdmins },
          { key: 'permissoes', label: 'Permissões' },
        ]}
      />
      {tab === 'auditoria' && <AuditLogTab />}
      {tab === 'administradores' && <AdministratorsTab />}
      {tab === 'permissoes' && <PermissionsTab />}
    </>
  )
}
