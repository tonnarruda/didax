import { Link } from 'react-router-dom'

import { useModules } from '../hooks/useModules.js'
import { useRole } from '../hooks/useRole.jsx'
import { recoveryOrigin } from '../lib/recovery.js'
import { Module } from '../lib/modules.js'
import './RecoveryDialog.css'

/**
 * De onde veio a atividade de recuperação (F2-07): a foto do diagnóstico que
 * a gerou. Fica no editor para o professor revisar sabendo quem e por quê.
 */
export default function RecoveryOrigin({ recovery, classes, draft = false, counts = false, interventionId = '' }) {
  const { href } = useRole()
  // Intervenções são um recurso do Gestão (DIDAX-COM-004).
  const interventionsOn = useModules().hasModule(Module.intervencoes)
  const klass = (classes ?? []).find((c) => c.id === recovery?.class_id)
  const nameOf = (id) => klass?.students?.find((s) => s.id === id)?.name
  const o = recoveryOrigin(recovery, nameOf)
  if (!o) return null
  return (
    <section className="card module-card recovery-origin" aria-label="Origem da recuperação" data-testid="recovery-origin">
      <p className="recovery-origin__title">
        Recuperação gerada pelo diagnóstico{o.when ? ` de ${o.when}` : ''} · {o.skills}{klass ? ` · ${klass.name}` : ''}
      </p>
      {interventionId && interventionsOn && (
        <p className="recovery-origin__note" data-testid="recovery-intervention-link">
          Faz parte de uma <Link to={href(`/intervencoes/${interventionId}`)}>intervenção pedagógica</Link>: o andamento fica lá.
        </p>
      )}
      <ul className="recovery-origin__list">
        {o.students.map((st) => <li key={st.id}>{st.text}</li>)}
      </ul>
      {/* O aviso segue o estado da atividade: publicada, ou já contando nota, não repete o que não vale mais. */}
      {(draft || !counts) && (
        <p className="recovery-origin__note">
          {draft && 'Revise as questões antes de publicar. '}
          {!counts && <>A atividade não conta para a média; para mudar, use <strong>Nota</strong>.</>}
        </p>
      )}
    </section>
  )
}
