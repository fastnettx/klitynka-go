// @vitest-environment jsdom
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vite-plus/test'
import { MathText } from './MathText'

const renderText = (source, props = {}) => render(<MathText {...props}>{source}</MathText>).container

describe('MathText', () => {
  it('малює формули в рядку й окремим рядком через KaTeX', () => {
    const container = renderText(String.raw`Дріб $\frac{3}{4}$ і корінь:

$$
\sqrt{x^2 + 1}
$$`)

    expect(container.querySelectorAll('.katex')).toHaveLength(2)
    expect(container.querySelector('.katex-display')).toBeTruthy()
    // KaTeX додає MathML — формулу «чують» скрінрідери.
    expect(container.querySelector('math')).toBeTruthy()
    expect(screen.getByText(/Дріб/)).toBeTruthy()
  })

  it('малює систему рівнянь', () => {
    const container = renderText(String.raw`$$
\begin{cases} x + y = 3 \\ x - y = 1 \end{cases}
$$`)

    expect(container.querySelector('.katex-display')).toBeTruthy()
    expect(container.querySelector('.katex-error')).toBeNull()
  })

  it('помилка в LaTeX не ламає решту тексту', () => {
    const container = renderText(String.raw`До $\frac{1}{$ і після`)

    expect(container.textContent).toContain('після')
  })

  it('не вставляє сирий HTML: теги лишаються текстом', () => {
    // Шкідливий тег збираємо з частин: IDE не розбирає рядок як HTML і не сварить на нього.
    const image = ['<', 'img src=x onerror=alert(1)', '>'].join('')
    const container = renderText(`Текст <script>window.hacked = true</script> <b>жирно</b> ${image}`)

    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('[onerror]')).toBeNull()
    expect(window.hacked).toBeUndefined()
  })

  it('вирізає посилання javascript: і відкриває звичайні в новій вкладці безпечно', () => {
    const container = renderText('[клік](javascript:alert(1)) і [довідка](https://uk.wikipedia.org)')
    const links = [...container.querySelectorAll('a')]

    expect(links.some((link) => (link.getAttribute('href') ?? '').startsWith('javascript:'))).toBe(false)
    // Від небезпечного посилання лишається текст, а не <a href="">.
    expect(links).toHaveLength(1)
    expect(screen.getByText('клік').tagName).toBe('SPAN')

    const safe = screen.getByRole('link', { name: 'довідка' })

    expect(safe.getAttribute('target')).toBe('_blank')
    expect(safe.getAttribute('rel')).toContain('noopener')
  })

  it('у режимі plainLinks показує адресу текстом, а не посилання з підписом', () => {
    const { container } = render(<MathText plainLinks>{'[Ваша оцінка](https://example.com/x)'}</MathText>)

    expect(container.querySelector('a')).toBeNull()
    expect(screen.getByText('https://example.com/x')).toBeTruthy()
    expect(screen.queryByText('Ваша оцінка')).toBeNull()
  })

  it('не показує картинки з Markdown', () => {
    const container = renderText('![стежка](https://tracker.example/pixel.png)')

    expect(container.querySelector('img')).toBeNull()
  })

  it('формула не виконує \\href і \\includegraphics', () => {
    const container = renderText(String.raw`$\href{javascript:alert(1)}{x}$ $\includegraphics{https://tracker.example/a.png}$`)

    expect(container.querySelector('a')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
  })

  it('у режимі inline не додає абзаців', () => {
    const container = renderText('Варіант $x^2$', { inline: true })

    expect(container.querySelector('p')).toBeNull()
    expect(container.querySelector('span.math-text--inline .katex')).toBeTruthy()
  })
})
