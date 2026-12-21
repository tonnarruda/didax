import { Component, type ReactNode } from 'react'
import { ErrorState } from '@/ui'

/** Falha numa tela (ex.: relatório) não derruba o backoffice (RNF-004). */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false }
  static getDerivedStateFromError() {
    return { failed: true }
  }
  render() {
    if (this.state.failed) return <ErrorState title="Algo deu errado nesta tela" message="Recarregue a página. Se continuar, abra um chamado técnico." onRetry={() => location.reload()} />
    return this.props.children
  }
}
