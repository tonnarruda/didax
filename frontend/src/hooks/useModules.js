import { useCallback } from 'react'

import { hasModule as hasModuleIn } from '../lib/modules.js'
import { useAuth } from './useAuth.jsx'

/** Módulos ligados na escola da sessão (SPEC-022). */
export function useModules() {
  const { user } = useAuth()
  const hasModule = useCallback((module) => hasModuleIn(user, module), [user])
  return { modules: user?.modules, hasModule }
}
