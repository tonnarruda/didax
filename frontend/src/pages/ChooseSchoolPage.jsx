import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'

import { useSession } from '../app/session.jsx'
import { AuthLayout } from '../components/auth/AuthLayout.jsx'
import { Banner, Button, Icon, PanelState } from '../components/ui'
import { describeError } from '../lib/errors.js'
import { roleLabel, safeReturnTo } from '../lib/session.js'
import './ChooseSchoolPage.css'

/** Escolher escola (SPEC-005 FR-79): só com mais de um vínculo; a troca também passa por aqui. */
export default function ChooseSchoolPage() {
  const session = useSession()
  const navigate = useNavigate()
  const returnTo = safeReturnTo(new URLSearchParams(useLocation().search).get('volta'))
  const [busy, setBusy] = useState(null)
  const [error, setError] = useState(null)

  if (session.status === 'loading') return <PanelState kind="loading" title="Abrindo o Didax" />
  if (session.status === 'anonymous') return <Navigate to="/entrar" replace />
  if (session.memberships.length === 1 && session.status === 'ready') return <Navigate to={returnTo} replace />

  const choose = async (schoolId) => {
    setBusy(schoolId)
    setError(null)
    try {
      await session.chooseSchool(schoolId)
      navigate(returnTo, { replace: true })
    } catch (err) {
      setError(describeError(err))
      setBusy(null)
    }
  }

  return (
    <AuthLayout title="Escolha a escola" subtitle={`Olá, ${session.user?.name ?? ''}. Você faz parte de mais de uma escola.`}>
      {error && <Banner tone={error.tone} title={error.title}>{error.message}</Banner>}
      <ul className="schools" aria-label="Suas escolas">
        {session.memberships.map((m) => {
          const name = session.schoolNames[m.schoolId]
          const current = m.schoolId === session.schoolId
          return (
            <li key={m.schoolId}>
              <button
                type="button"
                className="schools__item"
                onClick={() => choose(m.schoolId)}
                disabled={busy !== null}
                aria-current={current || undefined}
              >
                <span className="schools__text">
                  <span className="schools__name">{name ?? 'Carregando o nome…'}</span>
                  <span className="schools__role">
                    {roleLabel[m.role] ?? m.role}
                    {current && ' · escola atual'}
                  </span>
                </span>
                <Icon name="chevronRight" />
              </button>
            </li>
          )
        })}
      </ul>
      <div className="schools__out">
        <Button variant="ghost" icon="logout" onClick={() => session.logout()}>
          Sair
        </Button>
      </div>
    </AuthLayout>
  )
}
