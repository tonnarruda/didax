import { Ensure, equals } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const email = () => PageElement.located(By.id('bo-email')).describedAs('e-mail do operador')
const password = () => PageElement.located(By.id('bo-password')).describedAs('senha do operador')
const submit = () => PageElement.located(By.css('button.login__submit')).describedAs('Entrar')
const loginError = () => PageElement.located(By.css('.login__error[role="alert"]')).describedAs('erro de login')
const schoolsTitle = () => PageElement.located(By.css('h1.bo-head__title')).describedAs('título da página')
export const Backoffice = {
  logsIn: (user: string, pass: string) =>
    Task.where(
      `#actor entra no backoffice como ${user}`,
      Navigate.to('/backoffice'),
      Wait.upTo(Duration.ofSeconds(10)).until(email(), isVisible()),
      Enter.theValue(user).into(email()),
      Enter.theValue(pass).into(password()),
      Click.on(submit()),
      Wait.upTo(Duration.ofSeconds(10)).until(schoolsTitle(), isVisible()),
      // Depois do login o operador cai no Início (o que precisa de ação).
      Ensure.that(Text.of(schoolsTitle()), equals('Início')),
    ),

  failsToLogIn: (user: string, pass: string) =>
    Task.where(
      '#actor erra a senha do backoffice',
      Navigate.to('/backoffice'),
      Wait.upTo(Duration.ofSeconds(10)).until(email(), isVisible()),
      Enter.theValue(user).into(email()),
      Enter.theValue(pass).into(password()),
      Click.on(submit()),
      Wait.upTo(Duration.ofSeconds(5)).until(loginError(), isVisible()),
      Ensure.that(Text.of(loginError()), equals('E-mail ou senha inválidos.')),
    )
}
