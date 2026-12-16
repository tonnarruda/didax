import { useState } from 'react'

import { inviteMessage, inviteUntil } from '../lib/studentAccess.js'
import { Modal } from './ui.jsx'
import './StudentInviteModal.css'

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}

/**
 * Convite do aluno recém-criado (ou novo link): usuário de acesso e link para
 * criar a senha. O link só existe nesta tela; fechou, gera outro pela lista.
 */
export default function StudentInviteModal({ invite, onClose, who = 'aluno' }) {
  const teacher = who === 'professor'
  const [copied, setCopied] = useState(null)
  const until = inviteUntil(invite.expires_at)

  const doCopy = async (what, text) => {
    setCopied((await copy(text)) ? what : 'erro')
  }

  return (
    <Modal
      title={`Acesso de ${invite.name}`}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn btn--ghost" onClick={onClose}>
            Fechar
          </button>
          <button type="button" className="btn btn--primary" onClick={() => doCopy('mensagem', inviteMessage(invite))}>
            Copiar mensagem para enviar
          </button>
        </>
      }
    >
      <div className="invite">
        <p className="invite__lead">
          {teacher
            ? 'Envie o link para o professor. Ao abrir, ele cria a senha e já pode entrar; as turmas em que estiver vinculado aparecem para ele.'
            : 'Envie o link para o aluno ou o responsável. Ao abrir, ele cria a senha e já pode entrar.'}
          {until ? ` O link vale até ${until} e funciona uma vez.` : ''}
        </p>

        <div className="invite__field">
          <span className="invite__label">Usuário de acesso</span>
          <div className="invite__row">
            <code className="invite__value">{invite.login}</code>
            <button type="button" className="btn btn--ghost invite__copy" onClick={() => doCopy('usuario', invite.login)}>
              {copied === 'usuario' ? 'Copiado' : 'Copiar'}
            </button>
          </div>
        </div>

        <div className="invite__field">
          <span className="invite__label">Link para criar a senha</span>
          <div className="invite__row">
            <input
              className="input invite__link"
              readOnly
              value={invite.link}
              aria-label="Link para criar a senha"
              onFocus={(e) => e.target.select()}
            />
            <button type="button" className="btn btn--ghost invite__copy" onClick={() => doCopy('link', invite.link)}>
              {copied === 'link' ? 'Copiado' : 'Copiar'}
            </button>
          </div>
        </div>

        <p className="invite__note" role="status">
          {copied === 'mensagem' && 'Mensagem copiada: cole no WhatsApp ou no e-mail.'}
          {copied === 'erro' && 'Não deu para copiar: selecione o link e copie à mão.'}
          {!copied && (teacher
            ? 'Perdeu o link? Na lista de professores, use “Reenviar convite”: o anterior deixa de valer.'
            : 'Perdeu o link? Na lista de alunos, use “Gerar novo link”: o anterior deixa de valer.')}
        </p>
      </div>
    </Modal>
  )
}
