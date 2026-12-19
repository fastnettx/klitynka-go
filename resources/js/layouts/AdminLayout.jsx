import { usePage } from '@inertiajs/react';
import { AppShell } from './AppShell';
import { adminNavItems } from './navItems';
import './AdminLayout.css';

/**
 * Адмінка (`/admin/...`): той самий каркас, що й кабінет, але меню — з props
 * `admin.nav`, які сервер збирає за правами (лічильники нових заявок, група
 * «Доступ»). Підпис «адмінка» біля логотипа показує, де людина; останній пункт
 * меню веде назад до кабінету.
 */
export function AdminLayout({ children, title }) {
    const { admin } = usePage().props;

    return (
        <AppShell area="адмінка" items={adminNavItems(admin?.nav ?? [])} title={title}>
            <div className="admin-page">{children}</div>
        </AppShell>
    );
}

/** Права на дії сторінки: `can` самої сторінки поверх `admin.can`. */
export function useAdminCan(pageCan) {
    const { admin } = usePage().props;

    return { ...admin?.can, ...pageCan };
}
