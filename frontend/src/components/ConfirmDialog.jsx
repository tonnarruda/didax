import { Modal, Spinner } from './ui.jsx'

/**
 * Confirmação com o visual do app (no lugar do confirm() do navegador).
 * Ação destrutiva usa o botão vermelho.
 */
export default function ConfirmDialog({ title, message, confirmLabel = 'Confirmar', danger = false, busy = false, onConfirm, onCancel }) {
  return (
    <Modal
      title={title}
      onClose={() => !busy && onCancel()}
      footer={
        <>
          <button type="button" className="btn btn--ghost" disabled={busy} onClick={onCancel}>
            Cancelar
          </button>
          <button type="button" className={danger ? 'btn btn--danger' : 'btn btn--primary'} disabled={busy} onClick={onConfirm}>
            {busy ? <Spinner /> : null}
            {confirmLabel}
          </button>
        </>
      }
    >
      <p className="confirm-dialog__text">{message}</p>
    </Modal>
  )
}
