import { usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { ParentView } from './Dashboard/partials/ParentView';
import { TeachingView } from './Dashboard/partials/TeachingView';
import { TodayView } from './Dashboard/partials/TodayView';
import './Dashboard.css';

const NO_TODO = { active: [], done: [] };
const NO_TEACHING = { pending_review: 0, courses: [], upcoming: [], overdue: [], overdue_count: 0 };
const NO_SELECTION = { child: null, course: null, progress: null };

/**
 * Кабінет учня — «Сьогодні»: завдання, які треба зробити, і нещодавно здані
 * (`todo` від сервера, порядок теж його). Головна викладача (і асистента) —
 * що чекає перевірки, дедлайни, боржники (`teaching`). Викладач, який водночас
 * учень, бачить кабінет учня. Кабінет батьків (батьки, які не вчаться самі) —
 * діти, їхні курси, оцінки й пропущені роботи, лише перегляд (`children`, `parent`).
 */
export default function Dashboard({ children = [], parent = NO_SELECTION, teaching = NO_TEACHING, todo = NO_TODO }) {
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

    if (roles.includes('parent') && !isStudent) {
        return (
            <AppLayout title="Мій кабінет">
                <div className="dashboard-page">
                    <PageHeader eyebrow="Кабінет батьків" title={greeting} />
                    <ParentView linked={children} selection={parent} />
                </div>
            </AppLayout>
        );
    }

    if (!isStudent) {
        return (
            <AppLayout title="Мій кабінет">
                <div className="dashboard-page">
                    <PageHeader description={`Ви увійшли як ${auth.user.email}.`} title={greeting} />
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
