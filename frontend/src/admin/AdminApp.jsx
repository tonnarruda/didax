import { useCallback, useEffect, useRef, useState } from 'react'

import { operatorLogout, viewAs } from '../api/admin.js'
import { onSessionLost, setSessionRenewer } from '../api/client.js'
import { Spinner } from '../components/ui.jsx'
import { clearOperator, getOperator, getView, saveLastSchool, saveView, viewLabel } from '../lib/adminSession.js'
import AdminBar from './AdminBar.jsx'
import AdminHome from './AdminHome.jsx'
import AdminLogin from './AdminLogin.jsx'
import { useSchools } from './useSchools.js'
import './Admin.css'

/** Recarrega a página: nada que o app guardou em memória passa de uma visão para outra. */
function restart(view) {
  if (view) saveLastSchool(view.schoolId)
  saveView(view)
  window.location.assign('/')
}

/**
 * admin.didaxedu.app: o operador entra, escolhe a escola e o papel e usa o
 * app assim. As telas são as mesmas da escola; daqui só vêm a página inicial e
 * a faixa do topo.
 *
 * @param {{ renderApp: (props: { onLogout: () => void }) => React.ReactNode }} props
 */
export default function AdminApp({ renderApp }) {
  const [operator, setOperator] = useState(() => getOperator())
  const [view, setView] = useState(getView)
  const [notice, setNotice] = useState('')

  const expired = useCallback(() => {
    clearOperator()
    setNotice('Sua sessão expirou. Entre de novo para continuar.')
    setOperator(null)
  }, [])

  const schools = useSchools(expired)

  const unavailable = useCallback((message) => {
    saveView(null)
    setNotice(message)
    setView(null)
  }, [])

  const leave = useCallback(async () => {
    await operatorLogout()
    restart(null)
  }, [])

  if (!operator) {
    return (
      <AdminLogin
        notice={notice}
        onEnter={(s) => {
          setNotice('')
          setOperator(s)
        }}
      />
    )
  }
  if (!view) {
    return <AdminHome operator={operator.operator} schools={schools} notice={notice} onOpen={restart} onLeave={leave} />
  }
  return <AdminView view={view} schools={schools} renderApp={renderApp} onExpired={expired} onUnavailable={unavailable} onLeave={leave} />
}

function AdminView({ view, schools, renderApp, onExpired, onUnavailable, onLeave }) {
  const [state, setState] = useState('loading')
  const first = useRef(null)

  const fail = useCallback(
    (err) => {
      if (err?.status === 401) onExpired()
      else if (err?.code === 'school_suspended') onUnavailable(`${view.schoolName} está suspensa. Reative a escola no backoffice para abrir.`)
      else if (err?.status >= 400 && err.status < 500) onUnavailable(`Não foi possível abrir ${view.schoolName} como ${viewLabel(view.role)}: ${err.userMessage}`)
      else setState('error')
    },
    [onExpired, onUnavailable, view],
  )

  const open = useCallback(() => {
    let cancelled = false
    setState('loading')
    viewAs(view.schoolId, view.role)
      .then((data) => {
        if (cancelled) return
        // A sessão já aberta serve ao boot do app; depois, cada renovação pede outra.
        first.current = data
        setSessionRenewer(async () => {
          const ready = first.current
          first.current = null
          return ready ?? viewAs(view.schoolId, view.role)
        })
        setState('ready')
      })
      .catch((err) => !cancelled && fail(err))
    return () => {
      cancelled = true
      setSessionRenewer(null)
    }
  }, [view, fail])

  useEffect(open, [open])

  // Sessão recusada no meio do uso: volta ao login ou à página inicial, não ao login da escola.
  useEffect(
    () => onSessionLost((code) => fail({ code, status: getOperator() ? 403 : 401, userMessage: 'o acesso foi encerrado.' })),
    [fail],
  )

  if (state === 'loading') {
    return (
      <div className="admin-wait">
        <Spinner label={`Abrindo ${view.schoolName}`} />
      </div>
    )
  }
  if (state === 'error') {
    return (
      <div className="admin-wait">
        <p role="alert">Não foi possível abrir agora. Confira a conexão e tente de novo.</p>
        <div className="admin-wait__actions">
          <button type="button" className="btn btn--ghost" onClick={() => restart(null)}>Voltar ao início</button>
          <button type="button" className="btn btn--primary" onClick={open}>Tentar de novo</button>
        </div>
      </div>
    )
  }
  return (
    <div className="admin-view">
      <AdminBar view={view} schools={schools} onHome={() => restart(null)} onChange={restart} onLeave={onLeave} />
      {renderApp({ onLogout: () => restart(null) })}
    </div>
  )
}
