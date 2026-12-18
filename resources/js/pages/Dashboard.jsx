import { usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { TodayView } from './Dashboard/partials/TodayView';
import './Dashboard.css';

const NO_TODO = { active: [], done: [] };

/**
 * Кабінет учня — «Сьогодні»: завдання, які треба зробити, і нещодавно здані
 * (`todo` від сервера, порядок теж його). Головна викладача — G6, кабінет
 * батьків — G7; поки що вони лише вітають.
 */
export default function Dashboard({ todo = NO_TODO }) {
    const { auth } = usePage().props;
    const roles = auth?.roles ?? [];
    const isStudent = roles.includes('student');
    const greeting = `Вітаємо, ${auth.user.name}!`;

    if (!isStudent) {
        const eyebrow = roles.includes('teacher')
            ? 'Головна'
            : roles.includes('parent')
              ? 'Кабінет батьків'
              : undefined;

        return (
            <AppLayout title="Мій кабінет">
                <div className="dashboard-page">
                    <PageHeader description={`Ви увійшли як ${auth.user.email}.`} eyebrow={eyebrow} title={greeting} />
                </div>
            </AppLayout>
        );
    }

    return (
        <AppLayout title="Сьогодні">
            <div className="dashboard-page">
                <PageHeader
                    actions={
                        <Button icon="plus" to="/join">
                            Приєднатися до курсу
                        </Button>
                    }
                    eyebrow="Сьогодні"
                    title={greeting}
                />
                <TodayView todo={todo} />
            </div>
        </AppLayout>
    );
}
