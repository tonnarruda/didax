import { Link, useParams, useSearchParams } from 'react-router-dom'
import { schoolsApi } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, PageHeader, Tabs } from '@/ui'
import { formatCNPJ } from '@/utils/format'
import { SchoolStatusBadge } from '../shared/labels'
import { ClassesTab } from './tabs/ClassesTab'
import { ContractTab } from './tabs/ContractTab'
import { CreditsTab } from './tabs/CreditsTab'
import { GeneralTab } from './tabs/GeneralTab'
import { HistoryTab } from './tabs/HistoryTab'
import { ModulesTab } from './tabs/ModulesTab'
import { OrganizationTab } from './tabs/OrganizationTab'
import { UsersTab } from './tabs/UsersTab'

/** Detalhe da escola (RF-003). A aba fica na URL (?aba=) para poder compartilhar. */
export function SchoolDetailPage() {
  const { id = '' } = useParams()
  const state = useAsync(() => schoolsApi.get(id), [id])
  const [params, setParams] = useSearchParams()
  const canUsers = useCan('usuarios.ler')
  const canCredits = useCan('ia_consumo.ler')
  const canContracts = useCan('contratos.ler')

  const items = [
    { key: 'geral', label: 'Geral' },
    { key: 'organizacao', label: 'Organização' },
    { key: 'usuarios', label: 'Usuários', hidden: !canUsers },
    { key: 'turmas', label: 'Turmas' },
    { key: 'modulos', label: 'Módulos' },
    { key: 'creditos', label: 'Créditos de IA', hidden: !canCredits },
    { key: 'contrato', label: 'Contrato', hidden: !canContracts },
    { key: 'historico', label: 'Histórico' },
  ]
  const wanted = params.get('aba') ?? 'geral'
  const tab = items.some((i) => i.key === wanted && !i.hidden) ? wanted : 'geral'

  return (
    <Async state={state}>
      {(s) => (
        <>
          <PageHeader
            back={{ to: '/escolas', label: 'Escolas e unidades' }}
            title={
              <span className="row">
                {s.name} <SchoolStatusBadge status={s.status} />
              </span>
            }
            subtitle={
              <>
                {s.cnpj ? `CNPJ ${formatCNPJ(s.cnpj)}` : s.id}
                {s.organization_id && (
                  <>
                    {' · '}
                    <Link to={`/organizacoes/${encodeURIComponent(s.organization_id)}`}>{s.organization_name || s.organization_id}</Link>
                  </>
                )}
              </>
            }
          />
          <Tabs label="Seções da escola" active={tab} onChange={(k) => setParams(k === 'geral' ? {} : { aba: k }, { replace: true })} items={items} />
          {tab === 'geral' && <GeneralTab school={s} onChange={state.setData} />}
          {tab === 'organizacao' && <OrganizationTab school={s} onChanged={state.reload} />}
          {tab === 'usuarios' && <UsersTab school={s} />}
          {tab === 'turmas' && <ClassesTab schoolId={s.id} />}
          {tab === 'modulos' && <ModulesTab school={s} onChanged={state.reload} />}
          {tab === 'creditos' && <CreditsTab school={s} />}
          {tab === 'contrato' && <ContractTab school={s} />}
          {tab === 'historico' && <HistoryTab schoolId={s.id} />}
        </>
      )}
    </Async>
  )
}
