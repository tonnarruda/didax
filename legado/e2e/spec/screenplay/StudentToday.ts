import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, PageElement, Text } from '@serenity-js/web'

const today = () =>
  PageElement.located(By.xpath("//h2[normalize-space()='O que tenho para hoje']")).describedAs(
    'O que tenho para hoje',
  )
const todayPanel = () =>
  PageElement.located(
    By.xpath("//section[.//h2[normalize-space()='O que tenho para hoje']]"),
  ).describedAs('painel O que tenho para hoje')
const planWithoutLink = (title: string) =>
  PageElement.located(
    By.xpath(
      `//section[.//h2[normalize-space()='O que tenho para hoje']]//li[.//strong[normalize-space()='${title}'] and not(.//a)]`,
    ),
  ).describedAs(`plano ${title} sem link`)
const materialsPanel = () =>
  PageElement.located(By.xpath("//section[.//h2[normalize-space()='Materiais']]")).describedAs(
    'painel Materiais',
  )
const materialLink = (title: string) =>
  PageElement.located(
    By.xpath(
      `//section[.//h2[normalize-space()='Materiais']]//li//a[.//strong[normalize-space()='${title}'] and contains(.,'Material')]`,
    ),
  ).describedAs(`link do material ${title}`)
const materialHeading = (title: string) =>
  PageElement.located(By.xpath(`//h1[normalize-space()='${title}']`)).describedAs(`título ${title}`)

export const StudentToday = {
  seesPublishedPlan: (title: string, homework: string) =>
    Task.where(
      `#actor vê ${title} no que tem para hoje`,
      Wait.upTo(Duration.ofSeconds(10)).until(today(), isVisible()),
      Ensure.that(Text.of(todayPanel()), includes(title)),
      Ensure.that(Text.of(todayPanel()), includes(homework)),
      Wait.until(planWithoutLink(title), isVisible()),
    ),

  seesEmptyToday: () =>
    Task.where(
      '#actor vê o hoje vazio',
      Wait.upTo(Duration.ofSeconds(10)).until(today(), isVisible()),
      Ensure.that(Text.of(todayPanel()), includes('Nada para hoje nas suas turmas.')),
    ),

  seesPublishedMaterial: (title: string) =>
    Task.where(
      `#actor vê o material ${title} em Materiais, fora do que tem para hoje`,
      Wait.upTo(Duration.ofSeconds(10)).until(materialsPanel(), isVisible()),
      Ensure.that(Text.of(materialsPanel()), includes(title)),
      Wait.until(materialLink(title), isVisible()),
      Ensure.that(Text.of(todayPanel()), not(includes(title))),
    ),

  opensPublishedMaterial: (title: string, content: string) =>
    Task.where(
      `#actor abre o material ${title}`,
      Click.on(materialLink(title)),
      Wait.upTo(Duration.ofSeconds(10)).until(materialHeading(title), isVisible()),
      Ensure.that(Text.of(PageElement.located(By.css('main'))), includes(content)),
    ),
}
