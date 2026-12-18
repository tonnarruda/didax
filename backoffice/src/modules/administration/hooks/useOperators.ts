import { useAsync } from '@/hooks/useAsync'
import { administrationApi } from '../services/api'

/** Lista de administradores (GET /operators). */
export function useOperators() {
  return useAsync(() => administrationApi.listOperators(), [])
}
