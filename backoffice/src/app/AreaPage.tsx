import { EmptyState } from '@/ui'
import type { Area } from './navigation'

/** Página de uma área ainda sem telas. */
export function AreaPage({ area }: { area: Area }) {
  return (
    <section className="stack" aria-labelledby="area-title">
      <div className="page-head">
        <div className="page-head__text">
          <h1 id="area-title" className="page-head__title">
            {area.label}
          </h1>
          <p className="page-head__subtitle">{area.description}</p>
        </div>
      </div>
      <EmptyState title="Em construção" message="As telas desta área estão sendo redesenhadas." />
    </section>
  )
}
