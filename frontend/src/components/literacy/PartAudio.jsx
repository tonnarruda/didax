import { useEffect, useState } from 'react'

import * as api from '../../api/literacy.js'

/**
 * Gravação de uma parte da leitura; version abre a de uma versão anterior.
 * audioRef e onReady servem a quem toca trechos dela.
 */
export default function PartAudio({ attemptId, part, version, audioRef, onReady }) {
  const [url, setUrl] = useState('')
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let made = ''
    api
      .readingAudioURL(attemptId, part, version)
      .then((u) => {
        made = u
        setUrl(u)
      })
      .catch(() => setFailed(true))
    return () => made && URL.revokeObjectURL(made)
  }, [attemptId, part, version])
  if (failed) return <p className="lit-muted">Gravação indisponível (pode ter sido apagada pela retenção de 90 dias).</p>
  return url ? <audio ref={audioRef} controls src={url} className="lit-audio" onLoadedMetadata={onReady} /> : null
}
