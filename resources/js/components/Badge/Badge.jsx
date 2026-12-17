import './Badge.css'

/**
 * Невелика позначка з текстом. Тон задає колір; колір завжди йде разом із
 * текстом, тому зміст не губиться для тих, хто кольору не розрізняє.
 *
 * `color` — будь-який CSS-колір із токенів (наприклад, `var(--subject-algebra)`),
 * коли тону з переліку не досить.
 */
export function Badge({ children, className = '', color, dot = false, tone = 'neutral' }) {
  const style = color ? { '--badge-color': color } : undefined

  return (
    <span className={`badge badge--${tone} ${className}`.trim()} style={style}>
      {dot && <span aria-hidden="true" className="badge-dot" />}
      {children}
    </span>
  )
}
