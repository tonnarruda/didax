import tucoPng from '/tuco.png'

import Logo from './Logo.jsx'
import { IconReports, IconTypeAssessment, IconTypePlan } from './icons/Icons.jsx'
import './AuthLayout.css'

const FEATURES = [
  { Icon: IconTypePlan, text: 'Planos de aula alinhados à BNCC em minutos' },
  { Icon: IconTypeAssessment, text: 'Avaliações e correção com apoio da IA' },
  { Icon: IconReports, text: 'Desempenho de cada turma num só painel' },
]

/**
 * Moldura das telas de entrada (login e convite): painel da marca à esquerda,
 * formulário à direita. Em telas estreitas o painel some e fica só o formulário.
 */
export default function AuthLayout({ children }) {
  return (
    <div className="auth">
      <aside className="auth__brand" aria-hidden="true">
        <div className="auth__brand-copy">
          <span className="auth__eyebrow">Plataforma pedagógica com IA</span>
          <p className="auth__headline">
            Menos tempo com papelada, mais tempo com seus alunos.
          </p>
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
        <img className="auth__tuco" src={tucoPng} alt="" width={574} height={720} />
      </aside>

      <main className="auth__main">
        <div className="auth__panel">
          <Logo />
          {children}
        </div>
        <p className="auth__footer">© {new Date().getFullYear()} Didax</p>
      </main>
    </div>
  )
}
