import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, PageElement, Text } from '@serenity-js/web'

const today = () =>
  PageElement.located(By.xpath("//h2[normalize-space()='O que tenho para hoje']")).describedAs(
    'O que tenho para hoje',
  )
const todayPanel = () =>
  PageElement.located(
    By.xpath("//section[contains(@class,'stu-panel')][.//h2[normalize-space()='O que tenho para hoje']]"),
  ).describedAs('painel O que tenho para hoje')
const planWithoutLink = (title: string) =>
  PageElement.located(
    By.xpath(
      `//section[contains(@class,'stu-panel')][.//h2[normalize-space()='O que tenho para hoje']]//li[.//strong[normalize-space()='${title}'] and not(.//a)]`,
    ),
  ).describedAs(`plano ${title} sem link`)
const materialWithoutLink = (title: string) =>
  PageElement.located(
    By.xpath(
      `//section[contains(@class,'stu-panel')][.//h2[normalize-space()='O que tenho para hoje']]//li[.//strong[normalize-space()='${title}'] and contains(.,'Material') and not(.//a)]`,
    ),
  ).describedAs(`material ${title} sem link`)

export const StudentToday = {
  seesPublishedPlan: (title: string, homework: string) =>
    Task.where(
      `#actor vê ${title} no que tem para hoje`,
      Wait.upTo(Duration.ofSeconds(10)).until(today(), isVisible()),
      Ensure.that(Text.of(todayPanel()), includes(title)),
      Ensure.that(Text.of(todayPanel()), includes(homework)),
      Wait.until(planWithoutLink(title), isVisible()),
      Ensure.that(Text.of(todayPanel()), not(includes('Nada publicado nas suas turmas por enquanto.'))),
    ),

  seesEmptyToday: () =>
    Task.where(
      '#actor vê o hoje vazio',
      Wait.upTo(Duration.ofSeconds(10)).until(today(), isVisible()),
      Ensure.that(Text.of(todayPanel()), includes('Nada publicado nas suas turmas por enquanto.')),
    ),

  seesPublishedMaterial: (title: string) =>
    Task.where(
      `#actor vê o material ${title} no que tem para hoje`,
      Wait.upTo(Duration.ofSeconds(10)).until(today(), isVisible()),
      Ensure.that(Text.of(todayPanel()), includes(title)),
      Ensure.that(Text.of(todayPanel()), includes('Material')),
      Wait.until(materialWithoutLink(title), isVisible()),
      Ensure.that(Text.of(todayPanel()), not(includes('Nada publicado nas suas turmas por enquanto.'))),
    ),
}
