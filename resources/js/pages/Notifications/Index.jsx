import { Link, router } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { formatMoment } from '@/utils/formatDate';
import { describeNotification } from '@/utils/notifications';
import './Notifications.css';

const EMPTY_PAGE = { data: [], current_page: 1, last_page: 1, per_page: 20, total: 0 };

/** Адреса стрічки з фільтром і сторінкою; першу сторінку й «усі» в адресу не пишемо. */
function listUrl(unreadOnly, page = 1) {
    const params = new URLSearchParams();

    if (unreadOnly) {
        params.set('filter', 'unread');
    }

    if (page > 1) {
        params.set('page', String(page));
    }

    const query = params.toString();

    return query ? `/notifications?${query}` : '/notifications';
}

// Клік із Ctrl/⌘/Shift чи середньою кнопкою відкриває нову вкладку — його не перехоплюємо.
const opensElsewhere = (event) =>
    event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey;

function markRead(notification, options = {}) {
    router.post(`/notifications/${encodeURIComponent(notification.id)}/read`, {}, { preserveScroll: true, ...options });
}

function NotificationContent({ notification, view }) {
    const subject = [view.assignment && `«${view.assignment}»`, view.course].filter(Boolean).join(' · ');

    return (
        <>
            <span aria-hidden="true" className="notification-dot" />
            <span className="notification-body">
                <span className="notification-head">
                    <strong className="notification-title">{view.title}</strong>
                    <time className="notification-time" dateTime={notification.created_at}>
                        {formatMoment(notification.created_at)}
                    </time>
                </span>
                {subject && <span className="notification-subject">{subject}</span>}
                {view.detail && <span className="notification-detail">{view.detail}</span>}
                {view.grade && (
                    <span>
                        <GradeBadge
                            grade={view.grade.grade}
                            maxScore={view.grade.maxScore}
                            percent={view.grade.percent}
                            score={view.grade.score}
                        />
                    </span>
                )}
                {!notification.read_at && <span className="visually-hidden">Непрочитане.</span>}
            </span>
        </>
    );
}

/**
 * Відкрити сповіщення — позначити його прочитаним і перейти, куди воно веде.
 * Перехід не залежить від відповіді: якщо позначка не збережеться, сповіщення
 * лишиться непрочитаним, і нічого гіршого не станеться.
 */
function NotificationItem({ notification }) {
    const view = describeNotification(notification);
    const isUnread = !notification.read_at;
    const className = `notification-link${isUnread ? ' is-unread' : ''}`;

    const open = (event) => {
        if (opensElsewhere(event)) {
            if (isUnread) {
                markRead(notification, { preserveState: true });
            }

            return;
        }

        event.preventDefault();

        if (isUnread) {
            markRead(notification, { onFinish: () => router.visit(view.link) });
        } else {
            router.visit(view.link);
        }
    };

    return (
        <li>
            {view.link ? (
                <a className={className} href={view.link} onClick={open}>
                    <NotificationContent notification={notification} view={view} />
                </a>
            ) : (
                <button
                    className={className}
                    onClick={() => isUnread && markRead(notification, { preserveState: true })}
                    type="button"
                >
                    <NotificationContent notification={notification} view={view} />
                </button>
            )}
        </li>
    );
}

/**
 * Стрічка сповіщень (`/notifications`): новіші першими, по сторінках; фільтр
 * «Непрочитані» — у адресі (`?filter=unread`). Непрочитані виділені крапкою й
 * тлом. Окремі листи вимикаються в профілі — про це підказка внизу.
 */
export default function Index({ filters = {}, notifications = EMPTY_PAGE, unread = 0 }) {
    const unreadOnly = Boolean(filters.unread);
    const items = notifications.data ?? [];
    const lastPage = Math.max(1, notifications.last_page ?? 1);
    const page = notifications.current_page ?? 1;

    const markAll = () => router.post('/notifications/read-all', {}, { preserveScroll: true });

    const changeFilter = (nextUnreadOnly) => {
        if (nextUnreadOnly !== unreadOnly) {
            router.get(listUrl(nextUnreadOnly), {}, { preserveScroll: true, replace: true });
        }
    };

    return (
        <AppLayout title="Сповіщення">
            <div className="notifications-page">
                <PageHeader
                    actions={
                        unread > 0 && (
                            <Button icon="check" onClick={markAll}>
                                Позначити все прочитаним
                            </Button>
                        )
                    }
                    eyebrow="Акаунт"
                    title="Сповіщення"
                />

                <div aria-label="Які сповіщення показати" className="notifications-filter" role="group">
                    <Button
                        aria-pressed={!unreadOnly}
                        onClick={() => changeFilter(false)}
                        variant={unreadOnly ? 'ghost' : 'secondary'}
                    >
                        Усі
                    </Button>
                    <Button
                        aria-pressed={unreadOnly}
                        onClick={() => changeFilter(true)}
                        variant={unreadOnly ? 'secondary' : 'ghost'}
                    >
                        {unread > 0 ? `Непрочитані · ${unread}` : 'Непрочитані'}
                    </Button>
                </div>

                {items.length === 0 &&
                    (unreadOnly ? (
                        <EmptyState
                            action={
                                <Button onClick={() => changeFilter(false)} variant="ghost">
                                    Показати всі
                                </Button>
                            }
                            title="Непрочитаних немає"
                        >
                            Усе прочитано. Нові сповіщення зʼявляться тут.
                        </EmptyState>
                    ) : (
                        <EmptyState title="Сповіщень поки немає">
                            Тут зʼявляться нові завдання, оцінки й коментарі до робіт.
                        </EmptyState>
                    ))}

                {items.length > 0 && (
                    <ul className="notifications-list">
                        {items.map((notification) => (
                            <NotificationItem key={notification.id} notification={notification} />
                        ))}
                    </ul>
                )}

                {lastPage > 1 && (
                    <nav aria-label="Сторінки" className="notifications-pager">
                        <Button disabled={page <= 1} to={listUrl(unreadOnly, page - 1)}>
                            Назад
                        </Button>
                        <span>
                            Сторінка {page} з {lastPage}
                        </span>
                        <Button disabled={page >= lastPage} to={listUrl(unreadOnly, page + 1)}>
                            Далі
                        </Button>
                    </nav>
                )}

                <p className="field-hint">
                    У дзвіночок приходить усе. Листи про окремі події можна вимкнути в{' '}
                    <Link href="/profile#notifications">профілі</Link>.
                </p>
            </div>
        </AppLayout>
    );
}
