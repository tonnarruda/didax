export { ConfirmProvider, useConfirm } from '../components/Confirm.jsx'

/** Dica própria (no lugar do title do navegador). Aparece no hover e no foco. */
export function Tip({ label, children }) {
  return (
    <span className="bo__tip" data-tip={label}>
      {children}
    </span>
  )
}
