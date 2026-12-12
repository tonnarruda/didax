import { Link } from 'react-router-dom'

import { IconAssessment, IconCorrections, IconLessonPlan, IconQuestionBank } from '../components/icons/Icons.jsx'
import { useAuth } from '../hooks/useAuth.jsx'

/** Atalhos do Início do app: o que o professor faz pelo celular. */
const ACTIONS = [
  { to: '/correcoes?fotografar=1', label: 'Corrigir por foto', desc: 'Fotografe as folhas com QR e a correção sai na hora.', Icon: IconCorrections, primary: true },
  { to: '/planos/novo', label: 'Novo plano de aula', desc: 'A IA monta o plano alinhado à BNCC.', Icon: IconLessonPlan },
  { to: '/avaliacoes/novo?gerar=1', label: 'Gerar prova', desc: 'Prova ou avaliação pronta com a IA.', Icon: IconAssessment },
  { to: '/banco-de-questoes', label: 'Banco de questões', desc: 'Consulte as questões da escola e as suas.', Icon: IconQuestionBank },
]

/** Início do app do professor: saudação e os quatro atalhos. */
export default function AppHome() {
  const { user } = useAuth()
  const first = (user?.display_name || user?.name || '').split(' ')[0]
  return (
    <div className="mapp-home">
      <h1 className="mapp-home__hello">{first ? `Olá, ${first}` : 'Olá'}</h1>
      <p className="mapp-home__sub">O que vamos fazer agora?</p>
      <ul className="mapp-home__actions">
        {ACTIONS.map(({ to, label, desc, Icon, primary }) => (
          <li key={to}>
            <Link to={to} className={`mapp-action${primary ? ' mapp-action--primary' : ''}`}>
              <Icon aria-hidden="true" className="mapp-action__icon" />
              <span className="mapp-action__text">
                <strong>{label}</strong>
                <span>{desc}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}
