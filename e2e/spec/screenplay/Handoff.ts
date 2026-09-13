import { Ensure, includes, not } from '@serenity-js/assertions'
import { Duration, Task, Wait } from '@serenity-js/core'
import { By, isVisible, Navigate, PageElement, Text } from '@serenity-js/web'

const title = (value: string) =>
  PageElement.located(By.xpath(`//h1[contains(@class,'page-head__title')][normalize-space()='${value}']`)).describedAs(
    `título ${value}`,
  )

export const Handoff = {
  opensPersistedAssessment: (expectedTitle: string) =>
    Task.where(
      `#actor abre a avaliação persistida ${expectedTitle}`,
      Navigate.to('/avaliacoes/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(title(expectedTitle), isVisible()),
      Ensure.that(Text.of(title(expectedTitle)), includes(expectedTitle)),
    ),

  opensPersistedMaterial: (expectedTitle: string) =>
    Task.where(
      `#actor abre o material persistido ${expectedTitle}`,
      Navigate.to('/materiais/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(title(expectedTitle), isVisible()),
      Ensure.that(Text.of(title(expectedTitle)), includes(expectedTitle)),
    ),

  doesNotCreateAssessmentFromSlides: (slidesTitle: string) =>
    Task.where(
      '#actor não cria avaliação a partir do handoff de slides',
      Navigate.to('/avaliacoes/novo?handoff=1'),
      Wait.upTo(Duration.ofSeconds(10)).until(title('Nova avaliação'), isVisible()),
      Ensure.that(Text.of(title('Nova avaliação')), includes('Nova avaliação')),
      Ensure.that(title(slidesTitle), not(isVisible())),
    ),
}
