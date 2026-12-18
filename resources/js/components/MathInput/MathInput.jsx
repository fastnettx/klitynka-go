import { useEffect, useRef, useState } from 'react'
import { Field } from '../Field/Field'
import { Input } from '../Input/Input'
import 'katex/dist/katex.min.css'
import './MathInput.css'

/**
 * MathLive важкий (~1 МБ) і потрібен лише в редакторі, тож вантажиться при
 * першому показі поля, а не з усім застосунком. Шрифти бере з KaTeX, який уже
 * підключено, а звуки клавіатури вимкнені — у класі вони тільки заважають.
 */
let mathliveReady = null

function loadMathlive() {
  mathliveReady ??= import('mathlive')
    .then(({ MathfieldElement }) => {
      MathfieldElement.fontsDirectory = null
      MathfieldElement.soundsDirectory = null
    })
    .catch((error) => {
      // Невдача (мережа впала, нова версія сайту) не кешується назавжди:
      // наступне поле спробує завантажити редактор знову.
      mathliveReady = null
      throw error
    })

  return mathliveReady
}

/**
 * Поле для формули: пишеш як у зошиті, а значення — рядок LaTeX
 * (`\frac{3}{4}`). На телефоні при фокусі відкривається екранна клавіатура з
 * дробами, коренями й степенями; на компʼютері її відкриває кнопка в полі.
 */
export function MathInput({ disabled = false, error, hint, id, label, onChange, placeholder, value = '' }) {
  const fieldRef = useRef(null)
  const onChangeRef = useRef(onChange)
  const [isReady, setIsReady] = useState(false)
  const [hasFailed, setHasFailed] = useState(false)

  useEffect(() => {
    onChangeRef.current = onChange
  })

  useEffect(() => {
    let cancelled = false

    loadMathlive().then(
      () => {
        if (!cancelled) {
          setIsReady(true)
        }
      },
      () => {
        if (!cancelled) {
          setHasFailed(true)
        }
      },
    )

    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    const field = fieldRef.current

    if (!isReady || !field) {
      return undefined
    }

    // Англійське контекстне меню MathLive в українському інтерфейсі — зайве.
    field.menuItems = []

    const handleInput = () => onChangeRef.current?.(field.value)

    field.addEventListener('input', handleInput)

    return () => field.removeEventListener('input', handleInput)
  }, [isReady])

  // Значення записуємо лише після реєстрації елемента: властивість, задана до
  // неї, затулила б сеттер MathLive, і поле перестало б оновлюватися.
  useEffect(() => {
    const field = fieldRef.current

    if (isReady && field && field.value !== value) {
      field.value = value
    }
  }, [isReady, value])

  // Без редактора формул учень однаково має змогу відповісти: звичайне поле,
  // куди LaTeX чи вираз вводиться текстом.
  if (hasFailed) {
    return (
      <Input
        disabled={disabled}
        error={error}
        hint={[hint, 'Редактор формул не завантажився — введіть відповідь текстом, наприклад 3/4 або \\sqrt{2}.'].filter(Boolean).join(' ')}
        id={id}
        label={label}
        onChange={(event) => onChange?.(event.target.value)}
        placeholder={placeholder}
        value={value}
      />
    )
  }

  return (
    <Field error={error} hint={hint} id={id} label={label}>
      {/* Атрибути власного елемента React пише як є: true став би порожнім
          рядком, а aria-invalid="" скрінрідер не прочитає як помилку. */}
      {({ 'aria-invalid': invalid, ...controlProps }) => (
        <math-field
          aria-invalid={invalid ? 'true' : undefined}
          aria-label={label}
          class="control math-input"
          disabled={disabled || undefined}
          math-virtual-keyboard-policy="auto"
          placeholder={placeholder}
          ref={fieldRef}
          {...controlProps}
        />
      )}
    </Field>
  )
}
