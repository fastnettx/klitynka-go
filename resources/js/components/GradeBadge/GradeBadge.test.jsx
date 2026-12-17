// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vite-plus/test'
import { GradeBadge } from './GradeBadge'

describe('GradeBadge', () => {
  it('показує бали, відсоток, оцінку й рівень одним рядком', () => {
    const { container } = render(<GradeBadge grade={9} maxScore={18} percent={77.8} score={14} />)

    expect(container.textContent).toBe('14/18 · 78%9(достатній)')
    expect(screen.getByRole('img').getAttribute('aria-label')).toBe(
      '14 з 18 балів, 78%, оцінка 9, достатній рівень',
    )
  })

  it.each([
    [2, 'grade-badge--initial', 'початковий'],
    [5, 'grade-badge--medium', 'середній'],
    [8, 'grade-badge--sufficient', 'достатній'],
    [11, 'grade-badge--high', 'високий'],
  ])('оцінка %i має колір і назву свого рівня', (grade, className, level) => {
    render(<GradeBadge grade={grade} />)

    const badge = screen.getByRole('img')

    expect(badge.className).toContain(className)
    expect(badge.textContent).toContain(level)
  })

  it('дробові бали пише з комою', () => {
    const { container } = render(<GradeBadge grade={7} maxScore={10} percent={65} score={6.5} />)

    expect(container.textContent).toContain('6,5/10')
  })

  it('без оцінки, але з балами — лише бали', () => {
    const { container } = render(<GradeBadge maxScore={18} percent={61} score={11} />)

    expect(container.textContent).toBe('11/18 · 61%')
  })

  it('без даних — «Без оцінки», а не порожнє місце', () => {
    render(<GradeBadge />)

    expect(screen.getByText('Без оцінки')).toBeTruthy()
  })

  it('compact лишає тільки оцінку', () => {
    const { container } = render(<GradeBadge compact grade={10} maxScore={18} percent={90} score={16} />)

    expect(container.textContent).toBe('10')
  })
})

describe('GradeBadge compact без оцінки', () => {
  it('показує бали, а не порожню клітинку', () => {
    const { container } = render(<GradeBadge compact grade={null} maxScore={18} percent={78} score={14} />)

    expect(container.textContent).toBe('14/18')
  })
})
