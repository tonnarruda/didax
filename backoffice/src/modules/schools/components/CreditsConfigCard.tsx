import { useState, type FormEvent } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { usePermission } from '@/permissions/RequirePermission'
import { useMutation } from '@/hooks/useMutation'
import { formatNumber } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { CreditsMode } from '../types'
import { CREDITS_MODE } from '../utils/labels'

const MODES: CreditsMode[] = ['sombra', 'ativo']

/**
 * Franquia mensal de créditos de IA e modo da escola (SPEC-018 CR-03). O
 * contrato grava esses números ao ser aplicado; aqui é o ajuste manual.
 * Gravação em PATCH /schools/{id}/credits, auditada no backend.
 */
export function CreditsConfigCard({
  schoolId,
  allowance,
  mode,
  onSaved,
}: {
  schoolId: string
  allowance: number
  mode: string
  onSaved: () => void
}) {
  const canEdit = usePermission('financeiro')
  const validMode = (MODES as string[]).includes(mode)
  const [monthly, setMonthly] = useState(String(allowance))
  const [nextMode, setNextMode] = useState<CreditsMode>(validMode ? (mode as CreditsMode) : 'sombra')
  const [error, setError] = useState<string>()
  const [confirm, setConfirm] = useState(false)

  const value = Number(monthly)
  const changes: string[] = []
  if (value !== allowance) changes.push(`Franquia mensal: ${formatNumber(allowance)} → ${formatNumber(value)} créditos`)
  if (nextMode !== mode) changes.push(`Modo: ${CREDITS_MODE[mode] ?? mode} → ${CREDITS_MODE[nextMode]}`)

  const save = useMutation(() => schoolsApi.setCredits(schoolId, value, nextMode), {
    success: 'Créditos da escola atualizados.',
    onDone: () => {
      setConfirm(false)
      onSaved()
    },
  })

  function review(e: FormEvent) {
    e.preventDefault()
    if (!/^\d+$/.test(monthly.trim())) return setError('Informe um número inteiro de créditos, zero ou mais.')
    setError(undefined)
    if (changes.length) setConfirm(true)
  }

  if (!canEdit) return null

  return (
    <Card title="Franquia e modo">
      <p className="muted" style={{ marginTop: 0 }}>
        O contrato grava estes números quando é aplicado. Use aqui para ajustar manualmente. A mudança fica na auditoria.
      </p>
      {!validMode && (
        <p className="notice" role="alert">
          O modo gravado ({mode || 'vazio'}) não é válido: a escola está sem bloqueio e não aceita contrato até ser corrigido. Escolha um modo e salve.
        </p>
      )}
      <form className="form-grid" aria-label="Franquia e modo de créditos" noValidate onSubmit={review}>
        <FormField label="Franquia mensal (créditos)" required error={error} hint="Total da escola por mês; a coordenação reparte entre os professores.">
          <input className="input" inputMode="numeric" value={monthly} onChange={(e) => setMonthly(e.target.value)} />
        </FormField>
        <FormField label="Modo" required hint="Sombra só registra o uso; Ativo bloqueia a IA quando o saldo acaba.">
          <select className="input" value={nextMode} onChange={(e) => setNextMode(e.target.value as CreditsMode)}>
            {MODES.map((m) => (
              <option key={m} value={m}>
                {CREDITS_MODE[m]}
              </option>
            ))}
          </select>
        </FormField>
        <div className="form-actions">
          <Button variant="primary" type="submit" disabled={changes.length === 0 && validMode}>
            Salvar
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={confirm}
        title="Alterar os créditos da escola"
        confirmLabel="Salvar e aplicar"
        busy={save.busy}
        onCancel={() => setConfirm(false)}
        onConfirm={() => void save.run()}
        message={
          <>
            <ul>
              {changes.map((c) => (
                <li key={c}>{c}</li>
              ))}
            </ul>
            {nextMode === 'ativo' && value === 0 && (
              <p className="notice" role="alert">
                Ativo com franquia zero: ninguém da escola consegue usar a IA até receber créditos.
              </p>
            )}
            {value !== allowance && <p className="muted">Mudar a franquia cancela uma redução agendada pelo contrato, se houver.</p>}
          </>
        }
      />
    </Card>
  )
}
