import { Ensure, equals, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const menuItem = (label: string) =>
  PageElement.located(By.xpath(`//aside[@id='app-sidebar']//a[contains(normalize-space(.), '${label}')]`)).describedAs(
    `item ${label} do menu`,
  )
const outOfPlanTitle = () =>
  PageElement.located(By.xpath("//h1[normalize-space()='Recurso fora do plano da escola']")).describedAs(
    'título "fora do plano"',
  )
const outOfPlanText = () =>
  PageElement.located(By.css('.page-head__subtitle')).describedAs('texto "fora do plano"')
const loginError = () =>
  PageElement.located(By.css('.login__error[role="alert"]')).describedAs('aviso no login')

/** SPEC-022: módulos por escola vistos pela tela. */
export const Modules = {
  seesMenuItem: (label: string) =>
    Task.where(
      `#actor vê ${label} no menu`,
      Wait.upTo(Duration.ofSeconds(10)).until(menuItem(label), isVisible()),
    ),

  doesNotSeeMenuItem: (label: string) =>
    Task.where(`#actor não vê ${label} no menu`, Ensure.that(menuItem(label), not(isVisible()))),

  opensOutOfPlan: (path: string) =>
    Task.where(
      `#actor abre ${path} e vê que o recurso não é do plano`,
      Navigate.to(path),
      Wait.upTo(Duration.ofSeconds(10)).until(outOfPlanTitle(), isVisible()),
      Ensure.that(Text.of(outOfPlanText()), equals('Este recurso não faz parte do plano da sua escola.')),
    ),

  clicksMenuItem: (label: string) => Task.where(`#actor clica em ${label}`, Click.on(menuItem(label))),

  isBackAtLoginWithSuspension: () =>
    Task.where(
      '#actor volta ao login com o aviso de escola suspensa',
      Wait.upTo(Duration.ofSeconds(10)).until(loginError(), isVisible()),
      Ensure.that(Text.of(loginError()), includes('O acesso da sua escola está desativado')),
    ),
}
