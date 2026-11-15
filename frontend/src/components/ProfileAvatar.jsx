import { useEffect, useId, useRef, useState } from 'react'

import { deleteAvatar, getAvatar, putAvatar } from '../api/avatar.js'
import { initials } from '../lib/format.js'
import { AvatarImageError, resizeAvatar } from '../lib/avatarImage.js'
import './ProfileAvatar.css'

/**
 * Avatar do rodapé do menu. Sem foto mostra as iniciais. Quando `editable`,
 * vira botão que abre "Trocar foto / Remover foto".
 */
export default function ProfileAvatar({ name, userId, editable }) {
  const [url, setUrl] = useState('')
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const inputRef = useRef(null)
  const rootRef = useRef(null)
  const menuId = useId()

  // Troca a object URL liberando a anterior, para não vazar memória.
  const show = (blob) => {
    setUrl((old) => {
      if (old) URL.revokeObjectURL(old)
      return blob ? URL.createObjectURL(blob) : ''
    })
  }

  useEffect(() => {
    if (!editable || !userId) {
      show(null)
      return undefined
    }
    const ctrl = new AbortController()
    getAvatar(ctrl.signal)
      .then((blob) => show(blob))
      .catch(() => show(null)) // Sem foto ou falha: ficam as iniciais.
    return () => ctrl.abort()
  }, [editable, userId])

  useEffect(() => () => show(null), [])

  useEffect(() => {
    if (!open) return undefined
    const onDown = (e) => {
      if (!rootRef.current?.contains(e.target)) setOpen(false)
    }
    const onKey = (e) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  async function onFile(e) {
    const file = e.target.files?.[0]
    e.target.value = '' // Permite escolher o mesmo arquivo de novo.
    if (!file) return
    setOpen(false)
    setBusy(true)
    setError('')
    try {
      const blob = await resizeAvatar(file)
      await putAvatar(blob)
      show(blob)
    } catch (err) {
      setError(err instanceof AvatarImageError ? err.message : 'Não foi possível salvar a foto.')
    } finally {
      setBusy(false)
    }
  }

  async function onRemove() {
    setOpen(false)
    setBusy(true)
    setError('')
    try {
      await deleteAvatar()
      show(null)
    } catch {
      setError('Não foi possível remover a foto.')
    } finally {
      setBusy(false)
    }
  }

  const face = url ? (
    <img className="avatar__img" src={url} alt="" />
  ) : (
    <span className="avatar__initials" aria-hidden="true">
      {initials(name) || '?'}
    </span>
  )

  if (!editable) {
    return <span className="avatar">{face}</span>
  }

  return (
    <span className="avatar-wrap" ref={rootRef}>
      <button
        type="button"
        className={`avatar avatar--editable${busy ? ' avatar--busy' : ''}`}
        aria-label={url ? 'Foto de perfil: trocar ou remover' : 'Adicionar foto de perfil'}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        disabled={busy}
        onClick={() => setOpen((v) => !v)}
      >
        {face}
        <span className="avatar__badge" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M4 8h3l2-3h6l2 3h3v11H4z" />
            <circle cx="12" cy="13" r="3.5" />
          </svg>
        </span>
      </button>

      {open && (
        <span className="avatar-menu" id={menuId} role="menu">
          <button type="button" role="menuitem" className="avatar-menu__item" onClick={() => inputRef.current?.click()}>
            {url ? 'Trocar foto' : 'Adicionar foto'}
          </button>
          {url && (
            <button type="button" role="menuitem" className="avatar-menu__item avatar-menu__item--danger" onClick={onRemove}>
              Remover foto
            </button>
          )}
        </span>
      )}

      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        hidden
        onChange={onFile}
      />

      {error && (
        <span className="avatar-error" role="alert">
          {error}
        </span>
      )}
    </span>
  )
}
