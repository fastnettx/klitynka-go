import { Link, useForm, usePage } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { Input } from '@/components/Input/Input';
import { Textarea } from '@/components/Textarea/Textarea';
import { SUBJECTS } from '@/constants/subjects';
import { translateFormErrors } from '@/i18n/errors.uk';
import { GuestLayout } from '@/layouts/GuestLayout';
import './Onboarding.css';

const FIELDS = ['education', 'experience', 'profile_url', 'contact', 'wants_open_reviews'];

/** «linkedin.com/in/olena» → повна адреса: схему люди пропускають, а сервер її вимагає. */
function fullUrl(value) {
    const url = value.trim();

    if (!url) {
        return null;
    }

    return /^[a-z][a-z\d+.-]*:/i.test(url) ? url : `https://${url}`;
}

/**
 * Помилка предметів: сервер кладе її під `subjects` чи під `subjects.0`, `subjects.1`…
 * («повторюється», «не з переліку») — показуємо одну під групою прапорців.
 */
function subjectsErrorOf(errors) {
    const message = Object.entries(errors).find(
        ([field]) => field === 'subjects' || field.startsWith('subjects.'),
    )?.[1];

    return message === 'Заповніть це поле.' ? 'Оберіть хоча б один предмет.' : message;
}

/** Анкета на роль викладача. Роль видає адміністратор, підтвердивши її. */
export default function TeacherApplication({ email, hasApplication }) {
    const { free_learning: freeLearning } = usePage().props;
    const form = useForm({
        subjects: [],
        education: '',
        experience: '',
        profile_url: '',
        contact: '',
        wants_open_reviews: false,
    });
    const errors = translateFormErrors(form.errors);
    const subjectsError = subjectsErrorOf(errors);
    const otherErrors = Object.entries(errors).filter(
        ([field]) => !FIELDS.includes(field) && field !== 'subjects' && !field.startsWith('subjects.'),
    );

    function toggleSubject(id) {
        const subjects = form.data.subjects.includes(id)
            ? form.data.subjects.filter((item) => item !== id)
            : [...form.data.subjects, id];

        form.setData('subjects', subjects);
        const subjectFields = Object.keys(form.errors).filter((field) => field.startsWith('subjects'));

        // Без аргументів clearErrors прибрав би й помилки інших полів.
        if (subjectFields.length > 0) {
            form.clearErrors(...subjectFields);
        }
    }

    function change(field) {
        return (event) => {
            form.setData(field, event.target.value);
            form.clearErrors(field);
        };
    }

    function submit(event) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            contact: data.contact.trim() || null,
            profile_url: fullUrl(data.profile_url),
        }));
        form.post('/teacher-application');
    }

    return (
        <GuestLayout title="Заявка викладача">
            <main className="onboarding-page onboarding-page--narrow">
                <header className="onboarding-header">
                    <p className="eyebrow">Заявка викладача</p>
                    <h1>Розкажіть про себе</h1>
                    <p>
                        Адміністратор перегляне анкету й напише на <strong>{email}</strong>. Зазвичай це займає до доби.
                    </p>
                    <p>
                        Потрібна педагогічна чи математична освіта (або навчання на 3+ курсі) чи від року репетиторства.{' '}
                        <Link href="/teach">Докладніше</Link>
                    </p>
                </header>

                <Card padding="lg">
                    <form className="form-stack" noValidate onSubmit={submit}>
                        <fieldset
                            aria-describedby={subjectsError ? 'subjects-error' : undefined}
                            className="subject-options"
                        >
                            <legend>Що викладаєте</legend>
                            {SUBJECTS.map((subject) => (
                                <Checkbox
                                    checked={form.data.subjects.includes(subject.id)}
                                    key={subject.id}
                                    label={subject.label}
                                    onChange={() => toggleSubject(subject.id)}
                                />
                            ))}
                            {subjectsError && (
                                <p className="subject-options-error" id="subjects-error">
                                    {subjectsError}
                                </p>
                            )}
                        </fieldset>

                        <Textarea
                            error={errors.education}
                            hint="Заклад, спеціальність, рік закінчення або курс. Немає профільної освіти — напишіть, яка є."
                            label="Освіта"
                            maxLength={1000}
                            name="education"
                            onChange={change('education')}
                            rows={3}
                            value={form.data.education}
                        />

                        <Textarea
                            error={errors.experience}
                            hint="Скільки років викладаєте, з якими класами, до чого готуєте."
                            label="Досвід"
                            maxLength={2000}
                            name="experience"
                            onChange={change('experience')}
                            rows={5}
                            value={form.data.experience}
                        />

                        <Input
                            error={errors.profile_url}
                            hint="Необовʼязково: сторінка про вас або скан диплома за посиланням."
                            inputMode="url"
                            label="Посилання на диплом чи профіль"
                            maxLength={255}
                            name="profile_url"
                            onChange={change('profile_url')}
                            value={form.data.profile_url}
                        />

                        <Input
                            error={errors.contact}
                            hint="Необовʼязково: телефон чи нік у месенджері, якщо адміністратору знадобиться уточнити."
                            label="Як з вами звʼязатися"
                            maxLength={255}
                            name="contact"
                            onChange={change('contact')}
                            value={form.data.contact}
                        />

                        {freeLearning && (
                            <Checkbox
                                checked={form.data.wants_open_reviews}
                                hint="Волонтерська допомога учням «Шкільної програми». Після підтвердження зʼявиться черга робіт; вимкнути можна в профілі."
                                label="Хочу перевіряти роботи відкритих курсів"
                                name="wants_open_reviews"
                                onChange={(event) => form.setData('wants_open_reviews', event.target.checked)}
                            />
                        )}

                        {otherErrors.length > 0 && <Alert tone="error">{otherErrors[0][1]}</Alert>}

                        <div className="form-actions">
                            <Button
                                className="push-start"
                                to={hasApplication ? '/application' : '/onboarding'}
                                variant="ghost"
                            >
                                Назад
                            </Button>
                            <Button loading={form.processing} loadingText="Надсилаємо…" type="submit" variant="primary">
                                Надіслати заявку
                            </Button>
                        </div>
                    </form>
                </Card>
            </main>
        </GuestLayout>
    );
}
