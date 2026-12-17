import { router, useForm, usePage } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { translateFormErrors } from '@/i18n/errors.uk';
import { formatDayMonth } from '@/utils/formatDate';
import { firstError, hiddenError, useCopy } from './helpers';
import { StudentList } from './StudentList';

const INVITE_STATUS = {
    active: { label: 'Чинне', tone: 'success' },
    used: { label: 'Використане', tone: 'neutral' },
    expired: { label: 'Прострочене', tone: 'warning' },
};

/**
 * Індивідуальні учні — без групи — і одноразові запрошення для них. Код діє
 * 7 днів і спрацьовує один раз; з поштою — лише для цього акаунта. Код
 * щойно створеного запрошення приходить флешем `invite_code`.
 */
export function IndividualsPanel({ canManage, courseId, individuals, invites }) {
    const { flash } = usePage();
    const { copyCode, copyLink } = useCopy();
    const [created, setCreated] = useState(flash?.invite_code ?? null);
    const [lastFlash, setLastFlash] = useState(flash);
    const [revokeError, setRevokeError] = useState('');
    const [busyId, setBusyId] = useState(null);
    const busyRef = useRef(null);
    const headingRef = useRef(null);
    const form = useForm({ email: '' });
    const errors = translateFormErrors(form.errors);
    const message = hiddenError(form.errors, ['email']);

    // Новий флеш із кодом — показуємо його; флеш живе одну відповідь, тож код тримаємо в стані.
    if (flash !== lastFlash) {
        setLastFlash(flash);

        if (flash?.invite_code) {
            setCreated(flash.invite_code);
        }
    }

    function createInvite(event) {
        event.preventDefault();
        setRevokeError('');
        form.transform((data) => (data.email.trim() ? { email: data.email.trim() } : {}));
        form.post(`/courses/${courseId}/invites`, {
            preserveScroll: true,
            onSuccess: (page) => {
                form.reset();

                if (page?.flash?.invite_code) {
                    setCreated(page.flash.invite_code);
                }
            },
        });
    }

    function revoke(invite) {
        // Другий клік до відповіді сервера відкликав би вже відкликане — і показав би помилку.
        if (busyRef.current === invite.id) {
            return;
        }

        busyRef.current = invite.id;
        setBusyId(invite.id);
        setRevokeError('');
        router.delete(`/invites/${invite.id}`, {
            preserveScroll: true,
            onSuccess: () => {
                if (created === invite.code) {
                    setCreated(null);
                }

                // Кнопки відкликаного запрошення вже немає — фокус на заголовок розділу.
                headingRef.current?.focus();
            },
            onError: (serverErrors) => setRevokeError(firstError(serverErrors)),
            onFinish: () => {
                busyRef.current = null;
                setBusyId(null);
            },
        });
    }

    return (
        <div className="course-section">
            <section aria-labelledby="individuals-heading" className="form-stack">
                <h2 className="course-heading" id="individuals-heading">
                    Індивідуальні учні
                </h2>

                {individuals.length > 0 ? (
                    <StudentList courseId={courseId} students={individuals} />
                ) : (
                    <EmptyState title="Індивідуальних учнів поки немає">
                        Створіть запрошення нижче й передайте код учню — він приєднається сам.
                    </EmptyState>
                )}
            </section>

            <section aria-labelledby="invites-heading" className="form-stack">
                <h2 className="course-heading" id="invites-heading" ref={headingRef} tabIndex={-1}>
                    Запрошення
                </h2>
                <p className="course-text">Код спрацьовує один раз і діє 7 днів.</p>

                {canManage && (
                    <form className="member-add" noValidate onSubmit={createInvite}>
                        <Input
                            disabled={form.processing}
                            error={errors.email}
                            hint="Необовʼязково. З поштою код спрацює лише для цього акаунта."
                            label="Пошта учня"
                            name="email"
                            onChange={(event) => {
                                form.setData('email', event.target.value);
                                form.clearErrors();
                            }}
                            placeholder="student@example.com"
                            type="email"
                            value={form.data.email}
                        />
                        <Button
                            icon="plus"
                            loading={form.processing}
                            loadingText="Створюємо…"
                            type="submit"
                            variant="primary"
                        >
                            Створити запрошення
                        </Button>
                    </form>
                )}

                {created && (
                    <Alert
                        action={
                            <span className="copy-actions">
                                <Button icon="copy" onClick={() => copyCode(created)} size="sm">
                                    Скопіювати
                                </Button>
                                <Button icon="link" onClick={() => copyLink(created)} size="sm">
                                    Скопіювати посилання
                                </Button>
                            </span>
                        }
                        tone="success"
                    >
                        Код запрошення: <code className="code-value">{created}</code>. Передайте його учню.
                    </Alert>
                )}

                {(message || revokeError) && <Alert tone="error">{message || revokeError}</Alert>}

                {invites.length > 0 && (
                    <ul aria-busy={busyId !== null} className="invite-list">
                        {invites.map((invite) => (
                            <InviteRow
                                canManage={canManage}
                                invite={invite}
                                key={invite.id}
                                onCopyCode={copyCode}
                                onCopyLink={copyLink}
                                onRevoke={revoke}
                            />
                        ))}
                    </ul>
                )}
            </section>
        </div>
    );
}

function InviteRow({ canManage, invite, onCopyCode, onCopyLink, onRevoke }) {
    const status = INVITE_STATUS[invite.status] ?? INVITE_STATUS.expired;
    const isActive = invite.status === 'active';

    return (
        <li className="invite-row">
            <code className="code-value">{invite.code}</code>
            <Badge tone={status.tone}>{status.label}</Badge>

            <span className="invite-details">
                {invite.status === 'used' && invite.used_by && <span>Вступив(ла): {invite.used_by.name}</span>}
                {isActive && <span>Діє до {formatDayMonth(invite.expires_at)}</span>}
                {invite.email && <span>Лише для {invite.email}</span>}
            </span>

            {isActive && (
                <span className="group-actions">
                    <IconButton
                        icon="copy"
                        label={`Скопіювати код ${invite.code}`}
                        onClick={() => onCopyCode(invite.code)}
                    />
                    <IconButton
                        icon="link"
                        label={`Скопіювати посилання з кодом ${invite.code}`}
                        onClick={() => onCopyLink(invite.code)}
                    />
                    {canManage && (
                        <IconButton
                            icon="trash"
                            label={`Відкликати запрошення ${invite.code}`}
                            onClick={() => onRevoke(invite)}
                        />
                    )}
                </span>
            )}
        </li>
    );
}
