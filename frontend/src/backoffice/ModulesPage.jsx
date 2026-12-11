import { planCards, productName } from './format.js'
import { PageHead } from './Page.jsx'

/** Marca de item incluído no plano. */
function Check() {
  return (
    <svg className="bo__plan-check" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <path d="M3.5 8.4 6.6 11.4 12.5 4.8" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

/** Marca de item em desenvolvimento (ainda não existe no produto). */
function Clock() {
  return (
    <svg className="bo__plan-check bo__plan-check--soon" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <circle cx="8" cy="8" r="5.75" fill="none" stroke="currentColor" strokeWidth="1.4" />
      <path d="M8 5.2V8l1.9 1.3" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

/**
 * Módulos (SPEC-022, apresentação comercial de dez/2026): DIDAX Core, DIDAX
 * Gestão (tudo do Core, mais) e o Letramento, módulo adicional. Só leitura e
 * sem preço: a escola recebe o nível (e o Letramento) no cadastro, em
 * Escolas › Dados e módulos. Cada nível lista só o que acrescenta ao anterior.
 */
export default function ModulesPage() {
  const cards = planCards()
  return (
    <section className="bo-page">
      <PageHead
        title="Módulos"
        sub="O que cada solução inclui. Os da escola são escolhidos em Escolas › Dados e módulos; os preços, em Propostas › Tabela de preços."
      />
      <div className="bo__plans-panel">
        <h2 className="bo__plans-title">Uma plataforma completa para a evolução da escola.</h2>
        <p className="bo__plans-sub">Escolha a solução ideal para sua escola e amplie as possibilidades conforme suas necessidades.</p>
        <ul className="bo__plans" aria-label="Soluções">
          {cards.map((c) => {
            const soon = c.features.some((f) => f.soon)
            return (
              <li
                key={c.id}
                className="bo__plan"
                aria-labelledby={`plan-${c.id}`}
              >
                <h3 id={`plan-${c.id}`} className="bo__plan-name">
                  {productName(c.label)}
                </h3>
                {c.badge && <span className={`bo__plan-badge bo__plan-badge--${c.badge.tone}`}>{c.badge.label}</span>}
                <p className="bo__plan-tagline">{c.tagline}</p>
                <div className="bo__plan-body">
                  <p className="bo__plan-intro">{c.intro}</p>
                  <ul className="bo__plan-features">
                    {c.features.map((f) => (
                      <li key={f.label} className={f.soon ? 'bo__plan-soon' : undefined}>
                        {f.soon ? <Clock /> : <Check />}
                        <span>
                          {f.label}
                          {f.soon && <span className="bo__sr-only"> (em desenvolvimento)</span>}
                        </span>
                      </li>
                    ))}
                    {soon && (
                      <li className="bo__plan-soon bo__plan-legend" aria-hidden="true">
                        <Clock />
                        <span>Funcionalidades em desenvolvimento.</span>
                      </li>
                    )}
                  </ul>
                </div>
              </li>
            )
          })}
        </ul>
      </div>
    </section>
  )
}
