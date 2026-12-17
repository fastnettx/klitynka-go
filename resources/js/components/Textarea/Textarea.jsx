import { Field } from '../Field/Field'
import './Textarea.css'

export function Textarea({ error, hideLabel, hint, id, label, rows = 4, ...rest }) {
  return (
    <Field error={error} hideLabel={hideLabel} hint={hint} id={id} label={label}>
      {(controlProps) => (
        <textarea className="control textarea" rows={rows} {...controlProps} {...rest} />
      )}
    </Field>
  )
}
