import { describe, it } from '@serenity-js/playwright-test'
import { Ensure, not } from '@serenity-js/assertions'
import { By, PageElement, isVisible } from '@serenity-js/web'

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
  it('coordenador devolve rascunho e professor vê a devolutiva @critical', async ({ actor, page }) => {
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

  it('coordenador aprova rascunho e aluno vê o plano hoje @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aula publicada', 'Exercícios da página 12')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.approveDraft(plan.info.title),
      Ensure.that(
        PageElement.located(By.xpath(`//li[contains(@class,'coord-queue__item')][.//strong[normalize-space()='${plan.info.title}']]`)).describedAs('item na fila'),
        not(isVisible()),
      ),
      Authenticate.signOut(),
      Authenticate.asStudent(),
      StudentToday.seesPublishedPlan(plan.info.title, 'Exercícios da página 12'),
    )
  })

  it('professor marca notificação como lida e o badge some @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedNotification({
      id: 'event-e2e-1',
      title: 'E2E Reunião pedagógica',
      body: 'Evento próximo no calendário.',
      created_at: '2026-09-13T15:00:00Z',
      read: false,
    })
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      Notifications.markEventRead('E2E Reunião pedagógica'),
    )
  })

  it('coordenador vê a fila vazia quando não há rascunho @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.seesEmptyQueue(),
    )
  })

  it('aluno vê o hoje vazio quando nada foi publicado @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudent(),
      StudentToday.seesEmptyToday(),
    )
  })

  it('coordenador vê prazo e devolutiva já registrados na fila @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Plano com prazo')
    plan.review_comment = 'inclua a BNCC'
    plan.review_due_at = '2026-12-20T15:00:00Z'
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      ReviewQueue.openHome(),
      ReviewQueue.seesDueDate(plan.info.title),
    )
  })

  it('professor cria avaliação a partir do handoff persistido sem sessionStorage @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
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
      Authenticate.asProfessor(),
      Handoff.opensPersistedAssessment('E2E Avaliação do plano'),
    )
  })

  it('professor vê habilidades BNCC cobertas no relatório do bimestre @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedCoverage([{ code: 'EF09HI04', description: 'Revolução Francesa', plan_count: 1 }])
    api.seedCoverageForBimester('1', [])
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      BnccCoverage.seesSkill('EF09HI04'),
      BnccCoverage.switchesBimesterAndSeesEmpty('EF09HI04'),
    )
  })

  it('professor cria material a partir do handoff persistido sem sessionStorage @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedHandoff(slidesHandoff('E2E Slides do plano'), 'slides')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      Handoff.opensPersistedMaterial('E2E Slides do plano'),
    )
  })

  it('handoff de slides não preenche uma nova avaliação @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedHandoff(slidesHandoff('E2E Slides isolados'), 'slides')
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      Handoff.doesNotCreateAssessmentFromSlides('E2E Slides isolados'),
    )
  })

  it('aluno que abre área de coordenador ou plano permanece na área do aluno @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudent(),
      Access.studentStaysOnHomeFrom('/coordenador'),
      Access.studentStaysOnHomeFrom('/planos/00000000-0000-4000-8000-000000000001'),
    )
  })

  it('professor vê cobertura BNCC vazia no bimestre @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      BnccCoverage.seesEmptyCoverage(),
    )
  })

  it('coordenador aprova o rascunho pelo editor do plano @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aprovação no editor')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      PlanEditor.approveFromEditor(plan.id),
    )
  })

  it('aluno vê material publicado no que tem para hoje @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    api.seedMaterial(publishedMaterial('E2E Slides publicados'))
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asStudent(),
      StudentToday.seesPublishedMaterial('E2E Slides publicados'),
    )
  })

  it('professor não vê Aprovar no próprio rascunho @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Rascunho do professor')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asProfessor(),
      PlanEditor.professorDoesNotSeeApprove(plan.id),
    )
  })

  it('coordenador aprova o rascunho pela lista de planos @critical', async ({ actor, page }) => {
    const api = new DidaxApi()
    const plan = draftPlan('E2E Aprovação na lista')
    api.seedPlan(plan)
    await api.install(page)

    await actor.attemptsTo(
      Authenticate.asCoordinator(),
      PlanList.approveFromList(plan.info.title),
    )
  })
})
