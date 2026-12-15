import { useEffect, useState } from 'react'

import { saebByCodes } from '../api/saeb.js'
import { createSkillDescriber } from '../lib/skillDescriptions.js'

// Um só descritor no app, como na BNCC: cache e agrupamento valem para todos os cartões.
const describe = createSkillDescriber((codes) => saebByCodes(codes))

/** Descrição de cada descritor do Saeb ({ código: descrição }), para tooltip. */
export function useSaebDescriptions(codes = [], enabled = true) {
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
