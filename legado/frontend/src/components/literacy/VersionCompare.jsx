import { useState } from 'react'

import { wordDiff } from '../../lib/literacy.js'

/**
 * Comparação entre versões (SPEC-023 RE-04): diferença palavra a palavra e a
 * tabela de critérios com o nível de cada versão e a evolução.
 */
export default function VersionCompare({ versions, results }) {
  const [from, setFrom] = useState(0)
  const [to, setTo] = useState(versions.length - 1)
  if (versions.length < 2) return null
  const a = versions[from]
  const b = versions[to]
  const diff = wordDiff(a.content, b.content)
  const ra = results.find((r) => r.version_id === a.id)
  const rb = results.find((r) => r.version_id === b.id)
  return (
    <section className="lit-compare" aria-label="Comparar versões">
      <div className="lit-crit__row">
        <label className="field lit-crit__name">
          <span className="field__label">De</span>
          <select className="select" value={from} onChange={(e) => setFrom(Number(e.target.value))}>
            {versions.map((v, i) => (
              <option key={v.id} value={i}>
                Versão {v.number}
              </option>
            ))}
          </select>
        </label>
        <label className="field lit-crit__name">
          <span className="field__label">Para</span>
          <select className="select" value={to} onChange={(e) => setTo(Number(e.target.value))}>
            {versions.map((v, i) => (
              <option key={v.id} value={i}>
                Versão {v.number}
              </option>
            ))}
          </select>
        </label>
      </div>
      {ra && rb && (
        <div className="lit-table-wrap">
          <table className="lit-table">
            <thead>
              <tr>
                <th scope="col">Critério</th>
                <th scope="col">Versão {a.number}</th>
                <th scope="col">Versão {b.number}</th>
                <th scope="col">Evolução</th>
              </tr>
            </thead>
            <tbody>
              {rb.final.criteria.map((c) => {
                const before = ra.final.criteria.find((x) => x.key === c.key)
                const levels = ['inicial', 'em_desenvolvimento', 'adequado', 'avancado']
                const delta = levels.indexOf(c.level_code) - levels.indexOf(before?.level_code)
                return (
                  <tr key={c.key}>
                    <th scope="row">{c.name}</th>
                    <td>{before?.level_label ?? '—'}</td>
                    <td>{c.level_label}</td>
                    <td>{delta > 0 ? '↑ melhorou' : delta < 0 ? '↓ piorou' : '= dificuldade persistente'}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      <p className="lit-text lit-diff" aria-label="Diferença entre as versões">
        {diff.map((p, i) =>
          p.type === 'same' ? (
            <span key={i}>{p.text}</span>
          ) : p.type === 'add' ? (
            <ins key={i} className="lit-ins">
              {p.text}
            </ins>
          ) : (
            <del key={i} className="lit-del">
              {p.text}
            </del>
          ),
        )}
      </p>
    </section>
  )
}
