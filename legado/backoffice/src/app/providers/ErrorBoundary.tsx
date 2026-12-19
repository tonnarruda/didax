import { Component, type ErrorInfo, type ReactNode } from 'react'
import { ErrorState } from '@/components'

/** Tratamento global de erros (Fase 1): falha de renderização não derruba o app. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state = { error: null as Error | null }

  static getDerivedStateFromError(error: Error) {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Erro não tratado no backoffice', error, info.componentStack)
  }

  render() {
    if (this.state.error) {
      return (
        <div className="content">
          <ErrorState title="Algo deu errado nesta tela" message="Recarregue a página. Se continuar, avise o time de tecnologia." onRetry={() => location.reload()} />
        </div>
      )
    }
    return this.props.children
  }
}
