import { useEffect, useId, useState } from 'react'

import { searchSaeb } from '../api/saeb.js'
import { useSaebDescriptions } from '../hooks/useSaebDescriptions.js'
import { descriptorLabel, groupDescriptors, saebCycleGrade, saebUnavailableReason } from '../lib/saeb.js'
import SkillChip from './SkillChip.jsx'
import './QuestionEditor.css'
import './SaebField.css'

// A lista de uma disciplina e série é a mesma em todos os cartões da prova:
// busca uma vez por recorte e guarda a promessa.
const listCache = new Map()

function loadList(subject, grade) {
  const key = `${subject.trim().toLowerCase()}|${saebCycleGrade(grade)}`
  if (!listCache.has(key)) {
    const p = searchSaeb({ subject, grade }).then((res) => res?.items ?? [])
    p.catch(() => listCache.delete(key))
    listCache.set(key, p)
  }
  return listCache.get(key)
}

/**
 * Descritores do Saeb da questão (SPEC-022 SA-02). Escolha por lista, nunca
 * por código digitado: fora de Matemática o código é do Didax e o professor
 * não o conhece. A lista é da matriz que cobre a série (4º ano → 5º).
 */
export default function SaebField({ codes = [], onChange, subject = '', grade = '', label = 'Saeb', variant = 'card' }) {
  const modal = variant === 'modal'
  const labelId = useId()
  const [list, setList] = useState(null) // null: carregando
  const [failed, setFailed] = useState(false)
  const ready = Boolean(subject.trim() && grade.trim() && saebCycleGrade(grade))
  const descriptions = useSaebDescriptions(codes)

  useEffect(() => {
    if (!ready) {
      setList([])
      return undefined
    }
    let live = true
    setList(null)
    setFailed(false)
    loadList(subject, grade)
      .then((items) => { if (live) setList(items) })
      .catch(() => { if (live) { setList([]); setFailed(true) } })
    return () => { live = false }
  }, [ready, subject, grade])

  const options = (list ?? []).filter((d) => !codes.includes(d.code))
  const reason = failed ? '' : saebUnavailableReason({ subject, grade, count: list === null ? -1 : list.length })

  return (
    <div className={modal ? 'pe-field qm-wide saeb-field' : 'qedit__field saeb-field'}>
      {modal ? (
        <span className="pe-field__label" id={labelId}>
          {label} <span className="pe-field__opt">opcional</span>
        </span>
      ) : (
        <span className="qedit__label" id={labelId}>
          {label} <span className="qedit__hint">descritor da matriz alinhada à BNCC, opcional</span>
        </span>
      )}
      <div className="qedit__skills">
        {codes.map((code) => (
          <SkillChip key={code} code={code} description={descriptions[code]} className="qedit__skill saeb-chip">
            <button type="button" aria-label={`Remover ${code}`} onClick={() => onChange(codes.filter((c) => c !== code))}>×</button>
          </SkillChip>
        ))}
        {ready && list === null && <span className="qedit__hint">Carregando descritores…</span>}
        {ready && list !== null && options.length > 0 && (
          <select
            className={modal ? 'pe-select saeb-field__select' : 'qedit__select saeb-field__select'}
            aria-labelledby={labelId}
            value=""
            onChange={(e) => e.target.value && onChange([...codes, e.target.value])}
          >
            <option value="">{codes.length ? 'Adicionar outro descritor' : 'Escolher descritor'}</option>
            {groupDescriptors(options).map((group) => (
              <optgroup key={group.label} label={group.label}>
                {group.items.map((d) => <option key={d.code} value={d.code}>{descriptorLabel(d)}</option>)}
              </optgroup>
            ))}
          </select>
        )}
      </div>
      {failed && <p className="qedit__hint saeb-field__note">Não foi possível carregar os descritores. Feche e abra a questão para tentar de novo.</p>}
      {!failed && reason && list !== null && <p className="qedit__hint saeb-field__note">{reason}</p>}
    </div>
  )
}
