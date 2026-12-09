import { planCards } from './format.js'
import { PageHead } from './Page.jsx'

/** Marca de item incluído no plano. */
function Check() {
  return (
    <svg className="bo__plan-check" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      <circle cx="8" cy="8" r="7.25" fill="none" stroke="currentColor" strokeWidth="1.5" />
      <path d="M5 8.2 7.1 10.3 11 6.1" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

/**
 * Módulos (SPEC-022): o que cada nível inclui, do menor para o maior, e a
 * o Letramento, vendido à parte. Só leitura e sem preço: a escola recebe o
 * nível (e a Fluência) no cadastro, em Escolas › Dados da escola. Cada nível
 * lista só o que acrescenta ao anterior.
 */
export default function ModulesPage() {
  const cards = planCards()
  return (
    <section className="bo-page">
      <PageHead
        title="Módulos"
        sub="Cada nível traz tudo dos anteriores. O Letramento é vendido à parte e combina com qualquer nível. Os da escola são escolhidos em Escolas › Dados e módulos."
      />
      <ul className="bo__plans" aria-label="Módulos">
        {cards.map((c) => (
          <li key={c.id} className={c.addon ? 'bo__plan bo__plan--addon' : 'bo__plan'} aria-labelledby={`plan-${c.id}`}>
            <div className="bo__plan-head">
              <h2 id={`plan-${c.id}`} className="bo__plan-name">
                {c.label}
              </h2>
              {c.addon && <span className="bo__plan-badge">Vendido à parte</span>}
            </div>
            <p className="bo__plan-tagline">{c.tagline}</p>
            <p className="bo__plan-intro">{c.intro}</p>
            <ul className="bo__plan-features">
              {c.features.map((f) => (
                <li key={f.label} className={f.soon ? 'bo__plan-soon' : undefined}>
                  <Check />
                  <span>
                    {f.label}
                    {f.soon && <span className="bo__plan-soon-tag">Em breve</span>}
                  </span>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
    </section>
  )
}
