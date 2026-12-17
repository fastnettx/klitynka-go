import './Logo.css'

/**
 * Знак «Клітинки»: клітинка зошита, обведена чорнильним синім, і галочка
 * червоною ручкою викладача. `variant="mark"` — лише знак, без назви.
 *
 * Те саме зображення лежить у public/favicon.svg — змінюючи знак, оновіть обидва.
 */
export function Logo({ size = 32, variant = 'full' }) {
  const mark = (
    <svg
      aria-hidden="true"
      className="logo-mark"
      height={size}
      viewBox="0 0 32 32"
      width={size}
    >
      <rect className="logo-cell" height="26" rx="5" width="26" x="3" y="3" />
      <path className="logo-grid" d="M3 16h26M16 3v26" />
      <path className="logo-check" d="m9.5 16.5 4.5 4.5 9-10" />
    </svg>
  )

  if (variant === 'mark') {
    return mark
  }

  return (
    <span className="logo">
      {mark}
      <span className="logo-word">Клітинка</span>
    </span>
  )
}
