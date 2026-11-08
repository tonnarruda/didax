import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const headerApprove = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'ie-head__actions')]//button[normalize-space()='Aprovar']"),
  ).describedAs('Aprovar no editor')
const reviewTitle = () =>
  PageElement.located(By.xpath("//h2[contains(@class,'modal__title')][normalize-space()='Revisão pedagógica']")).describedAs(
    'Revisão pedagógica',
  )
const modalApprove = () =>
  PageElement.located(
    By.xpath("//footer[contains(@class,'modal__foot')]//button[normalize-space()='Aprovar']"),
  ).describedAs('Aprovar no modal')
const schoolReadOnly = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner')][contains(.,'Visão da escola — somente leitura')]"),
  ).describedAs('visão da escola somente leitura')
const draftHint = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner')][contains(.,'Enviado para aprovação em')]"),
  ).describedAs('aviso de rascunho enviado')
const submitButton = (label: string) =>
  PageElement.located(
    By.xpath(`//div[contains(@class,'ie-head__actions')]//button[normalize-space()='${label}']`),
  ).describedAs(`botão ${label}`)

export const PlanEditor = {
  /** P0-4: professor envia o rascunho para a fila da coordenação. */
  submitForApproval: (planId: string) =>
    Task.where(
      '#actor envia o plano para aprovação',
      Navigate.to(`/planos/${planId}`),
      Wait.upTo(Duration.ofSeconds(10)).until(submitButton('Enviar para aprovação'), isVisible()),
      Click.on(submitButton('Enviar para aprovação')),
      Wait.upTo(Duration.ofSeconds(10)).until(draftHint(), isVisible()),
      Ensure.that(submitButton('Aguardando aprovação'), isVisible()),
    ),

  approveFromEditor: (planId: string) =>
    Task.where(
      '#actor aprova o plano pelo editor',
      Navigate.to(`/coordenador/planos/${planId}`),
      Wait.upTo(Duration.ofSeconds(10)).until(headerApprove(), isVisible()),
      Click.on(headerApprove()),
      Wait.until(reviewTitle(), isVisible()),
      Click.on(modalApprove()),
      Wait.upTo(Duration.ofSeconds(10)).until(schoolReadOnly(), isVisible()),
      Ensure.that(Text.of(schoolReadOnly()), includes('Visão da escola — somente leitura')),
    ),

  professorDoesNotSeeApprove: (planId: string) =>
    Task.where(
      '#actor não vê Aprovar no plano',
      Navigate.to(`/planos/${planId}`),
      Wait.upTo(Duration.ofSeconds(10)).until(draftHint(), isVisible()),
      Ensure.that(headerApprove(), not(isVisible())),
    ),
}
