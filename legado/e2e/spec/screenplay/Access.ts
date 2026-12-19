import { Ensure, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement } from '@serenity-js/web'

// A home do aluno abre com o cartão de saudação; o subtítulo é só dela.
const studentHome = () =>
  PageElement.located(
    By.xpath("//p[contains(@class,'greeting__subtitle')][contains(.,'Pronto para aprender hoje')]"),
  ).describedAs('home do aluno')
const professorHome = () =>
  PageElement.located(
    By.xpath("//h2[normalize-space()='O que você deseja fazer hoje?']"),
  ).describedAs('home do professor')
const approvalQueue = () =>
  PageElement.located(By.css('[aria-label="Fila de aprovação"]')).describedAs('fila de aprovação')
const headerApprove = () =>
  PageElement.located(
    By.xpath("//*[contains(@class,'ie-head__actions')]//button[contains(.,'Aprovar')]"),
  ).describedAs('Aprovar no editor')

export const Access = {
  studentStaysOnHomeFrom: (path: string) =>
    Task.where(
      `#actor permanece na área do aluno ao abrir ${path}`,
      Navigate.to(path),
      Wait.upTo(Duration.ofSeconds(10)).until(studentHome(), isVisible()),
      Ensure.that(approvalQueue(), not(isVisible())),
      Ensure.that(headerApprove(), not(isVisible())),
    ),

  professorStaysOnHomeFrom: (path: string) =>
    Task.where(
      `#actor permanece na home do professor ao abrir ${path}`,
      Navigate.to(path),
      Wait.upTo(Duration.ofSeconds(10)).until(professorHome(), isVisible()),
      Ensure.that(approvalQueue(), not(isVisible())),
    ),
}
