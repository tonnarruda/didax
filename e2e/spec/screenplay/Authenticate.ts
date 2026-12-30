import { Ensure, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement } from '@serenity-js/web'

const emailField = () => PageElement.located(By.id('login-email')).describedAs('e-mail')
const passwordField = () => PageElement.located(By.id('login-password')).describedAs('senha')
const submit = () => PageElement.located(By.css('button.login__submit')).describedAs('Entrar')
const signOut = () =>
  PageElement.located(By.css('button[aria-label="Sair"]')).describedAs('Sair')
const loggedIn = () =>
  PageElement.located(By.css('button[aria-label="Notificações"]')).describedAs('Notificações')
const loginTitle = () =>
  PageElement.located(By.css('.login__title')).describedAs('título Entrar no Didax')
const loginError = () =>
  PageElement.located(By.css('.login__error[role="alert"]')).describedAs('erro de login')

export const Authenticate = {
  asCoordinator: () => Authenticate.with('celia@escola.didax', 'Didax!demo'),
  asProfessor: () => Authenticate.with('ana@escola.didax', 'Didax!demo'),
  asStudent: () => Authenticate.with('ana.beatriz@aluno.didax', 'Didax!demo'),

  /** Entra na área home após `DidaxApi.seedSession` — o refresh no boot restaura a sessão. */
  enterSeeded: (homePath: string) =>
    Task.where(
      `#actor entra com sessão semeada em ${homePath}`,
      Navigate.to(homePath),
      Wait.upTo(Duration.ofSeconds(10)).until(loggedIn(), isVisible()),
    ),

  asCoordinatorSeeded: () => Authenticate.enterSeeded('/coordenador'),
  asProfessorSeeded: () => Authenticate.enterSeeded('/'),
  asStudentSeeded: () => Authenticate.enterSeeded('/aluno'),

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

  loginFails: (email: string, password: string) =>
    Task.where(
      `#actor falha ao entrar como ${email}`,
      Navigate.to('/login'),
      Wait.upTo(Duration.ofSeconds(10)).until(emailField(), isVisible()),
      Enter.theValue(email).into(emailField()),
      Enter.theValue(password).into(passwordField()),
      Click.on(submit()),
      Wait.upTo(Duration.ofSeconds(10)).until(loginError(), isVisible()),
      Ensure.that(loginTitle(), isVisible()),
      Ensure.that(loggedIn(), not(isVisible())),
    ),

  /** Após `DidaxApi.expireSession` + reload, o boot recebe 401 no refresh. */
  seesLoginAfterSessionExpired: () =>
    Task.where(
      '#actor vê a tela de login após sessão expirada',
      Wait.upTo(Duration.ofSeconds(10)).until(loginTitle(), isVisible()),
      Ensure.that(loggedIn(), not(isVisible())),
    ),

  signOut: () =>
    Task.where(
      '#actor sai da sessão',
      Click.on(signOut()),
      Wait.upTo(Duration.ofSeconds(10)).until(loginTitle(), isVisible()),
    ),
}
