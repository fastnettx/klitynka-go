import { useId, useRef } from 'react'
import './Tabs.css'

/**
 * Вкладки за шаблоном WAI-ARIA: Tab заходить на активну вкладку, стрілки
 * ←/→, Home і End перемикають. Вміст панелі малює той, хто викликає, —
 * через `children(activeId)` або окремо за `value`.
 */
export function Tabs({ children, label, onChange, tabs, value }) {
  const baseId = useId()
  const listRef = useRef(null)

  const focusTab = (index) => {
    const tab = tabs[(index + tabs.length) % tabs.length]

    onChange(tab.id)
    listRef.current?.querySelector(`[data-tab-id="${tab.id}"]`)?.focus()
  }

  const handleKeyDown = (event) => {
    const index = tabs.findIndex((tab) => tab.id === value)
    const moves = {
      ArrowRight: index + 1,
      ArrowLeft: index - 1,
      Home: 0,
      End: tabs.length - 1,
    }

    if (event.key in moves) {
      event.preventDefault()
      focusTab(moves[event.key])
    }
  }

  return (
    <div className="tabs">
      <div aria-label={label} className="tabs-list" onKeyDown={handleKeyDown} ref={listRef} role="tablist">
        {tabs.map((tab) => {
          const isActive = tab.id === value

          return (
            <button
              aria-controls={`${baseId}-panel`}
              aria-selected={isActive}
              className="tabs-tab"
              data-tab-id={tab.id}
              id={`${baseId}-tab-${tab.id}`}
              key={tab.id}
              onClick={() => onChange(tab.id)}
              role="tab"
              tabIndex={isActive ? 0 : -1}
              type="button"
            >
              {tab.label}
              {tab.count !== undefined && <span className="tabs-count">{tab.count}</span>}
            </button>
          )
        })}
      </div>

      {children && (
        <div
          aria-labelledby={`${baseId}-tab-${value}`}
          className="tabs-panel"
          id={`${baseId}-panel`}
          role="tabpanel"
        >
          {typeof children === 'function' ? children(value) : children}
        </div>
      )}
    </div>
  )
}
