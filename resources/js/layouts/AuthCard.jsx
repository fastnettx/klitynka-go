import { Card } from '@/components/Card/Card';
import { GuestLayout } from './GuestLayout';
import './AuthCard.css';

/**
 * Екрани входу, реєстрації, пароля й підтвердження пошти: картка на мʼякому
 * синьому блоці під публічною шапкою. `title` — і заголовок картки, і вкладки;
 * `description` — рядок під заголовком.
 */
export function AuthCard({ children, description, title }) {
    return (
        <GuestLayout title={title}>
            <main className="auth-page">
                <Card aria-labelledby="auth-title" as="section" className="auth-card" padding="lg">
                    <header className="auth-card-header">
                        <h1 id="auth-title">{title}</h1>
                        {description && <p>{description}</p>}
                    </header>
                    {children}
                </Card>
            </main>
        </GuestLayout>
    );
}
