import { Head, Link, router, usePage } from '@inertiajs/react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { CookieConsent } from '@/components/CookieConsent/CookieConsent';
import { ErrorBoundary } from '@/components/ErrorBoundary/ErrorBoundary';
import { LegalLinks } from '@/components/LegalLinks/LegalLinks';
import { Logo } from '@/components/Logo/Logo';
import { SITE_CONTACTS } from '@/constants/siteContacts';
import { useFlashToasts } from './useFlashToasts';
import './GuestLayout.css';

// Той самий якір, що й у формі на головній.
const LESSON_REQUEST_PATH = '/#lesson-request';

/**
 * Каркас поза кабінетом: лендінг, вхід, реєстрація, документи, а також «Хто
 * ви?» і екран заявки — там людина вже увійшла, тож замість входу «Вийти».
 * Шапка лишається вгорі під час прокрутки й веде гостя до заявки на заняття.
 * Сторінка сама малює свій `<main>`.
 */
export function GuestLayout({ children, title }) {
    const {
        auth,
        free_learning: freeLearning,
        nmt_enabled: nmtEnabled,
        puzzles_enabled: puzzlesEnabled,
        status,
    } = usePage().props;
    const { url } = usePage();
    const user = auth?.user ?? null;

    // Помилку з флешу (вимкнений акаунт) гостьова сторінка показує у формі, а не тостом.
    useFlashToasts({ errors: false });

    return (
        <>
            {title && <Head title={title} />}
            <div className="public-layout paper-grid">
                <div className="public-header-bar">
                    <header className="public-header">
                        <Link aria-label="Клітинка — на головну" className="public-header-brand" href="/">
                            <Logo />
                        </Link>

                        {user ? (
                            <nav aria-label="Акаунт" className="public-header-actions">
                                <span className="public-header-user">{user.name}</span>
                                <Button onClick={() => router.post('/logout')} size="sm" variant="ghost">
                                    Вийти
                                </Button>
                            </nav>
                        ) : (
                            <nav aria-label="Вхід і реєстрація" className="public-header-actions">
                                {freeLearning && (
                                    <Link className="public-header-link" href="/school">
                                        Шкільна програма
                                    </Link>
                                )}
                                {nmtEnabled && (
                                    <Link className="public-header-link" href="/nmt">
                                        НМТ
                                    </Link>
                                )}
                                {puzzlesEnabled && (
                                    <Link className="public-header-link" href="/puzzles">
                                        Головоломки
                                    </Link>
                                )}
                                <Link className="public-header-link" href="/teach">
                                    Викладачам
                                </Link>
                                <Button className="public-header-register" size="sm" to="/register" variant="ghost">
                                    Зареєструватися
                                </Button>
                                <Button size="sm" to="/login" variant="secondary">
                                    Увійти
                                </Button>
                                <Button size="sm" to={LESSON_REQUEST_PATH} variant="primary">
                                    Записатися
                                </Button>
                            </nav>
                        )}
                    </header>
                </div>

                {status && (
                    <div className="public-status">
                        <Alert tone="success">{status}</Alert>
                    </div>
                )}

                <ErrorBoundary resetKey={url}>{children}</ErrorBoundary>

                <footer className="public-footer">
                    <div className="public-footer-columns">
                        <div className="public-footer-about">
                            <Logo />
                            <p>Заняття з математики, алгебри й геометрії для 5–11 класів і підготовка до НМТ.</p>
                        </div>

                        <div className="public-footer-column">
                            <h2>Контакти</h2>
                            <ul>
                                {SITE_CONTACTS.map((contact) => (
                                    <li key={contact.label}>
                                        <span>{contact.label}:</span> {contact.value}
                                    </li>
                                ))}
                            </ul>
                        </div>

                        <div className="public-footer-column">
                            <h2>Навчання</h2>
                            <ul>
                                {freeLearning && (
                                    <li>
                                        <Link href="/school">Шкільна програма</Link>
                                    </li>
                                )}
                                {nmtEnabled && (
                                    <li>
                                        <Link href="/nmt">Підготовка до НМТ</Link>
                                    </li>
                                )}
                                {puzzlesEnabled && (
                                    <li>
                                        <Link href="/puzzles">Цікаві задачі й головоломки</Link>
                                    </li>
                                )}
                                <li>
                                    <Link href="/teach">Стати викладачем</Link>
                                </li>
                            </ul>
                        </div>

                        <div className="public-footer-column">
                            <h2>Документи</h2>
                            <LegalLinks className="public-footer-legal" />
                        </div>
                    </div>

                    <p className="public-footer-copy">© Клітинка</p>
                </footer>
                {/* Малюється й для того, хто увійшов: там він лише зупиняє лічильник. */}
                <CookieConsent />
            </div>
        </>
    );
}
