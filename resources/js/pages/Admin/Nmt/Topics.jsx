import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { NMT_SECTIONS, toOptions } from '@/constants/nmt';
import { translateFormErrors } from '@/i18n/errors.uk';
import { AdminLayout } from '@/layouts/AdminLayout';
import { visit } from '@/utils/inertiaVisit';
import { plural } from '@/utils/plural';
import './Nmt.css';

const nextPosition = (topics, section) =>
    Math.max(0, ...topics.filter((topic) => topic.section === section).map((topic) => topic.position)) + 1;

/** Поля теми: і для нової, і для наявної. */
function TopicForm({ onCancel, onSaved, topic, topics }) {
    const form = useForm({
        name: topic?.name ?? '',
        section: topic?.section ?? 'algebra',
        position: String(topic?.position ?? nextPosition(topics, 'algebra')),
    });
    const errors = translateFormErrors(form.errors);

    const submit = (event) => {
        event.preventDefault();
        form.transform((data) => ({ ...data, position: data.position === '' ? null : Number(data.position) }));

        const options = { preserveScroll: true, onSuccess: onSaved };

        if (topic) {
            form.put(`/admin/nmt/topics/${topic.id}`, options);
        } else {
            form.post('/admin/nmt/topics', options);
        }
    };

    const changeSection = (section) =>
        form.setData((data) => ({
            ...data,
            section,
            // Нова тема стає останньою у своєму розділі; місце наявної людина міняє сама.
            position: topic ? data.position : String(nextPosition(topics, section)),
        }));

    return (
        <form className="nmt-topic-form" noValidate onSubmit={submit}>
            <Input
                error={errors.name}
                label="Назва теми"
                maxLength={120}
                onChange={(event) => form.setData('name', event.target.value)}
                value={form.data.name}
            />
            <Select
                error={errors.section}
                label="Розділ"
                onChange={(event) => changeSection(event.target.value)}
                options={toOptions(NMT_SECTIONS)}
                value={form.data.section}
            />
            <Input
                error={errors.position}
                label="Місце"
                min={1}
                onChange={(event) => form.setData('position', event.target.value)}
                type="number"
                value={form.data.position}
            />
            <div className="nmt-topic-form-actions">
                <Button loading={form.processing} type="submit" variant="primary">
                    {topic ? 'Зберегти' : 'Додати тему'}
                </Button>
                {onCancel && (
                    <Button onClick={onCancel} variant="ghost">
                        Скасувати
                    </Button>
                )}
            </div>
        </form>
    );
}

/** Теми НМТ (`/admin/nmt/topics`): за ними розкладається результат тесту. */
export default function Topics({ topics = [] }) {
    const [editing, setEditing] = useState(null);
    const [removing, setRemoving] = useState(null);

    return (
        <AdminLayout title="Теми НМТ">
            <PageHeader
                back={{ label: 'Підготовка до НМТ', to: '/admin/nmt' }}
                description="Тему отримує кожна задача в тесті. За темами учень бачить, що повторити."
                eyebrow="Підготовка до НМТ"
                title="Теми"
            />

            <Card as="section" aria-labelledby="nmt-new-topic">
                <h2 id="nmt-new-topic">Нова тема</h2>
                {/* Ключ скидає форму після додавання: назва порожня, місце — наступне. */}
                <TopicForm key={topics.length} topics={topics} />
            </Card>

            {topics.length === 0 && <EmptyState title="Тем поки немає">Додайте першу у формі вище.</EmptyState>}

            {Object.entries(NMT_SECTIONS).map(([section, label]) => {
                const rows = topics.filter((topic) => topic.section === section);

                return (
                    rows.length > 0 && (
                        <Card as="section" aria-label={label} key={section}>
                            <h2>{label}</h2>
                            <ul className="nmt-topics">
                                {rows.map((topic) => (
                                    <li key={topic.id}>
                                        {editing === topic.id ? (
                                            <TopicForm
                                                onCancel={() => setEditing(null)}
                                                onSaved={() => setEditing(null)}
                                                topic={topic}
                                                topics={topics}
                                            />
                                        ) : (
                                            <div className="nmt-topic">
                                                <span>
                                                    {topic.position}. {topic.name}
                                                    <span className="nmt-topic-usage">
                                                        {plural(topic.problems, 'задача', 'задачі', 'задач')},{' '}
                                                        {plural(topic.tests, 'тест', 'тести', 'тестів')}
                                                    </span>
                                                </span>
                                                <span className="nmt-topic-actions">
                                                    <IconButton
                                                        icon="pencil"
                                                        label={`Змінити тему «${topic.name}»`}
                                                        onClick={() => setEditing(topic.id)}
                                                    />
                                                    <IconButton
                                                        icon="trash"
                                                        label={`Видалити тему «${topic.name}»`}
                                                        onClick={() => setRemoving(topic)}
                                                    />
                                                </span>
                                            </div>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )
                );
            })}

            {removing && (
                <ConfirmDialog
                    confirmLabel="Видалити"
                    onCancel={() => setRemoving(null)}
                    onConfirm={async () => {
                        await visit('delete', `/admin/nmt/topics/${removing.id}`);
                        setRemoving(null);
                    }}
                    title={`Видалити тему «${removing.name}»?`}
                    tone="danger"
                >
                    Задачі цієї теми лишаться в банку, але вже без теми.
                </ConfirmDialog>
            )}
        </AdminLayout>
    );
}
