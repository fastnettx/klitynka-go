import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Avatar } from '@/components/Avatar/Avatar';
import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { CodeInput } from '@/components/CodeInput/CodeInput';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { CountBadge } from '@/components/CountBadge/CountBadge';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { ErrorBoundary } from '@/components/ErrorBoundary/ErrorBoundary';
import { Field } from '@/components/Field/Field';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { GroupBadge } from '@/components/GroupBadge/GroupBadge';
import { Icon } from '@/components/Icon/Icon';
import { ICON_NAMES } from '@/components/Icon/iconPaths';
import { IconButton } from '@/components/IconButton/IconButton';
import { Input } from '@/components/Input/Input';
import { LegalLinks } from '@/components/LegalLinks/LegalLinks';
import { LoadError } from '@/components/LoadError/LoadError';
import { Logo } from '@/components/Logo/Logo';
import { Modal } from '@/components/Modal/Modal';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { PageSkeleton } from '@/components/PageSkeleton/PageSkeleton';
import { PasswordInput } from '@/components/PasswordInput/PasswordInput';
import { PhotoViewer } from '@/components/PhotoViewer/PhotoViewer';
import { ProgressBar } from '@/components/ProgressBar/ProgressBar';
import { Select } from '@/components/Select/Select';
import { Sidebar } from '@/components/Sidebar/Sidebar';
import { Skeleton, SkeletonGroup } from '@/components/Skeleton/Skeleton';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { Tabs } from '@/components/Tabs/Tabs';
import { Textarea } from '@/components/Textarea/Textarea';
import { useToast } from '@/components/Toast/toastContext';
import { GROUP_COLORS } from '@/constants/groups';
import { SUBJECTS } from '@/constants/subjects';
import { SUBMISSION_STATUSES } from '@/constants/submissionStatuses';
import { translateFormErrors } from '@/i18n/errors.uk';
import { navItemsFor } from '@/layouts/navItems';
import './Ui.css';

const THEMES = [
    { value: 'system', label: 'Як у системі' },
    { value: 'light', label: 'Світла' },
    { value: 'dark', label: 'Темна' },
];

// Помилки в тому вигляді, в якому їх віддає Go-бекенд: текст правила або код.
const SAMPLE_ERRORS = translateFormErrors({
    email: 'The email field must be a valid email address.',
    name: 'required',
    password: 'The password field must be at least 8 characters.',
    about: 'The about field must not be greater than 500 characters.',
    google: 'google_last_login_method',
});

const PHOTOS = [
    { id: 1, url: '/favicon.svg' },
    { id: 2, url: '/favicon.svg' },
    { id: 3, url: null },
];

const DEMO_USER = { name: 'Олена Коваль', email: 'olena@example.com', avatar_url: null };

function Section({ children, title }) {
    return (
        <section className="dev-ui-section">
            <h2>{title}</h2>
            {children}
        </section>
    );
}

function Row({ children }) {
    return <div className="dev-ui-row">{children}</div>;
}

function Broken() {
    throw new Error('Вітрина: навмисна помилка');
}

