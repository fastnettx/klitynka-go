import { Field } from '../Field/Field'
import './Select.css'

/**
 * Нативний select: на телефоні він відкриває системний список, з яким
 * зручніше, ніж із будь-яким власним. Варіанти — через `options`
 * ({ value, label }) або дітьми `<option>`.
 */
export function Select({ children, error, hideLabel, hint, id, label, options, ...rest }) {
  return (
    <Field error={error} hideLabel={hideLabel} hint={hint} id={id} label={label}>
      {(controlProps) => (
        <select className="control select" {...controlProps} {...rest}>
          {options
            ? options.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))
            : children}
        </select>
      )}
    </Field>
  )
}
