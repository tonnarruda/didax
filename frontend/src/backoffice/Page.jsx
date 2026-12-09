import { useSearchParams } from 'react-router-dom'

import { Tabs as SharedTabs } from '../components/Tabs.jsx'

/**
 * Cabeçalho de página do backoffice, no ritmo das telas do app (título 20px,
 * frase curta abaixo, ações à direita). Uma ação principal no máximo.
 */
export function PageHead({ title, sub, actions, children }) {
  return (
    <header className="bo-head">
      <div className="bo-head__text">
        <h1 className="bo-head__title">{title}</h1>
        {sub && <p className="bo-head__sub">{sub}</p>}
        {children}
      </div>
      {actions && <div className="bo-head__actions">{actions}</div>}
    </header>
  )
}

/**
 * Aba ativa na URL (?aba=), para link e recarga abrirem a mesma. A primeira
 * aba é a padrão e não aparece na URL.
 */
export function useTabParam(tabs) {
  const [params, setParams] = useSearchParams()
  const wanted = params.get('aba')
  const active = tabs.some((t) => t.id === wanted) ? wanted : tabs[0].id
  const setActive = (id) => setParams(id === tabs[0].id ? {} : { aba: id }, { replace: true })
  return [active, setActive]
}

/** Abas do Didax (components/Tabs.jsx) com o painel ligado por ARIA. */
export function PageTabs({ tabs, active, onChange, idPrefix, label }) {
  return <SharedTabs tabs={tabs} active={active} onChange={onChange} idPrefix={idPrefix} label={label} />
}

export function TabBody({ idPrefix, id, children }) {
  return (
    <div className="bo-tabbody" role="tabpanel" id={`${idPrefix}-panel-${id}`} aria-labelledby={`${idPrefix}-tab-${id}`}>
      {children}
    </div>
  )
}
