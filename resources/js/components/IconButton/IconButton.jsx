import { Icon } from '../Icon/Icon'
import './IconButton.css'

/**
 * Кнопка лише з іконкою. `label` обовʼязковий: це її імʼя для скрінрідера
 * і підказка при наведенні — без нього кнопку неможливо зрозуміти.
 */
export function IconButton({
  className = '',
  icon,
  label,
  size = 'md',
  type = 'button',
  variant = 'ghost',
  ...rest
}) {
  return (
    <button
      aria-label={label}
      className={`icon-button icon-button--${variant} icon-button--${size} ${className}`.trim()}
      title={label}
      type={type}
      {...rest}
    >
      <Icon name={icon} size={size === 'sm' ? 16 : 20} />
    </button>
  )
}
