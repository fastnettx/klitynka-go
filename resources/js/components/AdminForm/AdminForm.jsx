import { Alert } from '../Alert/Alert';
import { Button } from '../Button/Button';
import { Card } from '../Card/Card';
import './AdminForm.css';

/**
 * Форма адмінки: картка з полями в сітку, загальна помилка над полями й рядок
 * кнопок унизу. Поля — діти (`Input`, `Select`…, помилки під ними передає
 * сторінка); `AdminFormSection` ділить форму на блоки з заголовком і описом.
 *
 * - `onSubmit()` — без події: `preventDefault` робить форма;
 * - `processing` — `form.processing` з `useForm`: кнопка показує прогрес;
 * - `submitLabel` — назва дії («Зберегти», «Створити»); `cancelHref` — куди «Скасувати»;
 * - `error` — помилка, якої немає під жодним полем; `columns` — 1, 2 або 3 колонки;
 * - `canSubmit={false}` ховає кнопку збереження (немає права змінювати).
 */
export function AdminForm({
    canSubmit = true,
    cancelHref,
    children,
    columns = 2,
    error,
    onSubmit,
    processing = false,
    submitLabel = 'Зберегти',
}) {
    const handleSubmit = (event) => {
        event.preventDefault();
        onSubmit();
    };

    return (
        <form className="admin-form" noValidate onSubmit={handleSubmit}>
            <Card className="admin-form-card">
                {error && <Alert tone="error">{error}</Alert>}
                <div className={`admin-form-grid admin-form-grid--${columns}`}>{children}</div>
            </Card>
            {(canSubmit || cancelHref) && (
                <div className="form-actions">
                    {cancelHref && (
                        <Button to={cancelHref} variant="ghost">
                            Скасувати
                        </Button>
                    )}
                    {canSubmit && (
                        <Button loading={processing} type="submit" variant="primary">
                            {submitLabel}
                        </Button>
                    )}
                </div>
            )}
        </form>
    );
}

/** Блок форми на всю ширину сітки: заголовок, опис і власна сітка полів. */
export function AdminFormSection({ children, columns = 3, description, title }) {
    return (
        <section className="admin-form-section">
            <div>
                <h2>{title}</h2>
                {description && <p className="field-hint">{description}</p>}
            </div>
            <div className={`admin-form-grid admin-form-grid--${columns}`}>{children}</div>
        </section>
    );
}

/** Поле на всю ширину сітки (опис курсу, ролі). */
export function AdminFormWide({ children }) {
    return <div className="admin-form-wide">{children}</div>;
}
