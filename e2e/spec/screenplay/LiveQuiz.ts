import { Ensure, equals, includes } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, Click, Enter, isVisible, Navigate, PageElement, PageElements, Text } from '@serenity-js/web'

// Quiz ao vivo (SPEC-020). Seletores: id → role/aria-label → texto da tela.
const prompt = () => PageElement.located(By.css('textarea[aria-label="Enunciado"]')).describedAs('enunciado')
const saved = () => PageElement.located(By.xpath("//span[contains(@class,'quiz-save') and normalize-space()='Salvo']")).describedAs('Salvo')
const modeTitles = () => PageElements.located(By.css('[role="radiogroup"][aria-label="Modo da partida"] [role="radio"] strong')).describedAs('títulos dos cartões de modo')
const button = (name: string) => PageElement.located(By.xpath(`//button[normalize-space()='${name}']`)).describedAs(`botão ${name}`)
const stageCode = () => PageElement.located(By.xpath("//p[contains(@aria-label,'Código')]")).describedAs('código no telão')
const qr = () => PageElement.located(By.css('img[alt^="QR Code para entrar na sala"]')).describedAs('QR Code')
const nickname = () => PageElement.located(By.id('play-nick')).describedAs('apelido')
const heading = (text: string) => PageElement.located(By.xpath(`//h1[normalize-space()='${text}']`)).describedAs(text)

export const LiveQuiz = {
  editPrompt: (quizId: string, text: string) =>
    Task.where(
      `#actor reescreve o enunciado do quiz ${quizId}`,
      Navigate.to(`/quizzes/${quizId}`),
      Wait.upTo(Duration.ofSeconds(10)).until(prompt(), isVisible()),
      Enter.theValue(text).into(prompt()),
      Wait.upTo(Duration.ofSeconds(10)).until(saved(), isVisible()),
    ),

  opensRoomFromSetup: (quizId: string) =>
    Task.where(
      `#actor abre a sala do quiz ${quizId}`,
      Navigate.to(`/quizzes/${quizId}/jogar`),
      Wait.upTo(Duration.ofSeconds(10)).until(button('Abrir a sala'), isVisible()),
      // Decisão de 07/12/2026: só Clássico e Times na tela.
      Ensure.that(Text.ofAll(modeTitles()), equals(['Clássico', 'Times'])),
      Click.on(button('Abrir a sala')),
      Wait.upTo(Duration.ofSeconds(10)).until(stageCode(), isVisible()),
      Ensure.that(Text.of(stageCode()), equals('482 913')),
      Wait.until(qr(), isVisible()),
    ),

  joinsAnonymously: (code: string, nick: string) =>
    Task.where(
      `#actor entra na sala ${code} como ${nick}`,
      Navigate.to(`/jogar/${code}`),
      Wait.upTo(Duration.ofSeconds(10)).until(nickname(), isVisible()),
      Enter.theValue(nick).into(nickname()),
      Click.on(button('Entrar')),
      Wait.upTo(Duration.ofSeconds(10)).until(heading('Você está na sala!'), isVisible()),
      Ensure.that(Text.of(PageElement.located(By.css('.play__who'))), includes(nick)),
    ),
}
