import { Link, useParams, useSearchParams } from 'react-router-dom'
import { ErrorState, LoadingState, PageHeader, StatusBadge, Tabs, type TabItem } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { usePermission } from '@/permissions/RequirePermission'
import { ContractTab } from '../components/ContractTab'
import { CreditsTab } from '../components/CreditsTab'
import { FinanceTab } from '../components/FinanceTab'
import { GeneralTab } from '../components/GeneralTab'
import { HistoryTab } from '../components/HistoryTab'
import { UsersTab } from '../components/UsersTab'
import { schoolsApi } from '../services/api'
import { SCHOOL_STATUS, lookup } from '../utils/labels'

/**
 * Detalhe da escola com as 6 abas do §3.2. Contrato e Financeiro exigem
 * `comercial`; Consumo de IA exige `financeiro`. Sem a permissão a aba some
 * (e o backend responderia 403 de qualquer forma).
 */
export function SchoolDetailPage() {
  const { id = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const canCommercial = usePermission('comercial')
  const canFinance = usePermission('financeiro')
  const school = useAsync(() => schoolsApi.get(id), [id])

  const tabs: TabItem[] = [
    { id: 'dados', label: 'Dados gerais' },
    { id: 'usuarios', label: 'Usuários' },
    { id: 'contrato', label: 'Contrato', hidden: !canCommercial },
    { id: 'consumo', label: 'Consumo de IA', hidden: !canFinance },
    { id: 'financeiro', label: 'Financeiro', hidden: !canCommercial },
    { id: 'historico', label: 'Histórico de atividades' },
  ]
  const wanted = params.get('aba') ?? 'dados'
  const active = tabs.find((t) => t.id === wanted && !t.hidden)?.id ?? 'dados'
  const setTab = (t: string) => setParams(t === 'dados' ? {} : { aba: t }, { replace: true })

  if (school.loading && !school.data) return <LoadingState />
  if (school.error || !school.data) return <ErrorState message={school.error ?? 'Escola não encontrada.'} onRetry={school.reload} />
  const s = school.data
  const st = lookup(SCHOOL_STATUS, s.status)

  return (
    <>
      <PageHeader
        title={
          <>
            {s.name} <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
          </>
        }
        subtitle={s.legal_name}
        breadcrumb={<Link to="/escolas">Escolas</Link>}
      />
      <Tabs tabs={tabs} active={active} onChange={setTab}>
        {active === 'dados' && <GeneralTab school={s} onChange={school.setData} />}
        {active === 'usuarios' && <UsersTab school={s} />}
        {active === 'contrato' && <ContractTab schoolId={s.id} />}
        {active === 'consumo' && <CreditsTab schoolId={s.id} />}
        {active === 'financeiro' && <FinanceTab schoolId={s.id} />}
        {active === 'historico' && <HistoryTab schoolId={s.id} />}
      </Tabs>
    </>
  )
}
