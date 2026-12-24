/** Endereço da escola no app. O clique não abre a linha da tabela. */
export function AccessLink({ url }: { url: string }) {
  return (
    <a href={url} target="_blank" rel="noreferrer" onClick={(e) => e.stopPropagation()}>
      {url.replace(/^https?:\/\//, '')}
    </a>
  )
}
