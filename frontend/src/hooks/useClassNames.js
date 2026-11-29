import { useEffect, useState } from 'react'

import { classListLabel, loadClassesCache } from '../lib/format.js'

/**
 * Nomes das turmas para as listas (planos, avaliações, materiais, fluência).
 *
 * O AppShell já carrega o cache de turmas, mas em paralelo com a lista da tela:
 * se a lista chega antes, nada redesenha e o ID cru fica visível. Aqui a tela
 * pede as turmas e redesenha quando os nomes chegam.
 *
 * Devolve uma função ids → "5º A, 5º B" (ou null), que ignora ID sem nome.
 */
export function useClassNames() {
  const [, setLoaded] = useState(0)
  useEffect(() => {
    const controller = new AbortController()
    loadClassesCache(controller.signal)
      .then(() => setLoaded((n) => n + 1))
      .catch(() => {})
    return () => controller.abort()
  }, [])
  return classListLabel
}
