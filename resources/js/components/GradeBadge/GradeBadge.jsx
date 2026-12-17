import { formatNumber, formatPercent, gradeLevel } from '../../utils/grading'
import './GradeBadge.css'

/**
 * Результат здачі одним рядком: `14/18 · 78% · 9 (достатній)`.
 *
 * Усі числа приходять із бекенду — фронт оцінку не рахує. Якщо оцінки ще
 * немає (здачу не перевірено), показуються лише бали, коли вони є.
 * `compact` лишає тільки оцінку — для тісних таблиць журналу; якщо оцінки
 * ще немає, лишає бали.
 */
export function GradeBadge({ compact = false, grade, maxScore, percent, score }) {
  const level = gradeLevel(grade)
  const hasScore = score !== null && score !== undefined && maxScore
  const hasPercent = percent !== null && percent !== undefined

  if (!level && !hasScore) {
    return <span className="grade-badge is-empty">Без оцінки</span>
  }

  const parts = []

  // Без оцінки компактний вигляд однаково показує бали — інакше клітинка
  // журналу лишилась би порожньою.
  if ((!compact || !level) && hasScore) {
    parts.push(`${formatNumber(score)}/${formatNumber(maxScore)}`)
  }

  if (!compact && hasPercent) {
    parts.push(formatPercent(percent))
  }

  const fullLabel = [
    hasScore ? `${formatNumber(score)} з ${formatNumber(maxScore)} балів` : null,
    hasPercent ? formatPercent(percent) : null,
    level ? `оцінка ${grade}, ${level.label} рівень` : null,
  ]
    .filter(Boolean)
    .join(', ')

  return (
    <span
      aria-label={fullLabel}
      className={`grade-badge${level ? ` grade-badge--${level.id}` : ''}`}
      role="img"
    >
      {parts.length > 0 && <span className="grade-badge-score">{parts.join(' · ')}</span>}
      {level && (
        <span className="grade-badge-grade">
          <strong>{grade}</strong>
          {!compact && <span className="grade-badge-level">({level.label})</span>}
        </span>
      )}
    </span>
  )
}
