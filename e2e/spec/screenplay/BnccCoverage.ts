import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement, Select, Text } from '@serenity-js/web'

const reportsHeading = () =>
  PageElement.located(By.xpath("//h1[normalize-space()='Relatórios']")).describedAs('Relatórios')
const main = () => PageElement.located(By.css('main')).describedAs('conteúdo')
const bimesterSelect = () =>
  PageElement.located(
    By.xpath("//select[contains(@class,'module-select')][.//option[normalize-space()='1º bimestre']]"),
  ).describedAs('bimestre')
const emptyMessage = 'Nenhuma habilidade coberta em planos publicados neste bimestre.'

export const BnccCoverage = {
  seesSkill: (code: string) =>
    Task.where(
      `#actor vê a cobertura ${code}`,
      Navigate.to('/relatorios'),
      Wait.upTo(Duration.ofSeconds(10)).until(reportsHeading(), isVisible()),
      Ensure.that(Text.of(main()), includes('Cobertura BNCC no bimestre')),
      Ensure.that(Text.of(main()), includes(code)),
    ),

  seesEmptyCoverage: () =>
    Task.where(
      '#actor vê cobertura BNCC vazia',
      Navigate.to('/relatorios'),
      Wait.upTo(Duration.ofSeconds(10)).until(reportsHeading(), isVisible()),
      Ensure.that(Text.of(main()), includes(emptyMessage)),
    ),

  switchesBimesterAndSeesEmpty: (hiddenCode: string) =>
    Task.where(
      '#actor troca o bimestre e vê cobertura vazia',
      Select.value('1').from(bimesterSelect()),
      Wait.upTo(Duration.ofSeconds(10)).until(Text.of(main()), includes(emptyMessage)),
      Ensure.that(Text.of(main()), not(includes(hiddenCode))),
    ),
}
