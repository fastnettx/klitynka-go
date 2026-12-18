import { router } from '@inertiajs/react';
import { Button } from '@/components/Button/Button';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { StudentProgress } from '@/components/StudentProgress/StudentProgress';
import { AppLayout } from '@/layouts/AppLayout';

/** Учню — поточна спроба: і пропущене відкривається, щоб побачити завдання. */
const linkFor = (cell) => (cell.latest_submission_id ? `/submissions/${cell.latest_submission_id}` : null);

/**
 * Прогрес учня: середня, вчасність, теми й графік — по одному курсу.
 * Обраний курс — в адресі (`?course=`), щоб після F5 лишався той самий;
 * курси, обраний і прогрес — з props.
 */
export default function Show({ courses = [], progress = null, selected = null }) {
    const changeCourse = (courseId) => {
        router.get(
            `/progress?course=${encodeURIComponent(courseId)}`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                replace: true,
            },
        );
    };

    return (
        <AppLayout title="Прогрес">
            <div className="progress-page">
                <PageHeader description="Середня оцінка, вчасність і теми, які варто підтягнути." title="Прогрес" />

                {courses.length === 0 ? (
                    <EmptyState
                        action={
                            <Button to="/join" variant="primary">
                                Приєднатися до курсу
                            </Button>
                        }
                        title="Ви ще не в курсі"
                    >
                        Попросіть у викладача код групи — і тут зʼявиться ваш прогрес.
                    </EmptyState>
                ) : (
                    <div className="form-stack">
                        {courses.length > 1 && (
                            <Select
                                id="progress-course"
                                label="Курс"
                                onChange={(event) => changeCourse(event.target.value)}
                                options={courses.map((course) => ({ value: String(course.id), label: course.title }))}
                                value={String(selected ?? courses[0].id)}
                            />
                        )}

                        {progress && <StudentProgress linkFor={linkFor} progress={progress} />}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
