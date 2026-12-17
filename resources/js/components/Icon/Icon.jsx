import { ICON_PATHS } from './iconPaths'

/**
 * Невеликий набір лінійних іконок 24×24. Іконка завжди декоративна: зміст
 * несе текст поруч або aria-label кнопки, тому тут aria-hidden.
 */
export function Icon({ name, size = 20, className }) {
  const path = ICON_PATHS[name]

  if (!path) {
    return null
  }

  return (
    <svg
      aria-hidden="true"
      className={className}
      fill="none"
      focusable="false"
      height={size}
      stroke="currentColor"
      strokeLinecap="round"
      strokeLinejoin="round"
      strokeWidth="2"
      viewBox="0 0 24 24"
      width={size}
    >
      <path d={path} />
    </svg>
  )
}
