import { Link } from '@inertiajs/react'
import { Icon } from '../Icon/Icon'
import './Button.css'

/**
 * Кнопка застосунку. Варіанти: primary — головна дія екрана (одна на екран чи
 * діалог), secondary — звичайна, ghost — тиха, danger — видалення.
 *
 * З `to` малює посилання Inertia з виглядом кнопки: перехід лишається
 * посиланням (можна відкрити в новій вкладці), а не кнопкою з navigate().
 * З `href` — звичайне посилання за межі застосунку (Google, адмінка).
 */
export function Button({
  block = false,
  children,
  className = '',
  disabled = false,
  href,
  icon,
  loading = false,
  loadingText,
  size = 'md',
  to,
  type = 'button',
  variant = 'secondary',
  ...rest
}) {
  const classes = [
    'button',
    `button--${variant}`,
    `button--${size}`,
    block ? 'button--block' : '',
    loading ? 'is-loading' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')

  const content = (
    <>
      {loading ? (
        <span aria-hidden="true" className="button-spinner" />
      ) : (
        icon && <Icon name={icon} size={size === 'sm' ? 16 : 18} />
      )}
      <span>{loading && loadingText ? loadingText : children}</span>
    </>
  )

  if (to || href) {
    // Посилання не вміє бути disabled. Неактивна кнопка-посилання стає
    // звичайним елементом без href: не переходить і не ловить фокус.
    if (disabled || loading) {
      return (
        <span aria-busy={loading || undefined} aria-disabled="true" className={`${classes} is-disabled`} role="link">
          {content}
        </span>
      )
    }

    if (href) {
      return (
        <a className={classes} href={href} {...rest}>
          {content}
        </a>
      )
    }

    return (
      <Link className={classes} href={to} {...rest}>
        {content}
      </Link>
    )
  }

  return (
    <button
      aria-busy={loading || undefined}
      className={classes}
      disabled={disabled || loading}
      type={type}
      {...rest}
    >
      {content}
    </button>
  )
}
