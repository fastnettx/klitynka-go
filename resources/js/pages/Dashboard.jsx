import { usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { TeachingView } from './Dashboard/partials/TeachingView';
import { TodayView } from './Dashboard/partials/TodayView';
import './Dashboard.css';

const NO_TODO = { active: [], done: [] };
const NO_TEACHING = { pending_review: 0, courses: [], upcoming: [], overdue: [], overdue_count: 0 };

/**
 * Кабінет учня — «Сьогодні»: завдання, які треба зробити, і нещодавно здані
 * (`todo` від сервера, порядок теж його). Головна викладача (і асистента) —
 * що чекає перевірки, дедлайни, боржники (`teaching`). Викладач, який водночас
 * учень, бачить кабінет учня. Кабінет батьків — G7; поки що він лише вітає.
 */
export default function Dashboard({ teaching = NO_TEACHING, todo = NO_TODO }) {
    const { auth } = usePage().props;
    const roles = auth?.roles ?? [];
    const isStudent = roles.includes('student');
    const greeting = `Вітаємо, ${auth.user.name}!`;

    if (roles.includes('teacher') && !isStudent) {
        return (
            <AppLayout title="Головна">
                <div className="dashboard-page">
                    <PageHeader eyebrow="Головна" title={greeting} />
                    <TeachingView overview={teaching} />
                </div>
            </AppLayout>
        );
    }

    if (!isStudent) {
        const eyebrow = roles.includes('parent') ? 'Кабінет батьків' : undefined;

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
