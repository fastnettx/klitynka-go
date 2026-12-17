import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { firstError } from './partials/helpers';
import './Courses.css';

/**
 * Учень вводить код групи чи індивідуального запрошення й потрапляє в курс.
 * Посилання `/join?code=…` від викладача підставляє код одразу (`code`).
 */
export default function Join({ code = '' }) {
    const form = useForm({ code: (code ?? '').toUpperCase() });
    const [clientError, setClientError] = useState('');
    const error = clientError || firstError(form.errors);

    function submit(event) {
        event.preventDefault();

        if (!form.data.code.trim()) {
            setClientError('Введіть код, який дав викладач.');
            return;
        }

        setClientError('');
        form.transform((data) => ({ code: data.code.trim() }));
        form.post('/join', { replace: true });
    }

    return (
        <AppLayout title="Приєднатися до курсу">
            <div className="join-page">
                <PageHeader
                    back={{ label: 'До моїх курсів', to: '/courses' }}
                    description="Код дає викладач: код групи — щоб потрапити в групу, або особисте запрошення."
                    eyebrow="Навчання"
                    title="Приєднатися до курсу"
                />

                <Card as="section">
                    <form className="form-stack" noValidate onSubmit={submit}>
                        <div className="join-code">
                            <Input
                                autoCapitalize="characters"
                                autoComplete="off"
                                autoFocus
                                disabled={form.processing}
                                error={error}
                                hint="Великі чи малі літери — неважливо."
                                label="Код курсу"
                                maxLength={32}
                                name="code"
                                onChange={(event) => {
                                    form.setData('code', event.target.value.toUpperCase());
                                    form.clearErrors();
                                    setClientError('');
                                }}
                                placeholder="Наприклад, K7M2QX"
                                spellCheck={false}
                                value={form.data.code}
                            />
                        </div>

                        <div className="form-actions">
                            <Button
                                loading={form.processing}
                                loadingText="Перевіряємо…"
                                type="submit"
                                variant="primary"
                            >
                                Приєднатися
                            </Button>
                        </div>
                    </form>
                </Card>
            </div>
        </AppLayout>
    );
}
