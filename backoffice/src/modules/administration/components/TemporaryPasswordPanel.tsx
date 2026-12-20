import { useState } from 'react'
import { Button, Card } from '@/components'

/**
 * Mostra a senha temporária do administrador recém-cadastrado. Ela vem só na
 * resposta do cadastro: ao fechar, o painel some e a senha deixa de existir na
 * tela (quem chama descarta o estado).
 */
export function TemporaryPasswordPanel({ name, email, password, onClose }: { name: string; email: string; password: string; onClose: () => void }) {
  const [copied, setCopied] = useState<'ok' | 'fail' | ''>('')

  async function copy() {
    try {
      await navigator.clipboard.writeText(password)
      setCopied('ok')
    } catch {
      setCopied('fail')
    }
  }

  return (
    <Card title="Administrador cadastrado">
      <div role="region" aria-label="Senha temporária">
        <p>
          <strong>{name}</strong> <span className="muted">({email})</span> já pode entrar com a senha temporária abaixo.
        </p>
        <p className="notice" role="note">
          Esta senha aparece <strong>uma única vez</strong>. Copie e entregue por um canal seguro. Depois de fechar este aviso, não será possível
          vê-la de novo.
        </p>
        <p>
          <code data-testid="temporary-password" style={{ fontSize: 18, userSelect: 'all' }}>
            {password}
          </code>
        </p>
        <div className="form-actions">
          <Button onClick={copy}>{copied === 'ok' ? 'Copiada' : 'Copiar senha'}</Button>
          <Button variant="primary" onClick={onClose}>
            Já copiei, fechar
          </Button>
        </div>
        {copied === 'fail' && (
          <p className="field__error" role="alert">
            Não foi possível copiar automaticamente. Selecione a senha e copie manualmente.
          </p>
        )}
      </div>
    </Card>
  )
}
