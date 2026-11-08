import { expect } from '@playwright/test'
import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { PlanEditor } from './screenplay/PlanEditor'
import { ReviewQueue } from './screenplay/ReviewQueue'
import { DidaxApi, draftPlan, unsubmittedDraft } from './screenplay/mock/DidaxApi'

/** BACKLOG-PILOTO P0-4 (enviar para aprovação) e P0-5 (retorno da revisão). */
describe('Fila de aprovação (P0-4, P0-5)', () => {
  it('rascunho não enviado fica fora da fila até o professor enviar @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = unsubmittedDraft('E2E Rascunho ainda não enviado')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.seesEmptyQueue(),
      Authenticate.signOut(),
      Authenticate.asProfessor(),
      PlanEditor.submitForApproval(plan.id),
      Authenticate.signOut(),
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.seesDraftInQueue(plan.info.title),
    )
  })

  it('coordenação não vê Aprovar em rascunho que o professor não enviou @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = unsubmittedDraft('E2E Rascunho pela metade')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(Authenticate.asCoordinator())
    await page.goto(`/coordenador/planos/${plan.id}`)
    await expect(page.getByText('Rascunho ainda não enviado pelo professor para aprovação.')).toBeVisible()
    await expect(page.locator('.ie-head__actions').getByRole('button', { name: 'Aprovar' })).toHaveCount(0)
    expect(api.planStatus(plan.id)).toBe('draft')
  })

  it('recusa da API ao aprovar aparece no modal, sem sumir @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Plano incompleto')
    api.seedPlan(plan)
    api.rejectApprovals = true
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.approveFails(plan.info.title, 'plano incompleto'),
    )
  })
})
