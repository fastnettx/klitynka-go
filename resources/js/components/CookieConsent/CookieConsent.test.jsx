// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { resetInertia, setPage } from '@/test/inertia';
import { CookieConsent } from './CookieConsent';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const googleScripts = () => [...document.head.querySelectorAll('script')].filter((s) => s.src.includes('google'));

describe('CookieConsent', () => {
    beforeEach(() => {
        resetInertia();
        window.localStorage.clear();
        googleScripts().forEach((script) => script.remove());
    });

    it('без ідентифікатора лічильника банера немає', () => {
        setPage({ props: { analytics_id: '' } });
        render(<CookieConsent />);

        expect(screen.queryByRole('region', { name: 'Файли cookie' })).toBeNull();
        expect(googleScripts()).toHaveLength(0);
    });

    it('зіпсований ідентифікатор не вмикає нічого', () => {
        setPage({ props: { analytics_id: 'G-1"><script>' } });
        render(<CookieConsent />);

        expect(screen.queryByRole('region', { name: 'Файли cookie' })).toBeNull();
    });

    it('до відповіді запитів до Google немає; відмова їх не вмикає й запамʼятовується', () => {
        setPage({ props: { analytics_id: 'G-TEST12345' } });
        const { unmount } = render(<CookieConsent />);

        expect(screen.getByRole('region', { name: 'Файли cookie' })).toBeTruthy();
        expect(googleScripts()).toHaveLength(0);

        fireEvent.click(screen.getByRole('button', { name: 'Відмовитися' }));
        expect(screen.queryByRole('region', { name: 'Файли cookie' })).toBeNull();
        expect(googleScripts()).toHaveLength(0);

        unmount();
        render(<CookieConsent />);
        expect(screen.queryByRole('region', { name: 'Файли cookie' })).toBeNull();
        expect(googleScripts()).toHaveLength(0);
    });

    it('після згоди підключається лічильник', () => {
        setPage({ props: { analytics_id: 'G-TEST12345' } });
        render(<CookieConsent />);

        fireEvent.click(screen.getByRole('button', { name: 'Погодитися' }));

        expect(screen.queryByRole('region', { name: 'Файли cookie' })).toBeNull();
        expect(googleScripts()).toHaveLength(1);
        expect(googleScripts()[0].src).toBe('https://www.googletagmanager.com/gtag/js?id=G-TEST12345');
    });
});
