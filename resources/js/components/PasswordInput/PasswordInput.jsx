import { useState } from 'react'
import { Field } from '../Field/Field'
import { IconButton } from '../IconButton/IconButton'
import './PasswordInput.css'

/**
 * Пароль із кнопкою «Показати». На телефоні легко помилитися в символі,
 * а поля «повторіть пароль» ми не хочемо робити обовʼязковим скрізь.
 */
export function PasswordInput({ error, hint, id, label = 'Пароль', ...rest }) {
  const [isVisible, setIsVisible] = useState(false)

  return (
    <Field error={error} hint={hint} id={id} label={label}>
      {(controlProps) => (
        <div className="password-input">
          <input
            className="control"
            type={isVisible ? 'text' : 'password'}
            {...controlProps}
            {...rest}
          />
          <IconButton
            aria-pressed={isVisible}
            className="password-toggle"
            icon={isVisible ? 'eyeOff' : 'eye'}
            label={isVisible ? 'Сховати пароль' : 'Показати пароль'}
            onClick={() => setIsVisible((value) => !value)}
            size="sm"
          />
        </div>
      )}
    </Field>
  )
}
