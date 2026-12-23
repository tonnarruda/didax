import { http } from '@/services/http'

/**
 * Recursos que a escola contrata (DIDAX-COM-004). O catálogo vem do backend
 * (school.Catalog): cada recurso tem o seu bloqueio no código, então a tela
 * só combina, nunca cria recurso.
 */
export type ModuleGroup = 'core' | 'gestao' | 'letramento'

export interface CatalogItem {
  key: string
  group: ModuleGroup
  label: string
  description: string
  requires: string[] | null
}

export interface ModuleCatalog {
  catalog: CatalogItem[]
  groups: { key: ModuleGroup; label: string }[]
}

export const modulesApi = {
  catalog: () => http.get<ModuleCatalog>('/module-catalog'),
}
