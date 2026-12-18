// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vite-plus/test'
import { MathInput } from './MathInput'

// Справжній MathLive у jsdom не працює (немає розкладки й шрифтів). Підміняємо
// реєстрацію: поле лишається <math-field>, а значення — його властивістю value.
const mathlive = vi.hoisted(() => ({ MathfieldElement: { fontsDirectory: 'fonts', soundsDirectory: 'sounds' } }))

vi.mock('mathlive', () => mathlive)

describe('MathInput', () => {
  it('показує поле з підписом, підказкою й помилкою', async () => {
    render(<MathInput error="Введіть правильний вираз." hint="/ — дріб" label="Правильна відповідь" />)

    const field = screen.getByLabelText('Правильна відповідь')

    expect(field.tagName.toLowerCase()).toBe('math-field')
    expect(field.getAttribute('aria-invalid')).toBe('true')
    expect(field.getAttribute('math-virtual-keyboard-policy')).toBe('auto')
    expect(screen.getByText('/ — дріб')).toBeTruthy()
    expect(screen.getByText('Введіть правильний вираз.')).toBeTruthy()
    await waitFor(() => expect(mathlive.MathfieldElement.fontsDirectory).toBeNull())
    expect(mathlive.MathfieldElement.soundsDirectory).toBeNull()
  })

  it('записує значення в поле після завантаження MathLive і віддає LaTeX при вводі', async () => {
    const onChange = vi.fn()

    render(<MathInput label="Формула" onChange={onChange} value={String.raw`\frac{3}{4}`} />)

    const field = screen.getByLabelText('Формула')

    await waitFor(() => expect(field.value).toBe(String.raw`\frac{3}{4}`))

    field.value = String.raw`\sqrt{2}`
    fireEvent(field, new Event('input'))

    expect(onChange).toHaveBeenCalledWith(String.raw`\sqrt{2}`)
  })

  it('оновлює поле, коли значення змінили ззовні', async () => {
    const { rerender } = render(<MathInput label="Формула" value="x" />)
    const field = screen.getByLabelText('Формула')

    await waitFor(() => expect(field.value).toBe('x'))

    rerender(<MathInput label="Формула" value="x^2" />)

    expect(field.value).toBe('x^2')
  })
})
