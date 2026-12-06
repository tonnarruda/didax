import { Tabs as SharedTabs } from '../components/Tabs.jsx'

/**
 * Barra de página do backoffice: abas à esquerda (com ícone e contagem) e
 * ações à direita, na mesma linha. Usada no Painel e em Créditos de IA.
 */
export function PageBar({ children, actions }) {
  return (
    <div className="bo__pagebar">
      {children}
      {actions && <div className="bo__pagebar-actions">{actions}</div>}
    </div>
  )
}

/**
 * As abas do Didax (components/Tabs.jsx) dentro da barra de página: a linha
 * de baixo é a da barra, então as abas vêm sem a delas.
 */
export function Tabs(props) {
  return <SharedTabs {...props} className="tabs--flush" />
}

export function TabPanel({ idPrefix, id, children }) {
  return (
    <div className="bo__tabpanel" role="tabpanel" id={`${idPrefix}-panel-${id}`} aria-labelledby={`${idPrefix}-tab-${id}`}>
      {children}
    </div>
  )
}
