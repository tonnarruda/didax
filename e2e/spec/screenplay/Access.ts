import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement } from '@serenity-js/web'

const studentHome = () =>
  PageElement.located(By.xpath("//h1[normalize-space()='Minha área']")).describedAs('Minha área')

export const Access = {
  studentStaysOnHomeFrom: (path: string) =>
    Task.where(
      `#actor permanece na área do aluno ao abrir ${path}`,
      Navigate.to(path),
      Wait.upTo(Duration.ofSeconds(10)).until(studentHome(), isVisible()),
    ),
}
