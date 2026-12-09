import { describe, it } from '@serenity-js/playwright-test'

import { Authenticate } from './screenplay/Authenticate'
import { Modules } from './screenplay/Modules'
import { DidaxApi } from './screenplay/mock/DidaxApi'

describe('Módulos por escola (SPEC-022)', () => {
  it('escola sem engajamento e fluência: menu sem Materiais e link direto "fora do plano" @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.setModules(['familia', 'vida_escolar'])
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Modules.seesMenuItem('Planos de Aula'),
      Modules.doesNotSeeMenuItem('Materiais'),
      Modules.opensOutOfPlan('/fluencia'),
    )
  })

  it('escola com todos os módulos: Materiais continua no menu', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.seesMenuItem('Materiais'))
  })

  it('escola suspensa no meio do uso volta ao login com o motivo @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded(), Modules.seesMenuItem('Planos de Aula'))
    api.suspendSchool()
    await actor.attemptsTo(Modules.clicksMenuItem('Planos de Aula'), Modules.isBackAtLoginWithSuspension())
  })
})
