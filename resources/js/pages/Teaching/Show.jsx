import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Icon } from '@/components/Icon/Icon';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { GuestLayout } from '@/layouts/GuestLayout';
import { plural } from '@/utils/plural';
import './Teaching.css';

const BENEFITS = [
    {
        title: 'Курси, групи й учні',
        text: 'Групи та індивідуальні учні в одному курсі, запрошення за кодом, асистенти.',
    },
    {
        title: 'Банк задач з автоперевіркою',
        text: 'Числа, вирази й тести перевіряє система. Свої задачі зберігаються в банку й видаються знову.',
    },
    {
        title: 'Перевірка фото із зошита',
        text: 'Учень здає розвʼязок з телефона, а ви ставите бали за кожну задачу й лишаєте коментарі.',
    },
    {
        title: 'Журнал і оцінка 1–12',
        text: 'Бали переводяться в оцінку за вашою шкалою, журнал заповнюється сам.',
    },
    { title: 'Батьки в курсі справ', text: 'Батьки бачать оцінки й прогрес дитини у власному кабінеті.' },
    { title: 'Повідомлення', text: 'Учень пише викладачу курсу просто в «Клітинці», без обміну номерами.' },
];

const STEPS = [
    { title: 'Реєстрація', text: 'Пошта або Google. На екрані «Хто ви?» оберіть «Я викладач».' },
    { title: 'Заявка', text: 'Предмети, освіта й досвід — кілька хвилин.' },
    { title: 'Розгляд', text: 'Адміністратор перегляне анкету й напише на пошту. Зазвичай це займає до доби.' },
    { title: 'Перший курс', text: 'Створіть курс, додайте теми й запросіть учнів за кодом.' },
];

const FAQ = [
    {
        question: 'Які вимоги до викладача?',
        answer: 'Педагогічна чи математична освіта (або навчання на 3+ курсі) чи від року репетиторства. Вимоги однакові і для власних курсів, і для перевірки робіт.',
    },
    {
        question: 'Чи потрібні документи?',
        answer: 'Ні, завантажувати нічого не треба. За бажанням додайте в заявку посилання на диплом чи профіль — так рішення буде швидшим.',
    },
    {
        question: 'Що, як заявку відхилять?',
        answer: 'У листі буде причина. Нову заявку можна подати через тиждень з того самого акаунта, якщо ви не обрали в ньому іншу роль.',
    },
    {
        question: 'Чи шукає «Клітинка» учнів для мого курсу?',
        answer: 'Ні. На свій курс учнів запрошуєте ви — кодом або посиланням.',
    },
    {
        question: 'Я вже маю акаунт учня чи батьків. Як стати викладачем?',
        answer: 'В акаунта одна роль. Зареєструйте окремий акаунт з іншою поштою й подайте заявку з нього.',
    },
];

const OPEN_REVIEWS_FAQ = {
    question: 'Чи оплачується перевірка робіт «Шкільної програми»?',
    answer: 'Ні, це волонтерська допомога учням. Ви самі вирішуєте, скільки робіт узяти, і можете зупинитися будь-коли.',
};

const ACTIONS = {
    guest: { to: '/register', label: 'Подати заявку' },
    newcomer: { to: '/onboarding/teacher', label: 'Подати заявку' },
    applicant: { to: '/application', label: 'Переглянути мою заявку' },
    teacher: { to: '/courses', label: 'Перейти до курсів' },
};

/**
 * «Стати викладачем» (`/teach`): що отримує викладач, кроки, вимоги, питання.
 * `viewer`: guest | newcomer | applicant | teacher | other. `waiting` — скільки робіт
 * відкритих курсів чекає перевірки; null — розділ вимкнено, тож про них не говоримо.
 */
export default function Show({ viewer = 'guest', waiting = null }) {
    const action = ACTIONS[viewer];
    const faq = waiting === null ? FAQ : [...FAQ, OPEN_REVIEWS_FAQ];

    return (
        <GuestLayout>
            <main className="teaching-page">
                <PageHeader eyebrow="Викладачам" title="Викладайте математику в «Клітинці»">
                    Курси, завдання, перевірка й журнал в одному місці — щоб час ішов на пояснення, а не на таблиці.
                </PageHeader>

                {viewer === 'other' && (
                    <Alert>
                        Ви увійшли з акаунта, у якого вже є інша роль. Щоб подати заявку викладача, зареєструйте окремий
                        акаунт з іншою поштою.
                    </Alert>
                )}
                {action && (
                    <p className="teaching-action">
                        <Button size="lg" to={action.to} variant="primary">
                            {action.label}
                        </Button>
                    </p>
                )}

                <section aria-labelledby="teaching-benefits-title">
                    <h2 id="teaching-benefits-title">Що ви отримуєте</h2>
                    <ul className="teaching-grid">
                        {BENEFITS.map((item) => (
                            <li key={item.title}>
                                <Card>
                                    <h3>{item.title}</h3>
                                    <p>{item.text}</p>
                                </Card>
                            </li>
                        ))}
                    </ul>
                </section>

                <section aria-labelledby="teaching-steps-title">
                    <h2 id="teaching-steps-title">Як це відбувається</h2>
                    <ol className="teaching-steps">
                        {STEPS.map((step) => (
                            <li key={step.title}>
                                <h3>{step.title}</h3>
                                <p>{step.text}</p>
                            </li>
                        ))}
                    </ol>
                </section>

                {waiting !== null && (
                    <section aria-labelledby="teaching-ways-title">
                        <h2 id="teaching-ways-title">Два способи долучитися</h2>
                        <ul className="teaching-grid">
                            <li>
                                <Card>
                                    <h3>Вести власні курси</h3>
                                    <p>Свої учні, свої завдання, свій темп.</p>
                                </Card>
                            </li>
                            <li>
                                <Card>
                                    <h3>Перевіряти роботи «Шкільної програми»</h3>
                                    <p>
                                        Волонтерська допомога учням відкритих курсів: берете роботу зі спільної черги,
                                        коли маєте час.{' '}
                                        {waiting > 0 && (
                                            <strong>
                                                Зараз {waiting % 10 === 1 && waiting % 100 !== 11 ? 'чекає' : 'чекають'}{' '}
                                                {plural(waiting, 'робота', 'роботи', 'робіт')}.
                                            </strong>
                                        )}
                                    </p>
                                </Card>
                            </li>
                        </ul>
                        <p className="teaching-note">
                            Можна поєднувати. Позначте готовність перевіряти в заявці або пізніше в профілі.
                        </p>
                    </section>
                )}

                <section aria-labelledby="teaching-faq-title">
                    <h2 id="teaching-faq-title">Питання й відповіді</h2>
                    <div className="teaching-faq">
                        {faq.map((item) => (
                            <details key={item.question}>
                                <summary>
                                    {item.question}
                                    <Icon className="teaching-chevron" name="arrowDown" size={18} />
                                </summary>
                                <p>{item.answer}</p>
                            </details>
                        ))}
                    </div>
                </section>
            </main>
        </GuestLayout>
    );
}
