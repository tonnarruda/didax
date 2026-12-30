import { Ensure, includes, isPresent, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement, Scroll, Text } from '@serenity-js/web'

const queue = () =>
  PageElement.located(By.css('[aria-label="Fila de aprovação"]')).describedAs('fila de aprovação')

const queueItem = (title: string) =>
  PageElement.located(
    By.xpath(
      `//*[@aria-label="Fila de aprovação"]//li[.//strong[normalize-space()='${title}']]`,
    ),
  ).describedAs(`item ${title}`)

const reviewButton = (title: string) =>
  PageElement.located(
    By.xpath(
      `//*[@aria-label="Fila de aprovação"]//li[.//strong[normalize-space()='${title}']]//button[normalize-space()='Revisar']`,
    ),
  ).describedAs(`Revisar ${title}`)

const dialog = () => PageElement.located(By.css('[role="dialog"]')).describedAs('diálogo')
const commentField = () =>
  PageElement.located(By.css('[role="dialog"] textarea')).describedAs('comentário pedagógico')
const returnButton = () =>
  PageElement.located(
    By.xpath("//*[@role='dialog']//button[normalize-space()='Devolver']"),
  ).describedAs('Devolver')
const returnDisabled = () =>
  PageElement.located(
    By.xpath("//*[@role='dialog']//button[normalize-space()='Devolver'][@disabled]"),
  ).describedAs('Devolver desabilitado')
const approveButton = () =>
  PageElement.located(
    By.xpath("//*[@role='dialog']//button[normalize-space()='Aprovar']"),
  ).describedAs('Aprovar')
const emptyQueue = () =>
  PageElement.located(By.css('[aria-label="Fila de aprovação"] .coord-panel__empty')).describedAs(
    'fila vazia',
  )
const dueInQueue = (title: string) =>
  PageElement.located(
    By.xpath(
      `//*[@aria-label="Fila de aprovação"]//li[.//strong[normalize-space()='${title}']][contains(.,'Prazo:')]`,
    ),
  ).describedAs(`prazo de ${title}`)
const devolutivaInQueue = (comment: string) =>
  PageElement.located(
    By.xpath(
      `//*[@aria-label="Fila de aprovação"]//li[contains(.,'Devolutiva: ${comment}')]`,
    ),
  ).describedAs('devolutiva na fila')
const planDevolutiva = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner--')][contains(.,'Devolutiva do coordenador')]"),
  ).describedAs('banner de devolutiva')
// A home do coordenador abre com o cartão de saudação; o subtítulo é só dela.
const schoolHeading = () =>
  PageElement.located(
    By.xpath("//p[contains(@class,'greeting__subtitle')][contains(.,'Veja como está a sua escola hoje')]"),
  ).describedAs('home do coordenador')

export const ReviewQueue = {
  openHome: () =>
    Task.where(
      '#actor abre a visão da escola',
      Navigate.to('/coordenador'),
      // isVisible exige estar na janela; a fila fica abaixo dos blocos da escola.
      Wait.upTo(Duration.ofSeconds(10)).until(queue(), isPresent()),
      Scroll.to(queue()),
      Ensure.that(queue(), isVisible()),
    ),

  returnDraft: (title: string, comment: string) =>
    Task.where(
      `#actor devolve ${title}`,
      Wait.until(reviewButton(title), isVisible()),
      Click.on(reviewButton(title)),
      Wait.until(dialog(), isVisible()),
      Wait.until(commentField(), isVisible()),
      Wait.until(returnDisabled(), isVisible()),
      Enter.theValue(comment).into(commentField()),
      Click.on(returnButton()),
      Wait.upTo(Duration.ofSeconds(10)).until(queueItem(title), not(isVisible())),
    ),

  approveDraft: (title: string) =>
    Task.where(
      `#actor aprova ${title}`,
      Wait.until(reviewButton(title), isVisible()),
      Click.on(reviewButton(title)),
      Wait.until(approveButton(), isVisible()),
      Click.on(approveButton()),
      Wait.upTo(Duration.ofSeconds(10)).until(schoolHeading(), isVisible()),
    ),

  seesEmptyQueue: () =>
    Task.where(
      '#actor vê a fila sem rascunhos',
      Wait.upTo(Duration.ofSeconds(10)).until(emptyQueue(), isVisible()),
      Ensure.that(Text.of(emptyQueue()), includes('Nenhum rascunho aguardando revisão.')),
    ),

  seesDueDateAndDevolutiva: (title: string, comment: string) =>
    Task.where(
      `#actor vê prazo e devolutiva de ${title}`,
      Wait.upTo(Duration.ofSeconds(10)).until(dueInQueue(title), isVisible()),
      Wait.until(devolutivaInQueue(comment), isVisible()),
      Ensure.that(Text.of(devolutivaInQueue(comment)), includes(`Devolutiva: ${comment}`)),
    ),

  itemLeftQueue: (title: string) =>
    Task.where(
      `#actor confirma que ${title} saiu da fila`,
      Ensure.that(queueItem(title), not(isVisible())),
    ),

  seesDraftInQueue: (title: string) =>
    Task.where(
      `#actor vê ${title} na fila`,
      Wait.upTo(Duration.ofSeconds(10)).until(reviewButton(title), isVisible()),
    ),

  seesDevolutivaOnPlan: (planId: string, comment: string) =>
    Task.where(
      '#actor vê a devolutiva no plano',
      Navigate.to(`/planos/${planId}`),
      Wait.upTo(Duration.ofSeconds(10)).until(planDevolutiva(), isVisible()),
      Ensure.that(Text.of(planDevolutiva()), includes(`Devolutiva do coordenador: ${comment}`)),
    ),
}
