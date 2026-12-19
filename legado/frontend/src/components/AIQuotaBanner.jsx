import { AI_QUOTA_MESSAGE, AI_TEACHER_LIMIT_MESSAGE } from '../api/client.js'
import { useAICredits } from '../hooks/useAICredits.jsx'
import { useAuth } from '../hooks/useAuth.jsx'

/**
 * Aviso de cota de IA esgotada no topo do app (SPEC-018 CR-12). O resto do
 * produto continua funcionando; só a IA para.
 */
export default function AIQuotaBanner() {
  const { blocked, reason, data } = useAICredits()
  const { user } = useAuth()
  if (!blocked) return null
  if (reason === 'teacher') {
    return (
      <div className="ai-quota-banner" role="status">
        <strong>{AI_TEACHER_LIMIT_MESSAGE}</strong>
        <span>
          {data?.my_cap != null ? ` O seu limite é de ${data.my_cap} créditos por mês e renova no dia 1.` : ' O limite renova no dia 1.'}
          {' '}Você pode continuar editando e usando tudo o que não depende da IA.
        </span>
      </div>
    )
  }
  const school = user?.role === 'coordenador' || user?.role === 'administrador'
  return (
    <div className="ai-quota-banner" role="status">
      <strong>{school ? 'A cota de IA da escola acabou este mês.' : AI_QUOTA_MESSAGE}</strong>
      <span>
        {school
          ? ' Os professores não conseguem usar a IA até a virada do mês ou a liberação de créditos extras pelo Didax. O resto do Didax funciona normalmente.'
          : ' Você pode continuar editando, publicando e usando tudo o que não depende da IA.'}
      </span>
    </div>
  )
}
