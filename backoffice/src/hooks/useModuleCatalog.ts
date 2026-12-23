import { modulesApi, type ModuleCatalog } from '@/api/modules'
import { useAsync } from './useAsync'

let cache: Promise<ModuleCatalog> | undefined

/** Catálogo de recursos (DIDAX-COM-004). Não muda sem deploy: lido uma vez por sessão. */
export function useModuleCatalog() {
  return useAsync(() => {
    cache ??= modulesApi.catalog().catch((e) => {
      cache = undefined
      throw e
    })
    return cache
  }, [])
}

/** Para os testes: esquece o catálogo lido. */
export function resetModuleCatalog() {
  cache = undefined
}
