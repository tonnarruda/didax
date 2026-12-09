import { Ensure, equals, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement, Text, Value } from '@serenity-js/web'

const title = (value: string) =>
  PageElement.located(
    By.xpath(`//h1[contains(@class,'page-head__title')][normalize-space()='${value}']`),
  ).describedAs(`título ${value}`)

// O editor de avaliação segue o do plano: o título é um campo editável no
// cabeçalho e o caminho diz em que tela se está.
const assessmentTitle = () =>
  PageElement.located(By.id('assessment-title')).describedAs('título da avaliação')
const assessmentCrumb = () =>
  PageElement.located(By.css('.pe-crumbs__here')).describedAs('caminho da avaliação')

const assessmentSubject = () =>
  PageElement.located(By.id('assessment-subject')).describedAs('disciplina da avaliação')
const assessmentGrade = () =>
  PageElement.located(By.id('assessment-grade')).describedAs('série da avaliação')
const materialSubject = () =>
  PageElement.located(By.id('material-subject')).describedAs('disciplina do material')
const materialGrade = () =>
  PageElement.located(By.id('material-grade')).describedAs('série do material')

export const Handoff = {
  opensPersistedAssessment: (expectedTitle: string, subject = 'História', grade = '9º ano') =>
    Task.where(
      `#actor abre a avaliação persistida ${expectedTitle}`,
      Navigate.to('/avaliacoes/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(Value.of(assessmentTitle()), equals(expectedTitle)),
      Ensure.that(Text.of(assessmentCrumb()), equals('Editar avaliação')),
      Ensure.that(Value.of(assessmentSubject()), equals(subject)),
      Ensure.that(Value.of(assessmentGrade()), equals(grade)),
    ),

  opensPersistedMaterial: (expectedTitle: string, subject = 'História', grade = '9º ano') =>
    Task.where(
      `#actor abre o material persistido ${expectedTitle}`,
      Navigate.to('/materiais/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(title(expectedTitle), isVisible()),
      Ensure.that(Text.of(title(expectedTitle)), includes(expectedTitle)),
      Ensure.that(Value.of(materialSubject()), equals(subject)),
      Ensure.that(Value.of(materialGrade()), equals(grade)),
    ),

  doesNotCreateAssessmentFromSlides: (slidesTitle: string) =>
    Task.where(
      '#actor não cria avaliação a partir do handoff de slides',
      Navigate.to('/avaliacoes/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(assessmentCrumb(), isVisible()),
      Ensure.that(Text.of(assessmentCrumb()), equals('Nova avaliação')),
      Ensure.that(Value.of(assessmentTitle()), not(equals(slidesTitle))),
    ),

  seesPersistedHandoffError: () =>
    Task.where(
      '#actor vê erro ao falhar o handoff persistido',
      Navigate.to('/avaliacoes/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(
        PageElement.located(By.css('.banner--error')).describedAs('banner de erro'),
        isVisible(),
      ),
      Ensure.that(
        Text.of(PageElement.located(By.css('.banner--error')).describedAs('banner de erro')),
        includes('Não foi possível recuperar o conteúdo do plano'),
      ),
    ),
}
