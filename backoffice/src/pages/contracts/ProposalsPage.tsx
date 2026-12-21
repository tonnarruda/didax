import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { contractOpsApi, type Proposal } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Button, DataTable, matches, SearchInput, SelectFilter, type Column } from '@/ui'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import { CommercialConditionsCard } from './CommercialConditionsCard'
import { MODE_LABEL, packageLabel, ProposalStatusBadge, proposalNumber, SHOWN_PROPOSAL_STATUS, shownProposalStatus } from './labels'

/** Propostas comerciais e condições comerciais (RF-005). */
export function ProposalsPage() {
  const state = useAsync(() => contractOpsApi.proposals(), [])
  const canEdit = useCan('contratos.editar')
  const navigate = useNavigate()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')

  const rows = useMemo(
    () => state.data?.filter((p) => (!status || shownProposalStatus(p) === status) && matches(q, p.customer.name, p.customer.legal_name, proposalNumber(p.number))),
    [state.data, q, status],
  )

  const columns: Column<Proposal>[] = [
    {
      key: 'number', header: 'Proposta', primary: true, sort: (p) => p.number, csv: (p) => proposalNumber(p.number),
      render: (p) => (
        <>
          <span className="cell-title">
            Nº {proposalNumber(p.number)} · {p.customer.name || 'Sem cliente'}
          </span>
          <span className="cell-sub">{[[p.customer.city, p.customer.uf].filter(Boolean).join('/'), p.customer.school_id ? '' : 'ainda sem cadastro', p.direct ? 'cadastro direto' : ''].filter(Boolean).join(' · ') || '—'}</span>
        </>
      ),
    },
    {
      key: 'plan', header: 'Plano', csv: (p) => `${packageLabel(p.terms.package)} · ${MODE_LABEL[p.terms.mode] ?? p.terms.mode}`,
      render: (p) => (
        <>
          <span>{packageLabel(p.terms.package)}</span>
          <span className="cell-sub">{p.terms.mode === 'por_aluno' ? `${p.terms.students.toLocaleString('pt-BR')} alunos` : MODE_LABEL[p.terms.mode] ?? p.terms.mode}</span>
        </>
      ),
    },
    { key: 'monthly', header: 'Valor mensal', align: 'right', sort: (p) => p.totals.monthly_cents, csv: (p) => (p.totals.monthly_cents / 100).toFixed(2), render: (p) => formatCents(p.totals.monthly_cents) },
    { key: 'status', header: 'Status', sort: (p) => shownProposalStatus(p), csv: (p) => SHOWN_PROPOSAL_STATUS[shownProposalStatus(p)].label, render: (p) => <ProposalStatusBadge p={p} /> },
    { key: 'valid', header: 'Validade', sort: (p) => p.terms.valid_until, csv: (p) => p.terms.valid_until, render: (p) => formatDate(p.terms.valid_until), hideOnMobile: true },
    { key: 'updated', header: 'Atualizada', sort: (p) => p.updated_at, csv: (p) => p.updated_at, render: (p) => formatDateTime(p.updated_at), hideOnMobile: true },
  ]

  return (
    <div className="stack">
      <DataTable
        caption="Propostas"
        columns={columns}
        rows={rows}
        rowKey={(p) => p.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={(p) => navigate(`/contratos/propostas/${encodeURIComponent(p.id)}`)}
        exportName="propostas"
        emptyTitle={q || status ? 'Nenhuma proposta com esses filtros' : 'Nenhuma proposta'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Cliente ou número" />
            <SelectFilter label="Status" value={status} onChange={setStatus} options={Object.entries(SHOWN_PROPOSAL_STATUS).map(([value, s]) => ({ value, label: s.label }))} />
            {canEdit && (
              <Button variant="primary" onClick={() => navigate('/contratos/propostas/nova')}>
                Nova proposta
              </Button>
            )}
          </>
        }
      />
      <CommercialConditionsCard />
    </div>
  )
}
