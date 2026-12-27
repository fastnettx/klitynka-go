import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { TEST_KINDS } from '@/constants/nmt';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';
import { visit } from '@/utils/inertiaVisit';
import './Nmt.css';

const COLUMNS = [
    {
        key: 'title',
        label: 'Назва',
        primary: true,
        wide: true,
        render: (test) => <Link href={`/admin/nmt/tests/${test.id}/edit`}>{test.title}</Link>,
    },
    {
        key: 'is_published',
        label: 'Статус',
        render: (test) => (
            <Badge dot tone={test.is_published ? 'success' : 'neutral'}>
                {test.is_published ? 'Опубліковано' : 'Приховано'}
            </Badge>
        ),
    },
    { key: 'year', label: 'Рік' },
    {
        key: 'kind',
        label: 'Вид',
        render: (test) => (test.kind === 'topic' ? `За темою: ${test.topic_name}` : TEST_KINDS.full),
    },
    { key: 'problems', label: 'Задач' },
    { key: 'points', label: 'Балів' },
    { key: 'duration_minutes', label: 'Час', render: (test) => `${test.duration_minutes}\u00a0хв` },
    { key: 'is_official', label: 'Завдання', render: (test) => (test.is_official ? 'Офіційні' : 'Власні') },
];

/** Перенесення тесту з іншої бази: файл, який дала кнопка «Завантажити файлом». */
function ImportCard() {
    const form = useForm({ file: null });
    const error = translateFormErrors(form.errors).file;

    const submit = (event) => {
        event.preventDefault();
        form.post('/admin/nmt/imports', { forceFormData: true, preserveScroll: true });
    };

    return (
        <Card as="section" aria-labelledby="nmt-import">
            <h2 id="nmt-import">Імпортувати тест із файлу</h2>
            <p className="field-hint">
                Тест зʼявиться неопублікованим. Задачі, які вже є в банку, не дублюються й не змінюються.
            </p>
            <form className="nmt-import" onSubmit={submit}>
                <input
                    accept=".zip,application/zip"
                    aria-label="Файл тесту"
                    onChange={(event) => {
                        form.setData('file', event.target.files[0] ?? null);
                        form.clearErrors();
                    }}
                    type="file"
                />
                <Button disabled={!form.data.file} loading={form.processing} loadingText="Імпортуємо…" type="submit">
                    Імпортувати
                </Button>
            </form>
            {error && <Alert tone="error">{error}</Alert>}
        </Card>
    );
}

/** «Підготовка до НМТ» в адмінці (`/admin/nmt`): вимикач розділу, тести, імпорт. */
export default function Index({ enabled = false, tests = [] }) {
    const [switching, setSwitching] = useState(false);
    const [error, setError] = useState('');

    const toggle = () => {
        setSwitching(true);
        setError('');
        visit('put', '/admin/nmt/section', { enabled: !enabled })
            .catch((reason) => setError(reason.message))
            .finally(() => setSwitching(false));
    };

    return (
        <AdminLayout title="Підготовка до НМТ">
            <PageHeader
                actions={
                    <>
                        <Button to="/admin/nmt/topics">Теми</Button>
                        <Button to="/admin/nmt/scales">Шкала балів</Button>
                        <Button to="/admin/nmt/coefficients">Коефіцієнти</Button>
                        <Button icon="plus" to="/admin/nmt/tests/create" variant="primary">
                            Новий тест
                        </Button>
                    </>
                }
                description="Тести складаються із задач вашого банку. Повний тест публікується, коли для його року є шкала балів."
                eyebrow="Адмінка"
                title="Підготовка до НМТ"
            />

            <Card className="nmt-switch">
                <div>
                    <h2>
                        Розділ для учнів{' '}
                        <Badge dot tone={enabled ? 'success' : 'neutral'}>
                            {enabled ? 'Увімкнено' : 'Вимкнено'}
                        </Badge>
                    </h2>
                    <p className="field-hint">
                        Опубліковані тести відкриті за адресою /nmt усім, і без реєстрації. Вимкнений розділ не
                        відкривається нікому.
                    </p>
                </div>
                <Button loading={switching} onClick={toggle} variant={enabled ? 'secondary' : 'primary'}>
                    {enabled ? 'Вимкнути розділ' : 'Увімкнути розділ'}
                </Button>
            </Card>
            {error && <Alert tone="error">{error}</Alert>}

            <DataTable
                columns={COLUMNS}
                empty={{ title: 'Тестів поки немає', text: 'Створіть перший або імпортуйте з файлу.' }}
                label="Тести НМТ"
                rows={tests}
                search={false}
            />

            <ImportCard />
        </AdminLayout>
    );
}
