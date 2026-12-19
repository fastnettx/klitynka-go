import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { Modal } from '@/components/Modal/Modal';
import { Textarea } from '@/components/Textarea/Textarea';
import { translateFormErrors } from '@/i18n/errors.uk';
import { visit } from '@/utils/inertiaVisit';

/** Через скільки днів після відмови можна подати нову заявку (як `TeacherApplication::REAPPLY_AFTER_DAYS`). */
export const REAPPLY_AFTER_DAYS = 7;
const REASON_MAX = 1000;

function RejectDialog({ application, onClose }) {
    const form = useForm({ reason: '' });
    const errors = translateFormErrors(form.errors);

    const submit = (event) => {
        event.preventDefault();

        const reason = form.data.reason.trim();

        if (reason === '') {
            form.setError('reason', 'required');

            return;
        }

        form.transform((data) => ({ ...data, reason: data.reason.trim() }));
        form.post(`/admin/teacher-applications/${application.id}/rejection`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    };

    return (
        <Modal
            description={`Причину отримає заявник у листі. Нову заявку можна буде подати через ${REAPPLY_AFTER_DAYS} днів.`}
            dismissible={!form.processing}
            onClose={onClose}
            title="Відхилити заявку"
        >
            <form className="form-stack" noValidate onSubmit={submit}>
                <Textarea
                    error={errors.reason}
                    label="Причина"
                    maxLength={REASON_MAX}
                    onChange={(event) => {
                        form.setData('reason', event.target.value);
                        form.clearErrors('reason');
                    }}
                    required
                    value={form.data.reason}
                />
                <div className="form-actions">
                    <Button disabled={form.processing} onClick={onClose}>
                        Скасувати
                    </Button>
                    <Button loading={form.processing} type="submit" variant="danger">
                        Відхилити
                    </Button>
                </div>
            </form>
        </Modal>
    );
}

/**
 * «Підтвердити» й «Відхилити» заявку викладача — лише для заявки на розгляді й
 * з правом розгляду (`can_review` у рядку). Підтвердження — із запитанням,
 * відмова — з причиною в діалозі. Результат приходить флешем (тост).
 */
export function ReviewActions({ application, size = 'md' }) {
    const [dialog, setDialog] = useState(null);

    if (!application.can_review) {
        return null;
    }

    const close = () => setDialog(null);

    return (
        <>
            <Button icon="check" onClick={() => setDialog('approve')} size={size} variant="primary">
                Підтвердити
            </Button>
            <Button icon="close" onClick={() => setDialog('reject')} size={size} variant="danger">
                Відхилити
            </Button>

            {dialog === 'approve' && (
                <ConfirmDialog
                    confirmLabel="Підтвердити"
                    onCancel={close}
                    onConfirm={async () => {
                        await visit('post', `/admin/teacher-applications/${application.id}/approval`);
                        close();
                    }}
                    title="Підтвердити заявку?"
                    tone="primary"
                >
                    Людина отримає роль викладача й лист про це.
                </ConfirmDialog>
            )}

            {dialog === 'reject' && <RejectDialog application={application} onClose={close} />}
        </>
    );
}

/** Колір статусу заявки — як у Filament. */
export const STATUS_TONES = { pending: 'warning', approved: 'success', rejected: 'danger', cancelled: 'neutral' };
