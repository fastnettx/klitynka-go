import { router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Avatar } from '@/components/Avatar/Avatar';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Input } from '@/components/Input/Input';
import { LegalLinks } from '@/components/LegalLinks/LegalLinks';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { PuzzleSummary } from '@/components/PuzzleSummary/PuzzleSummary';
import { googleAuthErrorMessage } from '@/constants/googleAuthErrors';
import { FALLBACK_MESSAGE, translateFormErrors, translateMessage } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { NOTIFICATION_EVENTS, notificationEventsFor } from '@/utils/notifications';
import { ParentsSection } from './partials/ParentsSection';
import './Show.css';

const ROLE_LABELS = {
    admin: 'Адміністратор',
    teacher: 'Викладач',
    student: 'Учень',
    parent: 'Батьки',
};

/**
 * Профіль: імʼя, пароль, вхід через Google, батьки (лише в учня — prop `parents`),
 * листи-сповіщення. Кожен розділ — своя форма; після збереження сервер повертає
 * назад із флешем `toast` (його показує макет), а свіжі дані приходять у props.
 */
export default function Show({
    emailNotifications,
    googleLinked,
    hasPassword,
    openReviews = null,
    parents = null,
    profile,
    puzzles = null,
}) {
    const roles = (profile.roles ?? []).map((role) => ROLE_LABELS[role]).filter(Boolean);

    // `/profile#notifications` — посилання зі сторінки сповіщень на налаштування листів.
    useEffect(() => {
        const { hash } = window.location;

        if (hash) {
            document.getElementById(hash.slice(1))?.scrollIntoView?.({ block: 'start' });
        }
    }, []);

    return (
        <AppLayout title="Профіль">
            <div className="profile-page">
                <PageHeader eyebrow="Акаунт" title="Профіль" />

                <Card className="profile-identity">
                    <Avatar name={profile.name} size="lg" src={profile.avatar_url} />
                    <div>
                        <strong>{profile.name}</strong>
                        <span>{profile.email}</span>
                        {roles.length > 0 && (
                            <span className="profile-roles">
                                {roles.map((role) => (
                                    <Badge key={role}>{role}</Badge>
                                ))}
                            </span>
                        )}
                    </div>
                </Card>

                {puzzles && (
                    <Card aria-labelledby="profile-puzzles-title" as="section" className="profile-section">
                        <h2 id="profile-puzzles-title">Цікаві задачі</h2>
                        <PuzzleSummary summary={puzzles} />
                        <div>
                            <Button icon="star" size="sm" to="/puzzles">
                                До головоломок
                            </Button>
                        </div>
                    </Card>
                )}

                <NameSection name={profile.name} />
                <PasswordSection hasPassword={hasPassword} key={String(hasPassword)} />
                <GoogleSection hasPassword={hasPassword} isLinked={googleLinked} />
                {parents && <ParentsSection parents={parents} />}
                {openReviews !== null && <OpenReviewsSection enabled={openReviews} />}
                <NotificationsSection roles={profile.roles ?? []} settings={emailNotifications} />
                <LegalLinks className="profile-legal" />
            </div>
        </AppLayout>
    );
}

function NameSection({ name }) {
    const form = useForm({ name });
    const errors = translateFormErrors(form.errors);

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({ name: data.name.trim() }));
        form.put('/profile', { preserveScroll: true });
    }

    return (
        <Card aria-labelledby="profile-name-title" as="section" className="profile-section">
            <h2 id="profile-name-title">Особисті дані</h2>
            <form className="form-stack" noValidate onSubmit={submit}>
                <Input
                    autoComplete="name"
                    error={errors.name}
                    label="Імʼя"
                    maxLength={255}
                    name="name"
                    onChange={(event) => {
                        form.setData('name', event.target.value);
                        form.clearErrors('name');
                    }}
                    value={form.data.name}
                />
                <div className="form-actions">
                    <Button
                        disabled={form.data.name.trim() === name}
                        loading={form.processing}
                        loadingText="Зберігаємо…"
                        type="submit"
                    >
                        Зберегти
                    </Button>
                </div>
            </form>
        </Card>
    );
}

const EMPTY_PASSWORDS = { current_password: '', password: '', password_confirmation: '' };
const PASSWORD_FIELDS = Object.keys(EMPTY_PASSWORDS);

