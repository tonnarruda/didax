import { useEffect, useState } from 'react'

import { bnccSkillsByCodes } from '../api/lessonPlans.js'
import { createSkillDescriber } from '../lib/skillDescriptions.js'

// Um só descritor no app: o cache e o agrupamento valem para todos os cartões.
const describe = createSkillDescriber((codes) => bnccSkillsByCodes(codes))

/** Descrição oficial de cada código BNCC ({ código: descrição }), para tooltip. */
export function useSkillDescriptions(codes = [], enabled = true) {
  const key = enabled ? [...new Set(codes.filter(Boolean))].sort().join(',') : ''
  const [descriptions, setDescriptions] = useState({})
  useEffect(() => {
    if (!key) return undefined
    let live = true
    describe(key.split(',')).then((found) => {
      if (live) setDescriptions(found)
    })
    return () => {
      live = false
    }
  }, [key])
  return descriptions
}
