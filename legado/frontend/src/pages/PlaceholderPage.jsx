import { Link } from 'react-router-dom'

/**
 * Rota de módulo que ainda não existe.
 *
 * Existe para o menu lateral funcionar inteiro: clicar em "Avaliações" e cair
 * numa tela em branco é pior que cair numa tela que diz o que está acontecendo.
 */
export default function PlaceholderPage({ title }) {
  return (
    <div className="placeholder">
      <h1 className="placeholder__title">{title}</h1>
      <p className="placeholder__text">
        Este módulo ainda não foi implementado. O backend hoje cobre o módulo
        Plano de Aula (PRD-002).
      </p>
      <Link to="/planos" className="btn btn--primary">
        Ir para Planos de Aula
      </Link>
    </div>
  )
}
