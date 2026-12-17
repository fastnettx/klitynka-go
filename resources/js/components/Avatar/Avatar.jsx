import { initialsOf } from '../../utils/initials'
import './Avatar.css'

/**
 * Фото або ініціали. Імʼя стоїть в `title` і `aria-label`, бо самі ініціали
 * людину не називають.
 */
export function Avatar({ name, size = 'md', src }) {
  return (
    <span aria-label={name} className={`avatar avatar--${size}`} role="img" title={name}>
      {src ? <img alt="" src={src} /> : <span aria-hidden="true">{initialsOf(name)}</span>}
    </span>
  )
}
