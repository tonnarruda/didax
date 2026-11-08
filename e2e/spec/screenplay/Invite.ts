import { Ensure, equals, includes, isPresent, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement, Text, Value } from '@serenity-js/web'

const loginCode = () => PageElement.located(By.css('[data-testid="invite-login"]')).describedAs('login do convite')
const greeting = () => PageElement.located(By.css('.invite__name')).describedAs('nome no convite')
const password = () => PageElement.located(By.id('invite-password')).describedAs('nova senha')
const confirm = () => PageElement.located(By.id('invite-confirm')).describedAs('confirmação da senha')
const save = () => PageElement.located(By.css('button.login__submit')).describedAs('Salvar senha')
const alert = () => PageElement.located(By.css('.login__error[role="alert"]')).describedAs('alerta')
const notice = () => PageElement.located(By.css('.login__notice[role="status"]')).describedAs('aviso de senha criada')
const loginTitle = () => PageElement.located(By.css('.login__title')).describedAs('título da tela')
const loginField = () => PageElement.located(By.id('login-email')).describedAs('e-mail ou usuário')
const loginPassword = () => PageElement.located(By.id('login-password')).describedAs('senha')
const enter = () => PageElement.located(By.css('button.login__submit')).describedAs('Entrar')
const loggedIn = () =>
  PageElement.located(By.css('button[aria-label="Notificações"]')).describedAs('Notificações')

export const Invite = {
  /** IV-11: abre o link e vê nome e login. */
  opens: (token: string, name: string, login: string) =>
    Task.where(
      `#actor abre o convite de ${name}`,
      Navigate.to(`/convite#token=${token}`),
      Wait.upTo(Duration.ofSeconds(10)).until(loginCode(), isVisible()),
      Ensure.that(Text.of(greeting()), equals(name)),
      Ensure.that(Text.of(loginCode()), equals(login)),
    ),

  /** IV-11: senha e confirmação, depois cai no login com aviso e login preenchido. */
  setsPassword: (value: string, login: string) =>
    Task.where(
      '#actor cria a senha',
      Enter.theValue(value).into(password()),
      Enter.theValue(value).into(confirm()),
      Click.on(save()),
      Wait.upTo(Duration.ofSeconds(10)).until(notice(), isVisible()),
      Ensure.that(Text.of(loginTitle()), equals('Entrar no Didax')),
      Ensure.that(Value.of(loginField()), equals(login)),
    ),

  /** LG-01: entra com o login do convite e a senha nova. */
  logsInWith: (value: string) =>
    Task.where(
      '#actor entra com a senha nova',
      Enter.theValue(value).into(loginPassword()),
      Click.on(enter()),
      Wait.upTo(Duration.ofSeconds(10)).until(loggedIn(), isVisible()),
    ),

  /** Validação no cliente: o erro aparece e o formulário continua. */
  typesMismatchedPasswords: (a: string, b: string) =>
    Task.where(
      '#actor digita senhas diferentes',
      Enter.theValue(a).into(password()),
      Enter.theValue(b).into(confirm()),
      Click.on(save()),
      Wait.upTo(Duration.ofSeconds(5)).until(alert(), isVisible()),
      Ensure.that(Text.of(alert()), includes('não são iguais')),
      Ensure.that(password(), isPresent()),
    ),

  /** IV-12: convite inválido mostra a mensagem única e nenhum formulário. */
  seesInvalid: (hash: string) =>
    Task.where(
      '#actor vê o convite inválido',
      Navigate.to(`/convite${hash}`),
      Wait.upTo(Duration.ofSeconds(10)).until(alert(), isVisible()),
      Ensure.that(
        Text.of(alert()),
        equals('Este convite é inválido, expirou ou já foi usado. Peça um novo link à escola.'),
      ),
      Ensure.that(password(), not(isPresent())),
    ),
}

