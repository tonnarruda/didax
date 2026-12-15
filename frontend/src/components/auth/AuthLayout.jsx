import './AuthLayout.css'

/** Moldura das telas fora da sessão (entrar, convite, escolher escola): logo e um cartão. */
export function AuthLayout({ title, subtitle, children, footer }) {
  return (
    <div className="auth">
      <main className="auth__main">
        <img className="auth__logo" src="/didax-logo.png" alt="Didax" width="160" height="48" />
        <section className="auth__card" aria-labelledby="auth-title">
          <header className="auth__head">
            <h1 id="auth-title" className="auth__title">
              {title}
            </h1>
            {subtitle && <p className="auth__subtitle">{subtitle}</p>}
          </header>
          {children}
        </section>
        {footer && <p className="auth__footer">{footer}</p>}
      </main>
    </div>
  )
}
