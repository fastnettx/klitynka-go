// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { LoadError } from './LoadError'

const BACK = { label: 'До курсів', to: '/courses' }

function renderError(props) {
  return render(
    <LoadError back={BACK} {...props}>
      Не вдалося відкрити курс.
    </LoadError>,
  )
}

describe('LoadError', () => {
  afterEach(cleanup)

  it.each([403, 404])('на %i веде назад, а не пропонує повтор', (errorStatus) => {
    renderError({ errorStatus, onRetry: vi.fn() })

    expect(screen.getByRole('heading', { name: 'Цього немає або воно вам недоступне' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'До курсів' }).getAttribute('href')).toBe('/courses')
    expect(screen.queryByRole('button', { name: 'Спробувати ще раз' })).toBeNull()
  })

  it('на збій мережі чи сервера пропонує повтор', () => {
    const onRetry = vi.fn()

    renderError({ errorStatus: 0, onRetry })
    fireEvent.click(screen.getByRole('button', { name: 'Спробувати ще раз' }))

    expect(screen.getByText('Не вдалося відкрити курс.')).toBeTruthy()
    expect(onRetry).toHaveBeenCalledTimes(1)
  })
})
