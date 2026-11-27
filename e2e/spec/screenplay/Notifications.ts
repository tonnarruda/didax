import { Ensure, equals, isPresent, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, isVisible, PageElement, Text } from '@serenity-js/web'

const bell = () =>
  PageElement.located(By.css('button[aria-label="Notificações"]')).describedAs('Notificações')
const badge = () => PageElement.located(By.css('.bell__badge')).describedAs('badge de não lidas')
const item = (title: string) =>
  PageElement.located(
    By.xpath(`//div[@aria-label='Notificações']//button[contains(@class,'notif-panel__item')][.//strong[normalize-space()='${title}']]`),
  ).describedAs(`notificação ${title}`)
// O h1 do calendário é só para leitor de tela (o título visível é o período):
// basta estar na página.
const calendarHeading = () =>
  PageElement.located(By.xpath("//h1[normalize-space()='Calendário']")).describedAs('Calendário')

export const Notifications = {
  markEventRead: (title: string) =>
    Task.where(
      `#actor marca ${title} como lida`,
      Wait.upTo(Duration.ofSeconds(10)).until(bell(), isVisible()),
      Wait.until(badge(), isVisible()),
      Ensure.that(Text.of(badge()), equals('1')),
      Click.on(bell()),
      Wait.until(item(title), isVisible()),
      Click.on(item(title)),
      Wait.upTo(Duration.ofSeconds(10)).until(calendarHeading(), isPresent()),
      Ensure.that(badge(), not(isVisible())),
    ),
}
