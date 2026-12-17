import { Link } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import * as corrections from '../api/corrections.js'
import { IconCorrections } from '../components/icons/Icons.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { correctionOverview, turmaProgress } from '../lib/correctionHome.js'
import './ModulePages.css'
import './PlansListPage.css'
import './CorrectionsPage.css'

/**
 * Correções da escola: a lista de avaliações publicadas, com o progresso de
 * cada turma (PRD correcao-unificada, RN-U01). É o único ponto de entrada: o
 * botão de cada turma abre a tela de correção dela.
 */
export default function CorrectionsHomePage() {
  const { readOnly, href } = useRole()
  const asm = useAsync((signal) => assessments.list({ status: 'published' }, signal))
  const cls = useAsync((signal) => listClasses(signal))
  const subs = useAsync((signal) => corrections.list({}, signal))
  const loading = asm.loading || cls.loading || subs.loading
  const error = asm.error || cls.error || subs.error
  const rows = loading || error
    ? []
    : correctionOverview((asm.data?.items ?? []).filter((a) => (a.class_ids ?? []).length), cls.data?.items ?? [], subs.data?.items ?? [])

  return (
    <div className="pe pl co">
      <div className="pl-head">
        <div className="pl-head__text">
          <h1 className="pl-head__title">Correções</h1>
          <p className="pl-head__sub">
            {readOnly
              ? 'Acompanhe a correção das avaliações de cada turma.'
              : 'Escolha a avaliação e a turma. Prova impressa e prova pelo app são corrigidas no mesmo lugar.'}
          </p>
        </div>
      </div>

      {loading && <p role="status" className="pe-loading pl-loading"><Spinner /> Carregando avaliações…</p>}
      {!loading && error && (
        <Banner tone="error">
          {error.userMessage || 'Não foi possível carregar as avaliações.'}{' '}
          <button type="button" className="banner__inline" onClick={() => { asm.reload(); cls.reload(); subs.reload() }}>Tentar de novo</button>
        </Banner>
      )}

      {!loading && !error && rows.length === 0 && (
        <div className="pl-empty">
          <IconCorrections className="pl-empty__icon" />
          <div className="pl-empty__text">
            <h2 className="pl-empty__title">Nenhuma avaliação para corrigir</h2>
            <p className="pl-empty__desc">Publique uma avaliação para uma turma. Ela aparece aqui para você corrigir as provas impressas e as respondidas pelo app.</p>
          </div>
          {!readOnly && <Link className="pe-btn pe-btn--secondary" to={href('/avaliacoes')}>Ir para Avaliações</Link>}
        </div>
      )}

      {!loading && !error && rows.length > 0 && (
        <ul className="ch-list" aria-label="Avaliações">
          {rows.map((row) => (
            <li key={row.id} className="ch-card">
              <div className="ch-card__head">
                <h2 className="ch-card__title">{row.title}</h2>
                <p className="ch-card__meta">{[row.subject, row.grade].filter(Boolean).join(' · ')}</p>
              </div>
              <ul className="ch-turmas">
                {row.turmas.map((t) => (
                  <li key={t.classId} className="ch-turma">
                    <div className="ch-turma__text">
                      <strong>{t.className}</strong>
                      <span>{turmaProgress(t)}</span>
                    </div>
                    {t.toCorrect > 0 && <span className="ch-badge">{t.toCorrect} a corrigir</span>}
                    <Link
                      className={`pe-btn ${t.toCorrect > 0 && !readOnly ? 'pe-btn--primary' : 'pe-btn--secondary'}`}
                      to={href(`/correcoes/${encodeURIComponent(row.id)}?turma=${encodeURIComponent(t.classId)}`)}
                    >
                      {readOnly ? 'Ver' : 'Corrigir'}
                    </Link>
                  </li>
                ))}
              </ul>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
