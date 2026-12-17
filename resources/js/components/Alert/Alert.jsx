import { Icon } from '../Icon/Icon'
import './Alert.css'

const ICONS = { info: 'info', success: 'check', error: 'alert' }

/**
 * Повідомлення в межах форми чи екрана: помилка запиту, пояснення, успіх.
 * Помилка оголошується скрінрідеру одразу (role="alert"), решта — ввічливо.
 */
export function Alert({ action, children, tone = 'info' }) {
  return (
    <div className={`alert alert--${tone}`} role={tone === 'error' ? 'alert' : 'status'}>
      <Icon className="alert-icon" name={ICONS[tone]} />
      <div className="alert-body">
        <div>{children}</div>
        {action && <div className="alert-action">{action}</div>}
      </div>
    </div>
  )
}
