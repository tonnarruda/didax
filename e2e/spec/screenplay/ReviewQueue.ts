import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const queue = () =>
  PageElement.located(By.css('[aria-label="Fila de aprovação"]')).describedAs('fila de aprovação')
const reviewButton = (title: string) =>
  PageElement.located(
    By.xpath(
      `//li[contains(@class,'coord-queue__item')][.//strong[normalize-space()='${title}']]//button[normalize-space()='Revisar']`,
    ),
  ).describedAs(`Revisar ${title}`)
const commentField = () =>
  PageElement.located(By.css('.modal textarea.input')).describedAs('comentário pedagógico')
const returnButton = () =>
  PageElement.located(By.xpath("//footer[contains(@class,'modal__foot')]//button[normalize-space()='Devolver']")).describedAs('Devolver')
const returnDisabled = () =>
  PageElement.located(
    By.xpath("//footer[contains(@class,'modal__foot')]//button[normalize-space()='Devolver'][@disabled]"),
  ).describedAs('Devolver desabilitado')
const emptyQueue = () =>
  PageElement.located(By.css('.coord-panel__empty')).describedAs('fila vazia')
const dueInQueue = (title: string) =>
  PageElement.located(
    By.xpath(`//li[contains(@class,'coord-queue__item')][.//strong[normalize-space()='${title}']][contains(.,'Prazo:')]`),
  ).describedAs(`prazo de ${title}`)
const approveButton = () =>
  PageElement.located(By.xpath("//footer[contains(@class,'modal__foot')]//button[normalize-space()='Aprovar']")).describedAs('Aprovar')
const devolutivaInQueue = (comment: string) =>
  PageElement.located(By.xpath(`//li[contains(@class,'coord-queue__item')][contains(.,'Devolutiva: ${comment}')]`)).describedAs('devolutiva na fila')
const planDevolutiva = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner')][contains(.,'Devolutiva do coordenador')]"),
  ).describedAs('banner de devolutiva')
const successBanner = (text: string) =>
  PageElement.located(By.xpath(`//div[contains(@class,'banner')][contains(.,'${text}')]`)).describedAs(`aviso: ${text}`)
const reviewError = (text: string) =>
  PageElement.located(By.xpath(`//div[contains(@class,'modal')]//p[@role='alert'][contains(.,'${text}')]`)).describedAs(
    `erro no modal: ${text}`,
  )
const queueItem = (title: string) =>
  PageElement.located(
    By.xpath(`//li[contains(@class,'coord-queue__item')][.//strong[normalize-space()='${title}']]`),
  ).describedAs(`${title} na fila`)
const schoolHeading = () =>
  PageElement.located(By.css('.page-head__title')).describedAs('título da home')

export const ReviewQueue = {
  openHome: () =>
    Task.where(
      '#actor abre a visão da escola',
      Navigate.to('/coordenador'),
      Wait.upTo(Duration.ofSeconds(10)).until(queue(), isVisible()),
    ),

  returnDraft: (title: string, comment: string) =>
    Task.where(
      `#actor devolve ${title}`,
      Wait.until(reviewButton(title), isVisible()),
      Click.on(reviewButton(title)),
      Wait.until(commentField(), isVisible()),
      Wait.until(returnDisabled(), isVisible()),
      Enter.theValue(comment).into(commentField()),
      Click.on(returnButton()),
      // P0-4: devolver tira da fila até o professor reenviar; P0-5: confirmação visível.
      Wait.upTo(Duration.ofSeconds(10)).until(successBanner(`Plano “${title}” devolvido ao professor.`), isVisible()),
      Ensure.that(queueItem(title), not(isVisible())),
    ),

  approveFails: (title: string, message: string) =>
    Task.where(
      `#actor tenta aprovar ${title} e vê a recusa`,
      Wait.until(reviewButton(title), isVisible()),
      Click.on(reviewButton(title)),
      Wait.until(approveButton(), isVisible()),
      Click.on(approveButton()),
      Wait.upTo(Duration.ofSeconds(10)).until(reviewError(message), isVisible()),
      Ensure.that(approveButton(), isVisible()),
    ),

  seesApprovedNotice: (title: string) =>
    Task.where(
      `#actor vê a confirmação de aprovação de ${title}`,
      Wait.upTo(Duration.ofSeconds(10)).until(successBanner(`Plano “${title}” aprovado e publicado.`), isVisible()),
    ),

  approveDraft: (title: string) =>
    Task.where(
      `#actor aprova ${title}`,
      Wait.until(reviewButton(title), isVisible()),
      Click.on(reviewButton(title)),
      Wait.until(approveButton(), isVisible()),
      Click.on(approveButton()),
      Wait.upTo(Duration.ofSeconds(10)).until(successBanner(`Plano “${title}” aprovado e publicado.`), isVisible()),
      Wait.until(schoolHeading(), isVisible()),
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
      Ensure.that(
        PageElement.located(
          By.xpath(
            `//li[contains(@class,'coord-queue__item')][.//strong[normalize-space()='${title}']]`,
          ),
        ).describedAs('item na fila'),
        not(isVisible()),
      ),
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
