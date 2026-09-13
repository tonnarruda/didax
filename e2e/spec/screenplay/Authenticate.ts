import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement } from '@serenity-js/web'

const emailField = () => PageElement.located(By.id('login-email')).describedAs('e-mail')
const passwordField = () => PageElement.located(By.id('login-password')).describedAs('senha')
const submit = () => PageElement.located(By.css('button.login__submit')).describedAs('Entrar')
const signOut = () =>
  PageElement.located(By.xpath("//button[normalize-space()='Sair']")).describedAs('Sair')
const loggedIn = () =>
  PageElement.located(By.css('button[aria-label="Notificações"]')).describedAs('Notificações')
const loginTitle = () =>
  PageElement.located(By.css('.login__title')).describedAs('título Entrar no Didax')

export const Authenticate = {
  asCoordinator: () => Authenticate.with('celia@escola.didax', 'Didax!demo'),
  asProfessor: () => Authenticate.with('ana@escola.didax', 'Didax!demo'),
  asStudent: () => Authenticate.with('ana.beatriz@aluno.didax', 'Didax!demo'),

  with: (email: string, password: string) =>
    Task.where(
      `#actor entra como ${email}`,
      Navigate.to('/login'),
      Wait.upTo(Duration.ofSeconds(10)).until(emailField(), isVisible()),
      Enter.theValue(email).into(emailField()),
      Enter.theValue(password).into(passwordField()),
      Click.on(submit()),
      Wait.upTo(Duration.ofSeconds(10)).until(loggedIn(), isVisible()),
    ),

  signOut: () =>
    Task.where(
      '#actor sai da sessão',
      Click.on(signOut()),
      Wait.upTo(Duration.ofSeconds(10)).until(loginTitle(), isVisible()),
    ),
}
