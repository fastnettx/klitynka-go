import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';

/**
 * Підтвердження «Вимкнути / Увімкнути акаунт» — тексти з Filament. Після відповіді
 * сервера діалог закривається; результат (або «Свій акаунт вимкнути не можна»)
 * приходить флешем і показується тостом.
 */
export function ActivationDialog({ onClose, onConfirm, user }) {
    const deactivating = user.is_active;

    return (
        <ConfirmDialog
            confirmLabel={deactivating ? 'Вимкнути' : 'Увімкнути'}
            onCancel={onClose}
            onConfirm={async () => {
                await onConfirm();
                onClose();
            }}
            title={deactivating ? 'Вимкнути акаунт?' : 'Увімкнути акаунт?'}
            tone={deactivating ? 'danger' : 'primary'}
        >
            {deactivating
                ? 'Людина одразу вийде з усіх пристроїв і не зможе увійти, доки акаунт не ввімкнуть знову. Дані лишаються.'
                : 'Людина знову зможе входити.'}
        </ConfirmDialog>
    );
}
