import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { courseSubtitle } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { GuestLayout } from '@/layouts/GuestLayout';
import { formatDayMonth } from '@/utils/formatDate';
import { plural } from '@/utils/plural';
import './Free.css';

const LESSON_REQUEST_PATH = '/#lesson-request';

/** «4 роботи», «1 роботу», «5 робіт». */
export function worksText(count) {
    return plural(count, 'роботу', 'роботи', 'робіт');
}

/** Розділ відкритий і гостю: у кабінеті — з меню, для гостя — з шапкою лендінгу. */
function FreeLayout({ children }) {
    const { auth } = usePage().props;

    if (auth?.user) {
        return <AppLayout>{children}</AppLayout>;
    }

    return (
        <GuestLayout>
            <main className="free-public">{children}</main>
        </GuestLayout>
    );
}

/** Лічильник учня: скільки ручних перевірок лишилося цього місяця. */
export function FreeUsage({ usage }) {
    if (!usage) {
        return null;
    }

    const left = Math.max(usage.limit - usage.used, 0);

    return (
        <p className="free-usage">
            <strong>
                Перевірок викладачем цього місяця: {usage.used} з {usage.limit}.
            </strong>{' '}
            {left > 0
                ? `Лишилося ${left}.`
                : `Ліміт вичерпано — задачі з автоперевіркою працюють і далі, а нові перевірки зʼявляться ${formatDayMonth(usage.resets_at)}.`}
        </p>
    );
}

function JoinButton({ course, viewer }) {
    const [joining, setJoining] = useState(false);
    const [error, setError] = useState('');

    if (course.joined) {
        return <Button to={`/courses/${course.id}`}>Відкрити курс</Button>;
    }

    if (viewer === 'guest') {
        return (
            <Button to="/register" variant="primary">
                Спробувати
            </Button>
        );
    }

    if (viewer !== 'student') {
        return null;
    }

    const join = () =>
        router.post(
            `/school/courses/${course.id}/enrollments`,
            {},
            {
                preserveScroll: true,
                onStart: () => {
                    setJoining(true);
                    setError('');
                },
                onFinish: () => setJoining(false),
                onError: (errors) => setError(Object.values(translateFormErrors(errors))[0] ?? ''),
            },
        );

    return (
        <>
            <Button loading={joining} loadingText="Записуємо…" onClick={join} variant="primary">
                Спробувати
            </Button>
            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}
        </>
    );
}

/**
 * «Шкільна програма» (`/school`): відкриті курси, умови навчання в них і, далі,
 * підготовка до НМТ.
 * `viewer`: guest | student | unverified | other.
 */
export default function Show({ courses = [], limit = 0, usage = null, viewer = 'guest' }) {
    const { nmt_enabled: nmtEnabled } = usePage().props;

    return (
        <FreeLayout>
            <div className="free-page">
                <PageHeader eyebrow="Відкриті курси" title="Шкільна програма">
                    Математика, алгебра й геометрія за шкільною програмою. Вступайте в курс самі, розвʼязуйте задачі й
                    тримайте темп.
                </PageHeader>

                {viewer === 'student' && <FreeUsage usage={usage} />}
                {viewer === 'unverified' && (
                    <Alert>
                        Щоб вступити у відкритий курс, підтвердьте пошту: лист із посиланням ми надіслали після
                        реєстрації.
                    </Alert>
                )}
                {viewer === 'other' && <Alert>Вступити у відкритий курс може учень. Увійдіть з акаунта учня.</Alert>}

                <section aria-labelledby="free-terms-title" className="free-terms">
                    <h2 id="free-terms-title">Як це працює</h2>
                    <ul className="free-terms-list">
                        <li>
                            <Card>
                                <h3>Задачі з автоперевіркою — без обмежень</h3>
                                <p>Відповідь перевіряється одразу. Розвʼязуйте стільки, скільки встигаєте.</p>
                            </Card>
                        </li>
                        <li>
                            <Card>
                                <h3>
                                    {limit > 0
                                        ? `${worksText(limit)} на місяць перевіряє викладач`
                                        : 'Зараз роботи перевіряються лише автоматично'}
                                </h3>
                                <p>
                                    {limit > 0
                                        ? 'Розгорнуті розвʼязки й фото із зошита перевіряють викладачі-волонтери. Це може тривати кілька днів — термін ми не обіцяємо.'
                                        : 'Перевірка розгорнутих розвʼязків викладачем тимчасово недоступна.'}
                                </p>
                            </Card>
                        </li>
                        <li>
                            <Card>
                                <h3>Є графік — і це умова</h3>
                                <p>
                                    У курсі є дедлайни. Роботу, здану після дедлайну, викладач не перевіряє — тримайте
                                    темп.
                                </p>
                            </Card>
                        </li>
                        <li>
                            <Card>
                                <h3>Питання — у повідомленнях</h3>
                                <p>
                                    Можна написати викладачу курсу. Батьки, якщо вони привʼязані, бачать це листування.
                                </p>
                            </Card>
                        </li>
                    </ul>
                </section>

                <section aria-labelledby="free-courses-title" className="free-courses">
                    <h2 id="free-courses-title">Відкриті курси</h2>
                    {courses.length === 0 ? (
                        <EmptyState title="Відкритих курсів поки немає">
                            Зазирніть пізніше або запишіться на пробне заняття.
                        </EmptyState>
                    ) : (
                        <ul className="free-course-list">
                            {courses.map((course) => (
                                <li key={course.id}>
                                    <Card className="free-course">
                                        <p className="free-course-subject">
                                            {courseSubtitle(course)}{' '}
                                            {course.joined && <Badge tone="success">Ви в курсі</Badge>}
                                        </p>
                                        <h3>{course.title}</h3>
                                        {course.description && <p className="free-course-text">{course.description}</p>}
                                        <div className="free-course-actions">
                                            <JoinButton course={course} viewer={viewer} />
                                        </div>
                                    </Card>
                                </li>
                            ))}
                        </ul>
                    )}
                    {viewer === 'guest' && courses.length > 0 && (
                        <p className="free-hint">
                            Після реєстрації оберіть «Я учень», підтвердьте пошту й відкрийте в меню «Шкільна програма»
                            — курс чекатиме тут.
                        </p>
                    )}
                </section>

                <section aria-labelledby="nmt-title" className="free-more" id="nmt">
                    <h2 id="nmt-title">Підготовка до НМТ</h2>
                    <p>
                        {nmtEnabled
                            ? 'Далі — підготовка до НМТ з математики. Пройдіть тест у форматі іспиту: результат, бал за шкалою 100–200 і теми, які варто повторити, побачите одразу.'
                            : 'Далі — підготовка до НМТ з математики: повторення тем шкільної програми, типові задачі тесту й розбір помилок із викладачем. Почати можна з пробного заняття.'}
                    </p>
                    <p>
                        <Button to={nmtEnabled ? '/nmt' : LESSON_REQUEST_PATH} variant="primary">
                            Спробувати
                        </Button>
                    </p>
                </section>
            </div>
        </FreeLayout>
    );
}
