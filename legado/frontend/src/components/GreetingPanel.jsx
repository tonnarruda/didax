import { acoesRapidas } from '../data/mock.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { greetingFor } from '../lib/format.js'
import { filterByModule } from '../lib/modules.js'
import './GreetingPanel.css'

/** 6.3 Saudação — varia conforme o horário. */
function saudacao(hora = new Date().getHours()) {
  if (hora < 12) return 'Bom dia'
  if (hora < 18) return 'Boa tarde'
  return 'Boa noite'
}

/**
 * Cartão de boas-vindas da home. O professor recebe as ações rápidas; o
 * coordenador e o aluno passam actions={[]} e um subtitle do papel, e o cartão
 * fica só com a saudação (a home deles já tem atalhos nos indicadores).
 */
export default function GreetingPanel({
  onAction = () => {},
  subtitle = 'Pronto para transformar sua aula de hoje?',
  actions = acoesRapidas,
}) {
  const { user } = useAuth()
  // Respeita o nome de exibição das configurações (o perfil, perto do "Sair",
  // fica com o nome do backoffice).
  const nome = greetingFor(user)
  // Atalho de módulo desligado some (SPEC-022 MD-34).
  const visible = filterByModule(actions, user)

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

export { saudacao }
