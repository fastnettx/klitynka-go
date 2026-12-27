import { Link, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { GradeBadge } from '@/components/GradeBadge/GradeBadge';
import { Icon } from '@/components/Icon/Icon';
import { LessonRequestForm } from '@/components/LessonRequestForm/LessonRequestForm';
import { StatusPill } from '@/components/StatusPill/StatusPill';
import { GOALS, LESSON_REQUEST_ANCHOR, OFFER, REVIEWS, ROLES, STEPS, TEACHER } from '@/constants/landingContent';
import { GuestLayout } from '@/layouts/GuestLayout';
import './Home.css';

/**
 * Лендінг для гостя: що пропонуємо, як це працює, хто викладає, питання й
 * заявка на пробне заняття. Тексти — у `constants/landingContent.js`.
 * Хто увійшов, сюди не потрапляє: сервер веде його на домашній екран.
 */
export default function Home({ faq = [], puzzles = [] }) {
    const { free_learning: freeLearning, nmt_enabled: nmtEnabled } = usePage().props;

    // Кнопка «Записатися» в шапці веде на `/#lesson-request` — докручуємо до форми,
    // і на повторному кліку теж (адреса та сама, тож слухаємо подію `hashchange`).
    useEffect(() => {
        const scrollToHash = () => {
            const { hash } = window.location;

            if (hash) {
                document.getElementById(hash.slice(1))?.scrollIntoView?.({ behavior: 'smooth', block: 'start' });
            }
        };

        scrollToHash();
        window.addEventListener('hashchange', scrollToHash);

        return () => window.removeEventListener('hashchange', scrollToHash);
    }, []);

    return (
        <GuestLayout>
            <main className="home-page">
                <section className="hero-section">
                    <div className="hero-inner">
                        <div className="hero-text">
                            <p className="hero-eyebrow">Репетитор з математики онлайн</p>
                            <h1>Математика, алгебра й геометрія — зрозуміло, з планом і без стресу</h1>
                            <p className="hero-copy">
                                Заняття для 5–11 класів і підготовка до НМТ. Завдання, перевірка й оцінки — у
                                «Клітинці», а батьки бачать прогрес дитини.
                            </p>

                            <div className="hero-actions">
                                <Button href={`#${LESSON_REQUEST_ANCHOR}`} size="lg" variant="primary">
                                    Записатися на пробне заняття
                                </Button>
                                {puzzles.length > 0 ? (
                                    <Button size="lg" to="/puzzles">
                                        Спробувати головоломку
                                    </Button>
                                ) : (
                                    <Button size="lg" to="/login">
                                        Увійти
                                    </Button>
                                )}
                            </div>
                        </div>

                        <Card aria-hidden="true" className="hero-sample" padding="lg">
                            <p className="eyebrow">Алгебра · 9 клас</p>
                            <strong className="hero-sample-title">Квадратні рівняння, №4</strong>
                            <p className="hero-sample-task">x² − 5x + 6 = 0</p>
                            <p className="hero-sample-answer">
                                x₁ = 2, x₂ = 3 <span className="hero-sample-pen">✓ Чудово, і перевірку зроблено!</span>
                            </p>
                            <div className="hero-sample-footer">
                                <StatusPill status="graded" />
                                <GradeBadge grade={11} maxScore={12} percent={92} score={11} />
                            </div>
                        </Card>
                    </div>

                    <ul aria-label="Що вивчаємо" className="hero-offer">
                        {OFFER.map((item) => (
                            <li key={item.id}>
                                <strong>{item.title}</strong>
                                <span>{item.grades}</span>
                            </li>
                        ))}
                    </ul>
                </section>

                <section aria-labelledby="goals-title" className="home-section">
                    <h2 id="goals-title">Оберіть свою ціль</h2>
                    <div className="goal-grid">
                        {GOALS.map((goal) => (
                            <Card as="article" className="goal-card" key={goal.title} padding="lg">
                                <h3>{goal.title}</h3>
                                <p>{goal.text}</p>
                                <ul aria-label="Теми" className="chip-list">
                                    {goal.tags.map((tag) => (
                                        <li key={tag}>{tag}</li>
                                    ))}
                                </ul>
                            </Card>
                        ))}
                    </div>
                </section>

                <section aria-labelledby="offer-title" className="home-section home-section--tinted">
                    <h2 id="offer-title">Що вивчаємо</h2>
                    <div className="offer-grid">
                        {OFFER.map((item) => (
                            <Card as="article" key={item.id} padding="lg">
                                <p className="eyebrow">{item.grades}</p>
                                <h3>{item.title}</h3>
                                <p>{item.text}</p>
                            </Card>
                        ))}
                    </div>
                </section>

                <section aria-labelledby="steps-title" className="home-section">
                    <h2 id="steps-title">Як почати</h2>
                    <ol className="step-list">
                        {STEPS.map((step, index) => (
                            <li key={step.title}>
                                <Card className="step-card" padding="lg">
                                    <span aria-hidden="true" className="step-number">
                                        {index + 1}
                                    </span>
                                    <strong>{step.title}</strong>
                                    <span>{step.text}</span>
                                </Card>
                            </li>
                        ))}
                    </ol>
                </section>

                <section aria-labelledby="teacher-title" className="home-section home-section--tinted">
                    <h2 id="teacher-title">Про викладача</h2>
                    <Card as="article" className="teacher-card" padding="lg">
                        <div aria-hidden="true" className="teacher-photo">
                            <Icon name="users" size={48} />
                        </div>
                        <div className="teacher-text">
                            <h3>{TEACHER.name}</h3>
                            <p className="teacher-role">{TEACHER.role}</p>
                            <ul className="teacher-facts">
                                {TEACHER.facts.map((fact) => (
                                    <li key={fact}>
                                        <Icon name="check" size={18} />
                                        {fact}
                                    </li>
                                ))}
                            </ul>
                            <p>{TEACHER.text}</p>
                        </div>
                    </Card>
                </section>

                <section aria-labelledby="roles-title" className="home-section">
                    <h2 id="roles-title">Кожному — своє</h2>
                    <div className="feature-grid">
                        {ROLES.map((role) => (
                            <Card as="article" key={role.title} padding="lg">
                                <h3>{role.title}</h3>
                                <ul className="feature-points">
                                    {role.points.map((point) => (
                                        <li key={point}>{point}</li>
                                    ))}
                                </ul>
                                {role.note && <p className="feature-note">{role.note}</p>}
                            </Card>
                        ))}
                    </div>
                </section>

                <section aria-labelledby="reviews-title" className="home-section home-section--tinted">
                    <h2 id="reviews-title">Відгуки</h2>
                    <div className="review-grid">
                        {REVIEWS.map((review, index) => (
                            <Card as="figure" className="review-card" key={index} padding="lg">
                                <blockquote>{review.text}</blockquote>
                                <figcaption>{review.author}</figcaption>
                            </Card>
                        ))}
                    </div>
                </section>

                {puzzles.length > 0 && (
                    <section aria-labelledby="puzzles-title" className="home-section">
                        <h2 id="puzzles-title">Спробуйте головоломку</h2>
                        <p className="home-section-lead">
                            Без реєстрації: відповідь перевіряється одразу, а за правильну — зірки.
                        </p>
                        <ul className="home-puzzles">
                            {puzzles.map((puzzle) => (
                                <li key={puzzle.id}>
                                    <Link className="home-puzzle" href={puzzle.path}>
                                        <span className="home-puzzle-title">{puzzle.title}</span>
                                        <span aria-hidden="true" className="home-puzzle-stars">
                                            {'★'.repeat(puzzle.difficulty)}
                                        </span>
                                        <span className="visually-hidden">Складність: {puzzle.difficulty} із 3</span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                        <p>
                            <Button to="/puzzles">Усі головоломки</Button>
                        </p>
                    </section>
                )}

                {freeLearning && (
                    <section aria-labelledby="school-title" className="home-section home-section--tinted">
                        <h2 id="school-title">Шкільна програма</h2>
                        <p className="home-section-lead">
                            Відкриті курси з математики, алгебри й геометрії за шкільною програмою. Задачі з
                            автоперевіркою — без обмежень, кілька робіт на місяць перевіряє викладач. Умова одна —
                            тримати темп і здавати вчасно.
                        </p>
                        <p className="home-section-actions">
                            <Button to="/school">Дізнатися більше</Button>
                            <Button to="/register" variant="primary">
                                Спробувати
                            </Button>
                        </p>
                    </section>
                )}

                {(freeLearning || nmtEnabled) && (
                    <section aria-labelledby="nmt-title" className="home-section">
                        <h2 id="nmt-title">Підготовка до НМТ</h2>
                        <p className="home-section-lead">
                            {nmtEnabled
                                ? 'Тести НМТ з математики у форматі іспиту: таймер, бал за шкалою 100–200 одразу після завершення й розбір кожної задачі. Почати можна без реєстрації.'
                                : 'Після шкільної програми — підготовка до НМТ з математики: повторення тем, типові задачі тесту й розбір помилок із викладачем.'}
                        </p>
                        <p className="home-section-actions">
                            {freeLearning && <Button to="/school#nmt">Дізнатися більше</Button>}
                            {nmtEnabled ? (
                                <Button to="/nmt" variant="primary">
                                    Спробувати
                                </Button>
                            ) : (
                                <Button href={`#${LESSON_REQUEST_ANCHOR}`} variant="primary">
                                    Спробувати
                                </Button>
                            )}
                        </p>
                    </section>
                )}

                <section aria-labelledby="faq-title" className="home-section">
                    <h2 id="faq-title">Питання й відповіді</h2>
                    <div className="faq-list">
                        {faq.map((item) => (
                            <details className="faq-item" key={item.question}>
                                <summary>
                                    {item.question}
                                    <Icon className="faq-chevron" name="arrowDown" size={18} />
                                </summary>
                                <p>{item.answer}</p>
                            </details>
                        ))}
                    </div>
                </section>

                <section aria-labelledby="request-title" className="request-section" id={LESSON_REQUEST_ANCHOR}>
                    <div className="request-intro">
                        <h2 id="request-title">Запишіться на пробне заняття</h2>
                        <p>Залиште контакт — звʼяжемося, познайомимось і разом складемо план занять.</p>
                    </div>
                    <Card className="request-card" padding="lg">
                        <LessonRequestForm />
                    </Card>
                </section>

                <section className="home-cta">
                    <div>
                        <h2>Ви викладач?</h2>
                        <p>
                            Ведіть курси, групи й журнал у «Клітинці». Подивіться, як це влаштовано і як подати заявку.
                        </p>
                    </div>
                    <Button size="lg" to="/teach" variant="primary">
                        Стати викладачем
                    </Button>
                </section>
            </main>
        </GuestLayout>
    );
}
