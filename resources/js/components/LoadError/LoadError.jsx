import { Alert } from '../Alert/Alert'
import { Button } from '../Button/Button'
import { EmptyState } from '../EmptyState/EmptyState'

/**
 * Не вдалося відкрити те, що показує сторінка. Якщо цього немає (404) чи воно
 * вам недоступне (403), «Спробувати ще раз» нічого не дасть — даємо дорогу
 * назад. Інакше (мережа, збій сервера) — повтор.
 *
 * `back` — `{ label, to }`, як у PageHeader.
 */
export function LoadError({ back, children, errorStatus, onRetry }) {
  if (errorStatus === 403 || errorStatus === 404) {
    return (
      <EmptyState
        action={
          back && (
            <Button to={back.to} variant="primary">
              {back.label}
            </Button>
          )
        }
        title="Цього немає або воно вам недоступне"
      >
        Можливо, це видалили або посилання призначене іншому акаунту.
      </EmptyState>
    )
  }

  return (
    <Alert
      action={
        <Button onClick={onRetry} size="sm">
          Спробувати ще раз
        </Button>
      }
      tone="error"
    >
      {children}
    </Alert>
  )
}
