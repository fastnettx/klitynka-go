import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Icon } from '../Icon/Icon'
import { IconButton } from '../IconButton/IconButton'
import { ToastContext } from './toastContext'
import './Toast.css'

// Помилку треба встигнути прочитати й зрозуміти, тому вона висить довше.
const DURATION_MS = { info: 5000, success: 4000, error: 8000 }
const ICONS = { info: 'info', success: 'check', error: 'alert' }
const MAX_VISIBLE = 3

let nextId = 1

export function ToastProvider({ children }) {
  const [toasts, setToasts] = useState([])

  const dismiss = useCallback((id) => {
    setToasts((current) => current.filter((toast) => toast.id !== id))
  }, [])

  const show = useCallback((message, { tone = 'info' } = {}) => {
    const id = nextId++

    setToasts((current) => [...current, { id, message, tone }].slice(-MAX_VISIBLE))

    return id
  }, [])

  const value = useMemo(
    () => ({
      show,
      dismiss,
      info: (message) => show(message, { tone: 'info' }),
      success: (message) => show(message, { tone: 'success' }),
      error: (message) => show(message, { tone: 'error' }),
    }),
    [dismiss, show],
  )

  return (
    <ToastContext.Provider value={value}>
      {children}
      {/* Живі області — самі повідомлення (alert для помилок, status для решти).
          Контейнер лише групує їх: якби він теж був aria-live, скрінрідер
          читав би кожне повідомлення двічі. */}
      <div aria-label="Сповіщення" className="toast-region" role="region">
        {toasts.map((toast) => (
          <ToastItem key={toast.id} onDismiss={dismiss} toast={toast} />
        ))}
      </div>
    </ToastContext.Provider>
  )
}

function ToastItem({ onDismiss, toast }) {
  const timerRef = useRef(null)
  // Курсор і фокус рахуються окремо: повідомлення зникає, лише коли його не
  // тримає жоден із них. Інакше відведена миша запускала б таймер, поки
  // фокус ще на кнопці «Закрити».
  const holdRef = useRef({ hover: false, focus: false })

  const restart = useCallback(() => {
    window.clearTimeout(timerRef.current)

    if (holdRef.current.hover || holdRef.current.focus) {
      return
    }

    timerRef.current = window.setTimeout(() => onDismiss(toast.id), DURATION_MS[toast.tone])
  }, [onDismiss, toast.id, toast.tone])

  const hold = (key, value) => {
    holdRef.current[key] = value
    restart()
  }

  useEffect(() => {
    restart()

    return () => window.clearTimeout(timerRef.current)
  }, [restart])

  return (
    <div
      className={`toast toast--${toast.tone}`}
      onBlur={() => hold('focus', false)}
      onFocus={() => hold('focus', true)}
      onMouseEnter={() => hold('hover', true)}
      onMouseLeave={() => hold('hover', false)}
      role={toast.tone === 'error' ? 'alert' : 'status'}
    >
      <Icon className="toast-icon" name={ICONS[toast.tone]} />
      <p className="toast-message">{toast.message}</p>
      <IconButton icon="close" label="Закрити сповіщення" onClick={() => onDismiss(toast.id)} size="sm" />
    </div>
  )
}
