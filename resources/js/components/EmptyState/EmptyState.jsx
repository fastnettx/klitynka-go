import { Logo } from '../Logo/Logo'
import './EmptyState.css'

/**
 * Порожній стан на папері в клітинку: що тут буде і що зробити далі.
 * `action` — кнопка з наступним кроком; без неї екран — глухий кут.
 */
export function EmptyState({ action, children, title }) {
  return (
    <section className="empty-state paper-grid">
      <Logo size={48} variant="mark" />
      <h2>{title}</h2>
      {children && <div className="empty-state-text">{children}</div>}
      {action && <div className="empty-state-action">{action}</div>}
    </section>
  )
}
