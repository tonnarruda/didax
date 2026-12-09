import { planCards } from './format.js'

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
 * Fluência Leitora, vendida à parte. Só leitura e sem preço: a escola recebe o
 * nível (e a Fluência) no cadastro, em Escolas › Dados da escola. Cada nível
 * lista só o que acrescenta ao anterior.
 */
export default function ModulesPage() {
  const cards = planCards()
  return (
    <section>
      <div className="bo__titlebar">
        <div>
          <h1 className="bo__title">Módulos</h1>
          <p className="bo__subtitle">Cada nível traz tudo dos anteriores. A Fluência Leitora é vendida à parte e combina com qualquer nível. Os da escola são escolhidos no cadastro dela, em Escolas › Dados da escola.</p>
        </div>
      </div>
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
                <li key={f}>
                  <Check />
                  <span>{f}</span>
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
    </section>
  )
}
