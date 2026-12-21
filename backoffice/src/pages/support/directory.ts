import { useMemo } from 'react'
import { organizationsApi, type Organization } from '@/api/organizations'
import { schoolsApi, type School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

/** Usuário da escola (userViewResponse em backoffice.go). */
export interface SchoolUser {
  id: string
  name: string
  role: string
  login: string
  email?: string
  status: string
}

/**
 * GET /schools/{id}/users (permissão usuarios.ler). Fica aqui até a API de
 * escolas ganhar a chamada; ver relatório da entrega.
 */
export const schoolUsers = (schoolId: string) =>
  http.get<ItemList<SchoolUser>>(`/schools/${encodeURIComponent(schoolId)}/users`).then((r) => r.items ?? [])

/** Organizações e escolas para mostrar nomes e montar os seletores do chamado. */
export function useDirectory() {
  const canOrgs = useCan('organizacoes.ler')
  const orgs = useAsync<Organization[]>(() => (canOrgs ? organizationsApi.list().then((r) => r.items ?? []) : Promise.resolve([])), [canOrgs])
  const schools = useAsync<School[]>(() => (canOrgs ? schoolsApi.list() : Promise.resolve([])), [canOrgs])
  return useMemo(() => {
    const orgName = new Map((orgs.data ?? []).map((o) => [o.id, o.name]))
    const schoolName = new Map((schools.data ?? []).map((s) => [s.id, s.name]))
    return {
      orgs: orgs.data ?? [],
      schools: schools.data ?? [],
      orgName: (id: string) => (id ? orgName.get(id) ?? id : ''),
      schoolName: (id: string) => (id ? schoolName.get(id) ?? id : ''),
    }
  }, [orgs.data, schools.data])
}

export type Directory = ReturnType<typeof useDirectory>
