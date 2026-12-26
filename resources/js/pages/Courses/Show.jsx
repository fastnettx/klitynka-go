import { Link, router, usePage } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { courseColor, courseSubtitle } from '@/constants/courses';
import { AppLayout } from '@/layouts/AppLayout';
import { FreeUsage } from '@/pages/Free/Show';
import { GroupsPanel } from './partials/GroupsPanel';
import { IndividualsPanel } from './partials/IndividualsPanel';
import { SettingsPanel } from './partials/SettingsPanel';
import { StaffPanel } from './partials/StaffPanel';
import { TopicsPanel } from './partials/TopicsPanel';
import '@/components/Tabs/Tabs.css';
import './Courses.css';

const TAB_LABELS = {
    overview: 'Огляд',
    groups: 'Групи',
    individuals: 'Індивідуальні',
    staff: 'Викладачі',
    settings: 'Налаштування',
};

const BACK = { label: 'До курсів', to: '/courses' };

/**
 * Сторінка курсу. Які вкладки видно (`tabs`) і що можна робити (`can`) —
 * вирішує сервер; дані вкладки приходять у props лише для відкритої (`tab`).
 * Вкладки — посилання `?tab=`: їх можна відкрити в новій вкладці браузера.
 */
export default function Show({
    assignments = [],
    can = {},
    course,
    freeUsage = null,
    gradingScale = null,
    groups = [],
    individuals = [],
    invites = [],
    members = [],
    staffGroups = [],
    tab = 'overview',
    tabs = ['overview'],
    topics = [],
}) {
    // Рейтинг — частина розділу «Цікаві задачі». Вимкнули розділ — кнопка лишається
    // тільки викладачеві курсу: там він відмічає вже зароблені заняття проведеними.
    const showLeaderboard = usePage().props.puzzles_enabled !== false || Boolean(can.manageStudents);
    const visibleTabs = tabs.filter((id) => TAB_LABELS[id]);
    // Перевіряє й веде журнал персонал курсу (як `manageAssignments` у PHP-версії).
    const canReview = can.review ?? can.manageAssignments;
    const canViewGradebook = can.viewGradebook;
    const activeTab = visibleTabs.includes(tab) ? tab : 'overview';

    const panels = {
        overview: () => (
            <>
                {course.description && <p className="course-description">{course.description}</p>}
                <TopicsPanel
                    assignments={can.manageAssignments ? assignments : null}
                    canManage={Boolean(can.manageTopics)}
                    courseId={course.id}
                    topics={topics}
                />
            </>
        ),
        groups: () => (
            <GroupsPanel
                canCreateAssignment={Boolean(can.manageAssignments)}
                canManage={Boolean(can.manageStudents)}
                courseId={course.id}
                groups={groups}
            />
        ),
        individuals: () => (
            <IndividualsPanel
                canManage={Boolean(can.manageInvites)}
                courseId={course.id}
                individuals={individuals}
                invites={invites}
            />
        ),
        staff: () => (
            <StaffPanel
                canManage={Boolean(can.manageMembers)}
                courseId={course.id}
                groups={staffGroups}
                members={members}
            />
        ),
        settings: () => <SettingsPanel can={can} course={course} gradingScale={gradingScale} />,
    };

    return (
        <AppLayout title={course.title}>
            <div className="course-page" style={{ '--course-color': courseColor(course) }}>
                <PageHeader
                    actions={
                        <>
                            {showLeaderboard && (
                                <Button icon="trophy" to={`/courses/${course.id}/leaderboard`}>
                                    Рейтинг
                                </Button>
                            )}
                            {course.my_role === 'student' && course.status !== 'archived' && (
                                <Button
                                    icon="message"
                                    onClick={() => router.post('/messages', { course_id: course.id })}
                                >
                                    Написати викладачу
                                </Button>
                            )}
                            {canViewGradebook && (
                                <Button icon="table" to={`/courses/${course.id}/gradebook`}>
                                    Журнал
                                </Button>
                            )}
                            {canReview && (
                                <Button icon="check" to={`/courses/${course.id}/review`} variant="primary">
                                    Перевірка робіт
                                </Button>
                            )}
                        </>
                    }
                    back={BACK}
                    eyebrow={courseSubtitle(course)}
                    title={course.title}
                >
                    <p className="course-meta">
                        <span>Викладач: {course.teacher?.name}</span>
                        {course.my_role === 'student' && <GroupBadge group={course.my_group} />}
                        {course.is_open && <Badge tone="accent">Відкритий курс</Badge>}
                        {course.status === 'archived' && <Badge>В архіві</Badge>}
                    </p>
                </PageHeader>

                {freeUsage && (
                    <>
                        <FreeUsage usage={freeUsage} />
                        <p className="course-free-note">
                            Це відкритий курс: навчання без оплати, але за графіком. Роботу, здану після дедлайну,
                            викладач не перевіряє. <Link href="/free">Як це працює</Link>
                        </p>
                    </>
                )}

                {visibleTabs.length > 1 && (
                    <nav aria-label="Розділи курсу" className="tabs">
                        <ul className="tabs-list course-tabs">
                            {visibleTabs.map((id) => (
                                <li key={id}>
                                    <Link
                                        aria-current={id === activeTab ? 'page' : undefined}
                                        className="tabs-tab"
                                        href={`/courses/${course.id}?tab=${id}`}
                                        preserveScroll
                                        preserveState
                                    >
                                        {TAB_LABELS[id]}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </nav>
                )}

                <div className={visibleTabs.length > 1 ? 'tabs-panel' : undefined}>{panels[activeTab]()}</div>
            </div>
        </AppLayout>
    );
}