function PasswordSection({ hasPassword }) {
    const form = useForm(EMPTY_PASSWORDS);
    const errors = translateFormErrors(form.errors);
    // Помилка під полем, якого на екрані немає (поточний пароль у Google-користувача), — загальним рядком.
    const hiddenError = Object.entries(errors).find(
        ([field]) => !PASSWORD_FIELDS.includes(field) || (field === 'current_password' && !hasPassword),
    )?.[1];

    function field(name) {
        return {
            error: errors[name],
            name,
            onChange: (event) => {
                form.setData(name, event.target.value);
                form.clearErrors(name);
            },
            value: form.data[name],
        };
    }

    function submit(event) {
        event.preventDefault();
        // Без пароля (вхід лише через Google) поля поточного пароля сервер не приймає взагалі.
        form.transform(({ current_password: current, ...data }) =>
            hasPassword ? { current_password: current, ...data } : data,
        );
        form.put('/profile/password', { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <Card aria-labelledby="profile-password-title" as="section" className="profile-section">
            <h2 id="profile-password-title">{hasPassword ? 'Пароль' : 'Задати пароль'}</h2>
            {!hasPassword && (
                <p className="profile-section-text">
                    Ви входите через Google. З паролем можна буде входити й поштою — і відвʼязати Google, якщо
                    знадобиться.
                </p>
            )}
            <form className="form-stack" noValidate onSubmit={submit}>
                {hasPassword && (
                    <PasswordInput
                        autoComplete="current-password"
                        label="Поточний пароль"
                        {...field('current_password')}
                    />
                )}
                <PasswordInput
                    autoComplete="new-password"
                    hint="Щонайменше 8 символів."
                    label="Новий пароль"
                    {...field('password')}
                />
                <PasswordInput
                    autoComplete="new-password"
                    label="Повторіть пароль"
                    {...field('password_confirmation')}
                />
                {hiddenError && <Alert tone="error">{hiddenError}</Alert>}
                <div className="form-actions">
                    <Button loading={form.processing} loadingText="Зберігаємо…" type="submit">
                        {hasPassword ? 'Змінити пароль' : 'Задати пароль'}
                    </Button>
                </div>
            </form>
        </Card>
    );
}

function GoogleSection({ hasPassword, isLinked }) {
    const { flash } = usePage();
    const [isConfirming, setIsConfirming] = useState(false);
    const [isStarting, setIsStarting] = useState(false);
    // Помилку відвʼязки (`password`) тримаємо тут, а не беремо з props.errors: туди ж
    // потрапляють і помилки форми пароля з тим самим ключем.
    const [unlinkError, setUnlinkError] = useState('');
    const error = flash?.google_error ? googleAuthErrorMessage(flash.google_error) : unlinkError;

    // Повернулися кнопкою «Назад» зі сторінки Google — сторінка з кешу браузера не має
    // лишатися в «Відкриваємо Google…».
    useEffect(() => {
        const reset = (event) => event.persisted && setIsStarting(false);

        window.addEventListener('pageshow', reset);

        return () => window.removeEventListener('pageshow', reset);
    }, []);

    const unlink = () =>
        new Promise((resolve) => {
            setUnlinkError('');
            router.delete('/me/social-accounts/google', {
                preserveScroll: true,
                onError: (errors) =>
                    setUnlinkError(translateMessage(errors.password ?? Object.values(errors)[0]) ?? FALLBACK_MESSAGE),
                onFinish: resolve,
            });
        }).then(() => setIsConfirming(false));

    return (
        <Card aria-labelledby="profile-google-title" as="section" className="profile-section">
            <div className="profile-section-heading">
                <h2 id="profile-google-title">Вхід через Google</h2>
                <Badge tone={isLinked ? 'success' : 'neutral'}>{isLinked ? 'Привʼязано' : 'Не привʼязано'}</Badge>
            </div>

            {error && <Alert tone="error">{error}</Alert>}

            <p className="profile-section-text">
                {isLinked
                    ? 'Можна входити кнопкою «Увійти через Google» без пароля.'
                    : 'Привʼяжіть Google, щоб входити однією кнопкою.'}
            </p>

            {isLinked ? (
                <div className="form-actions">
                    <Button disabled={!hasPassword} onClick={() => setIsConfirming(true)} variant="danger">
                        Відвʼязати Google
                    </Button>
                </div>
            ) : (
                // На візит Inertia сервер відповідає 409 з X-Inertia-Location, і Inertia
                // робить повний перехід на Google.
                <div className="form-actions">
                    <Button
                        loading={isStarting}
                        loadingText="Відкриваємо Google…"
                        onClick={() => {
                            setIsStarting(true);
                            router.post('/me/social-accounts/google', {}, { onError: () => setIsStarting(false) });
                        }}
                    >
                        Привʼязати Google
                    </Button>
                </div>
            )}

            {isLinked && !hasPassword && (
                <p className="profile-section-text">
                    Щоб відвʼязати Google, спершу задайте пароль — інакше увійти буде нічим.
                </p>
            )}

            {isConfirming && (
                <ConfirmDialog
                    confirmLabel="Відвʼязати"
                    onCancel={() => setIsConfirming(false)}
                    onConfirm={unlink}
                    title="Відвʼязати Google?"
                >
                    Входити далі можна буде поштою й паролем.
                </ConfirmDialog>
            )}
        </Card>
    );
}

/** Значення з props: подія, якої там немає, — увімкнена (як у PHP-версії). */
/** Згода викладача перевіряти роботи відкритих курсів (G17). */
function OpenReviewsSection({ enabled }) {
    const [saving, setSaving] = useState(false);

    const toggle = () =>
        router.put(
            '/profile/open-reviews',
            { enabled: !enabled },
            { preserveScroll: true, onStart: () => setSaving(true), onFinish: () => setSaving(false) },
        );

    return (
        <Card aria-labelledby="profile-open-reviews-title" as="section" className="profile-section">
            <h2 id="profile-open-reviews-title">Відкриті курси</h2>
            <p className="profile-section-text">
                У відкритих курсах учні вступають і навчаються самі. Їхні роботи з розгорнутими розвʼязками чекають у
                спільній черзі: ви берете роботу, перевіряєте й ставите оцінку. Учня видно лише на імʼя. Раз на день,
                якщо черга не порожня, приходить лист.
            </p>
            <p className="profile-section-text">
                <strong>
                    {enabled
                        ? 'Ви перевіряєте роботи відкритих курсів.'
                        : 'Зараз ви не перевіряєте роботи відкритих курсів.'}
                </strong>
            </p>
            <div>
                {enabled ? (
                    <Button loading={saving} onClick={toggle}>
                        Більше не перевіряти
                    </Button>
                ) : (
                    <Button loading={saving} onClick={toggle} variant="primary">
                        Перевіряю роботи відкритих курсів
                    </Button>
                )}{' '}
                {enabled && <Button to="/open-reviews">Відкрити чергу</Button>}
            </div>
        </Card>
    );
}

function settingsOf(saved) {
    return Object.fromEntries(NOTIFICATION_EVENTS.map((event) => [event.id, saved?.[event.id] !== false]));
}

function NotificationsSection({ roles, settings }) {
    const saved = settingsOf(settings);
    const form = useForm({ email: saved });
    const incoming = JSON.stringify(saved);
    const [source, setSource] = useState(incoming);

    // Налаштування змінилися поза формою (оновили профіль з іншої вкладки) — беремо їх.
    // Не через key: перемонтування після власного збереження губило б фокус кнопки.
    if (incoming !== source) {
        setSource(incoming);
        form.setData('email', saved);
    }
    const events = notificationEventsFor({ roles });
    const isChanged = events.some((event) => form.data.email[event.id] !== saved[event.id]);
    const errors = translateFormErrors(form.errors);
    const error = Object.values(errors)[0];

    function submit(event) {
        event.preventDefault();
        // Сервер вимагає всі сім подій, навіть ті, яких ця роль не бачить.
        form.put('/profile/email-notifications', {
            preserveScroll: true,
            onSuccess: () => form.setDefaults(),
        });
    }

    return (
        <Card aria-labelledby="profile-notifications-title" as="section" className="profile-section" id="notifications">
            <h2 id="profile-notifications-title">Сповіщення</h2>
            <p className="profile-section-text">
                У дзвіночок у меню приходить усе. Листом — лише те, що позначено нижче.
            </p>
            <form className="form-stack" noValidate onSubmit={submit}>
                <fieldset className="profile-checkboxes">
                    <legend className="visually-hidden">Надсилати листом</legend>
                    {events.map((notificationEvent) => (
                        <Checkbox
                            checked={form.data.email[notificationEvent.id]}
                            hint={notificationEvent.hint}
                            key={notificationEvent.id}
                            label={notificationEvent.label}
                            name={notificationEvent.id}
                            onChange={(changeEvent) =>
                                form.setData('email', {
                                    ...form.data.email,
                                    [notificationEvent.id]: changeEvent.target.checked,
                                })
                            }
                        />
                    ))}
                </fieldset>
                {error && <Alert tone="error">{error}</Alert>}
                <div className="form-actions">
                    <Button disabled={!isChanged} loading={form.processing} loadingText="Зберігаємо…" type="submit">
                        Зберегти
                    </Button>
                </div>
            </form>
        </Card>
    );
}
