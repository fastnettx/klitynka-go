import { Link } from '@inertiajs/react'
import { Avatar } from '../Avatar/Avatar'
import { CountBadge } from '../CountBadge/CountBadge'
import { Icon } from '../Icon/Icon'
import { Logo } from '../Logo/Logo'
import './Sidebar.css'

/** Пункт активний на своїй адресі й на вкладених: «Курси» світиться і на `/courses/5`. */
export function isActivePath(currentUrl, to) {
  const path = (currentUrl ?? '').split(/[?#]/)[0]

  return path === to || path.startsWith(`${to}/`)
}

/**
 * Бічне меню. `items` — пункти навігації { to | href, label, icon, badge }: які саме,
 * вирішує макет за роллю користувача. `currentUrl` — поточна адреса (`usePage().url`)
 * для підсвічування пункту. `onNavigate` закриває мобільне меню після переходу.
 */
export function Sidebar({ currentUrl, items, onLogout, onNavigate, user }) {
  return (
    <div className="sidebar">
      <Link aria-label="Клітинка — на головну" className="sidebar-brand" href="/" onClick={onNavigate}>
        <Logo />
      </Link>

      <nav aria-label="Головне меню" className="sidebar-nav">
        <ul>
          {items.map((item) => {
            const active = item.to && isActivePath(currentUrl, item.to)

            return (
              <li key={item.to ?? item.href}>
                {item.href ? (
                  <a className="sidebar-link" href={item.href}>
                    <Icon name={item.icon} />
                    <span>{item.label}</span>
                  </a>
                ) : (
                  <Link
                    aria-current={active ? 'page' : undefined}
                    className={`sidebar-link${active ? ' active' : ''}`}
                    href={item.to}
                    onClick={onNavigate}
                  >
                    <Icon name={item.icon} />
                    <span>{item.label}</span>
                    {item.badge > 0 && <CountBadge className="sidebar-link-badge" count={item.badge} />}
                  </Link>
                )}
              </li>
            )
          })}
        </ul>
      </nav>

      {user && (
        <div className="sidebar-user">
          <Avatar name={user.name} src={user.avatar_url} />
          <div className="sidebar-user-text">
            <strong>{user.name}</strong>
            <span>{user.email}</span>
          </div>
          <button className="sidebar-logout" onClick={onLogout} type="button">
            <Icon name="logout" size={18} />
            <span>Вийти</span>
          </button>
        </div>
      )}
    </div>
  )
}
