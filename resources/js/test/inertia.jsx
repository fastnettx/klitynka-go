/**
 * Підробка `@inertiajs/react` для тестів сторінок. Підключення в тесті:
 *
 *     vi.mock('@inertiajs/react', () => import('@/test/inertia'));
 *     import { setPage, respondWith, visits } from '@/test/inertia';
 *
 * `setPage({ flash, props })` — що поверне `usePage()` (до рендера).
 * `respondWith(({ method, url, data }) => ({ errors }) | ({ flash }))` — як «сервер»
 * відповість на наступні візити: з `errors` спрацює `onError`, інакше `onSuccess`.
 * `visits` — усі надіслані візити з уже перетвореними (`transform`) даними.
 * Відповідь може містити `props` — вони зливаються в props сторінки (так
 * приходить частковий `router.reload({ only })`). `router.replace({ url })`
 * лише міняє `url` сторінки.
 */
import { useCallback, useRef, useState } from 'react';
import { vi } from 'vite-plus/test';

const defaultPage = () => ({
    component: 'Test',
    url: '/',
    flash: {},
    props: { auth: { user: null, roles: [], permissions: [] }, errors: {}, notifications: { unread: 0 } },
});

let page = defaultPage();
let responder = () => ({});

export const visits = [];

export function setPage({ flash = {}, props = {}, ...rest } = {}) {
    const base = defaultPage();

    page = { ...base, ...rest, flash, props: { ...base.props, ...props } };
}

export function respondWith(handler) {
    responder = handler;
}

export function resetInertia() {
    page = defaultPage();
    responder = () => ({});
    visits.length = 0;
}

function send(method, url, data, options = {}) {
    visits.push({ method, url, data, only: options.only });
    options.onStart?.();
    const response = responder({ method, url, data, only: options.only }) ?? {};

    if (response.props) {
        page = { ...page, props: { ...page.props, ...response.props } };
    }

    if (response.errors && Object.keys(response.errors).length > 0) {
        page = { ...page, props: { ...page.props, errors: response.errors } };
        options.onError?.(response.errors);
    } else {
        page = { ...page, flash: response.flash ?? {}, props: { ...page.props, errors: {} } };
        options.onSuccess?.(page);
    }

    options.onFinish?.();
}

export function usePage() {
    return page;
}

export const router = {
    visit: vi.fn((url, options = {}) => send(options.method ?? 'get', url, options.data ?? {}, options)),
    get: vi.fn((url, data, options) => send('get', url, data, options)),
    post: vi.fn((url, data, options) => send('post', url, data, options)),
    put: vi.fn((url, data, options) => send('put', url, data, options)),
    delete: vi.fn((url, options) => send('delete', url, {}, options)),
    reload: vi.fn((options = {}) => send('reload', page.url, options.data ?? {}, options)),
    replace: vi.fn((params = {}) => {
        page = { ...page, url: params.url ?? page.url };
    }),
};

export function useForm(initial) {
    const [data, setDataState] = useState(initial);
    const [defaults, setDefaultsState] = useState(initial);
    const [errors, setErrors] = useState({});
    const [processing, setProcessing] = useState(false);
    const transformRef = useRef((value) => value);
    const dataRef = useRef(data);

    dataRef.current = data;

    const setData = useCallback((key, value) => {
        setDataState((current) => {
            const next = typeof key === 'string' ? { ...current, [key]: value } : key;

            dataRef.current = next;

            return next;
        });
    }, []);

    const submit = (method, url, options = {}) => {
        setProcessing(true);
        send(method, url, transformRef.current(dataRef.current), {
            ...options,
            onError: (serverErrors) => {
                setErrors(serverErrors);
                options.onError?.(serverErrors);
            },
            onSuccess: (nextPage) => {
                setErrors({});
                options.onSuccess?.(nextPage);
            },
            onFinish: () => {
                setProcessing(false);
                options.onFinish?.();
            },
        });
    };

    return {
        data,
        errors,
        processing,
        hasErrors: Object.keys(errors).length > 0,
        setData,
        transform: (callback) => {
            transformRef.current = callback;
        },
        setDefaults: () => setDefaultsState(dataRef.current),
        reset: (...fields) => {
            const next =
                fields.length === 0
                    ? defaults
                    : { ...dataRef.current, ...Object.fromEntries(fields.map((field) => [field, defaults[field]])) };

            dataRef.current = next;
            setDataState(next);
        },
        clearErrors: (...fields) =>
            setErrors((current) =>
                fields.length === 0
                    ? {}
                    : Object.fromEntries(Object.entries(current).filter(([field]) => !fields.includes(field))),
            ),
        setError: (field, message) => setErrors((current) => ({ ...current, [field]: message })),
        post: (url, options) => submit('post', url, options),
        put: (url, options) => submit('put', url, options),
        patch: (url, options) => submit('patch', url, options),
        delete: (url, options) => submit('delete', url, options),
    };
}

// eslint-disable-next-line no-unused-vars -- властивості Inertia, яких у <a> бути не повинно
export function Link({
    children,
    href,
    as: _as,
    method: _method,
    preserveScroll: _scroll,
    preserveState: _state,
    ...rest
}) {
    return (
        <a href={href} {...rest}>
            {children}
        </a>
    );
}

export function Head() {
    return null;
}
