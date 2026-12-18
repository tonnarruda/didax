import { PendingFeature } from '@/components'

/** Tudo o que é cadastro/edição de IA depende da refatoração multi-provedor. */
export function RF001Pending({ title, what }: { title: string; what: string }) {
  return (
    <PendingFeature
      title={title}
      reason={`${what} Depende da refatoração de múltiplos provedores (DIDAX-RF-001), que ainda não existe no backend nem no repositório. Hoje a configuração vem do código e das variáveis de ambiente da API e muda só com novo deploy.`}
      phase="Fase 4 — Inteligência Artificial"
    />
  )
}
