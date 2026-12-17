import { useId } from 'react'
import './Field.css'

/**
 * Обгортка поля форми: підпис, підказка, помилка і звʼязок між ними для
 * скрінрідера. Поле отримує id, aria-describedby і aria-invalid через
 * render-проп, тому кожен контрол (input, select, textarea) лишається собою.
 *
 * `hideLabel` ховає підпис візуально, але не для скрінрідера — для фільтрів,
 * де роль поля видно з placeholder.
 */
export function Field({ children, error, hideLabel = false, hint, id, label }) {
  const generatedId = useId()
  const controlId = id ?? generatedId
  const hintId = hint ? `${controlId}-hint` : undefined
  const errorId = error ? `${controlId}-error` : undefined
  const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined

  return (
    <div className={`field${error ? ' has-error' : ''}`}>
      <label className={hideLabel ? 'visually-hidden' : 'field-label'} htmlFor={controlId}>
        {label}
      </label>

      {children({
        id: controlId,
        'aria-describedby': describedBy,
        'aria-invalid': error ? true : undefined,
      })}

      {hint && (
        <p className="field-hint" id={hintId}>
          {hint}
        </p>
      )}
      {error && (
        <p className="field-error" id={errorId}>
          {error}
        </p>
      )}
    </div>
  )
}
