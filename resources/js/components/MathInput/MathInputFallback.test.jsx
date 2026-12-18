// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vite-plus/test'
import { MathInput } from './MathInput'

// MathLive не завантажився (мережа впала або сайт оновився).
vi.mock('mathlive', () => {
  throw new Error('Failed to fetch dynamically imported module')
})

describe('MathInput без MathLive', () => {
  it('дає відповісти звичайним текстом', async () => {
    const onChange = vi.fn()

    render(<MathInput label="Відповідь" onChange={onChange} value="3/4" />)

    const input = await screen.findByRole('textbox', { name: 'Відповідь' })

    expect(input.value).toBe('3/4')
    expect(screen.getByText(/Редактор формул не завантажився/)).toBeTruthy()

    fireEvent.change(input, { target: { value: '1/2' } })
    expect(onChange).toHaveBeenCalledWith('1/2')
  })
})
