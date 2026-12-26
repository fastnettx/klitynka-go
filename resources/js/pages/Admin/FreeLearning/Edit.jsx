import { Link, useForm } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { courseSubtitle } from '@/constants/courses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';
import './FreeLearning.css';

/**
 * «Навчання без оплати» в адмінці (`/admin/free-learning`): вимикач розділу, місячний
 * ліміт ручних перевірок, стан спільної черги й список відкритих курсів.
 */
export default function Edit({ courses = [], reviewers = 0, settings, waiting = 0 }) {
    const form = useForm({ enabled: settings.enabled, limit: String(settings.limit) });
    const errors = translateFormErrors(form.errors);

    const submit = (event) => {
        event.preventDefault();
        form.transform((data) => ({ enabled: data.enabled, limit: data.limit === '' ? null : Number(data.limit) }));
        form.put('/admin/free-learning', { preserveScroll: true });
    };

    return (
        <AdminLayout title="Навчання без оплати">
            <PageHeader eyebrow="Адмінка" title="Навчання без оплати">
                Відкриті курси, у які учень вступає сам, без коду. Задачі з автоперевіркою — без обмежень; роботи, які
                перевіряє людина, — за місячним лімітом.
            </PageHeader>

            <div className="free-admin">
                <Card as="section" aria-labelledby="free-admin-state">
                    <h2 id="free-admin-state">Спільна черга перевірки</h2>
                    <dl className="free-admin-stats">
                        <div>
                            <dt>Робіт чекає й ніким не взято</dt>
                            <dd>{waiting}</dd>
                        </div>
                        <div>
                            <dt>Викладачів, що погодились перевіряти</dt>
                            <dd>{reviewers}</dd>
                        </div>
                    </dl>
                    <p className="free-admin-note">
                        Перевіряти може підтверджений викладач, який увімкнув у профілі «Перевіряю роботи відкритих
                        курсів». Якщо черга росте, а перевіряльників мало — зменште ліміт.
                    </p>
                </Card>

                <Card as="section" aria-labelledby="free-admin-settings">
                    <h2 id="free-admin-settings">Налаштування</h2>
                    <form className="free-admin-form" noValidate onSubmit={submit}>
                        <Checkbox
                            checked={form.data.enabled}
                            label="Розділ увімкнено: сторінка «Навчання без оплати» відкрита, учні можуть вступати"
                            onChange={(event) => form.setData('enabled', event.target.checked)}
                        />
                        <Input
                            error={errors.limit}
                            hint={`Скільки робіт на місяць одному учневі перевіряє людина, у всіх відкритих курсах разом. Від 0 до ${settings.max_limit}; 0 — лише автоперевірка.`}
                            inputMode="numeric"
                            label="Ручних перевірок на місяць"
                            max={settings.max_limit}
                            min={0}
                            onChange={(event) => form.setData('limit', event.target.value)}
                            required
                            type="number"
                            value={form.data.limit}
                        />
                        <div>
                            <Button loading={form.processing} type="submit" variant="primary">
                                Зберегти
                            </Button>
                        </div>
                    </form>
                </Card>

                <Card as="section" aria-labelledby="free-admin-courses">
                    <h2 id="free-admin-courses">Відкриті курси: {courses.length}</h2>
                    {courses.length === 0 ? (
                        <p className="free-admin-note">
                            Жоден курс не відкрито. Відкрийте курс у його формі: «Курси» → курс → «Відкритий курс».
                        </p>
                    ) : (
                        <ul className="free-admin-courses">
                            {courses.map((course) => (
                                <li key={course.id}>
                                    <Link href={`/admin/courses/${course.id}/edit`}>{course.title}</Link>{' '}
                                    <Badge>{courseSubtitle(course)}</Badge>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>
        </AdminLayout>
    );
}
