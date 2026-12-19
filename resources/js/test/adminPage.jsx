/**
 * Спільне для тестів сторінок адмінки: користувач-адмін, меню, пагінатор і
 * рендер у `ToastProvider` (макет показує флеш тостами).
 */
import { render } from '@testing-library/react';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { setPage } from '@/test/inertia';

export const ADMIN_AUTH = {
    user: { id: 1, name: 'Адмін', email: 'admin@example.com' },
    roles: ['admin'],
    permissions: [],
};

export const paginate = (data, overrides = {}) => ({
    data,
    current_page: 1,
    last_page: 1,
    per_page: 20,
    total: data.length,
    ...overrides,
});

/** Сторінка адмінки за адресою `url` з правами `can` (і в `admin.can`, і в props). */
export function setAdminPage(url, can = {}) {
    setPage({ url, props: { auth: ADMIN_AUTH, admin: { nav: [], can } } });
}

export function renderPage(Page, props = {}) {
    return render(
        <ToastProvider>
            <Page {...props} />
        </ToastProvider>,
    );
}
