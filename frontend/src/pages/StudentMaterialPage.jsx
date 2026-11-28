import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import { IconChevronLeft, IconSlidesRecent } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import SlidePresenter from '../components/SlidePresenter.jsx'
import SlideView from '../components/SlideView.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { isEmptySlide } from '../lib/slides.js'
import '../components/Slides.css'
import './ModulePages.css'

/**
 * Leitura de um material publicado pelo aluno. A API só entrega material
 * publicado da turma do aluno, já sem as notas do professor e sem o gabarito
 * do quiz; esta tela não edita nada.
 */
export default function StudentMaterialPage() {
  const { id } = useParams()
  const { href } = useRole()
  const [presenting, setPresenting] = useState(false)
  const { data, error, loading, reload } = useAsync((signal) => materials.get(id, signal), { deps: [id] })

  if (loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (error || !data) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  const slides = (data.slides ?? []).filter((slide) => !isEmptySlide(slide))
  const theme = data.theme || 'classico'
  const meta = [data.subject, data.grade].filter(Boolean).join(' · ')

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div>
            <h1 className="page-head__title">{data.title}</h1>
            {meta && <p className="page-head__subtitle">{meta}</p>}
          </div>
        </div>
        {slides.length > 0 && (
          <div className="module-actions">
            <button className="btn btn--primary" type="button" onClick={() => setPresenting(true)}><IconSlidesRecent /> Ver em tela cheia</button>
          </div>
        )}
      </header>

      {slides.length > 0 ? (
        <ol className={`student-deck slide-theme--${theme}`} aria-label="Slides">
          {slides.map((slide, index) => (
            <li key={index} className="student-deck__item">
              <SlideView slide={slide} deckTitle={data.title} index={index} total={slides.length} />
            </li>
          ))}
        </ol>
      ) : (
        <section className="card module-card">
          <div className="student-material__body">{data.body || 'Este material ainda não tem conteúdo.'}</div>
        </section>
      )}

      {presenting && <SlidePresenter title={data.title} slides={slides} theme={theme} onClose={() => setPresenting(false)} />}
    </div>
  )
}
