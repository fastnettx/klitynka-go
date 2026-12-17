import { Head } from '@inertiajs/react';
import { Card } from '@/components/Card/Card';
import { Logo } from '@/components/Logo/Logo';

export function AuthCard({ children, title }) {
    return (
        <>
            <Head title={title} />
            <main className="prototype">
                <Card padding="lg">
                    <Logo />
                    <h1>{title}</h1>
                    {children}
                </Card>
            </main>
        </>
    );
}
