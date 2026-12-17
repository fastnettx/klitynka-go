import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Icon } from '@/components/Icon/Icon';
import { FALLBACK_MESSAGE, translateMessage } from '@/i18n/errors.uk';
import { GuestLayout } from '@/layouts/GuestLayout';
import './Onboarding.css';

const ROLES = [
    {
        id: 'teacher',
        icon: 'layers',
        title: 'Я викладач',
        text: 'Веду курси, даю завдання й перевіряю розвʼязки. Потрібна коротка анкета — її підтверджує адміністратор.',
    },
    {
        id: 'student',
        icon: 'check',
        title: 'Я учень',
        text: 'Отримую завдання від викладача, здаю розвʼязки й бачу свої оцінки.',
    },
    {
        id: 'parent',
        icon: 'users',
        title: 'Я батьки',
        text: 'Стежу за оцінками й прогресом дитини.',
    },
];

/**
 * «Хто ви?» — перший екран після реєстрації. Викладач іде на анкету (без запиту),
 * учень і батьки обирають роль тут — сервер веде їх на домашній екран.
 */
export default function Index({ name }) {
    const { errors } = usePage().props;
    const [pendingRole, setPendingRole] = useState('');
    const roleError = errors?.role ? (translateMessage(errors.role) ?? FALLBACK_MESSAGE) : '';

    function choose(role) {
        if (role === 'teacher') {
            router.visit('/onboarding/teacher');

            return;
        }

        router.post(
            '/onboarding',
            { role },
            { onStart: () => setPendingRole(role), onFinish: () => setPendingRole('') },
        );
    }

    return (
        <GuestLayout title="Хто ви?">
            <main className="onboarding-page">
                <header className="onboarding-header">
                    <p className="eyebrow">Вітаємо, {name}</p>
                    <h1>Хто ви?</h1>
                    <p>Від цього залежить, що ви побачите в «Клітинці».</p>
                </header>

                {roleError && <Alert tone="error">{roleError}</Alert>}

                <ul className="role-grid">
                    {ROLES.map((role) => (
                        <li key={role.id}>
                            <button
                                aria-busy={pendingRole === role.id || undefined}
                                className="role-card"
                                disabled={Boolean(pendingRole)}
                                onClick={() => choose(role.id)}
                                type="button"
                            >
                                <span aria-hidden="true" className="role-card-icon">
                                    <Icon name={role.icon} size={24} />
                                </span>
                                <strong>{role.title}</strong>
                                <span>{pendingRole === role.id ? 'Зберігаємо…' : role.text}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            </main>
        </GuestLayout>
    );
}
