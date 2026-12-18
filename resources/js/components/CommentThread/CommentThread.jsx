import { useId, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Textarea } from '@/components/Textarea/Textarea';
import { formatDeadline } from '@/utils/formatDate';
import './CommentThread.css';

export const COMMENT_MAX_LENGTH = 2000;

/**
 * Розмова про роботу чи задачу: коментарі викладача — «червоною ручкою»,
 * відповіді учня — звичайним чорнилом. Коментарі не редагуються, це журнал.
 *
 * `onSend(body)` повертає проміс; поки він виконується, форма заблокована,
 * помилка показується під полем. `templates` — швидкі коментарі одним кліком
 * (лише для викладача). `loadError` — список не завантажився: замість «коментарів
 * немає» показується помилка з `onRetry`.
 */
export function CommentThread({
    comments,
    composeLabel = 'Написати коментар',
    disabled = false,
    emptyText = null,
    loadError = null,
    onRetry,
    onSend,
    templates = [],
    title,
}) {
    const headingId = useId();
    const [isOpen, setIsOpen] = useState(false);
    const [body, setBody] = useState('');
    const [isSending, setIsSending] = useState(false);
    const [error, setError] = useState('');

    const send = async (event) => {
        event.preventDefault();
        const text = body.trim();

        if (text === '') {
            setError('Напишіть коментар.');

            return;
        }

        setIsSending(true);
        setError('');

        try {
            await onSend(text);
            setBody('');
            setIsOpen(false);
        } catch (sendError) {
            setError(sendError.errors?.body?.[0] ?? sendError.message);
        } finally {
            setIsSending(false);
        }
    };

    const applyTemplate = (template) => {
        setBody((current) => (current.trim() === '' ? template : `${current.trimEnd()} ${template}`));
        setIsOpen(true);
    };

    return (
        <section aria-labelledby={title ? headingId : undefined} className="comment-thread">
            {title && (
                <h3 className="comment-thread-title" id={headingId}>
                    {title}
                </h3>
            )}

            {loadError && (
                <Alert
                    action={
                        onRetry && (
                            <Button onClick={onRetry} size="sm">
                                Спробувати ще раз
                            </Button>
                        )
                    }
                    tone="error"
                >
                    Не вдалося завантажити коментарі. {loadError}
                </Alert>
            )}

            {comments.length === 0 ? (
                !loadError && emptyText && <p className="field-hint">{emptyText}</p>
            ) : (
                <ol className="comment-list">
                    {comments.map((comment) => (
                        <li className={`comment${comment.is_staff ? ' is-staff' : ''}`} key={comment.id}>
                            <p className="comment-meta">
                                <span className="comment-author">
                                    {comment.author?.name ?? 'Видалений користувач'}
                                </span>
                                <time dateTime={comment.created_at}>{formatDeadline(comment.created_at)}</time>
                                {comment.attempt > 1 && <span>спроба {comment.attempt}</span>}
                            </p>
                            <p className="comment-body">{comment.body}</p>
                        </li>
                    ))}
                </ol>
            )}

            {!disabled && templates.length > 0 && (
                <div aria-label="Швидкі коментарі" className="comment-templates" role="group">
                    {templates.map((template) => (
                        <button
                            className="comment-template"
                            key={template}
                            onClick={() => applyTemplate(template)}
                            type="button"
                        >
                            {template}
                        </button>
                    ))}
                </div>
            )}

            {!disabled &&
                (isOpen ? (
                    <form className="comment-form" noValidate onSubmit={send}>
                        <Textarea
                            autoFocus
                            disabled={isSending}
                            error={error}
                            label={composeLabel}
                            maxLength={COMMENT_MAX_LENGTH}
                            onChange={(event) => setBody(event.target.value)}
                            rows={3}
                            value={body}
                        />
                        <div className="comment-form-actions">
                            <Button
                                loading={isSending}
                                loadingText="Надсилаємо…"
                                size="sm"
                                type="submit"
                                variant="primary"
                            >
                                Надіслати
                            </Button>
                            <Button
                                disabled={isSending}
                                onClick={() => {
                                    setIsOpen(false);
                                    setError('');
                                }}
                                size="sm"
                                variant="ghost"
                            >
                                Скасувати
                            </Button>
                        </div>
                    </form>
                ) : (
                    <Button icon="message" onClick={() => setIsOpen(true)} size="sm" variant="ghost">
                        {composeLabel}
                    </Button>
                ))}
        </section>
    );
}
