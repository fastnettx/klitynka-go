// Google Analytics вмикається лише після згоди відвідувача й лише на відкритих
// сторінках (сервер передає ідентифікатор тільки гостю). Скрипт підвантажується
// елементом <script>, без вбудованого коду: політика CSP вбудований код забороняє.

const CONSENT_KEY = 'klitynka-cookie-consent';
const ID_PATTERN = /^G-[A-Z0-9]{4,20}$/;

let loadedId = null;

/** Відповідь відвідувача: 'granted', 'denied' або null — ще не питали. */
export function readConsent() {
    try {
        const value = window.localStorage.getItem(CONSENT_KEY);

        return value === 'granted' || value === 'denied' ? value : null;
    } catch {
        return null;
    }
}

export function saveConsent(value) {
    try {
        window.localStorage.setItem(CONSENT_KEY, value);
    } catch {
        // Приватний режим: відповідь діятиме до закриття вкладки.
    }
}

export const isAnalyticsId = (id) => typeof id === 'string' && ID_PATTERN.test(id);

/** Підключає лічильник один раз; повторний виклик нічого не робить. */
export function loadAnalytics(id) {
    if (!isAnalyticsId(id)) {
        return;
    }

    // Знову на відкритій сторінці після паузи (pauseAnalytics).
    window[`ga-disable-${id}`] = false;

    if (loadedId) {
        return;
    }

    loadedId = id;
    window.dataLayer = window.dataLayer || [];
    window.gtag = function gtag() {
        // gtag.js читає саме обʼєкт arguments, а не масив.
        // eslint-disable-next-line prefer-rest-params
        window.dataLayer.push(arguments);
    };
    window.gtag('js', new Date());
    window.gtag('config', id, { anonymize_ip: true, send_page_view: false });

    const script = document.createElement('script');
    script.async = true;
    script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(id)}`;
    document.head.appendChild(script);
}

/**
 * Зупиняє вже підключений лічильник: людина увійшла або перейшла на сторінку, якої
 * аналітика не рахує. Скрипт Google лишається в памʼяті до перезавантаження сторінки й
 * сам стежить за зміною адреси, тож без цього адреси кабінету йшли б у Google.
 */
export function pauseAnalytics() {
    if (loadedId) {
        window[`ga-disable-${loadedId}`] = true;
    }
}

/**
 * Сторінки, які рахує аналітика: лише відкритий зміст. Вхід, реєстрація, скидання
 * пароля (токен стоїть просто в адресі), підтвердження пошти й кабінет — ніколи.
 */
export function isPublicPath(path) {
    const clean = (path ?? '').split(/[?#]/)[0];

    return clean === '/' || clean === '/terms' || clean === '/privacy' || /^\/puzzles(\/[a-z0-9-]+)?$/.test(clean);
}

/** Перегляд сторінки: Inertia міняє сторінки без перезавантаження, тож шлемо самі. */
export function trackPageView(path) {
    if (!loadedId || typeof window.gtag !== 'function' || !isPublicPath(path)) {
        return;
    }

    // Адресу збираємо самі, без рядка запиту: gtag інакше взяв би поточну з браузера.
    const clean = path.split(/[?#]/)[0];
    window.gtag('event', 'page_view', { page_path: clean, page_location: window.location.origin + clean });
}
