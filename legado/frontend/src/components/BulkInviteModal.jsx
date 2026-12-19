import { useState } from 'react'

import { inviteUntil, invitesCSV, invitesText } from '../lib/studentAccess.js'
import { Modal } from './ui.jsx'
import './StudentInviteModal.css'

/**
 * Resultado do "Criar acesso para todos": um link por aluno, para copiar tudo
 * de uma vez ou baixar a planilha. Os links só existem nesta tela.
 */
export default function BulkInviteModal({ result, className, onClose }) {
  const { invites, failures } = result
  const [note, setNote] = useState(null)
  const until = invites.length ? inviteUntil(invites[0].expires_at) : ''

  const copyAll = async () => {
    try {
      await navigator.clipboard.writeText(invitesText(invites))
      setNote('Mensagens copiadas: cole no WhatsApp ou no e-mail.')
    } catch {
      setNote('Não deu para copiar: use “Baixar planilha”.')
    }
  }

  const download = () => {
    const blob = new Blob([invitesCSV(invites)], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `acessos-${(className || 'turma').toLowerCase().replace(/[^a-z0-9]+/gi, '-')}.csv`
    a.click()
    URL.revokeObjectURL(url)
    setNote('Planilha baixada. Guarde com cuidado: cada link dá acesso a um aluno.')
  }

  return (
    <Modal
      title={invites.length === 1 ? '1 acesso criado' : `${invites.length} acessos criados`}
      wide
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Fechar
          </button>
          {invites.length > 0 && (
            <>
              <button type="button" className="btn btn--ghost" onClick={download}>
                Baixar planilha
              </button>
              <button type="button" className="btn btn--primary" onClick={copyAll}>
                Copiar todas as mensagens
              </button>
            </>
          )}
        </>
      }
    >
      <div className="invite">
        {invites.length > 0 ? (
          <p className="invite__lead">
            Mande a cada aluno ou responsável o link dele: ao abrir, cria a senha e já pode entrar.
            {until ? ` Os links valem até ${until} e cada um funciona uma vez.` : ''}
          </p>
        ) : (
          <p className="invite__lead">Nenhum aluno ficou com acesso novo.</p>
        )}

        {invites.length > 0 && (
          <div className="invite__table-wrap">
            <table className="invite__table">
              <thead>
                <tr>
                  <th scope="col">Aluno</th>
                  <th scope="col">Usuário</th>
                  <th scope="col">Link</th>
                </tr>
              </thead>
              <tbody>
                {invites.map((inv) => (
                  <tr key={inv.student_id}>
                    <td>{inv.name}</td>
                    <td><code>{inv.login}</code></td>
                    <td>
                      <input
                        className="input invite__link"
                        readOnly
                        value={inv.link}
                        aria-label={`Link de ${inv.name}`}
                        onFocus={(e) => e.target.select()}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {failures.length > 0 && (
          <div className="invite__failures" role="alert">
            <strong>{failures.length === 1 ? '1 aluno ficou sem acesso' : `${failures.length} alunos ficaram sem acesso`}</strong>
            <ul>
              {failures.map((f) => (
                <li key={f.student_id}>
                  {f.name}: {f.message}
                </li>
              ))}
            </ul>
          </div>
        )}

        {note && <p className="invite__note" role="status">{note}</p>}
      </div>
    </Modal>
  )
}
