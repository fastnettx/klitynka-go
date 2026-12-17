// @vitest-environment jsdom
import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vite-plus/test'
import { PhotoViewer } from './PhotoViewer'

describe('PhotoViewer', () => {
  it('гортаючи до фото без посилання, показує «недоступне», а не порожню картинку', () => {
    render(
      <PhotoViewer
        label="Фото до задачі 1"
        photos={[
          { id: 1, url: 'https://files.test/1.jpg' },
          { id: 2, url: null },
        ]}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Відкрити фото 1' }))
    const dialog = screen.getByRole('dialog')
    fireEvent.click(within(dialog).getByRole('button', { name: 'Наступне' }))

    expect(within(dialog).getByText('Фото 2 зараз недоступне')).toBeTruthy()
    expect(within(dialog).queryByRole('img')).toBeNull()
  })
})
