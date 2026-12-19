import { Ensure, includes } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const planTitle = (title: string) =>
  PageElement.located(By.xpath(`//span[contains(@class,'plan-card__title')][normalize-space()='${title}']`)).describedAs(
    `plano ${title}`,
  )
const actionsMenu = (title: string) =>
  PageElement.located(By.css(`button[aria-label="Ações de ${title}"]`)).describedAs(`menu de ${title}`)
const approveItem = () =>
  PageElement.located(By.xpath("//button[@role='menuitem'][normalize-space()='Aprovar']")).describedAs(
    'Aprovar na lista',
  )
const successBanner = () =>
  PageElement.located(By.css('.banner')).describedAs('banner de feedback')

export const PlanList = {
  seesDraft: (title: string) =>
    Task.where(
      `#actor vê o rascunho ${title} na lista`,
      Navigate.to('/planos'),
      Wait.upTo(Duration.ofSeconds(10)).until(planTitle(title), isVisible()),
    ),

  approveFromList: (title: string) =>
    Task.where(
      `#actor aprova ${title} pela lista`,
      Navigate.to('/coordenador/planos'),
      Wait.upTo(Duration.ofSeconds(10)).until(planTitle(title), isVisible()),
      Click.on(actionsMenu(title)),
      Wait.until(approveItem(), isVisible()),
      Click.on(approveItem()),
      Wait.upTo(Duration.ofSeconds(10)).until(successBanner(), isVisible()),
      Ensure.that(Text.of(successBanner()), includes('Plano aprovado e publicado')),
      Ensure.that(Text.of(successBanner()), includes(title)),
    ),
}
