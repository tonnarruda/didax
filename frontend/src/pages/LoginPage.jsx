import { useEffect, useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { login, logout } from '../api/auth.js'
import { ErrorCode } from '../api/client.js'
import { fetchSchoolBySlug } from '../api/schoolAddress.js'
import AuthLayout from '../components/AuthLayout.jsx'
import { IconAlert, IconEye, IconEyeOff } from '../components/icons/Icons.jsx'
import { useAuth } from '../hooks/useAuth.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { areaAllowedForRole, homePathForRole } from '../lib/session.js'
import { loginErrorMessage } from '../lib/loginError.js'
import { FROM_OTHER_SCHOOL, rightSchoolAddress, schoolSlugFromHost } from '../lib/schoolAddress.js'
import '../components/ui.css'
import './LoginPage.css'

function IconInfo() {
  return (
    <svg viewBox="0 0 20 20" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
      <circle cx="10" cy="10" r="7.5" />
      <path d="M10 9v4.5M10 6.5v.01" strokeLinecap="round" />
    </svg>
  )
}

/** Login de demonstração pré-preenchido só no build de desenvolvimento (SPEC-015 LG-04). */
const SHOW_DEMO = import.meta.env.DEV === true

/** Tela de entrada. Papel e tenant vêm do diretório, não da URL. */
/** Motivos de sessão encerrada pelo servidor que o login explica (SPEC-022). */
const SESSION_LOST_NOTICES = new Set(['school_suspended', 'guardian_portal_unavailable'])

/**
 * Escola dona do endereço: { name } quando existe, { missing: true } quando o
 * endereço não é de nenhuma. Falha de rede não tranca o login: a tela fica sem
 * o nome.
 */
function useAddressSchool() {
  const [school, setSchool] = useState({})
  useEffect(() => {
    const slug = schoolSlugFromHost(window.location.hostname)
    if (!slug) return undefined
    const controller = new AbortController()
    fetchSchoolBySlug(slug, controller.signal)
      .then((data) => setSchool({ name: data.name }))
      .catch((err) => {
        if (err?.code === ErrorCode.notFound) setSchool({ missing: true })
      })
    return () => controller.abort()
  }, [])
  return school
}

export default function LoginPage() {
  useDocumentTitle('Entrar')
  const { user, ready, refreshUser, lostReason } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const params = new URLSearchParams(location.search)
  const fromInvite = params.get('convite') === 'ok'
  const fromOtherSchool = params.has(FROM_OTHER_SCHOOL)
  const school = useAddressSchool()
  const [email, setEmail] = useState(
    () => location.state?.login ?? (SHOW_DEMO && !fromInvite ? 'ana@escola.didax' : ''),
  )
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showPassword, setShowPassword] = useState(false)

  // Para onde ir depois do login: a página de origem, se o papel pode estar
  // nela; senão a home do papel. Os dois caminhos usam a mesma regra: o
  // refreshUser() re-renderiza esta tela já com o usuário, e o ramo abaixo
  // mandava para a home antes de o navigate(dest) valer (o aluno vindo do QR
  // Code do quiz caía em /aluno em vez de voltar para /jogar).
  const destFor = (role) => {
    const from = location.state?.from
    return from && areaAllowedForRole(role, from.pathname)
      ? `${from.pathname}${from.search ?? ''}`
      : homePathForRole(role)
  }

  if (!ready) return null
  if (user) {
    return <Navigate to={destFor(user.role)} replace />
  }

  const submit = async (event) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const data = await login(email, password)
      // Entrou pelo endereço de outra escola: a sessão daqui acaba, e a pessoa
      // entra de novo no endereço da sua (o cookie não passa de um para o outro).
      const right = rightSchoolAddress(window.location.hostname, data.user.school_url)
      if (right) {
        await logout().catch(() => {})
        window.location.replace(right)
        return
      }
      refreshUser()
      navigate(destFor(data.user.role), { replace: true })
    } catch (err) {
      setError(loginErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  if (school.missing) {
    return (
      <AuthLayout>
        <div className="login__form" data-testid="school-missing">
          <h1 className="login__title">Escola não encontrada</h1>
          <p className="login__lead">Confira o endereço que você recebeu ou fale com a coordenação da sua escola.</p>
        </div>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout>
      <form className="login__form" onSubmit={submit}>
        <h1 className="login__title">{school.name ? `Entrar · ${school.name}` : 'Entrar no Didax'}</h1>
        <p className="login__lead">Acesse com o e-mail ou usuário fornecido pela sua escola.</p>
        {fromInvite && (
          <p className="login__notice" role="status">
            Senha criada. Agora entre com seu login e a nova senha.
          </p>
        )}
        {fromOtherSchool && !error && (
          <p className="login__notice" role="status">
            Este é o endereço da sua escola. Entre de novo por aqui e use sempre este link.
          </p>
        )}
        {!error && SESSION_LOST_NOTICES.has(lostReason) && (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{loginErrorMessage({ code: lostReason })}</span>
          </p>
        )}
        {error && (
          <p className="login__error" role="alert">
            <IconAlert aria-hidden="true" />
            <span>{error}</span>
          </p>
        )}
        <label className="login__field" htmlFor="login-email">
          E-mail ou usuário
          <input
            id="login-email"
            type="text"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            autoComplete="username"
            placeholder="seu.nome@escola.com.br"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </label>
        <div className="login__field">
          <label htmlFor="login-password">Senha</label>
          <div className="login__password">
            <input
              id="login-password"
              type={showPassword ? 'text' : 'password'}
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
            <button
              type="button"
              className="login__reveal"
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? 'Ocultar senha' : 'Mostrar senha'}
              aria-pressed={showPassword}
            >
              {showPassword ? <IconEyeOff /> : <IconEye />}
            </button>
          </div>
        </div>
        <button className="btn btn--primary login__submit" type="submit" disabled={busy}>
          {busy && <span className="login__spinner" aria-hidden="true" />}
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
        <p className="login__help">
          <IconInfo />
          <span>Não recebeu o acesso? Fale com a coordenação da sua escola.</span>
        </p>
      </form>
    </AuthLayout>
  )
}
