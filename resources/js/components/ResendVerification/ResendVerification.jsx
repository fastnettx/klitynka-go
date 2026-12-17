import { router } from '@inertiajs/react'
import { useState } from 'react'
import { RESEND_SENT_MESSAGE } from '../../constants/authMessages'
import { FALLBACK_MESSAGE, translateMessage } from '../../i18n/errors.uk'
import { Button } from '../Button/Button'

/**
 * «Надіслати лист ще раз» для непідтвердженої пошти. Кнопка, а не форма:
 * стоїть і всередині форми входу. Сервер відповідає однаково для будь-якої
 * адреси й повертає назад, тож стан «надіслано» тримаємо тут — він переживає
 * повернення на ту саму сторінку (Inertia зберігає стан компонента).
 */
export function ResendVerification({ email }) {
  const [status, setStatus] = useState('idle')
  const [error, setError] = useState('')

  const handleResend = () => {
    setStatus('sending')
    setError('')

    router.post(
      '/email/verification-notification',
      { email },
      {
        preserveScroll: true,
        onSuccess: () => setStatus('sent'),
        onError: (errors) => {
          setStatus('idle')
          setError(translateMessage(errors.email ?? Object.values(errors)[0]) ?? FALLBACK_MESSAGE)
        },
        // Запит обірвався чи впав без помилок полів — кнопка не має висіти в «Надсилаємо…».
        onFinish: () => setStatus((current) => (current === 'sending' ? 'idle' : current)),
      },
    )
  }

  return (
    <div className="form-stack">
      <Button
        disabled={status === 'sent'}
        loading={status === 'sending'}
        loadingText="Надсилаємо…"
        onClick={handleResend}
      >
        {status === 'sent' ? 'Лист надіслано' : 'Надіслати лист ще раз'}
      </Button>
      <p aria-live="polite" className="resend-verification-message">
        {status === 'sent' ? RESEND_SENT_MESSAGE : error}
      </p>
    </div>
  )
}
