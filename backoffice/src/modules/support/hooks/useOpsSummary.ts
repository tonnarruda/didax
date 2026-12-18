import { useAsync } from '@/hooks/useAsync'
import { supportApi } from '../services/api'

/** Resumo de saúde e falhas na janela (GET /ops/summary). */
export function useOpsSummary(hours: number) {
  return useAsync(() => supportApi.summary(hours), [hours])
}
