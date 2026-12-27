import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { subjectById } from '@/constants/subjects';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { GuestLayout } from '@/layouts/GuestLayout';
import { formatDayMonth } from '@/utils/formatDate';
import './Onboarding.css';

/**
 * Візит Inertia як проміс для `ConfirmDialog`: діалог чекає, поки сервер
 * відповість. Успіх — сервер сам веде на інший екран; помилка під полем
 * (`application`, `role`) показується на сторінці, а діалог закривається.
 */
function visit(send) {
    return new Promise((resolve) => {
        send({ onFinish: resolve });
    });
}

/** «Заявку надіслано» або «Заявку відхилено» — поки в людини ще немає ролі. */
export default function ApplicationStatus({ application, canReapply, email }) {
    const { errors } = usePage().props;
    const [confirming, setConfirming] = useState('');
    const isPending = application?.status === 'pending';
    const errorText = [errors?.application, errors?.role]
        .filter(Boolean)
        .map((message) => translateMessage(message) ?? FALLBACK_MESSAGE)[0];

    // Вибір ролі учня сам скасовує заявку на розгляді (так працює сервер).
    const becomeStudent = () =>
        visit((options) => router.post('/onboarding', { role: 'student' }, options)).then(() => setConfirming(''));

    const cancelApplication = () =>
        visit((options) => router.delete('/teacher-application', options)).then(() => setConfirming(''));

    if (!application) {
        return null;
    }

    return (
        <GuestLayout title="Заявка викладача">
            <main className="onboarding-page onboarding-page--narrow">
                <header className="onboarding-header">
                    <p className="eyebrow">Заявка викладача</p>
                    <h1>{isPending ? 'Заявку надіслано' : 'Заявку відхилено'}</h1>
                    <p>
                        {isPending ? (
                            <>
                                Ми напишемо на <strong>{email}</strong>, щойно адміністратор її розгляне. Поки що курси
                                створювати не можна.
                            </>
                        ) : (
                            'Адміністратор розглянув анкету й поки не підтвердив роль викладача.'
                        )}
                    </p>
                </header>

                {errorText && <Alert tone="error">{errorText}</Alert>}

                {!isPending && application.reject_reason && (
                    <Alert tone="error">
                        <strong>Причина:</strong> {application.reject_reason}
                    </Alert>
                )}

                <Card padding="lg">
                    <dl className="application-summary">
                        <div>
                            <dt>Предмети</dt>
                            <dd className="application-subjects">
                                {application.subjects.map((id) => {
                                    const subject = subjectById(id);

                                    return (
                                        <Badge color={subject.color} key={id}>
                                            {subject.label}
                                        </Badge>
                                    );
                                })}
                            </dd>
                        </div>
                        {application.education && (
                            <div>
                                <dt>Освіта</dt>
                                <dd>{application.education}</dd>
                            </div>
                        )}
                        <div>
                            <dt>Досвід</dt>
                            <dd>{application.experience}</dd>
                        </div>
                        {application.profile_url && (
                            <div>
                                <dt>Посилання</dt>
                                <dd>{application.profile_url}</dd>
                            </div>
                        )}
                        {application.wants_open_reviews && (
                            <div>
                                <dt>Відкриті курси</dt>
                                <dd>Готові перевіряти роботи</dd>
                            </div>
                        )}
                        {application.contact && (
                            <div>
                                <dt>Звʼязок</dt>
                                <dd>{application.contact}</dd>
                            </div>
                        )}
                        <div>
                            <dt>Подано</dt>
                            <dd>{formatDayMonth(application.created_at)}</dd>
                        </div>
                    </dl>
                </Card>

                <div className="form-actions">
                    {isPending ? (
                        <>
                            <Button className="push-start" onClick={() => setConfirming('cancel')} variant="ghost">
                                Скасувати заявку
                            </Button>
                            <Button onClick={() => setConfirming('student')}>Скасувати й увійти як учень</Button>
                        </>
                    ) : (
                        <>
                            <Button className="push-start" onClick={() => setConfirming('student')} variant="ghost">
                                Продовжити як учень
                            </Button>
                            <Button disabled={!canReapply} to="/onboarding/teacher" variant="primary">
                                Подати нову заявку
                            </Button>
                        </>
                    )}
                </div>

                {!isPending && !canReapply && application.reapply_available_at && (
                    <p className="onboarding-note">
                        Нову заявку можна подати з {formatDayMonth(application.reapply_available_at)}.
                    </p>
                )}

                {confirming === 'student' && (
                    <ConfirmDialog
                        confirmLabel="Увійти як учень"
                        onCancel={() => setConfirming('')}
                        onConfirm={becomeStudent}
                        title="Увійти як учень?"
                        tone="primary"
                    >
                        {isPending ? 'Заявку викладача буде скасовано. ' : 'Ви отримаєте кабінет учня. '}
                        Роль обирається один раз: щоб пізніше стати викладачем, знадобиться окремий акаунт з іншою
                        поштою.
                    </ConfirmDialog>
                )}

                {confirming === 'cancel' && (
                    <ConfirmDialog
                        confirmLabel="Скасувати заявку"
                        onCancel={() => setConfirming('')}
                        onConfirm={cancelApplication}
                        title="Скасувати заявку?"
                    >
                        Ви повернетеся до вибору «Хто ви?».
                    </ConfirmDialog>
                )}
            </main>
        </GuestLayout>
    );
}
