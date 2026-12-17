import { Head } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Logo } from '@/components/Logo/Logo';

const MESSAGES = {
    403: 'У вас немає доступу до цієї сторінки.',
    404: 'Такої сторінки немає.',
    419: 'Сторінка застаріла. Оновіть її й спробуйте ще раз.',
    429: 'Забагато спроб. Зачекайте трохи.',
    500: 'Щось зламалося на нашому боці. Спробуйте пізніше.',
};

export default function Error({ error }) {
    const message = MESSAGES[error.status] ?? MESSAGES[500];

    return (
        <>
            <Head title={String(error.status)} />
            <main className="prototype">
                <Card padding="lg">
                    <Logo />
                    <h1>{error.status}</h1>
                    <p>{message}</p>
                    <Button to="/">На головну</Button>
                </Card>
            </main>
        </>
    );
}
