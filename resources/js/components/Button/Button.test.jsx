// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vite-plus/test'
import { Button } from './Button'

describe('Button', () => {
  it('за замовчуванням — кнопка type="button", щоб не відправляти форму випадково', () => {
    render(<Button>Скасувати</Button>)

    expect(screen.getByRole('button', { name: 'Скасувати' }).getAttribute('type')).toBe('button')
  })

  it('викликає onClick', () => {
    const onClick = vi.fn()

    render(<Button onClick={onClick}>Зберегти</Button>)
    fireEvent.click(screen.getByRole('button', { name: 'Зберегти' }))

    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('під час завантаження неактивна, позначена aria-busy і показує текст процесу', () => {
    const onClick = vi.fn()

    render(
      <Button loading loadingText="Зберігаємо…" onClick={onClick}>
        Зберегти
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'Зберігаємо…' })

    expect(button.disabled).toBe(true)
    expect(button.getAttribute('aria-busy')).toBe('true')
    fireEvent.click(button)
    expect(onClick).not.toHaveBeenCalled()
  })

  it('з `href` стає звичайним посиланням за межі застосунку', () => {
    render(<Button href="https://example.com/auth">Продовжити з Google</Button>)

    expect(screen.getByRole('link', { name: 'Продовжити з Google' }).getAttribute('href')).toBe(
      'https://example.com/auth',
    )
  })

  it('з `to` стає посиланням, а не кнопкою', () => {
    render(
      <Button to="/register">Зареєструватися</Button>,
    )

    expect(screen.getByRole('link', { name: 'Зареєструватися' }).getAttribute('href')).toBe('/register')
    expect(screen.queryByRole('button')).toBeNull()
  })
})

describe('Button як посилання', () => {
  it('неактивне посилання не має href і позначене aria-disabled', () => {
    render(
      <Button disabled to="/next">
        Далі
      </Button>,
    )

    const link = screen.getByRole('link', { name: 'Далі' })

    expect(link.getAttribute('href')).toBeNull()
    expect(link.getAttribute('aria-disabled')).toBe('true')
  })
})
