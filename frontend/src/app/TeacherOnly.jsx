import { useAuth } from '../hooks/useAuth.jsx'

/**
 * Quem entra no app sem ser professor (coordenação, direção, aluno,
 * responsável): o app é só do professor; o resto do Didax segue no navegador.
 */
export default function TeacherOnly() {
  const { logout } = useAuth()
  return (
    <div className="mapp-only">
      <img className="mapp__logo" src="/didax-logo.png" alt="Didax" />
      <h1>O app do Didax é para professores</h1>
      <p>Para a sua conta, use o Didax pelo navegador, no computador ou no celular.</p>
      <button type="button" className="btn btn--primary" onClick={() => logout()}>Sair e entrar com outra conta</button>
    </div>
  )
}
