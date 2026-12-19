import { useEffect } from 'react'

const APP_NAME = 'Didax'

/** Título da aba: "<título> · Didax". Ao sair da tela, volta ao anterior. */
export function useDocumentTitle(title) {
  useEffect(() => {
    const previous = document.title
    document.title = title ? `${title} · ${APP_NAME}` : APP_NAME
    return () => {
      document.title = previous
    }
  }, [title])
}
