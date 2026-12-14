import { Link, useNavigate } from 'react-router-dom'

import { list as listCorrections } from '../api/corrections.js'
import { getHome } from '../api/home.js'
import { listPlans } from '../api/lessonPlans.js'
import { ContentTypeIcon } from '../components/ContentTypeIcon.jsx'
import { IconArrowRight, IconAssessment, IconChevronRight, IconCorrections, IconLessonPlan, IconQuestionBank, IconSparkles } from '../components/icons/Icons.jsx'
import Tuco from '../components/Tuco.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { pendingItems } from '../lib/appPending.js'
import { contentHref, typeLabel } from '../lib/contentPath.js'
import { shortDate } from '../lib/format.js'
import AppProfileButton from './AppProfileButton.jsx'

/** Atalhos do "Meu espaço pedagógico": só o que o app faz. */
const SPACES = [
  { to: '/planos', label: 'Planos de aula', desc: 'Crie e organize suas aulas', Icon: IconLessonPlan, tone: 'violet' },
  { to: '/avaliacoes', label: 'Avaliações', desc: 'Monte provas com a IA', Icon: IconAssessment, tone: 'teal' },
  { to: '/correcoes', label: 'Correções', desc: 'Corrija provas por foto', Icon: IconCorrections, tone: 'amber' },
  { to: '/banco-de-questoes', label: 'Banco de questões', desc: 'Questões da escola e suas', Icon: IconQuestionBank, tone: 'pink' },
]

/** Tipos que o app abre; o resto (materiais) fica no navegador. */
const APP_TYPES = new Set(['plan', 'assessment'])

/** Início do app do professor: saudação, Tuco, atalhos e o que continuar. */
export default function AppHome() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const first = (user?.display_name || user?.name || '').split(' ')[0]
  const { data, loading, error } = useAsync((signal) => getHome(signal))
  const pending = (data?.continue_items ?? []).filter((i) => APP_TYPES.has(i.type)).slice(0, 3)
  // "Para fazer agora": só aparece quando há algo; erro aqui não atrapalha o Início.
  const todo = useAsync(async (signal) => {
    const [corr, plans] = await Promise.all([
      listCorrections({ status: 'pending' }, signal).catch(() => ({ items: [] })),
      listPlans({ status: 'draft', limit: 100 }, signal).catch(() => ({ items: [] })),
    ])
    return pendingItems({ corrections: corr?.items ?? [], plans: plans?.items ?? [] })
  })

  return (
    <div className="mapp-home">
      <section className="mapp-hero">
        <div className="mapp-hero__bar">
          <span className="mapp-hero__brand">
            <img className="mapp-hero__logo" src="/didax-logo.png" alt="Didax" />
            <span>Professor</span>
          </span>
          <AppProfileButton inverse />
        </div>
        <h1 className="mapp-hero__hello">{first ? `Olá, ${first}!` : 'Olá!'}</h1>
        <p className="mapp-hero__sub">Conte com o Tuco para deixar seu dia mais leve.</p>
      </section>

      <section className="mapp-tuco" aria-labelledby="mapp-tuco-title">
        <Tuco className="mapp-tuco__img" />
        <div className="mapp-tuco__body">
          <h2 id="mapp-tuco-title" className="mapp-tuco__title">Em que posso ajudar hoje?</h2>
          <p className="mapp-tuco__text">Crie um plano de aula, gere questões ou tire uma dúvida.</p>
          <button type="button" className="mapp-tuco__ask" onClick={() => navigate('/ia-didax')}>
            <IconSparkles aria-hidden="true" className="mapp-tuco__spark" />
            <span>Fale com o Tuco…</span>
            <span className="mapp-tuco__go" aria-hidden="true"><IconArrowRight /></span>
          </button>
        </div>
      </section>

      {todo.data?.length > 0 && (
        <section className="mapp-section" aria-labelledby="mapp-todo-title">
          <h2 id="mapp-todo-title" className="mapp-section__title">Para fazer agora</h2>
          <ul className="mapp-todo">
            {todo.data.map((item) => (
              <li key={item.key}>
                <Link to={item.to} className="mapp-todo__item">
                  <span className={`mapp-todo__dot mapp-space__tile--${item.tone}`} aria-hidden="true" />
                  <span className="mapp-todo__label">{item.label}</span>
                  <IconChevronRight aria-hidden="true" className="mapp-space__chev" />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section className="mapp-section" aria-labelledby="mapp-spaces-title">
        <h2 id="mapp-spaces-title" className="mapp-section__title">Meu espaço pedagógico</h2>
        <ul className="mapp-spaces">
          {SPACES.map(({ to, label, desc, Icon, tone }) => (
            <li key={to}>
              <Link to={to} className="mapp-space">
                <span className={`mapp-space__tile mapp-space__tile--${tone}`}><Icon aria-hidden="true" /></span>
                <span className="mapp-space__text">
                  <strong>{label}</strong>
                  <span>{desc}</span>
                </span>
                <IconChevronRight aria-hidden="true" className="mapp-space__chev" />
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <section className="mapp-section mapp-continue" aria-labelledby="mapp-continue-title">
        <h2 id="mapp-continue-title" className="mapp-section__title">Continue de onde parou</h2>
        {loading && !data && <p className="mapp-continue__note">Carregando…</p>}
        {error && <p className="mapp-continue__note">Não deu para carregar agora. Puxe a tela para tentar de novo.</p>}
        {data && pending.length === 0 && (
          <p className="mapp-continue__note">Nada em andamento. Que tal começar um plano pelo botão Criar?</p>
        )}
        {pending.length > 0 && (
          <ul className="mapp-continue__list">
            {pending.map((item) => (
              <li key={`${item.type}-${item.id}`}>
                <Link to={contentHref(item)} className="mapp-continue__item">
                  <ContentTypeIcon type={item.type} />
                  <span className="mapp-continue__body">
                    <span className="mapp-continue__name">{item.title || 'Sem título'}</span>
                    <span className="mapp-continue__meta">
                      {typeLabel[item.type]}
                      {item.updated_at ? ` • ${shortDate(item.updated_at)}` : ''}
                    </span>
                  </span>
                  <IconChevronRight aria-hidden="true" className="mapp-space__chev" />
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
