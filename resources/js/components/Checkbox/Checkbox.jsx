import { useId } from 'react'
import './Checkbox.css'

export function Checkbox({ hint, id, label, ...rest }) {
  const generatedId = useId()
  const controlId = id ?? generatedId
  const hintId = hint ? `${controlId}-hint` : undefined

  return (
    <div className="checkbox">
      <input
        aria-describedby={hintId}
        className="checkbox-input"
        id={controlId}
        type="checkbox"
        {...rest}
      />
      <label className="checkbox-label" htmlFor={controlId}>
        <span aria-hidden="true" className="checkbox-box" />
        <span>{label}</span>
      </label>
      {hint && (
        <p className="checkbox-hint" id={hintId}>
          {hint}
        </p>
      )}
    </div>
  )
}
