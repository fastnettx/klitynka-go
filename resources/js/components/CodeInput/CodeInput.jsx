import { useId, useRef } from 'react'
import './CodeInput.css'

const FILTERS = {
  // Регістр не важить: учень переписує код з дошки, і «a» та «A» — одне й те саме.
  alphanumeric: (text) => text.toUpperCase().replace(/[^A-Z0-9]/g, ''),
  numeric: (text) => text.replace(/\D/g, ''),
}

/**
 * Код із кількох символів (код курсу, код дитини, код з листа): окрема
 * клітинка на символ. Вставка з буфера розкладає код по клітинках, Backspace
 * на порожній клітинці повертається назад, стрілки ходять між клітинками.
 *
 * `value` — рядок, де символ стоїть на місці своєї клітинки, а порожня
 * клітинка посередині — пробіл (`'AB 123'`): так стерта чи пропущена клітинка
 * не зсуває решту коду. Хвостові пробіли відкидаються. `onComplete`
 * викликається, коли заповнено всі клітинки.
 */
export function CodeInput({
  autoFocus = false,
  disabled = false,
  error,
  label,
  length = 6,
  mode = 'alphanumeric',
  onChange,
  onComplete,
  value = '',
}) {
  const labelId = useId()
  const errorId = useId()
  const inputsRef = useRef([])
  const filter = FILTERS[mode]
  const chars = Array.from({ length }, (_, index) => (value[index] ?? '').trim())

  const focusAt = (index) => {
    const input = inputsRef.current[Math.min(Math.max(index, 0), length - 1)]

    input?.focus()
    input?.select()
  }

  const commit = (nextChars) => {
    const cells = nextChars.slice(0, length)

    onChange(cells.map((char) => char || ' ').join('').trimEnd())

    if (cells.every(Boolean)) {
      onComplete?.(cells.join(''))
    }
  }

  // Пишемо з позиції `index`: один символ із клавіатури або кілька — з
  // автозаповнення SMS чи вставки.
  const writeFrom = (index, text) => {
    const clean = filter(text)

    if (!clean) {
      return
    }

    const nextChars = [...chars]

    for (let offset = 0; offset < clean.length && index + offset < length; offset += 1) {
      nextChars[index + offset] = clean[offset]
    }

    commit(nextChars)
    focusAt(index + clean.length)
  }

  const handleChange = (index, event) => {
    const typed = event.target.value
    const current = chars[index]

    // Порожня клітинка: усе введене — нове (один символ із клавіатури або
    // цілий код з автозаповнення SMS). Клітинка з символом: прибираємо старий
    // символ з того боку, де він стоїть відносно курсора.
    let text = typed

    if (current && typed.length > 1) {
      if (typed.startsWith(current)) {
        text = typed.slice(1)
      } else if (typed.endsWith(current)) {
        text = typed.slice(0, -1)
      }
    }

    writeFrom(index, text)
  }

  const handleKeyDown = (index, event) => {
    if (event.key === 'Backspace') {
      event.preventDefault()

      const nextChars = [...chars]

      if (nextChars[index]) {
        nextChars[index] = ''
        commit(nextChars)
      } else if (index > 0) {
        nextChars[index - 1] = ''
        commit(nextChars)
        focusAt(index - 1)
      }
    } else if (event.key === 'ArrowLeft') {
      event.preventDefault()
      focusAt(index - 1)
    } else if (event.key === 'ArrowRight') {
      event.preventDefault()
      focusAt(index + 1)
    }
  }

  const handlePaste = (index, event) => {
    event.preventDefault()
    writeFrom(index, event.clipboardData.getData('text'))
  }

  return (
    <div className={`code-input${error ? ' has-error' : ''}`}>
      <span className="field-label" id={labelId}>
        {label}
      </span>

      <div
        aria-describedby={error ? errorId : undefined}
        aria-labelledby={labelId}
        className="code-input-cells"
        role="group"
      >
        {chars.map((char, index) => (
          <input
            aria-invalid={error ? true : undefined}
            aria-label={`Символ ${index + 1} з ${length}`}
            autoCapitalize="characters"
            autoComplete={index === 0 ? 'one-time-code' : 'off'}
            autoCorrect="off"
            autoFocus={autoFocus && index === 0}
            className="code-input-cell"
            disabled={disabled}
            inputMode={mode === 'numeric' ? 'numeric' : 'text'}
            key={index}
            onChange={(event) => handleChange(index, event)}
            onFocus={(event) => event.target.select()}
            onKeyDown={(event) => handleKeyDown(index, event)}
            onPaste={(event) => handlePaste(index, event)}
            ref={(element) => {
              inputsRef.current[index] = element
            }}
            spellCheck={false}
            type="text"
            value={char}
          />
        ))}
      </div>

      {error && (
        <p className="field-error" id={errorId}>
          {error}
        </p>
      )}
    </div>
  )
}
