import tucoPng from '/tuco.png'

import Logo from './Logo.jsx'
import { IconReports, IconSparkles, IconTypeAssessment, IconTypePlan } from './icons/Icons.jsx'
import './AuthLayout.css'

const FEATURES = [
  { Icon: IconTypePlan, text: 'Planos de aula alinhados à BNCC em minutos' },
  { Icon: IconTypeAssessment, text: 'Avaliações e correção com apoio da IA' },
  { Icon: IconReports, text: 'Desempenho de cada turma num só painel' },
]

/** Alturas (%) das colunas do mini gráfico "Desempenho da Turma". */
const BARS = [46, 62, 38, 70, 50, 58, 82, 66]

/** Links legais do rodapé: só aparecem quando a URL estiver configurada no build. */
const LEGAL = [
  { label: 'Termos de Uso', href: import.meta.env.VITE_TERMS_URL },
  { label: 'Privacidade', href: import.meta.env.VITE_PRIVACY_URL },
].filter((l) => l.href)

function CheckBadge() {
  return (
    <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
      <circle cx="8" cy="8" r="8" fill="currentColor" />
      <path d="M4.6 8.2l2.2 2.2 4.6-4.8" fill="none" stroke="#3a2a9e" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}

/**
 * Moldura das telas de entrada (login e convite): painel da marca à esquerda,
 * formulário à direita. Em telas estreitas o painel some e fica só o formulário.
 * A prévia do produto no painel é ilustração (aria-hidden), não dado real.
 */
export default function AuthLayout({ children }) {
  return (
    <div className="auth">
      <aside className="auth__brand" aria-hidden="true">
        <div className="auth__stage">
          <div className="auth__brand-copy">
            <span className="auth__eyebrow">
              <IconSparkles />
              Plataforma pedagógica com IA
            </span>
            <p className="auth__headline">
              Menos tempo com papelada,
              <br />
              mais tempo com seus alunos.
            </p>
            <p className="auth__sub">Planeje, avalie e acompanhe turmas em um só lugar.</p>

            <div className="auth__glass">
              <div className="auth__preview">
                <div className="auth__preview-col">
                  <div className="auth__chip">
                    <span className="auth__chip-row">
                      Plano BNCC • 94%
                      <CheckBadge />
                    </span>
                    <span className="auth__progress">
                      <span style={{ width: '94%' }} />
                    </span>
                  </div>
                  <div className="auth__chip">
                    <span className="auth__chip-row">Correção IA • Concluída</span>
                  </div>
                </div>
                <div className="auth__chip auth__chart">
                  <span className="auth__chip-row">Desempenho da Turma</span>
                  <span className="auth__bars">
                    {BARS.map((h, i) => (
                      <span key={i} style={{ height: `${h}%` }} />
                    ))}
                  </span>
                </div>
              </div>

              <ul className="auth__features">
                {FEATURES.map(({ Icon, text }) => (
                  <li key={text}>
                    <span className="auth__feature-icon">
                      <Icon />
                    </span>
                    {text}
                  </li>
                ))}
              </ul>
            </div>
          </div>
          <img className="auth__tuco" src={tucoPng} alt="" width={574} height={720} />
        </div>
      </aside>

      <main className="auth__main">
        <div className="auth__panel">
          <Logo />
          {children}
        </div>
        <p className="auth__footer">
          <span>© {new Date().getFullYear()} Didax</span>
          {LEGAL.map((l) => (
            <a key={l.label} href={l.href} target="_blank" rel="noreferrer">
              {l.label}
            </a>
          ))}
        </p>
      </main>
    </div>
  )
}
