import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

/** Classe `ie-head__actions` já existe no produto; texto Aprovar é o contrato visível. */
const headerApprove = () =>
  PageElement.located(
    By.xpath("//*[contains(@class,'ie-head__actions')]//button[contains(.,'Aprovar')]"),
  ).describedAs('Aprovar no editor')
const reviewTitle = () =>
  PageElement.located(
    By.xpath("//*[@role='dialog']//h2[normalize-space()='Revisão pedagógica']"),
  ).describedAs('Revisão pedagógica')
const modalApprove = () =>
  PageElement.located(
    By.xpath("//*[@role='dialog']//button[normalize-space()='Aprovar']"),
  ).describedAs('Aprovar no modal')
const schoolReadOnly = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner--')][contains(.,'Visão da escola — somente leitura')]"),
  ).describedAs('visão da escola somente leitura')
const draftHint = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'banner--')][contains(.,'Este plano fica em rascunho até o coordenador aprovar')]"),
  ).describedAs('aviso de rascunho')

export const PlanEditor = {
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
