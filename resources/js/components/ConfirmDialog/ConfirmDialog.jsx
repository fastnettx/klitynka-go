import { useState } from 'react'
import { Button } from '../Button/Button'
import { Modal } from '../Modal/Modal'

/**
 * Підтвердження дії, яку не скасувати. Кнопка підтвердження називає дію
 * («Видалити курс»), а не «Так» — щоб людина бачила, на що погоджується.
 *
 * `onConfirm` може повернути проміс: поки він виконується, кнопки неактивні
 * й діалог не закривається; помилка показується тут же.
 */
export function ConfirmDialog({
  cancelLabel = 'Скасувати',
  children,
  confirmLabel,
  onCancel,
  onConfirm,
  title,
  tone = 'danger',
}) {
  const [isBusy, setIsBusy] = useState(false)
  const [error, setError] = useState('')

  const handleConfirm = async () => {
    setIsBusy(true)
    setError('')

    try {
      await onConfirm()
    } catch (exception) {
      setError(exception.message || 'Не вдалося виконати дію. Спробуйте ще раз.')
      setIsBusy(false)
    }
  }

  return (
    <Modal dismissible={!isBusy} onClose={onCancel} size="sm" title={title}>
      <div className="form-stack">
        {children && <div>{children}</div>}

        {error && (
          <p className="field-error" role="alert">
            {error}
          </p>
        )}

        <div className="form-actions">
          <Button disabled={isBusy} onClick={onCancel}>
            {cancelLabel}
          </Button>
          <Button
            loading={isBusy}
            onClick={handleConfirm}
            variant={tone === 'danger' ? 'danger' : 'primary'}
          >
            {confirmLabel}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
