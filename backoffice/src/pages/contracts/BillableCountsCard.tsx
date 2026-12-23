import { useState } from 'react'
import { contractOpsApi, type BillableCount, type Contract, type ContractView } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, Modal, useToast } from '@/ui'
import { formatCents, formatDateTime, formatMonth, formatNumber } from '@/utils/format'

/**
 * Alunos faturáveis (DIDAX-COM-005 §3.1 e §3.2): a foto das matrículas ativas
 * de cada mês. A foto não muda o contrato sozinha: quando difere, o
 * operador aplica (vale da competência seguinte, com auditoria) ou mantém.
 * Reduzir exige a justificativa da escola.
 */
export function BillableCountsCard({ schoolId, contract: c, canEdit, onChanged }: { schoolId: string; contract: Contract; canEdit: boolean; onChanged: (v: ContractView) => void }) {
  const state = useAsync(() => contractOpsApi.billableCounts(schoolId), [schoolId])
  const [deciding, setDeciding] = useState<BillableCount | null>(null)
  if (c.mode !== 'por_aluno') return null
  return (
    <Card title="Alunos faturáveis" subtitle="Foto das matrículas ativas no início de cada mês. Só muda o contrato quando alguém aplica.">
      <Async state={state}>
        {(list) =>
          list.length === 0 ? (
            <p className="muted small">A primeira foto é tirada no início do próximo mês (ou na próxima hora, se o contrato já está vigente).</p>
          ) : (
            <DataTable
              rows={list}
              rowKey={(b) => b.id}
              pageSize={6}
              columns={[
                { key: 'period', header: 'Competência', primary: true, render: (b) => <span className="cell-title">{formatMonth(b.period)}</span> },
                { key: 'students', header: 'Ativos na foto', align: 'right', render: (b) => formatNumber(b.students) },
                { key: 'contract', header: 'No contrato', align: 'right', render: (b) => formatNumber(b.contract_students) },
                {
                  key: 'status', header: 'Situação',
                  render: (b) =>
                    b.decision === 'aplicada' ? (
                      <span className="cell-sub">Aplicada a partir de {formatMonth(b.applied_from)} · {b.decided_by}</span>
                    ) : b.decision === 'mantida' ? (
                      <span className="cell-sub">Contrato mantido · {b.decided_by}</span>
                    ) : b.pending ? (
                      <Badge tone="warn">{b.students > b.contract_students ? 'Acima do contrato' : 'Abaixo do contrato'}</Badge>
                    ) : (
                      <Badge tone="ok">Igual ao contrato</Badge>
                    ),
                },
                {
                  key: 'act', header: '',
                  render: (b) =>
                    canEdit && b.pending && b.contract_id === c.id ? (
                      <Button size="sm" onClick={() => setDeciding(b)}>
                        Decidir
                      </Button>
                    ) : null,
                },
              ]}
            />
          )
        }
      </Async>
      {deciding && (
        <DecideDialog
          count={deciding}
          contract={c}
          schoolId={schoolId}
          onClose={() => setDeciding(null)}
          onDone={(v) => {
            setDeciding(null)
            state.reload()
            onChanged(v)
          }}
        />
      )}
    </Card>
  )
}

function DecideDialog({ count: b, contract: c, schoolId, onClose, onDone }: { count: BillableCount; contract: Contract; schoolId: string; onClose: () => void; onDone: (v: ContractView) => void }) {
  const toast = useToast()
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState<'apply' | 'keep' | null>(null)
  const reduce = b.students < b.contract_students
  const monthly = Math.max(b.students * c.student_price_cents, c.minimum_cents)

  async function decide(apply: boolean) {
    setBusy(apply ? 'apply' : 'keep')
    try {
      const v = await contractOpsApi.decideBillableCount(schoolId, b.period, { apply, note: note.trim(), version: c.version })
      toast.success(apply ? 'Contagem aplicada ao contrato.' : 'Contrato mantido.')
      onDone(v)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(null)
    }
  }

  return (
    <Modal
      title={`Contagem de ${formatMonth(b.period)}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button busy={busy === 'keep'} disabled={!!busy} onClick={() => void decide(false)}>
            Manter {formatNumber(b.contract_students)} alunos
          </Button>
          <Button variant="primary" busy={busy === 'apply'} disabled={!!busy || (reduce && note.trim().length < 10)} onClick={() => void decide(true)}>
            Aplicar {formatNumber(b.students)} alunos
          </Button>
        </>
      }
    >
      <div className="stack">
        <p>
          A foto encontrou <strong>{formatNumber(b.students)}</strong> matrículas ativas; o contrato tem <strong>{formatNumber(b.contract_students)}</strong>.
          Aplicada, a mensalidade passa a {formatCents(monthly)} (mínimo do plano respeitado) a partir da competência seguinte, nas mensalidades ainda sem
          pagamento. O cliente precisa ser comunicado da alteração de preço.
        </p>
        <Field label={reduce ? 'Justificativa da escola (obrigatória para reduzir)' : 'Observação'} hint={`Foto tirada em ${formatDateTime(b.taken_at)}.`} wide>
          <textarea className="input" rows={3} maxLength={2000} value={note} onChange={(e) => setNote(e.target.value)} />
        </Field>
      </div>
    </Modal>
  )
}
