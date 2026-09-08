import { Navigate, useLocation } from 'react-router-dom'

import { useAuth } from '../hooks/useAuth.jsx'
import { areaAllowedForRole, homePathForRole } from '../lib/session.js'

/** Exige sessão e impede trocar de papel pela URL. */
export default function RequireAuth({ children }) {
  const { user, ready } = useAuth()
  const location = useLocation()

  if (!ready) {
    return <div className="auth-boot" aria-busy="true" />
  }
  if (!user) {
    return <Navigate to="/entrar" replace state={{ from: location }} />
  }
  if (!areaAllowedForRole(user.role, location.pathname)) {
    return <Navigate to={homePathForRole(user.role)} replace />
  }
  return children
}
