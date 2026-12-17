import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Field } from '@/components/Field/Field';
import { Input } from '@/components/Input/Input';
import { Logo } from '@/components/Logo/Logo';

// Сторінка прототипу G0: перевіряє, що Inertia працює на JSX без TypeScript і Tailwind,
// дизайн-система PHP-версії переноситься без змін, а помилки валідації з Go
// зʼявляються біля поля.
export default function Home({ attachments, frameworkVersion }) {
    const { auth, status } = usePage().props;
    const form = useForm({ name: '' });
    const upload = useForm({ photo: null });

    function submit(event) {
        event.preventDefault();
        form.post('/prototype/greet');
    }

    function submitPhoto(event) {
        event.preventDefault();
        upload.post('/prototype/attachments', {
            forceFormData: true,
            onSuccess: () => upload.reset(),
        });
    }

    return (
        <>
            <Head title="Прототип" />
            <main className="prototype">
                <Card padding="lg">
                    <Logo />
                    <h1>Клітинка на Laravel Go</h1>
                    <p className="prototype__muted">Прототип G0 · Laravel Go {frameworkVersion}</p>

                    {status && <Alert tone="success">{status}</Alert>}

                    <form className="prototype__form" noValidate onSubmit={submit}>
                        <Input
                            error={form.errors.name}
                            hint="Від 2 до 40 символів"
                            label="Ваше імʼя"
                            onChange={(event) => form.setData('name', event.target.value)}
                            value={form.data.name}
                        />
                        <Button loading={form.processing} loadingText="Надсилаємо…" type="submit" variant="primary">
                            Привітатися
                        </Button>
                    </form>

                    {auth.user && (
                        <form className="prototype__form" noValidate onSubmit={submitPhoto}>
                            <Field error={upload.errors.photo} hint="PNG, JPG або WebP до 5 МБ" label="Фото розвʼязку">
                                {(fieldProps) => (
                                    <input
                                        {...fieldProps}
                                        accept="image/png,image/jpeg,image/webp"
                                        onChange={(event) => upload.setData('photo', event.target.files[0] ?? null)}
                                        type="file"
                                    />
                                )}
                            </Field>
                            <Button loading={upload.processing} loadingText="Завантажуємо…" type="submit">
                                Завантажити
                            </Button>
                        </form>
                    )}

                    {attachments.length > 0 && (
                        <ul className="prototype__files">
                            {attachments.map((file) => (
                                <li key={file.name}>
                                    <a href={file.url} rel="noreferrer" target="_blank">
                                        <img alt="" src={file.url} />
                                    </a>
                                </li>
                            ))}
                        </ul>
                    )}

                    <p className="prototype__muted">
                        {auth.user ? (
                            <Link href="/dashboard">Мій кабінет</Link>
                        ) : (
                            <>
                                <Link href="/login">Увійти</Link> · <Link href="/register">Зареєструватися</Link>
                            </>
                        )}
                    </p>
                </Card>
            </main>
        </>
    );
}
