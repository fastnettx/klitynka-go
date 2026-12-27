import { usePage } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Icon } from '@/components/Icon/Icon';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AppLayout } from '@/layouts/AppLayout';
import { plural } from '@/utils/plural';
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
/** «Головоломка дня» учня: найновіша нерозвʼязана й зібрані зірки. */
function PuzzleOfTheDay({ block }) {
    return (
        <Card aria-labelledby="dashboard-puzzle-heading" as="section" className="dashboard-puzzle">
            <div>
                <h2 className="today-heading" id="dashboard-puzzle-heading">
                    Цікаві задачі
                </h2>
                <p className="dashboard-puzzle-text">
                    <Icon name="star" size={18} />
                    <span>
                        У вас {plural(block.stars, 'зірка', 'зірки', 'зірок')}.{' '}
                        {block.next
                            ? `Головоломка дня: «${block.next.title}».`
                            : 'Усі головоломки розвʼязано — чекайте нових.'}
                    </span>
                </p>
            </div>
            <Button
                to={block.next ? (block.next.path ?? `/puzzles/${block.next.id}`) : '/puzzles'}
                variant={block.next ? 'primary' : 'secondary'}
            >
                {block.next ? 'Розвʼязати' : 'До головоломок'}
            </Button>
        </Card>
    );
}

export default function Dashboard({
    child_nmt: childNmt = null,
    child_puzzles: childPuzzles = null,
    children = [],
    parent = NO_SELECTION,
    puzzles = null,
    teaching = NO_TEACHING,
    todo = NO_TODO,
}) {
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
                    <ParentView linked={children} nmt={childNmt} puzzles={childPuzzles} selection={parent} />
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
                {puzzles && <PuzzleOfTheDay block={puzzles} />}
                <TodayView todo={todo} />
            </div>
        </AppLayout>
    );
}
