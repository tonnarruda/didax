import AuthLayout from '../components/AuthLayout.jsx'

export default function UnknownHost() {
  return (
    <AuthLayout>
      <h1 className="login__title">Endereço não encontrado</h1>
      <p className="login__lead">Confira o endereço da escola. O login só abre no endereço certo.</p>
    </AuthLayout>
  )
}