export default function Ui() {
    const toast = useToast();
    const [theme, setTheme] = useState('system');
    const [tab, setTab] = useState('all');
    const [code, setCode] = useState('');
    const [checked, setChecked] = useState(true);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [isConfirmOpen, setIsConfirmOpen] = useState(false);
    const [isBroken, setIsBroken] = useState(false);

    useEffect(() => {
        const root = document.documentElement;

        if (theme === 'system') {
            delete root.dataset.theme;
        } else {
            root.dataset.theme = theme;
        }

        return () => {
            delete root.dataset.theme;
        };
    }, [theme]);

    return (
        <>
            <Head title="Вітрина компонентів" />
            <main className="dev-ui paper-grid">
                <div className="dev-ui-inner">
                    <PageHeader
                        actions={
                            <Select
                                label="Тема"
                                onChange={(event) => setTheme(event.target.value)}
                                options={THEMES}
                                value={theme}
                            />
                        }
                        description="Кожен компонент дизайн-системи в основних станах. Перевіряйте в обох темах і на 375px."
                        eyebrow="Розробка"
                        title="Вітрина компонентів"
                    />

                    <Section title="Логотип і іконки">
                        <Row>
                            <Logo />
                            <Logo size={28} />
                            <Logo variant="mark" />
                        </Row>
                        <ul className="dev-ui-icons">
                            {ICON_NAMES.map((name) => (
                                <li key={name}>
                                    <Icon name={name} />
                                    <span>{name}</span>
                                </li>
                            ))}
                        </ul>
                    </Section>

                    <Section title="Кнопки">
                        <Row>
                            <Button variant="primary">Видати завдання</Button>
                            <Button>Зберегти чернетку</Button>
                            <Button variant="ghost">Скасувати</Button>
                            <Button variant="danger">Видалити</Button>
                        </Row>
                        <Row>
                            <Button icon="plus" size="sm" variant="primary">
                                Мала
                            </Button>
                            <Button size="lg" variant="primary">
                                Велика
                            </Button>
                            <Button loading loadingText="Зберігаємо…" variant="primary">
                                Зберегти
                            </Button>
                            <Button disabled>Неактивна</Button>
                            <Button to="/dev/ui">Посилання Inertia</Button>
                            <Button disabled to="/dev/ui">
                                Неактивне посилання
                            </Button>
                        </Row>
                        <Button block variant="primary">
                            На всю ширину
                        </Button>
                        <Row>
                            <IconButton icon="pencil" label="Редагувати" />
                            <IconButton icon="trash" label="Видалити" variant="secondary" />
                            <IconButton icon="close" label="Закрити" size="sm" />
                        </Row>
                    </Section>

                    <Section title="Повідомлення">
                        <Alert>Нове завдання зʼявиться в учнів одразу після видачі.</Alert>
                        <Alert tone="success">Завдання видано 24 учням.</Alert>
                        <Alert
                            action={
                                <Button size="sm" onClick={() => toast.info('Спробували ще раз')}>
                                    Спробувати ще раз
                                </Button>
                            }
                            tone="error"
                        >
                            Не вдалося зберегти. Перевірте інтернет і спробуйте ще раз.
                        </Alert>
                        <Row>
                            <Button onClick={() => toast.info('Чернетку збережено автоматично.')}>Toast: інфо</Button>
                            <Button onClick={() => toast.success('Оцінку збережено.')}>Toast: успіх</Button>
                            <Button onClick={() => toast.error('Не вдалося перемістити. Спробуйте ще раз.')}>
                                Toast: помилка
                            </Button>
                        </Row>
                    </Section>

                    <Section title="Поля форми">
                        <div className="dev-ui-grid">
                            <Input hint="Як вас бачитимуть учні" label="Імʼя" placeholder="Олена Коваль" />
                            <Input error={SAMPLE_ERRORS.name} label="Імʼя (помилка-код)" />
                            <Input error={SAMPLE_ERRORS.email} label="Пошта" type="email" />
                            <PasswordInput error={SAMPLE_ERRORS.password} hint="Щонайменше 8 символів" />
                            <Select
                                label="Предмет"
                                options={SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label }))}
                            />
                            <Select error={SAMPLE_ERRORS.google} label="Вхід через Google">
                                <option value="">Оберіть…</option>
                            </Select>
                            <Textarea hint="Markdown без HTML" label="Пояснення до завдання" />
                            <Textarea error={SAMPLE_ERRORS.about} label="Про себе" rows={3} />
                            <Field hint="PNG, JPG або WebP до 5 МБ" label="Фото розвʼязку">
                                {(fieldProps) => <input {...fieldProps} type="file" />}
                            </Field>
                            <Input disabled label="Неактивне поле" value="Не змінюється" />
                        </div>
                        <Checkbox
                            checked={checked}
                            hint="Лист прийде, коли учень здасть роботу"
                            label="Сповіщати поштою"
                            onChange={(event) => setChecked(event.target.checked)}
                        />
                        <Checkbox disabled label="Неактивний прапорець" />
                        <CodeInput label="Код курсу" onChange={setCode} value={code} />
                        <CodeInput
                            error="Цей код не підходить. Перевірте його у викладача."
                            label="Код із помилкою"
                            mode="numeric"
                            onChange={() => {}}
                            value="12"
                        />
                    </Section>

                    <Section title="Позначки">
                        <Row>
                            <Badge>Звичайна</Badge>
                            <Badge tone="accent">Акцент</Badge>
                            <Badge tone="pen">Ручка</Badge>
                            <Badge tone="success">Успіх</Badge>
                            <Badge tone="warning">Увага</Badge>
                            <Badge tone="danger">Небезпека</Badge>
                            <Badge dot tone="success">
                                З крапкою
                            </Badge>
                            {SUBJECTS.map((subject) => (
                                <Badge color={subject.color} dot key={subject.id}>
                                    {subject.label}
                                </Badge>
                            ))}
                        </Row>
                        <Row>
                            {Object.keys(SUBMISSION_STATUSES).map((status) => (
                                <StatusPill key={status} status={status} />
                            ))}
                            <StatusPill late status="submitted" />
                        </Row>
                        <Row>
                            {GROUP_COLORS.map((color) => (
                                <GroupBadge group={{ name: color.label, color: color.value }} key={color.value} />
                            ))}
                            <GroupBadge group={null} />
                        </Row>
                        <Row>
                            <GradeBadge grade={11} maxScore={18} percent={94} score={17} />
                            <GradeBadge grade={9} maxScore={18} percent={78} score={14} />
                            <GradeBadge grade={5} maxScore={18} percent={40} score={7.25} />
                            <GradeBadge grade={2} maxScore={18} percent={12} score={2} />
                            <GradeBadge maxScore={18} score={10} />
                            <GradeBadge compact grade={9} maxScore={18} percent={78} score={14} />
                        </Row>
                        <Row>
                            <span className="dev-ui-count">
                                Сповіщення <CountBadge count={3} />
                            </span>
                            <span className="dev-ui-count">
                                Багато <CountBadge count={140} />
                            </span>
                            <Avatar name="Олена Коваль" size="sm" />
                            <Avatar name="Олена Коваль" />
                            <Avatar name="Іван" size="lg" />
                            <Avatar name="З фото" src="/favicon.svg" />
                        </Row>
                    </Section>

                    <Section title="Прогрес">
                        <ProgressBar label="Здали роботу" value={64} />
                        <ProgressBar label="Правильних відповідей" tone="success" value={92} />
                        <ProgressBar label="Пропущено" tone="warning" value={18} />
                        <ProgressBar label="Задач розвʼязано" max={12} showValue={false} value={5} />
                    </Section>

                    <Section title="Вкладки й картки">
                        <Tabs
                            label="Здачі"
                            onChange={setTab}
                            tabs={[
                                { id: 'all', label: 'Усі', count: 24 },
                                { id: 'submitted', label: 'Здано', count: 7 },
                                { id: 'graded', label: 'Оцінено' },
                            ]}
                            value={tab}
                        >
                            {(active) => <p>Відкрито вкладку «{active}».</p>}
                        </Tabs>
                        <div className="dev-ui-grid">
                            <Card padding="sm">Картка з малим відступом</Card>
                            <Card>Звичайна картка</Card>
                            <Card padding="lg">Картка з великим відступом</Card>
                            <Card interactive>Інтерактивна картка</Card>
                        </div>
                    </Section>

                    <Section title="Порожньо, помилки, завантаження">
                        <EmptyState action={<Button variant="primary">Створити курс</Button>} title="Курсів ще немає">
                            Створіть перший курс, щоб видавати завдання.
                        </EmptyState>
                        <LoadError errorStatus={404} back={{ label: 'До курсів', to: '/courses' }} />
                        <LoadError errorStatus={500} onRetry={() => toast.info('Повтор')}>
                            Не вдалося відкрити курс.
                        </LoadError>
                        <Row>
                            <Button onClick={() => setIsBroken(true)} variant="danger">
                                Зламати блок нижче
                            </Button>
                            <Button onClick={() => setIsBroken(false)}>Полагодити</Button>
                        </Row>
                        <Card>
                            <ErrorBoundary resetKey={String(isBroken)}>
                                {isBroken ? <Broken /> : <p>Блок працює.</p>}
                            </ErrorBoundary>
                        </Card>
                        <SkeletonGroup>
                            <Skeleton width="40%" />
                            <Skeleton lines={3} />
                            <Row>
                                <Skeleton height="var(--tap)" variant="circle" width="var(--tap)" />
                                <Skeleton height="var(--space-8)" variant="block" width="50%" />
                            </Row>
                        </SkeletonGroup>
                        <Card>
                            <PageSkeleton />
                        </Card>
                    </Section>

                    <Section title="Модалки й фото">
                        <Row>
                            <Button onClick={() => setIsModalOpen(true)}>Відкрити модалку</Button>
                            <Button onClick={() => setIsConfirmOpen(true)} variant="danger">
                                Видалити чернетку
                            </Button>
                        </Row>
                        <PhotoViewer label="Фото розвʼязку" photos={PHOTOS} />
                        {isModalOpen && (
                            <Modal
                                description="Модалка тримає фокус і закривається по Esc."
                                onClose={() => setIsModalOpen(false)}
                                title="Нова тема"
                            >
                                <Input label="Назва теми" />
                                <Button onClick={() => setIsModalOpen(false)} variant="primary">
                                    Створити тему
                                </Button>
                            </Modal>
                        )}
                        {isConfirmOpen && (
                            <ConfirmDialog
                                confirmLabel="Видалити"
                                onCancel={() => setIsConfirmOpen(false)}
                                onConfirm={() => {
                                    setIsConfirmOpen(false);
                                    toast.success('Чернетку видалено.');
                                }}
                                title="Видалити чернетку?"
                            >
                                Чернетку не можна буде відновити.
                            </ConfirmDialog>
                        )}
                    </Section>

                    <Section title="Меню й підвал">
                        <Card padding="none">
                            <div className="dev-ui-sidebar">
                                <Sidebar
                                    currentUrl="/courses/5"
                                    items={navItemsFor({ roles: ['teacher'], permissions: ['problems.create'] }, 3)}
                                    onLogout={() => toast.info('Вихід')}
                                    user={DEMO_USER}
                                />
                            </div>
                        </Card>
                        <LegalLinks />
                    </Section>
                </div>
            </main>
        </>
    );
}
