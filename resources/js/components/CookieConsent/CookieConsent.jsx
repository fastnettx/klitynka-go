import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Button } from '@/components/Button/Button';
import { PRIVACY_PATH } from '@/components/LegalLinks/LegalLinks';
import {
    isAnalyticsId,
    isPublicPath,
    loadAnalytics,
    pauseAnalytics,
    readConsent,
    saveConsent,
    trackPageView,
} from '@/utils/analytics';
import './CookieConsent.css';

/**
 * Згода на аналітику для відкритих сторінок. Доки відвідувач не погодився, жодного
 * запиту до Google немає. Без ідентифікатора лічильника (він у налаштуваннях сервера)
 * банера немає взагалі.
 */
export function CookieConsent() {
    const { analytics_id: analyticsId } = usePage().props;
    const { url } = usePage();
    // Лічильник і банер — лише на відкритому змісті; на сторінках входу й скидання
    // пароля скрипт Google навіть не підключається.
    const enabled = isAnalyticsId(analyticsId) && isPublicPath(url);
    // На сервері й до першого ефекту відповіді ще не знаємо — банер не малюємо.
    const [consent, setConsent] = useState('unknown');

    useEffect(() => {
        setConsent(readConsent());
    }, []);

    useEffect(() => {
        if (enabled && consent === 'granted') {
            loadAnalytics(analyticsId);
            trackPageView(url);
        } else {
            pauseAnalytics();
        }
    }, [analyticsId, consent, enabled, url]);

    if (!enabled || consent !== null) {
        return null;
    }

    const answer = (value) => {
        saveConsent(value);
        setConsent(value);
    };

    return (
        <section aria-label="Файли cookie" className="cookie-consent">
            <p>
                Щоб розуміти, які сторінки корисні, ми хочемо рахувати відвідування через Google Analytics. Без вашої
                згоди лічильник не вмикається. <Link href={PRIVACY_PATH}>Докладніше</Link>
            </p>
            <div className="cookie-consent-actions">
                <Button onClick={() => answer('denied')} size="sm" variant="secondary">
                    Відмовитися
                </Button>
                <Button onClick={() => answer('granted')} size="sm" variant="primary">
                    Погодитися
                </Button>
            </div>
        </section>
    );
}
