import { Ensure, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement } from '@serenity-js/web'

const studentHome = () =>
  PageElement.located(By.xpath("//h1[normalize-space()='Minha área']")).describedAs('Minha área')
const professorHome = () =>
  PageElement.located(
    By.xpath("//h2[normalize-space()='O que você deseja fazer hoje?']"),
  ).describedAs('home do professor')
const approvalQueue = () =>
  PageElement.located(By.css('[aria-label="Fila de aprovação"]')).describedAs('fila de aprovação')
const headerApprove = () =>
  PageElement.located(
    By.xpath("//div[contains(@class,'ie-head__actions')]//button[normalize-space()='Aprovar']"),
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
