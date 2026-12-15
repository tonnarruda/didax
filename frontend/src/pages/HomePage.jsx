import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import * as ai from '../api/ai.js'
import * as school from '../api/school.js'
import { useSession } from '../app/session.jsx'
import { useWallet } from '../app/wallet.jsx'
import { PageHeader } from '../components/shell/PageHeader.jsx'
import { Badge, Button, ButtonLink, PanelState } from '../components/ui'
import { describeError } from '../lib/errors.js'
import { credits, firstName, planKindLabel, relativeDate, shiftLabel } from '../lib/format.js'
import { seesFullWallet } from '../lib/nav.js'
import './HomePage.css'

/** Carrega uma lista; devolve {data, error, loading, retry}. */
function useLoad(load) {
  const { api } = useSession()
  const [state, setState] = useState({ loading: true, data: null, error: null })
  const [nonce, setNonce] = useState(0)
  useEffect(() => {
    const ctrl = new AbortController()
    setState({ loading: true, data: null, error: null })
    load(api, ctrl.signal)
      .then((data) => setState({ loading: false, data, error: null }))
      .catch((error) => error.code !== 'ABORTED' && setState({ loading: false, data: null, error }))
    return () => ctrl.abort()
  }, [api, load, nonce])
  return { ...state, retry: () => setNonce((n) => n + 1) }
}

const loadPlans = (api, signal) => ai.listPlans(api, { limit: 5 }, { signal })
const loadGroups = (api, signal) => school.listClassGroups(api, { status: 'ACTIVE' }, { signal })

/**
 * Início (FR-81, D-44): atalhos, planos recentes, turmas e saldo. Só o que o
 * backend oferece hoje; os painéis da main voltam com os módulos deles.
 */
export default function HomePage() {
  const s = useSession()
  const plans = useLoad(loadPlans)
  const groups = useLoad(loadGroups)
  const wallet = useWallet()

  return (
    <>
      <PageHeader
        title={`Olá, ${firstName(s.user?.name)}`}
        subtitle="O que você quer preparar hoje?"
        actions={
          <ButtonLink variant="primary" icon="sparkle" to="/planos/novo">
            Gerar plano com IA
          </ButtonLink>
        }
      />
      <div className="home">
        <section className="home__card home__plans" aria-labelledby="home-plans">
          <div className="home__card-head">
            <h2 id="home-plans" className="home__card-title">
              Planos recentes
            </h2>
            <Link to="/planos" className="home__more">
              Ver todos
            </Link>
          </div>
          <List
            state={plans}
            items={plans.data?.items}
            empty={
              <PanelState kind="empty" title="Nenhum plano ainda" action={<ButtonLink variant="primary" to="/planos/novo">Gerar o primeiro</ButtonLink>}>
                Gere um plano com a IA ou escreva à mão.
              </PanelState>
            }
            render={(p) => (
              <Link to={`/planos/${p.id}`} className="home__row">
                <span className="home__row-main">
                  <span className="home__row-title">{p.title}</span>
                  <span className="home__row-meta">
                    {planKindLabel[p.kind]} · {relativeDate(p.updatedAt)}
                    {p.authorName && seesFullWallet(s.role) ? ` · ${p.authorName}` : ''}
                  </span>
                </span>
                {p.origin === 'ADAPTATION' && <Badge tone="info">Adaptação</Badge>}
              </Link>
            )}
          />
        </section>

        <section className="home__card" aria-labelledby="home-groups">
          <div className="home__card-head">
            <h2 id="home-groups" className="home__card-title">
              {s.role === 'TEACHER' ? 'Suas turmas' : 'Turmas'}
            </h2>
            <Link to="/turmas" className="home__more">
              Ver todas
            </Link>
          </div>
          <List
            state={groups}
            items={groups.data?.items?.slice(0, 6)}
            empty={
              <PanelState kind="empty" title={s.role === 'TEACHER' ? 'Nenhuma turma sua ainda' : 'Nenhuma turma ainda'}>
                {s.role === 'TEACHER' ? 'Quando a coordenação atribuir uma disciplina a você, ela aparece aqui.' : 'Crie a primeira turma do ano letivo.'}
              </PanelState>
            }
            render={(g) => (
              <Link to={`/turmas/${g.id}`} className="home__row">
                <span className="home__row-main">
                  <span className="home__row-title">{g.name}</span>
                  <span className="home__row-meta">
                    {g.gradeLevel?.name} · {shiftLabel[g.shift] ?? g.shift} · {g.subjects.map((x) => x.name).join(', ') || 'sem disciplinas'}
                  </span>
                </span>
              </Link>
            )}
          />
        </section>

        <section className="home__card home__credits" aria-labelledby="home-credits">
          <h2 id="home-credits" className="home__card-title">
            Créditos de IA
          </h2>
          {wallet.loading ? (
            <PanelState kind="loading" title="Carregando o saldo" />
          ) : wallet.error ? (
            <PanelState kind="error" title="Não deu para carregar o saldo." action={<Button onClick={wallet.refresh}>Tentar de novo</Button>}>
              {describeError(wallet.error).title}
            </PanelState>
          ) : (
            <>
              <p className="home__balance">{credits(wallet.available)}</p>
              <p className="home__hint">disponíveis para a escola neste mês. Gerar um plano de aula custa 6; esclarecer, ações e adaptações custam 1.</p>
              {seesFullWallet(s.role) && (
                <Link to="/creditos" className="home__more">
                  Ver o extrato
                </Link>
              )}
            </>
          )}
        </section>
      </div>
    </>
  )
}

function List({ state, items, empty, render }) {
  if (state.loading) return <PanelState kind="loading" title="Carregando" />
  if (state.error) {
    const d = describeError(state.error)
    return (
      <PanelState kind={d.kind === 'forbidden' ? 'forbidden' : 'error'} title="Não deu para carregar." action={<Button onClick={state.retry}>Tentar de novo</Button>}>
        {d.title}
      </PanelState>
    )
  }
  if (!items?.length) return empty
  return (
    <ul className="home__list">
      {items.map((item) => (
        <li key={item.id}>{render(item)}</li>
      ))}
    </ul>
  )
}
