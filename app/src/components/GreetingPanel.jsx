import { IconBrain, IconTypeAssessment, IconTypeMaterial, IconTypePlan } from './icons/Icons.jsx'
import { greetingName } from '../lib/session.js'
import './GreetingPanel.css'

const acoesRapidas = [
  { id: 'criar-plano', label: ['Criar plano de aula', 'com IA'], Icon: IconTypePlan, tone: 'violet' },
  { id: 'gerar-avaliacao', label: ['Gerar avaliação', 'personalizada'], Icon: IconTypeAssessment, tone: 'teal' },
  { id: 'criar-slides', label: ['Criar slides', 'inteligentes'], Icon: IconTypeMaterial, tone: 'amber', module: 'gestao' },
  { id: 'explorar', label: ['Explorar', 'conteúdos'], Icon: IconBrain, tone: 'pink' },
]

/**
 * Cartão de boas-vindas da home. O professor recebe as ações rápidas; o
 * coordenador e o aluno passam actions={[]} e um subtitle do papel.
 */
export default function GreetingPanel({
  name = '',
  onAction = () => {},
  subtitle = 'Pronto para transformar sua aula de hoje?',
  actions = acoesRapidas,
  modules = [],
}) {
  const nome = greetingName(name)
  const enabled = new Set(modules)
  const visible = actions.filter((item) => !item.module || enabled.has(item.module))

  return (
    <section className="card greeting">
      <h1 className="greeting__title">
        {nome ? `Olá, ${nome}!` : 'Olá!'} <span aria-hidden="true">👋</span>
      </h1>
      <p className="greeting__subtitle">{subtitle}</p>

      {visible.length > 0 && (
        <>
          <h2 className="greeting__question">O que você deseja fazer hoje?</h2>
          <div className="quick-actions">
            {visible.map(({ id, label, Icon, tone }) => (
              <button
                key={id}
                type="button"
                className="quick-action"
                onClick={() => onAction(id)}
                title={label.join(' ')}
              >
                <span className={`quick-action__tile quick-action__tile--${tone}`}>
                  <Icon />
                </span>
                <span className="quick-action__label">
                  {label.map((linha) => (
                    <span key={linha}>{linha}</span>
                  ))}
                </span>
              </button>
            ))}
          </div>
        </>
      )}

      <span className="greeting__glow" aria-hidden="true" />
    </section>
  )
}
