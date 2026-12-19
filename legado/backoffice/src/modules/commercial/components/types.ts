import type { ContractView } from '../types'

/** Ação com controle de versão (ver hooks/useContractAction). */
export type RunAction = <R>(fn: () => Promise<R>, success?: string, onError?: (e: unknown) => void) => Promise<R | undefined>

export interface ContractFormProps {
  view: ContractView
  run: RunAction
  busy: boolean
  onSaved: (v: ContractView) => void
  onCancel: () => void
}
