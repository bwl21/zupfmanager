export const difficultyOptions = ['Easy', 'Medium', 'Hard', 'Expert'].map((label) => ({
  label,
  value: label.toLowerCase(),
}))

function priorities(labels: string[]) {
  return labels.map((label, index) => ({ label: `${index + 1} - ${label}`, value: index + 1 }))
}

export const priorityOptions = priorities(['Highest', 'High', 'Medium', 'Low'])
export const buildPriorityOptions = priorities([
  'Only highest priority songs',
  'High priority and above',
  'Medium priority and above',
  'All songs',
])

export function genreOptions(songs: Array<{ genre?: string } | undefined>) {
  const genres = songs.map((song) => song?.genre).filter((value): value is string => !!value)
  return [...new Set(['altchr', 'neuchr', 'saek', 'klass', 'trad', ...genres])].sort()
}
