import { describe, it } from '@serenity-js/playwright-test'

import { Access } from './screenplay/Access'
import { Authenticate } from './screenplay/Authenticate'
import { BnccCoverage } from './screenplay/BnccCoverage'
import { Handoff } from './screenplay/Handoff'
import { Notifications } from './screenplay/Notifications'
import { PlanEditor } from './screenplay/PlanEditor'
import { PlanList } from './screenplay/PlanList'
import { ReviewQueue } from './screenplay/ReviewQueue'
import { StudentToday } from './screenplay/StudentToday'
import { DidaxApi, draftPlan, publishedMaterial } from './screenplay/mock/DidaxApi'

const slidesHandoff = (title: string) => ({
  source_plan_id: '00000000-0000-4000-8000-000000000001',
  title,
  subject: 'História',
  grade: '9º ano',
  duration_minutes: 50,
  objectives: ['Identificar as causas'],
  competencies: [],
  skills: [],
  outline: ['Introdução', 'Desenvolvimento'],
  syllabus: 'Revolução Francesa',
})

describe('Ciclo pedagogico', () => {
  it('coordenador devolve rascunho e professor vê a devolutiva @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Devolutiva BNCC')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.returnDraft(plan.info.title, 'inclua a BNCC'),
      Authenticate.signOut(),
      Authenticate.asProfessor(),
      ReviewQueue.seesDevolutivaOnPlan(plan.id, 'inclua a BNCC'),
    )
  })

  it('coordenador aprova rascunho e aluno vê o plano hoje @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aula publicada', 'Exercícios da página 12')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.approveDraft(plan.info.title),
      ReviewQueue.itemLeftQueue(plan.info.title),
      Authenticate.signOut(),
      Authenticate.asStudent(),
      StudentToday.seesPublishedPlan(plan.info.title, 'Exercícios da página 12'),
    )
  })

  it('professor marca notificação como lida e o badge some @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedNotification({
      id: 'event-e2e-1',
      title: 'E2E Reunião pedagógica',
      body: 'Evento próximo no calendário.',
      created_at: '2026-09-13T15:00:00Z',
      read: false,
    })
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Notifications.markEventRead('E2E Reunião pedagógica'),
    )
  })

  it('coordenador vê a fila vazia quando não há rascunho @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('celia@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinatorSeeded(),
      ReviewQueue.openHome(),
      ReviewQueue.seesEmptyQueue(),
    )
  })

  it('aluno vê o hoje vazio quando nada foi publicado @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudentSeeded(),
      StudentToday.seesEmptyToday(),
    )
  })

  it('coordenador vê prazo e devolutiva já registrados na fila @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Plano com prazo')
    plan.review_comment = 'inclua a BNCC'
    plan.review_due_at = '2026-12-20T15:00:00Z'
    api.seedSession('celia@escola.didax')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinatorSeeded(),
      ReviewQueue.openHome(),
      ReviewQueue.seesDueDateAndDevolutiva(plan.info.title, 'inclua a BNCC'),
    )
  })

  it('professor cria avaliação a partir do handoff persistido sem sessionStorage @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedHandoff({
      source_plan_id: '00000000-0000-4000-8000-000000000001',
      title: 'E2E Avaliação do plano',
      subject: 'História',
      grade: '9º ano',
      duration_minutes: 50,
      objectives: ['Identificar as causas'],
      competencies: [],
      skills: [],
      outline: ['Introdução', 'Desenvolvimento'],
      syllabus: 'Revolução Francesa',
    })
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Handoff.opensPersistedAssessment('E2E Avaliação do plano'),
    )
  })

  it('professor vê habilidades BNCC cobertas no relatório do bimestre @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedCoverage([{ code: 'EF09HI04', description: 'Revolução Francesa', plan_count: 1 }])
    api.seedCoverageForBimester('1', [])
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      BnccCoverage.seesSkill('EF09HI04'),
      BnccCoverage.switchesBimesterAndSeesEmpty('EF09HI04'),
    )
  })

  it('professor cria material a partir do handoff persistido sem sessionStorage @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedHandoff(slidesHandoff('E2E Slides do plano'), 'slides')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Handoff.opensPersistedMaterial('E2E Slides do plano'),
    )
  })

  it('handoff de slides não preenche uma nova avaliação @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    api.seedHandoff(slidesHandoff('E2E Slides isolados'), 'slides')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Handoff.doesNotCreateAssessmentFromSlides('E2E Slides isolados'),
    )
  })

  it('aluno que abre área de coordenador ou plano permanece na área do aluno @smoke @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana.beatriz@aluno.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudentSeeded(),
      Access.studentStaysOnHomeFrom('/coordenador'),
      Access.studentStaysOnHomeFrom('/planos/00000000-0000-4000-8000-000000000001'),
    )
  })

  it('professor vê cobertura BNCC vazia no bimestre @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      BnccCoverage.seesEmptyCoverage(),
    )
  })

  it('coordenador aprova o rascunho pelo editor do plano @regression @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aprovação no editor')
    api.seedSession('celia@escola.didax')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinatorSeeded(),
      PlanEditor.approveFromEditor(plan.id),
    )
  })

  it('aluno vê e abre material publicado em Materiais @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana.beatriz@aluno.didax')
    api.seedMaterial(publishedMaterial('E2E Slides publicados'))
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudentSeeded(),
      StudentToday.seesPublishedMaterial('E2E Slides publicados'),
      StudentToday.opensPublishedMaterial('E2E Slides publicados', 'Revolução Francesa'),
    )
  })

  it('professor não vê Aprovar no próprio rascunho @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Rascunho do professor')
    api.seedSession('ana@escola.didax')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      PlanEditor.professorDoesNotSeeApprove(plan.id),
    )
  })

  it('coordenador aprova o rascunho pela lista de planos @regression @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aprovação na lista')
    api.seedSession('celia@escola.didax')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinatorSeeded(),
      PlanList.approveFromList(plan.info.title),
    )
  })

  it('rascunho do professor aparece na fila do coordenador @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Rascunho na fila')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      PlanList.seesDraft(plan.info.title),
      Authenticate.signOut(),
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.seesDraftInQueue(plan.info.title),
    )
  })

  it('login com senha inválida mostra erro @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.loginFails('ana@escola.didax', 'senha-errada'),
    )
  })

  it('professor que abre área de coordenador permanece na home @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Access.professorStaysOnHomeFrom('/coordenador'),
    )
  })

  it('sessão expirada no reload volta para o login @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(Authenticate.asProfessorSeeded())
    api.expireSession()
    await page.reload()
    await actor.attemptsTo(Authenticate.seesLoginAfterSessionExpired())
  })

  it('rascunho WIP sem envio não aparece na fila do coordenador @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E WIP fora da fila')
    plan.awaiting_review = false
    api.seedSession('celia@escola.didax')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinatorSeeded(),
      ReviewQueue.openHome(),
      ReviewQueue.seesEmptyQueue(),
    )
  })

  it('falha ao buscar handoff persistido mostra erro claro @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedSession('ana@escola.didax')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessorSeeded(),
      Handoff.seesPersistedHandoffError(),
    )
  })
})
