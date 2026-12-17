import { useEffect, useId, useRef } from 'react'
import { createPortal } from 'react-dom'
import { IconButton } from '../IconButton/IconButton'
import { isTopModal, pushModal, removeModal } from './modalStack'
import './Modal.css'

const FOCUSABLE = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  // Поле формули MathLive: фокус живе в його shadow DOM, а сам елемент
  // tabindex не має.
  'math-field:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

/**
 * Діалог поверх сторінки.
 *
 * - фокус переходить у діалог (на перший контрол вмісту),
 *   Tab і Shift+Tab ходять по колу всередині, після закриття фокус
 *   повертається туди, звідки діалог відкрили;
 * - Esc і клік по затемненню закривають; `dismissible={false}` вимикає це,
 *   поки йде збереження;
 * - сторінка під діалогом не прокручується.
 */
export function Modal({ children, description, dismissible = true, onClose, size = 'md', title }) {
  const panelRef = useRef(null)
  const titleId = useId()
  const descriptionId = useId()
  const modalId = useId()

  // Обробник читає актуальні пропси через ref: ефект нижче не перезапускається,
  // коли батько передає новий onClose, і фокус не стрибає посеред вводу.
  const latest = useRef({ dismissible, onClose })

  useEffect(() => {
    latest.current = { dismissible, onClose }
  })

  useEffect(() => {
    const panel = panelRef.current
    const previouslyFocused = document.activeElement

    pushModal(modalId)

    // Спершу — перший контрол вмісту, а не хрестик у заголовку: у формі це
    // перше поле, у підтвердженні — безпечна «Скасувати».
    if (!panel.contains(document.activeElement)) {
      const first =
        panel.querySelector(`.modal-body :is(${FOCUSABLE})`) ?? panel.querySelector(FOCUSABLE)

      ;(first ?? panel).focus()
    }

    const handleKeyDown = (event) => {
      if (!isTopModal(modalId)) {
        return
      }

      if (event.key === 'Escape' && latest.current.dismissible) {
        event.stopPropagation()
        latest.current.onClose()

        return
      }

      if (event.key !== 'Tab') {
        return
      }

      const focusable = [...panel.querySelectorAll(FOCUSABLE)]

      if (focusable.length === 0) {
        event.preventDefault()
        panel.focus()

        return
      }

      const first = focusable[0]
      const last = focusable[focusable.length - 1]

      if (event.shiftKey && (document.activeElement === first || document.activeElement === panel)) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first.focus()
      }
    }

    document.addEventListener('keydown', handleKeyDown)

    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      removeModal(modalId)

      if (previouslyFocused instanceof HTMLElement && previouslyFocused.isConnected) {
        previouslyFocused.focus()
      }
    }
  }, [modalId])

  const handleOverlayMouseDown = (event) => {
    // mousedown, а не click: якщо виділення тексту в полі почалось усередині
    // діалогу й закінчилось на затемненні, діалог не повинен закритись.
    if (event.target === event.currentTarget && dismissible) {
      onClose()
    }
  }

  return createPortal(
    <div className="modal-overlay" onMouseDown={handleOverlayMouseDown} role="presentation">
      <div
        aria-describedby={description ? descriptionId : undefined}
        aria-labelledby={titleId}
        aria-modal="true"
        className={`modal-panel modal-panel--${size}`}
        ref={panelRef}
        role="dialog"
        tabIndex={-1}
      >
        <div className="modal-header">
          <div>
            <h2 id={titleId}>{title}</h2>
            {description && (
              <p className="modal-description" id={descriptionId}>
                {description}
              </p>
            )}
          </div>
          <IconButton disabled={!dismissible} icon="close" label="Закрити" onClick={onClose} />
        </div>

        <div className="modal-body">{children}</div>
      </div>
    </div>,
    document.body,
  )
}
