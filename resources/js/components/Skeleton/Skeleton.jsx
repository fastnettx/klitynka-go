import './Skeleton.css'

/**
 * Заглушка на місці даних, що вантажаться: сторінка зберігає форму, і
 * нічого не стрибає, коли дані приходять. Для скрінрідера — одне
 * повідомлення «Завантаження…» на весь блок, а не на кожну смужку.
 */
export function Skeleton({ height, lines = 1, variant = 'text', width }) {
  const style = { width, height }

  if (variant === 'text' && lines > 1) {
    return (
      <span aria-hidden="true" className="skeleton-lines">
        {Array.from({ length: lines }, (_, index) => (
          <span
            className="skeleton skeleton--text"
            key={index}
            style={index === lines - 1 ? { width: '60%' } : undefined}
          />
        ))}
      </span>
    )
  }

  return <span aria-hidden="true" className={`skeleton skeleton--${variant}`} style={style} />
}

/** Обгортка для групи заглушок: каже скрінрідеру, що йде завантаження. */
export function SkeletonGroup({ children, label = 'Завантаження…' }) {
  return (
    <div aria-busy="true" className="skeleton-group" role="status">
      <span className="visually-hidden">{label}</span>
      {children}
    </div>
  )
}
