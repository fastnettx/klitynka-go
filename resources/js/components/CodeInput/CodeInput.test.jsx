// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vite-plus/test'
import { CodeInput } from './CodeInput'

function Harness({ mode, onComplete = () => {} }) {
  const [value, setValue] = useState('')

  return (
    <>
      <CodeInput label="Код курсу" mode={mode} onChange={setValue} onComplete={onComplete} value={value} />
      <output data-testid="value">{value}</output>
    </>
  )
}

const cells = () => screen.getAllByRole('textbox')
const value = () => screen.getByTestId('value').textContent

describe('CodeInput', () => {
  it('шість клітинок у групі з підписом', () => {
    render(<Harness />)

    expect(screen.getByRole('group', { name: 'Код курсу' })).toBeTruthy()
    expect(cells()).toHaveLength(6)
    expect(cells()[0].getAttribute('aria-label')).toBe('Символ 1 з 6')
  })

  it('введений символ стає великою літерою, фокус іде далі', () => {
    render(<Harness />)

    fireEvent.change(cells()[0], { target: { value: 'a' } })

    expect(value()).toBe('A')
    expect(document.activeElement).toBe(cells()[1])
  })

  it('вставка розкладає код по клітинках і викликає onComplete', () => {
    const onComplete = vi.fn()

    render(<Harness onComplete={onComplete} />)
    fireEvent.paste(cells()[0], { clipboardData: { getData: () => ' abc-123 ' } })

    expect(value()).toBe('ABC123')
    expect(cells().map((cell) => cell.value)).toEqual(['A', 'B', 'C', '1', '2', '3'])
    expect(onComplete).toHaveBeenCalledWith('ABC123')
  })

  it('Backspace на порожній клітинці стирає попередню й повертається на неї', () => {
    render(<Harness />)
    fireEvent.paste(cells()[0], { clipboardData: { getData: () => 'AB' } })

    expect(document.activeElement).toBe(cells()[2])
    fireEvent.keyDown(cells()[2], { key: 'Backspace' })

    expect(value()).toBe('A')
    expect(document.activeElement).toBe(cells()[1])
  })

  it('у цифровому режимі пропускає лише цифри', () => {
    render(<Harness mode="numeric" />)

    fireEvent.paste(cells()[0], { clipboardData: { getData: () => '12a3-4' } })

    expect(value()).toBe('1234')
    expect(cells()[0].getAttribute('inputmode')).toBe('numeric')
  })

  it('недопустимий символ не записується', () => {
    render(<Harness />)

    fireEvent.change(cells()[0], { target: { value: '#' } })

    expect(value()).toBe('')
  })
})

describe('CodeInput: позиції клітинок', () => {
  it('автозаповнення з SMS у порожню клітинку не губить перший символ', () => {
    const onComplete = vi.fn()

    render(<Harness mode="numeric" onComplete={onComplete} />)
    fireEvent.change(cells()[0], { target: { value: '123456' } })

    expect(value()).toBe('123456')
    expect(onComplete).toHaveBeenCalledWith('123456')
  })

  it('символ, введений перед наявним, замінює його й не зачіпає сусідню клітинку', () => {
    render(<Harness />)
    fireEvent.paste(cells()[0], { clipboardData: { getData: () => 'AZ' } })

    fireEvent.change(cells()[0], { target: { value: 'bA' } })

    expect(cells().map((cell) => cell.value).slice(0, 2)).toEqual(['B', 'Z'])
  })

  it('стерта клітинка посередині не зсуває решту коду', () => {
    const onComplete = vi.fn()

    render(<Harness onComplete={onComplete} />)
    fireEvent.paste(cells()[0], { clipboardData: { getData: () => 'ABC123' } })
    onComplete.mockClear()

    fireEvent.keyDown(cells()[2], { key: 'Backspace' })

    expect(cells().map((cell) => cell.value)).toEqual(['A', 'B', '', '1', '2', '3'])
    expect(onComplete).not.toHaveBeenCalled()

    fireEvent.change(cells()[2], { target: { value: 'x' } })

    expect(value()).toBe('ABX123')
    expect(onComplete).toHaveBeenCalledWith('ABX123')
  })

  it('символ у пізнішій клітинці лишається на своєму місці', () => {
    render(<Harness />)

    fireEvent.change(cells()[3], { target: { value: 'x' } })

    expect(cells().map((cell) => cell.value)).toEqual(['', '', '', 'X', '', ''])
  })
})
