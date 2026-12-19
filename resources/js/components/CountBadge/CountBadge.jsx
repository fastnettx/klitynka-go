import { unreadLabel } from '../../utils/notifications'
import './CountBadge.css'

const MAX_SHOWN = 99

/**
 * Червоний лічильник непрочитаних. Число бачать очима, а скрінрідер чує
 * «3 непрочитаних» — сама цифра поруч із назвою пункту нічого не пояснює.
 * `label` замінює цей текст, коли лічильник рахує інше («3 нові» в адмінці).
 */
export function CountBadge({ className = '', count, label }) {
  return (
    <span className={`count-badge ${className}`.trim()}>
      <span aria-hidden="true">{count > MAX_SHOWN ? `${MAX_SHOWN}+` : count}</span>
      <span className="visually-hidden">, {label ?? unreadLabel(count)}</span>
    </span>
  )
}
