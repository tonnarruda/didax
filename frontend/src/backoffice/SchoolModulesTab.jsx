import { useCallback, useEffect, useState } from 'react'

import { getSchoolModules, setSchoolModules } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { MODULES, MODULE_PACKAGES, hiddenOnDisable, modulesConfirm, packageOf, sortModules } from './format.js'

/**
 * Aba "Módulos" da escola (SPEC-022 MD-41): interruptores, atalhos de pacote
 * e confirmação ao desligar com o que fica oculto. Salva a lista inteira com
 * a versão lida: se outra pessoa salvou antes, recarrega em vez de
 * sobrescrever.
 */
export default function SchoolModulesTab({ school, onSaved }) {
  const confirm = useConfirm()
  const [data, setData] = useState(null)
  const [selected, setSelected] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    return getSchoolModules(school.id)
      .then((d) => {
        setData(d)
        setSelected(sortModules(d.modules))
      })
      .catch((err) => setError(err.message))
  }, [school.id])
  useEffect(() => {
    load()
  }, [load])

  if (error && !data)
    return (
      <p className="bo__alert" role="alert">
        {error}
      </p>
    )
  if (!data) return <p className="bo__muted">Carregando…</p>

  const current = sortModules(data.modules)
  const dirty = current.join(',') !== selected.join(',')
  const pkg = packageOf(selected, data.packages)

  const toggle = (id) => {
    setNotice('')
    setSelected((cur) => sortModules(cur.includes(id) ? cur.filter((m) => m !== id) : [...cur, id]))
  }
  const applyPackage = (id) => {
    setNotice('')
    setSelected(sortModules(data.packages[id] ?? []))
  }

  const save = async () => {
    const ask = modulesConfirm(school.name, current, selected, data.hidden, data.cache_seconds)
    if (ask && !(await confirm(ask))) return
    setBusy(true)
    setError('')
    try {
      const saved = await setSchoolModules(school.id, { modules: selected, version: data.version })
      setData(saved)
      setSelected(sortModules(saved.modules))
      setNotice('Módulos salvos.')
      onSaved?.()
    } catch (err) {
      if (err.status === 409) {
        await load()
        setError('Outra pessoa mudou os módulos desta escola. A tela foi atualizada: confira e salve de novo.')
      } else {
        setError(err.message)
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="bo__card bo__panel bo__modules">
      <div className="bo__panel-head">
        <h2 className="bo__panel-title">Módulos contratados</h2>
        <span className="bo__muted">{pkg ? `Pacote ${MODULE_PACKAGES.find((p) => p.id === pkg).label}` : 'Combinação própria'}</span>
      </div>
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <div className="bo__viewswitch bo__modules-packages" role="group" aria-label="Aplicar pacote">
        {MODULE_PACKAGES.map((p) => (
          <button
            key={p.id}
            type="button"
            className="bo__viewswitch-btn"
            aria-pressed={pkg === p.id}
            onClick={() => applyPackage(p.id)}
            disabled={busy}
          >
            {p.label}
          </button>
        ))}
      </div>
      <p className="field__hint">O Essencial (planos, avaliações, correções, turmas, relatórios e Tuco) vem sempre.</p>
      <ul className="bo__modules-list">
        {MODULES.map((m) => {
          const on = selected.includes(m.id)
          const turningOff = !on && current.includes(m.id)
          return (
            <li key={m.id} className="bo__modules-item">
              <label className="bo__check">
                <input type="checkbox" role="switch" checked={on} onChange={() => toggle(m.id)} disabled={busy} />
                <span>
                  <strong>{m.label}</strong>
                  <span className="bo__muted"> · {m.detail}</span>
                  {turningOff && <span className="bo__modules-warn">{hiddenOnDisable(m.id, data.hidden)}. Nada é apagado.</span>}
                </span>
              </label>
            </li>
          )
        })}
      </ul>
      <div className="bo__formactions">
        <button className="btn btn--primary" type="button" onClick={save} disabled={busy || !dirty}>
          {busy ? 'Salvando…' : 'Salvar módulos'}
        </button>
        {dirty && (
          <button className="btn btn--ghost" type="button" onClick={() => setSelected(current)} disabled={busy}>
            Desfazer
          </button>
        )}
      </div>
    </div>
  )
}
