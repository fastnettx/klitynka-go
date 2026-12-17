import { Link, useForm } from '@inertiajs/react'
import { useEffect, useRef, useState } from 'react'
import { SUBJECTS } from '../../constants/subjects'
import { FALLBACK_MESSAGE, translateFormErrors } from '../../i18n/errors.uk'
import { Alert } from '../Alert/Alert'
import { Button } from '../Button/Button'
import { Input } from '../Input/Input'
import { PRIVACY_PATH } from '../LegalLinks/LegalLinks'
import { Select } from '../Select/Select'
import { Textarea } from '../Textarea/Textarea'
import './LessonRequestForm.css'

const EMPTY = { name: '', contact: '', subject: '', grade_level: '', comment: '', website: '' }

/** Поля з підписом на екрані: помилку до них видно під полем. */
const VISIBLE_FIELDS = ['name', 'contact', 'subject', 'grade_level', 'comment']

const SUBJECT_OPTIONS = [
  { value: '', label: 'Ще не знаю' },
  ...SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label })),
]

const GRADE_OPTIONS = [
  { value: '', label: 'Не вказано' },
  ...Array.from({ length: 7 }, (_, index) => ({ value: String(index + 5), label: `${index + 5} клас` })),
]

/**
 * Тіло запиту: порожні необовʼязкові поля — null. Пастку `website` теж шлемо
 * null, якщо вона порожня: сервер вважає ботом будь-яке надіслане значення.
 */
function payloadOf(values) {
  return {
    name: values.name.trim(),
    contact: values.contact.trim(),
    subject: values.subject || null,
    grade_level: values.grade_level ? Number(values.grade_level) : null,
    comment: values.comment.trim() || null,
    website: values.website || null,
  }
}

function localErrorsOf(values) {
  const errors = {}

  if (!values.name.trim()) {
    errors.name = 'Як до вас звертатися?'
  }

  if (values.contact.trim().length < 5) {
    errors.contact = 'Вкажіть телефон, Telegram або пошту.'
  }

  return errors
}

/**
 * Заявка на пробне заняття з лендінгу → `POST /lesson-requests`. Сервер
 * повертає назад із флешем `lessonRequested`; екран «Заявку отримано!» тримаємо
 * в стані форми, щоб «Надіслати ще одну» прибирала його, хоч би що лишилось у флеші.
 */
export function LessonRequestForm() {
  const form = useForm(EMPTY)
  const [localErrors, setLocalErrors] = useState({})
  const [isSent, setIsSent] = useState(false)
  const doneRef = useRef(null)

  // Картка успіху коротша за форму: без цього в полі зору лишився б футер.
  useEffect(() => {
    if (isSent) {
      doneRef.current?.scrollIntoView?.({ block: 'center' })
      doneRef.current?.focus({ preventScroll: true })
    }
  }, [isSent])

  const serverErrors = translateFormErrors(form.errors)
  const errors = { ...serverErrors, ...localErrors }
  const hiddenErrors = Object.entries(serverErrors).filter(([field]) => !VISIBLE_FIELDS.includes(field))
  // Помилку поля, якого людина не бачить (ліміт заявок — `form`), показуємо над кнопкою.
  const formError = hiddenErrors.length > 0 ? (serverErrors.form ?? hiddenErrors[0][1] ?? FALLBACK_MESSAGE) : ''

  const change = (field) => (event) => {
    form.setData(field, event.target.value)
    form.clearErrors(field, 'form')
    setLocalErrors((current) => ({ ...current, [field]: undefined }))
  }

  const handleSubmit = (event) => {
    event.preventDefault()
    const found = localErrorsOf(form.data)

    if (Object.keys(found).length > 0) {
      setLocalErrors(found)

      return
    }

    form.transform(payloadOf)
    form.post('/lesson-requests', {
      preserveScroll: true,
      onSuccess: () => {
        form.reset()
        setIsSent(true)
      },
    })
  }

  if (isSent) {
    return (
      <div className="lesson-request-done" ref={doneRef} role="status" tabIndex={-1}>
        <strong>Заявку отримано!</strong>
        <p>Ми звʼяжемося з вами за вказаним контактом і домовимося про пробне заняття.</p>
        <Button
          onClick={() => {
            form.reset()
            form.clearErrors()
            setLocalErrors({})
            setIsSent(false)
          }}
        >
          Надіслати ще одну
        </Button>
      </div>
    )
  }

  return (
    <form className="lesson-request-form" noValidate onSubmit={handleSubmit}>
      <div className="lesson-request-grid">
        <Input
          autoComplete="name"
          error={errors.name}
          label="Імʼя"
          maxLength={100}
          onChange={change('name')}
          value={form.data.name}
        />
        <Input
          autoComplete="tel"
          error={errors.contact}
          hint="Телефон, Telegram або пошта"
          label="Як з вами звʼязатися"
          maxLength={100}
          onChange={change('contact')}
          value={form.data.contact}
        />
        <Select
          error={errors.subject}
          label="Предмет"
          onChange={change('subject')}
          options={SUBJECT_OPTIONS}
          value={form.data.subject}
        />
        <Select
          error={errors.grade_level}
          label="Клас"
          onChange={change('grade_level')}
          options={GRADE_OPTIONS}
          value={form.data.grade_level}
        />
      </div>
      <Textarea
        error={errors.comment}
        label="Коментар"
        maxLength={1000}
        onChange={change('comment')}
        placeholder="Наприклад: готуємось до НМТ, слабке місце — геометрія"
        rows={3}
        value={form.data.comment}
      />

      {/* Пастка для ботів: людина цього поля не бачить і не заповнює. */}
      <div aria-hidden="true" className="lesson-request-trap">
        <label htmlFor="lesson-request-website">Сайт</label>
        <input
          autoComplete="off"
          id="lesson-request-website"
          name="website"
          onChange={change('website')}
          tabIndex={-1}
          type="text"
          value={form.data.website}
        />
      </div>

      {formError && <Alert tone="error">{formError}</Alert>}

      <div className="lesson-request-actions">
        <Button loading={form.processing} loadingText="Надсилаємо…" size="lg" type="submit" variant="primary">
          Надіслати заявку
        </Button>
        <p className="lesson-request-consent">
          Надсилаючи заявку, ви погоджуєтеся з <Link href={PRIVACY_PATH}>Політикою конфіденційності</Link>.
        </p>
      </div>
    </form>
  )
}
