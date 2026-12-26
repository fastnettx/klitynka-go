import { Link, router, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { MathText } from '@/components/MathText/MathText';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { PhotoViewer } from '@/components/PhotoViewer/PhotoViewer';
import { Textarea } from '@/components/Textarea/Textarea';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { compressImage } from '@/utils/compressImage';
import { formatMoment } from '@/utils/formatDate';
import './Messages.css';

/** Як часто відкрита розмова перепитує сервер про нові повідомлення. */
export const POLL_INTERVAL_MS = 15_000;

/**
 * Скільки без руху миші чи клавіатури розмова ще вважається «перед очима». Далі
 * опитування зупиняється: інакше залишена відкритою вкладка позначала б усе
 * прочитаним, і людина не отримала б ні лічильника на телефоні, ні листа.
 */
export const IDLE_LIMIT_MS = 2 * 60_000;

/** Сервер (Caddy) приймає запит до 13 МБ — лишаємо запас на текст і службові поля. */
const MAX_UPLOAD_BYTES = 12 * 1024 * 1024;

/** Підписане посилання на фото живе 15 хвилин — тримаємо його трохи менше. */
const PHOTO_URL_TTL_MS = 10 * 60_000;

const CLOSED_TEXT = {
    left: 'Учень більше не в цьому курсі — розмова доступна лише для читання.',
    archived: 'Курс в архіві — розмова доступна лише для читання.',
};

function ConversationList({ activeId, conversations }) {
    if (conversations.length === 0) {
        return null;
    }

    return (
        <ul className="conversation-list">
            {conversations.map((item) => (
                <li key={item.id}>
                    <Link
                        aria-current={item.id === activeId ? 'page' : undefined}
                        className={`conversation-link${item.unread ? ' is-unread' : ''}`}
                        href={`/messages/${item.id}`}
                    >
                        <span className="conversation-head">
                            <strong className="conversation-with">{item.with || item.course_title}</strong>
                            {item.last_message_at && (
                                <time className="conversation-time" dateTime={item.last_message_at}>
                                    {formatMoment(item.last_message_at)}
                                </time>
                            )}
                        </span>
                        <span className="conversation-course">{item.course_title}</span>
                        <span className="conversation-excerpt">
                            {item.unread && <span className="visually-hidden">Непрочитане. </span>}
                            {item.excerpt || 'Фото або видалене повідомлення'}
                        </span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}

/** Курси учня, у яких розмови ще немає: кнопка відкриває (чи створює) розмову. */
function StartList({ conversations, courses }) {
    const started = new Set(conversations.map((item) => item.course_id));
    const available = courses.filter((course) => !started.has(course.course_id));

    if (available.length === 0) {
        return null;
    }

    return (
        <section aria-labelledby="start-title" className="conversation-start">
            <h2 className="conversation-start-title" id="start-title">
                Написати викладачу
            </h2>
            <ul className="conversation-start-list">
                {available.map((course) => (
                    <li key={course.course_id}>
                        <Button
                            icon="message"
                            onClick={() => router.post('/messages', { course_id: course.course_id })}
                            size="sm"
                        >
                            {course.course_title}
                            {course.teacher ? ` · ${course.teacher}` : ''}
                        </Button>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Message({ canAct, message, onRemove, onReport }) {
    const tone = message.is_staff ? ' is-staff' : '';
    const mine = message.mine ? ' is-mine' : '';

    return (
        <li className={`message${tone}${mine}`}>
            <p className="message-meta">
                <span className="message-author">{message.author?.name ?? 'Видалений користувач'}</span>
                <time dateTime={message.created_at}>{formatMoment(message.created_at)}</time>
            </p>
            {message.removed ? (
                <p className="message-removed">Повідомлення видалено.</p>
            ) : (
                <>
                    {message.body && (
                        <div className="message-body">
                            <MathText plainLinks>{message.body}</MathText>
                        </div>
                    )}
                    <PhotoViewer label="Фото в повідомленні" photos={message.photos ?? []} />
                    {canAct && (
                        <p className="message-actions">
                            {message.can_remove && (
                                <button className="message-action" onClick={() => onRemove(message)} type="button">
                                    Видалити
                                </button>
                            )}
                            {!message.mine && (
                                <button className="message-action" onClick={() => onReport(message)} type="button">
                                    Поскаржитися
                                </button>
                            )}
                        </p>
                    )}
                </>
            )}
        </li>
    );
}

function Composer({ conversationId, limits }) {
    const form = useForm({ body: '', photos: [] });
    const fileRef = useRef(null);
    const errors = translateFormErrors(form.errors);
    const photoError = Object.entries(errors).find(([field]) => field.startsWith('photos'))?.[1];

    const send = () => {
        if (form.processing || (form.data.body.trim() === '' && form.data.photos.length === 0)) {
            return;
        }

        form.post(`/messages/${conversationId}/messages`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                if (fileRef.current) {
                    fileRef.current.value = '';
                }
            },
        });
    };

    const onKeyDown = (event) => {
        // Enter надсилає, Shift+Enter — новий рядок; під час набору ієрогліфів (IME) не чіпаємо.
        // На телефоні Shift+Enter немає, тож там Enter — це новий рядок, а надсилає кнопка.
        const hasKeyboard = window.matchMedia?.('(pointer: fine)').matches ?? true;

        if (hasKeyboard && event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
            event.preventDefault();
            send();
        }
    };

    const pickPhotos = async (event) => {
        const input = event.target;
        const picked = Array.from(input.files ?? []);
        const refuse = (text) => {
            form.setError('photos', text);
            input.value = '';
            form.setData('photos', []);
        };

        form.clearErrors();
        if (picked.length > limits.photos) {
            refuse(`Не більше ${limits.photos} фото в одному повідомленні.`);

            return;
        }

        // Фото з камери важать 5–12 МБ: зменшуємо, як у розвʼязках задач.
        const files = await Promise.all(picked.map((file) => compressImage(file)));

        if (files.reduce((total, file) => total + file.size, 0) > MAX_UPLOAD_BYTES) {
            refuse('Фото разом завеликі. Додайте менше фото або надішліть їх окремими повідомленнями.');

            return;
        }

        form.setData('photos', files);
    };

    return (
        <form
            className="message-form"
            noValidate
            onSubmit={(event) => {
                event.preventDefault();
                send();
            }}
        >
            <Textarea
                disabled={form.processing}
                error={errors.body}
                hint="Enter — надіслати, Shift+Enter — новий рядок (на телефоні надсилає кнопка). Формули — між знаками $, наприклад $x^2$."
                label="Повідомлення"
                maxLength={limits.length}
                onChange={(event) => form.setData('body', event.target.value)}
                onKeyDown={onKeyDown}
                rows={3}
                value={form.data.body}
            />
            <div className="message-form-row">
                <label className="message-file">
                    <span className="message-file-label">Фото (до {limits.photos})</span>
                    <input
                        accept="image/jpeg,image/png,image/webp"
                        disabled={form.processing}
                        multiple
                        onChange={pickPhotos}
                        ref={fileRef}
                        type="file"
                    />
                </label>
                <Button loading={form.processing} loadingText="Надсилаємо…" type="submit" variant="primary">
                    Надіслати
                </Button>
            </div>
            {(photoError || form.errors.photos) && (
                <p className="field-error" role="alert">
                    {photoError ?? form.errors.photos}
                </p>
            )}
        </form>
    );
}

function Thread({ active, limits }) {
    const { can_write: canWrite, closed_reason: closedReason, conversation, messages, side } = active;
    const [removing, setRemoving] = useState(null);
    const [reporting, setReporting] = useState(null);
    const [reason, setReason] = useState('');
    const endRef = useRef(null);
    const lastId = messages.at(-1)?.id ?? 0;

    // Нове повідомлення (своє чи чуже) — прокручуємо до нього.
    useEffect(() => {
        endRef.current?.scrollIntoView({ block: 'end' });
    }, [lastId, conversation.id]);

    // Поки розмова відкрита, вкладка видима й людина поруч — перепитуємо сервер.
    useEffect(() => {
        const reload = () => router.reload({ only: ['active', 'conversations', 'messages_unread'] });
        let activeAt = Date.now();
        const isIdle = () => Date.now() - activeAt > IDLE_LIMIT_MS;
        const onActivity = () => {
            const wasIdle = isIdle();

            activeAt = Date.now();
            // Повернулися після паузи — показуємо нове одразу, не чекаючи таймера.
            if (wasIdle && document.visibilityState !== 'hidden') {
                reload();
            }
        };
        const events = ['pointerdown', 'pointermove', 'keydown', 'scroll', 'focus'];
        const timerId = window.setInterval(() => {
            if (document.visibilityState !== 'hidden' && !isIdle()) {
                reload();
            }
        }, POLL_INTERVAL_MS);

        events.forEach((name) => window.addEventListener(name, onActivity, { passive: true }));

        return () => {
            window.clearInterval(timerId);
            events.forEach((name) => window.removeEventListener(name, onActivity));
        };
    }, [conversation.id]);

    // Кожна відповідь сервера несе заново підписані посилання на ті самі фото. Якби
    // віддавати їх як є, браузер раз на 15 секунд перезавантажував би всі фото розмови.
    const photoUrls = useRef(new Map());
    const stablePhotos = (photos) =>
        (photos ?? []).map((photo) => {
            const known = photoUrls.current.get(photo.id);

            if (known && Date.now() - known.at < PHOTO_URL_TTL_MS) {
                return { ...photo, url: known.url };
            }
            photoUrls.current.set(photo.id, { url: photo.url, at: Date.now() });

            return photo;
        });

    const base = `/messages/${conversation.id}/messages`;
    const visit = (method, url, data = {}) =>
        new Promise((resolve, reject) => {
            router[method](url, data, {
                preserveScroll: true,
                onSuccess: resolve,
                onError: () => reject(new Error('Не вдалося виконати дію. Спробуйте ще раз.')),
            });
        });

    return (
        <section aria-labelledby="thread-title" className="thread">
            <header className="thread-header">
                <Link className="thread-back" href="/messages">
                    ← Усі розмови
                </Link>
                <h2 className="thread-title" id="thread-title">
                    {conversation.with || conversation.course_title}
                </h2>
                <p className="thread-course">{conversation.course_title}</p>
            </header>

            {side === 'parent' && <Alert tone="info">Ви лише переглядаєте розмову дитини з викладачами.</Alert>}
            {side === 'student' && (
                <p className="thread-note">Цю розмову бачать викладачі курсу й ваші батьки, якщо вони привʼязані.</p>
            )}

            {messages.length === 0 ? (
                <p className="thread-empty">Повідомлень ще немає. Напишіть перше.</p>
            ) : (
                <ol aria-live="polite" className="message-list">
                    {messages.map((message) => (
                        <Message
                            canAct
                            key={message.id}
                            message={{ ...message, photos: stablePhotos(message.photos) }}
                            onRemove={setRemoving}
                            onReport={(target) => {
                                setReason('');
                                setReporting(target);
                            }}
                        />
                    ))}
                </ol>
            )}
            <div ref={endRef} />

            {canWrite ? (
                <Composer conversationId={conversation.id} limits={limits} />
            ) : (
                side !== 'parent' && closedReason && <Alert tone="info">{CLOSED_TEXT[closedReason]}</Alert>
            )}

            {removing && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setRemoving(null)}
                    onConfirm={async () => {
                        await visit('delete', `${base}/${removing.id}`);
                        setRemoving(null);
                    }}
                    title="Видалити повідомлення?"
                >
                    У розмові залишиться позначка «Повідомлення видалено».
                </ConfirmDialog>
            )}

            {reporting && (
                <ConfirmDialog
                    confirmLabel="Надіслати скаргу"
                    onCancel={() => setReporting(null)}
                    onConfirm={async () => {
                        await visit('post', `${base}/${reporting.id}/reports`, { reason });
                        setReporting(null);
                    }}
                    title="Поскаржитися на повідомлення?"
                >
                    <p>Адміністратор побачить це повідомлення й розмову навколо нього.</p>
                    <Textarea
                        label="Що не так (необовʼязково)"
                        maxLength={500}
                        onChange={(event) => setReason(event.target.value)}
                        rows={2}
                        value={reason}
                    />
                </ConfirmDialog>
            )}
        </section>
    );
}

export default function MessagesIndex({ active = null, conversations = [], courses = [], limits }) {
    const bounds = limits ?? { length: 2000, photos: 3 };
    const isEmpty = conversations.length === 0 && courses.length === 0;

    return (
        <AppLayout title="Повідомлення">
            <div className={`messages-page${active ? ' has-active' : ''}`}>
                <PageHeader title="Повідомлення">Розмови учнів із викладачами курсів.</PageHeader>

                {isEmpty && !active ? (
                    <EmptyState title="Розмов ще немає">
                        Тут зʼявляться розмови учня з викладачами курсу. Почати розмову можна зі сторінки курсу.
                    </EmptyState>
                ) : (
                    <div className="messages-layout">
                        <aside aria-label="Розмови" className="messages-aside">
                            <ConversationList
                                activeId={active?.conversation.id ?? null}
                                conversations={conversations}
                            />
                            <StartList conversations={conversations} courses={courses} />
                        </aside>
                        <div className="messages-main">
                            {active ? (
                                <Thread active={active} key={active.conversation.id} limits={bounds} />
                            ) : (
                                <p className="thread-empty messages-placeholder">Оберіть розмову зі списку.</p>
                            )}
                        </div>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
