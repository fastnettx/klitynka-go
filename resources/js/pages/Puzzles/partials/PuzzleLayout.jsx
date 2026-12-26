import { usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { AppLayout } from '@/layouts/AppLayout';
import { GuestLayout } from '@/layouts/GuestLayout';

/**
 * Розділ відкритий і гостю: хто увійшов, бачить його в кабінеті з меню, гість — у
 * відкритому каркасі з шапкою лендінгу. Заголовок вкладки ставить сервер (він потрібен
 * пошуковику), тому тут його немає.
 */
export function PuzzleLayout({ children }) {
    const { auth } = usePage().props;

    if (auth?.user) {
        return <AppLayout>{children}</AppLayout>;
    }

    return (
        <GuestLayout>
            <main className="puzzle-public">{children}</main>
        </GuestLayout>
    );
}

/** Запрошення гостю: зірки поки лише в цьому браузері. */
export function GuestSave({ children }) {
    return (
        <div className="puzzle-guest-save">
            <p>{children}</p>
            <div className="puzzle-guest-actions">
                <Button to="/register" variant="primary">
                    Зареєструватися
                </Button>
                <Button to="/login">Увійти</Button>
            </div>
        </div>
    );
}
