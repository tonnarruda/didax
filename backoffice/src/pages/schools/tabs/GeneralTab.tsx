import { useState } from 'react'
import { schoolsApi, type School } from '@/api/schools'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Button, Card, ConfirmDialog, Kpi, KpiGrid, useToast } from '@/ui'
import { formatCNPJ, formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { FinanceBadge, SchoolStatusBadge } from '../../shared/labels'
import { useModuleCatalog } from '@/hooks/useModuleCatalog'
import { modulesSummary } from '@/utils/modules'
import { maskCEP, maskPhone } from '../profile'
import { OnboardingBadge, teachersText } from '../labels'
import { SchoolForm } from '../SchoolForm'

/** Aba Geral: indicadores, cadastro (com edição) e suspensão/reativação. */
export function GeneralTab({ school: s, onChange }: { school: School; onChange: (s: School) => void }) {
  const catalog = useModuleCatalog().data?.catalog ?? []
  const canEdit = useCan('organizacoes.editar')
  const toast = useToast()
  const [editing, setEditing] = useState(false)
  const [toggling, setToggling] = useState(false)
  const [busy, setBusy] = useState(false)
  const suspended = s.status === 'suspended'
  const a = s.address ?? { cep: '', street: '', number: '', complement: '', district: '', city: '', uf: '' }
  const addr = [a.street && `${a.street}, ${a.number}`, a.complement, a.district, a.city && `${a.city}/${a.uf}`, a.cep && maskCEP(a.cep)].filter(Boolean).join(' · ')

  async function toggle() {
    setBusy(true)
    try {
      await (suspended ? schoolsApi.activate(s.id) : schoolsApi.suspend(s.id))
      // A resposta da troca de status não traz os números: relê a escola.
      onChange(await schoolsApi.get(s.id))
      toast.success(suspended ? 'Escola reativada.' : 'Escola suspensa.')
      setToggling(false)
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="stack">
      <KpiGrid>
        <Kpi label="Professores (ativos / limite)" value={teachersText(s)} hint={s.teachers_pending ? `${formatNumber(s.teachers_pending)} aguardando senha` : undefined} />
        <Kpi label="Alunos" value={formatNumber(s.students)} />
        <Kpi label="Turmas" value={formatNumber(s.classes)} />
        <Kpi label="Pessoas cadastradas" value={formatNumber(s.users)} hint={s.disabled ? `${formatNumber(s.disabled)} desativada(s)` : undefined} />
      </KpiGrid>
      <div className="grid-2">
        <Card
          title="Cadastro"
          actions={
            canEdit && (
              <Button size="sm" onClick={() => setEditing(true)}>
                Editar cadastro
              </Button>
            )
          }
        >
          <dl className="dl">
            <dt>ID</dt>
            <dd className="mono">{s.id}</dd>
            {s.url && (
              <>
                <dt>Link de acesso</dt>
                <dd>
                  <a href={s.url} target="_blank" rel="noreferrer">
                    {s.url.replace(/^https?:\/\//, '')}
                  </a>
                </dd>
              </>
            )}
            <dt>Razão social</dt>
            <dd>{s.legal_name || '—'}</dd>
            <dt>CNPJ</dt>
            <dd>{s.cnpj ? formatCNPJ(s.cnpj) : '—'}</dd>
            <dt>Endereço</dt>
            <dd>{addr || '—'}</dd>
            <dt>Responsável</dt>
            <dd>{[s.contact?.name, s.contact?.email, s.contact?.phone && maskPhone(s.contact.phone)].filter(Boolean).join(' · ') || '—'}</dd>
            <dt>Cadastrada em</dt>
            <dd>{formatDateTime(s.created_at)}</dd>
          </dl>
        </Card>
        <Card
          title="Situação"
          actions={
            canEdit && (
              <Button size="sm" variant={suspended ? 'primary' : 'danger'} onClick={() => setToggling(true)}>
                {suspended ? 'Reativar escola' : 'Suspender escola'}
              </Button>
            )
          }
        >
          <dl className="dl">
            <dt>Acesso</dt>
            <dd>
              <SchoolStatusBadge status={s.status} />
            </dd>
            <dt>Onboarding</dt>
            <dd>
              <OnboardingBadge value={s.onboarding} stalledDays={s.stalled_days} />
            </dd>
            <dt>Financeiro</dt>
            <dd>
              <FinanceBadge value={s.finance} />
            </dd>
            <dt>Contrato até</dt>
            <dd>{s.contract ? formatDate(s.contract.ends_on) : 'Sem contrato'}</dd>
            <dt>Recursos</dt>
            <dd>{catalog.length ? modulesSummary(catalog, s.modules ?? []) : (s.modules ?? []).join(', ')}</dd>
          </dl>
          {suspended && <p className="notice notice--warn">Escola suspensa: ninguém da escola consegue entrar até a reativação.</p>}
        </Card>
      </div>
      {editing && (
        <SchoolForm
          school={s}
          onClose={() => setEditing(false)}
          onSave={async (body) => {
            onChange(await schoolsApi.update(s.id, body))
            toast.success('Cadastro atualizado.')
          }}
        />
      )}
      {toggling && (
        <ConfirmDialog
          danger={!suspended}
          title={suspended ? 'Reativar escola' : 'Suspender escola'}
          message={
            suspended ? (
              <p>
                Direção, coordenação, professores e alunos de <strong className="strong">{s.name}</strong> voltam a entrar na hora. Os dados estão como
                ficaram na suspensão.
              </p>
            ) : (
              <p>
                Ninguém de <strong className="strong">{s.name}</strong> (direção, coordenação, professores e alunos) consegue entrar enquanto a escola
                estiver suspensa. Nenhum dado é apagado e a reativação devolve o acesso. A ação fica na auditoria.
              </p>
            )
          }
          confirmLabel={suspended ? 'Reativar' : 'Suspender'}
          busy={busy}
          onClose={() => setToggling(false)}
          onConfirm={() => void toggle()}
        />
      )}
    </div>
  )
}
