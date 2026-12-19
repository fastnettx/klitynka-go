import { Link } from '@inertiajs/react'
import { useId } from 'react'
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

/** Сусідні пункти з однаковою `group` → блоки меню; пункти без групи — блок без заголовка. */
export function groupNavItems(items) {
  const groups = []

  for (const item of items) {
    const name = item.group ?? null
    const last = groups.at(-1)

    if (last && last.name === name) {
      last.items.push(item)
    } else {
      groups.push({ name, items: [item] })
    }
  }

  return groups
}

function NavLinkItem({ currentUrl, item, onNavigate }) {
  const active = item.to && isActivePath(currentUrl, item.to)

  return (
    <li>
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
          {item.badge > 0 && (
            <CountBadge className="sidebar-link-badge" count={item.badge} label={item.badgeLabel} />
          )}
        </Link>
      )}
    </li>
  )
}

/**
 * Бічне меню. `items` — пункти навігації { to | href, label, icon, badge, group }: які
 * саме, вирішує макет за роллю користувача. Пункти з `group` стають окремим блоком
 * із заголовком («Доступ» в адмінці). `currentUrl` — поточна адреса (`usePage().url`)
 * для підсвічування пункту. `onNavigate` закриває мобільне меню після переходу.
 * `area` — підпис поруч із логотипом («адмінка»).
 */
export function Sidebar({ area, currentUrl, items, onLogout, onNavigate, user }) {
  // Меню малюється двічі (бічна панель і мобільна шухляда) — id заголовків мають бути різні.
  const idPrefix = useId()

  return (
    <div className="sidebar">
      <Link
        aria-label={area ? `Клітинка — ${area}` : 'Клітинка — на головну'}
        className="sidebar-brand"
        href="/"
        onClick={onNavigate}
      >
        <Logo />
        {area && <span className="sidebar-area">{area}</span>}
      </Link>

      <nav aria-label="Головне меню" className="sidebar-nav">
        {groupNavItems(items).map((group, index) => (
          <div className="sidebar-group" key={`${group.name ?? ''}-${index}`}>
            {group.name && (
              <p className="sidebar-group-title" id={`${idPrefix}-group-${index}`}>
                {group.name}
              </p>
            )}
            <ul aria-labelledby={group.name ? `${idPrefix}-group-${index}` : undefined}>
              {group.items.map((item) => (
                <NavLinkItem
                  currentUrl={currentUrl}
                  item={item}
                  key={item.to ?? item.href}
                  onNavigate={onNavigate}
                />
              ))}
            </ul>
          </div>
        ))}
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
