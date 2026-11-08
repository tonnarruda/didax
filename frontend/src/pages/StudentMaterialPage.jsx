import { Link, useParams } from 'react-router-dom'

import * as materialsApi from '../api/materials.js'
import { IconChevronLeft } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import './ModulePages.css'

// Tipos do domínio (backend/internal/domain/material/material.go).
export const MATERIAL_TYPE_LABEL = {
  slides: 'Slides',
  worksheet: 'Folha de atividades',
  other: 'Material',
}

/**
 * Material publicado, aberto pelo aluno (BACKLOG P0-3). Só leitura: a API só
 * devolve ao aluno material publicado das turmas em que ele está.
 */
export default function StudentMaterialPage() {
  const { id } = useParams()
  const { data, error, loading, reload } = useAsync((signal) => materialsApi.get(id, signal), { deps: [id] })

  return (
    <div className="page">
      <div className="page__main">
        <header className="page-head">
          <div>
            <Link to="/aluno" className="module-back">
              <IconChevronLeft /> Voltar
            </Link>
            <h1 className="page-head__title">{data?.title ?? 'Material'}</h1>
            {data && (
              <p className="page-head__subtitle">
                {[MATERIAL_TYPE_LABEL[data.type] ?? 'Material', data.subject, data.grade].filter(Boolean).join(' · ')}
              </p>
            )}
          </div>
        </header>
        <section className="card" style={{ padding: 24 }}>
          {loading && <PanelLoading rows={4} label="Carregando material" />}
          {!loading && error && <PanelError error={error} onRetry={reload} />}
          {!loading && data && (
            <article className="student-material">
              {(data.outline ?? []).length > 0 && (
                <>
                  <h2 className="class-panel__title">Roteiro</h2>
                  <ol className="student-material__outline">
                    {data.outline.map((line, index) => (
                      <li key={index}>{line}</li>
                    ))}
                  </ol>
                </>
              )}
              {data.body ? (
                <div className="student-material__body">{data.body}</div>
              ) : (
                (data.outline ?? []).length === 0 && <p className="class-empty__text">Este material ainda não tem conteúdo.</p>
              )}
            </article>
          )}
        </section>
      </div>
    </div>
  )
}
