import { Field } from '../Field/Field'

export function Input({ error, hideLabel, hint, id, label, type = 'text', ...rest }) {
  return (
    <Field error={error} hideLabel={hideLabel} hint={hint} id={id} label={label}>
      {(controlProps) => <input className="control" type={type} {...controlProps} {...rest} />}
    </Field>
  )
}
