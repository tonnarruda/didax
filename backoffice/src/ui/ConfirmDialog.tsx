import { useState, type ReactNode } from 'react'
import { Button } from './Button'
import { Field } from './Field'
import { Modal } from './Modal'

/**
 * Confirmação de operação crítica (RNF-005). Com `reason`, exige o motivo,
 * que vai para a auditoria.
 */
export function ConfirmDialog({
  title, message, confirmLabel = 'Confirmar', danger, reason, busy, onConfirm, onClose,
}: {
  title: string
  message: ReactNode
  confirmLabel?: string
  danger?: boolean
  reason?: { label: string; required?: boolean }
  busy?: boolean
  onConfirm: (reason: string) => void
  onClose: () => void
}) {
  const [text, setText] = useState('')
  const blocked = !!reason?.required && !text.trim()
  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant={danger ? 'danger' : 'primary'} busy={busy} disabled={blocked} onClick={() => onConfirm(text.trim())}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <div className="stack">
        <div className="confirm__message">{message}</div>
        {reason && (
          <Field label={reason.label} required={reason.required}>
            <textarea className="input" rows={3} value={text} onChange={(e) => setText(e.target.value)} maxLength={500} />
          </Field>
        )}
      </div>
    </Modal>
  )
}
