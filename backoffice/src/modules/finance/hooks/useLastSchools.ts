import { useEffect, useState } from 'react'
import type { AISpend } from '../types'

/**
 * Lista de escolas para o filtro. Com uma escola filtrada, /ai/spend devolve
 * só ela; guardamos a última lista completa para o filtro não encolher.
 */
export function useLastSchools(d: AISpend | undefined): { school_id: string; school_name: string }[] {
  const [list, setList] = useState<{ school_id: string; school_name: string }[]>([])
  useEffect(() => {
    if (d && !d.school_id) setList(d.schools.map((s) => ({ school_id: s.school_id, school_name: s.school_name })))
  }, [d])
  return list
}
