import { useCallback, useEffect, useRef, useState } from 'react'

import { operatorLogout, viewAs } from '../api/admin.js'
import { onSessionLost, setSessionRenewer } from '../api/client.js'
import { Spinner } from '../components/ui.jsx'
import { clearOperator, getOperator, getView, saveView } from '../lib/adminSession.js'
import AdminBar from './AdminBar.jsx'
import AdminLogin from './AdminLogin.jsx'
import AdminPicker from './AdminPicker.jsx'
import './Admin.css'

/** Recarrega a página: nada que o app guardou em memória passa de uma pessoa para outra. */
function restart(view) {
  saveView(view)
  window.location.assign('/')
}

/**
 * admin.didaxedu.app: o operador entra, escolhe a pessoa e usa o app como ela.
 * As telas são as mesmas da escola; daqui só vêm a escolha e a faixa do topo.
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
    return <AdminPicker operator={operator.operator} notice={notice} onPick={restart} onExpired={expired} onLeave={leave} />
  }
  return <AdminView view={view} renderApp={renderApp} onExpired={expired} onUnavailable={unavailable} onLeave={leave} />
}

function AdminView({ view, renderApp, onExpired, onUnavailable, onLeave }) {
  const [state, setState] = useState('loading')
  const first = useRef(null)

  const fail = useCallback(
    (err) => {
      if (err?.status === 401) onExpired()
      else if (err?.code === 'school_suspended') onUnavailable(`${view.schoolName} está suspensa. Reative a escola no backoffice para abrir.`)
      else if (err?.status >= 400 && err.status < 500) onUnavailable(`Não foi possível abrir como ${view.name}: ${err.userMessage}`)
      else setState('error')
    },
    [onExpired, onUnavailable, view],
  )

  const open = useCallback(() => {
    let cancelled = false
    setState('loading')
    viewAs(view.userId)
      .then((data) => {
        if (cancelled) return
        // A sessão já aberta serve ao boot do app; depois, cada renovação pede outra.
        first.current = data
        setSessionRenewer(async () => {
          const ready = first.current
          first.current = null
          return ready ?? viewAs(view.userId)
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

  // Sessão recusada no meio do uso: volta ao login ou à escolha, não ao login da escola.
  useEffect(
    () => onSessionLost((code) => fail({ code, status: getOperator() ? 403 : 401, userMessage: 'o acesso foi encerrado.' })),
    [fail],
  )

  if (state === 'loading') {
    return (
      <div className="admin-wait">
        <Spinner label={`Abrindo como ${view.name}`} />
      </div>
    )
  }
  if (state === 'error') {
    return (
      <div className="admin-wait">
        <p role="alert">Não foi possível abrir agora. Confira a conexão e tente de novo.</p>
        <div className="admin-wait__actions">
          <button type="button" className="btn btn--ghost" onClick={() => restart(null)}>Escolher outra pessoa</button>
          <button type="button" className="btn btn--primary" onClick={open}>Tentar de novo</button>
        </div>
      </div>
    )
  }
  return (
    <div className="admin-view">
      <AdminBar view={view} onSwitch={() => restart(null)} onLeave={onLeave} />
      {renderApp({ onLogout: () => restart(null) })}
    </div>
  )
}
