import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { ConfirmDialog } from '@/components/ConfirmDialog/ConfirmDialog';
import { IconButton } from '@/components/IconButton/IconButton';
import { useToast } from '@/components/Toast/toastContext';
import { copyText } from '@/utils/clipboard';
import { formatDayMonth, formatDeadline } from '@/utils/formatDate';
import { firstError, visit } from '@/utils/inertiaVisit';

// `focus` і `visibilitychange` приходять майже разом — другий запит зайвий.
const MIN_GAP_MS = 2_000;

/** «K7M2QXPA» → «K7M2 QXPA»: вісім символів легше продиктувати двома частинами. */
function spaced(code) {
    return code.length > 4 ? `${code.slice(0, 4)} ${code.slice(4)}` : code;
}

/**
 * Код використовують на іншому пристрої: повернувшись у вкладку, учень бачить
 * нових привʼязаних, а використаний код зникає, щоб його не віддали ще раз.
 */
function useParentsRefresh() {
    useEffect(() => {
        let lastAt = Date.now();

        const onReturn = () => {
            if (document.visibilityState === 'hidden' || Date.now() - lastAt < MIN_GAP_MS) {
                return;
            }

            lastAt = Date.now();
            router.reload({ only: ['parents'] });
        };

        window.addEventListener('focus', onReturn);
        document.addEventListener('visibilitychange', onReturn);

        return () => {
            window.removeEventListener('focus', onReturn);
            document.removeEventListener('visibilitychange', onReturn);
        };
    }, []);
}

/**
 * Профіль учня: код для батьків і хто вже привʼязаний (prop `parents`). Батьки
 * бачать оцінки й роботи, але нічого не змінюють; відвʼязати можна будь-кого й
 * будь-коли. Новий код і список приходять у props після відповіді сервера.
 */
export function ParentsSection({ parents }) {
    const toast = useToast();
    const [error, setError] = useState('');
    const [isCreating, setIsCreating] = useState(false);
    const [unlinking, setUnlinking] = useState(null);
    const isFull = parents.parents.length >= parents.max_parents;

    useParentsRefresh();

    const createCode = () => {
        setError('');
        router.post(
            '/profile/parent-code',
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => setIsCreating(true),
                onError: (errors) => setError(firstError(errors)),
                onFinish: () => setIsCreating(false),
            },
        );
    };

    const copyCode = async (code) => {
        if (await copyText(code)) {
            toast.success(`Код ${code} скопійовано`);
        } else {
            toast.error('Не вдалося скопіювати. Виділіть код і скопіюйте вручну.');
        }
    };

    return (
        <Card aria-labelledby="profile-parents-title" as="section" className="profile-section" id="parents">
            <h2 id="profile-parents-title">Батьки</h2>
            <p className="profile-section-text">
                Дайте код батькам — вони введуть його у своєму кабінеті й бачитимуть ваші оцінки та роботи. Змінити
                нічого не зможуть.
            </p>

            {parents.code ? (
                <div className="parent-code">
                    <span className="parent-code-label">Код для батьків</span>
                    <code className="parent-code-value">{spaced(parents.code.code)}</code>
                    <IconButton
                        icon="copy"
                        label="Скопіювати код для батьків"
                        onClick={() => copyCode(parents.code.code)}
                    />
                    <p className="field-hint">
                        Діє до {formatDeadline(parents.code.expires_at)}, лише один раз. Новий код скасовує цей.
                    </p>
                </div>
            ) : (
                !isFull && <p className="profile-section-text">Код одноразовий і діє 7 днів.</p>
            )}

            {error && <Alert tone="error">{error}</Alert>}
            {isFull && (
                <p className="profile-section-text">
                    Привʼязано вже {parents.max_parents} акаунти батьків — більше не можна. Щоб видати код, спершу
                    відвʼяжіть когось.
                </p>
            )}

            <div className="form-actions">
                <Button
                    disabled={isFull}
                    loading={isCreating}
                    loadingText="Створюємо…"
                    onClick={createCode}
                    variant={parents.code ? 'secondary' : 'primary'}
                >
                    {parents.code ? 'Новий код' : 'Отримати код'}
                </Button>
            </div>

            <h3 className="profile-subheading">Привʼязані</h3>
            {parents.parents.length === 0 ? (
                <p className="profile-section-text">Поки нікого не привʼязано.</p>
            ) : (
                <ul className="parent-list">
                    {parents.parents.map((parent) => (
                        <li className="parent-item" key={parent.id}>
                            <span className="parent-item-text">
                                <strong>{parent.name}</strong>
                                <span>{parent.email}</span>
                                <span className="field-hint">привʼязано {formatDayMonth(parent.linked_at)}</span>
                            </span>
                            <Button onClick={() => setUnlinking(parent)} size="sm" variant="danger">
                                Відвʼязати
                            </Button>
                        </li>
                    ))}
                </ul>
            )}

            {unlinking && (
                <ConfirmDialog
                    confirmLabel="Відвʼязати"
                    onCancel={() => setUnlinking(null)}
                    onConfirm={async () => {
                        await visit('delete', `/profile/parents/${unlinking.id}`);
                        setUnlinking(null);
                    }}
                    title="Відвʼязати акаунт батьків?"
                >
                    {unlinking.name} ({unlinking.email}) одразу перестане бачити ваші оцінки й роботи. Привʼязати знову
                    можна новим кодом.
                </ConfirmDialog>
            )}
        </Card>
    );
}
