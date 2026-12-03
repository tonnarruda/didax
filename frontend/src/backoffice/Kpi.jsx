/** Cartão de indicador do backoffice (painel, saúde do sistema). */
export default function Kpi({ label, value, sub, testid }) {
  return (
    <div className="bo__kpi bo__kpi--tile" data-testid={testid}>
      <span className="bo__kpi-label">{label}</span>
      <span className="bo__kpi-value">{value}</span>
      {sub && <span className="bo__kpi-sub">{sub}</span>}
    </div>
  )
}
