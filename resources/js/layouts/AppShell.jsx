import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { CountBadge } from '@/components/CountBadge/CountBadge';
import { ErrorBoundary } from '@/components/ErrorBoundary/ErrorBoundary';
import { Icon } from '@/components/Icon/Icon';
import { IconButton } from '@/components/IconButton/IconButton';
import { Logo } from '@/components/Logo/Logo';
import { isModalOpen } from '@/components/Modal/modalStack';
import { Sidebar } from '@/components/Sidebar/Sidebar';
import { useUnreadNotifications } from '@/hooks/useUnreadNotifications';
import { pauseAnalytics } from '@/utils/analytics';
import { unreadLabel } from '@/utils/notifications';
import { useFlashToasts } from './useFlashToasts';
import './AppLayout.css';

/**
 * Каркас кабінету й адмінки: бічне меню на широкому екрані, верхня смуга з кнопкою
 * меню — на телефоні. Відкрите мобільне меню робить решту сторінки `inert`:
 * Tab не тікає під затемнення, а Esc закриває меню й повертає фокус на кнопку.
 * Які пункти в меню — вирішує макет (`AppLayout`, `AdminLayout`). `area` — підпис
 * поруч із логотипом («адмінка»), щоб було видно, в якій частині застосунку людина.
 */
export function AppShell({ area, children, items, title }) {
    const { auth, status } = usePage().props;

    // Кабінет аналітика не рахує: якщо гість погодився на лічильник і увійшов без
    // перезавантаження сторінки, тут він зупиняється.
    useEffect(() => {
        if (auth?.user) {
            pauseAnalytics();
        }
    }, [auth?.user]);
    const { url } = usePage();
    const user = auth?.user ?? null;
    const unreadCount = useUnreadNotifications();
    const [isMenuOpen, setIsMenuOpen] = useState(false);
    const [openedAt, setOpenedAt] = useState(url);
    const menuButtonRef = useRef(null);
    const drawerRef = useRef(null);

    useFlashToasts();

    // Перехід на іншу сторінку закриває меню. Стан порівнюється під час рендера,
    // а не в ефекті, — так радить React для стану, похідного від пропсів.
    if (openedAt !== url) {
        setOpenedAt(url);
        setIsMenuOpen(false);
    }

    useEffect(() => {
        if (!isMenuOpen) {
            return undefined;
        }

        const menuButton = menuButtonRef.current;

        drawerRef.current?.querySelector('a, button')?.focus();

        const handleKeyDown = (event) => {
            // Модалка поверх меню закривається першою, меню — наступним Esc.
            if (event.key === 'Escape' && !isModalOpen()) {
                setIsMenuOpen(false);
            }
        };

        document.addEventListener('keydown', handleKeyDown);

        return () => {
            document.removeEventListener('keydown', handleKeyDown);
            menuButton?.focus();
        };
    }, [isMenuOpen]);

    const closeMenu = () => setIsMenuOpen(false);
    const logout = () => router.post('/logout');

    return (
        <>
            {title && <Head title={title} />}
            <div className="app-layout">
                <a className="skip-link" href="#main" inert={isMenuOpen}>
                    Перейти до вмісту
                </a>

                <aside className="app-layout-sidebar">
                    <Sidebar area={area} currentUrl={url} items={items} onLogout={logout} user={user} />
                </aside>

                <header className="app-layout-topbar" inert={isMenuOpen}>
                    <Link
                        aria-label={area ? `Клітинка — ${area}` : 'Клітинка — на головну'}
                        className="app-layout-topbar-brand"
                        href="/"
                    >
                        <Logo size={28} />
                        {area && <span className="app-layout-area">{area}</span>}
                    </Link>
                    <div className="app-layout-topbar-actions">
                        <Link
                            aria-label={unreadCount > 0 ? `Сповіщення, ${unreadLabel(unreadCount)}` : 'Сповіщення'}
                            className="app-layout-bell"
                            href="/notifications"
                            title="Сповіщення"
                        >
                            <Icon name="bell" size={20} />
                            {unreadCount > 0 && <CountBadge className="app-layout-bell-badge" count={unreadCount} />}
                        </Link>
                        <IconButton
                            aria-expanded={isMenuOpen}
                            icon="menu"
                            label="Відкрити меню"
                            onClick={() => setIsMenuOpen(true)}
                            ref={menuButtonRef}
                        />
                    </div>
                </header>

                {isMenuOpen && (
                    <div
                        className="app-layout-drawer"
                        role="presentation"
                        onMouseDown={(event) => event.target === event.currentTarget && closeMenu()}
                    >
                        <div
                            aria-label="Меню"
                            aria-modal="true"
                            className="app-layout-drawer-panel"
                            ref={drawerRef}
                            role="dialog"
                        >
                            <IconButton
                                className="app-layout-drawer-close"
                                icon="close"
                                label="Закрити меню"
                                onClick={closeMenu}
                            />
                            <Sidebar
                                area={area}
                                currentUrl={url}
                                items={items}
                                onLogout={logout}
                                onNavigate={closeMenu}
                                user={user}
                            />
                        </div>
                    </div>
                )}

                <main className="app-layout-main" id="main" inert={isMenuOpen} tabIndex={-1}>
                    {status && (
                        <div className="app-layout-status">
                            <Alert tone="success">{status}</Alert>
                        </div>
                    )}
                    <ErrorBoundary resetKey={url}>{children}</ErrorBoundary>
                </main>
            </div>
        </>
    );
}
