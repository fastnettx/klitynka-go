// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vite-plus/test'
import { Modal } from './Modal'

function Harness({ dismissible = true, onClose = () => {} }) {
  const [isOpen, setIsOpen] = useState(false)

  return (
    <>
      <button onClick={() => setIsOpen(true)} type="button">
        Відкрити
      </button>
      {isOpen && (
        <Modal
          dismissible={dismissible}
          onClose={() => {
            onClose()
            setIsOpen(false)
          }}
          title="Новий курс"
        >
          <input aria-label="Назва" />
          <button type="button">Створити</button>
        </Modal>
      )}
    </>
  )
}

const open = () => {
  const opener = screen.getByRole('button', { name: 'Відкрити' })

  opener.focus()
  fireEvent.click(opener)

  return opener
}

describe('Modal', () => {
  it('має роль dialog і назву із заголовка', () => {
    render(<Harness />)
    open()

    const dialog = screen.getByRole('dialog', { name: 'Новий курс' })

    expect(dialog.getAttribute('aria-modal')).toBe('true')
  })

  it('переносить фокус на перший контрол вмісту, а не на хрестик', () => {
    render(<Harness />)
    open()

    expect(document.activeElement).toBe(screen.getByLabelText('Назва'))
  })

  it('Esc закриває і повертає фокус на кнопку, що відкрила', () => {
    const onClose = vi.fn()

    render(<Harness onClose={onClose} />)
    const opener = open()

    fireEvent.keyDown(document, { key: 'Escape' })

    expect(onClose).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(document.activeElement).toBe(opener)
  })

  it('Tab з останнього контролу переходить на перший — фокус не тікає зі сторінки', () => {
    render(<Harness />)
    open()

    const close = screen.getByRole('button', { name: 'Закрити' })
    const last = screen.getByRole('button', { name: 'Створити' })

    last.focus()
    fireEvent.keyDown(document, { key: 'Tab' })
    expect(document.activeElement).toBe(close)

    fireEvent.keyDown(document, { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(last)
  })

  it('клік по затемненню закриває, клік усередині — ні', () => {
    const onClose = vi.fn()

    render(<Harness onClose={onClose} />)
    open()

    fireEvent.mouseDown(screen.getByLabelText('Назва'))
    expect(onClose).not.toHaveBeenCalled()

    fireEvent.mouseDown(screen.getByRole('dialog').parentElement)
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it('поки dismissible={false}, Esc і затемнення не закривають', () => {
    const onClose = vi.fn()

    render(<Harness dismissible={false} onClose={onClose} />)
    open()

    fireEvent.keyDown(document, { key: 'Escape' })
    fireEvent.mouseDown(screen.getByRole('dialog').parentElement)

    expect(onClose).not.toHaveBeenCalled()
    expect(screen.getByRole('dialog')).toBeTruthy()
  })

  it('блокує прокрутку сторінки, поки відкритий', () => {
    render(<Harness />)
    open()
    expect(document.body.style.overflow).toBe('hidden')

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(document.body.style.overflow).toBe('')
  })
})

describe('Modal: вкладені діалоги', () => {
  function Nested({ open }) {
    return open ? (
      <Modal onClose={() => {}} title="Налаштування">
        <Modal onClose={() => {}} title="Видалити?">
          <button type="button">Так</button>
        </Modal>
      </Modal>
    ) : null
  }

  it('коли обидва закриваються разом, прокрутка сторінки повертається', () => {
    const { rerender } = render(<Nested open />)

    expect(document.body.style.overflow).toBe('hidden')

    rerender(<Nested open={false} />)

    expect(document.body.style.overflow).toBe('')
  })

  it('Esc закриває лише верхній діалог', () => {
    const outer = vi.fn()
    const inner = vi.fn()

    // Як у застосунку: підтвердження відкривається поверх уже відкритого діалогу.
    const Stack = ({ withInner }) => (
      <Modal onClose={outer} title="Налаштування">
        {withInner && (
          <Modal onClose={inner} title="Видалити?">
            <button type="button">Так</button>
          </Modal>
        )}
      </Modal>
    )
    const { rerender } = render(<Stack withInner={false} />)

    rerender(<Stack withInner />)
    fireEvent.keyDown(document, { key: 'Escape' })

    expect(inner).toHaveBeenCalledTimes(1)
    expect(outer).not.toHaveBeenCalled()
  })
})
