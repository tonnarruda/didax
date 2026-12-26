import { useEffect, useState } from 'react'

import * as api from '../../api/literacy.js'

/**
 * Gravação de uma parte da leitura; version abre a de uma versão anterior.
 * audioRef e onReady servem a quem toca trechos dela.
 */
export default function PartAudio({ attemptId, part, version, audioRef, onReady }) {
  const [url, setUrl] = useState('')
  const [failed, setFailed] = useState('')
  useEffect(() => {
    let made = ''
    let left = false
    setUrl('')
    setFailed('')
    api
      .readingAudioURL(attemptId, part, version)
      .then((u) => {
        if (left) return URL.revokeObjectURL(u)
        made = u
        setUrl(u)
      })
      .catch(() => !left && setFailed('Gravação indisponível (pode ter sido apagada pela retenção de 90 dias).'))
    return () => {
      left = true
      if (made) URL.revokeObjectURL(made)
    }
  }, [attemptId, part, version])
  if (failed) return <p className="lit-muted" role="status">{failed}</p>
  if (!url) return null
  return (
    <audio
      ref={audioRef}
      controls
      src={url}
      className="lit-audio"
      onLoadedMetadata={onReady}
      onError={() => setFailed('Este navegador não conseguiu tocar a gravação. Atualize a página ou tente em outro navegador.')}
    />
  )
}
