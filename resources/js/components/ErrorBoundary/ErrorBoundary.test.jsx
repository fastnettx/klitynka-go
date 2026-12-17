// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vite-plus/test'
import { ErrorBoundary } from './ErrorBoundary'

function Broken({ error }) {
  throw error
}

function renderBoundary(children, resetKey = '/a') {
  return render(<ErrorBoundary resetKey={resetKey}>{children}</ErrorBoundary>)
}

describe('ErrorBoundary', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    window.sessionStorage.clear()
  })

  it('shows a way out instead of a blank screen', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})

    renderBoundary(<Broken error={new Error('boom')} />)

    expect(screen.getByRole('heading', { name: 'Сторінка не відкрилась' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Оновити сторінку' })).toBeTruthy()
  })

  it('explains a missing chunk after a release', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    // Перезавантаження вже було щойно — другий раз сторінка не перезавантажується.
    window.sessionStorage.setItem('klitynka:chunk-reload-at', String(Date.now()))

    renderBoundary(<Broken error={new TypeError('Failed to fetch dynamically imported module: /assets/x.js')} />)

    expect(screen.getByRole('heading', { name: 'Сайт оновився' })).toBeTruthy()
  })

  it('recovers on another address', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})

    const { rerender } = renderBoundary(<Broken error={new Error('boom')} />)

    rerender(
      <ErrorBoundary resetKey="/b">
        <p>Інша сторінка</p>
      </ErrorBoundary>,
    )

    expect(screen.getByText('Інша сторінка')).toBeTruthy()
  })
})
