import { Navigate, useLocation } from 'react-router-dom'

import { useAuth } from '../hooks/useAuth.jsx'
import TeacherOnly from './TeacherOnly.jsx'

/** Rotas do app: sem sessão vai ao login; outro papel vê TeacherOnly. */
export default function RequireTeacher({ children }) {
  const { user, ready } = useAuth()
  const location = useLocation()
  if (!ready) return <div className="auth-boot" aria-busy="true" />
  if (!user) return <Navigate to="/login" replace state={{ from: location }} />
  if (user.role !== 'professor') return <TeacherOnly />
  return children
}
