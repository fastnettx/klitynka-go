import { Button } from '../Button/Button'
import './PageHeader.css'

/**
 * Шапка екрана: «назад», надзаголовок, заголовок, опис і дії праворуч.
 * На телефоні дії переносяться під заголовок.
 */
export function PageHeader({ actions, back, children, description, eyebrow, title }) {
  return (
    <header className="page-header">
      <div className="page-header-main">
        {back && (
          <Button className="page-header-back" icon="arrowLeft" onClick={back.onClick} size="sm" to={back.to} variant="ghost">
            {back.label}
          </Button>
        )}
        {eyebrow && <p className="eyebrow">{eyebrow}</p>}
        <h1>{title}</h1>
        {description && <p className="page-header-description">{description}</p>}
        {children}
      </div>

      {actions && <div className="page-header-actions">{actions}</div>}
    </header>
  )
}
