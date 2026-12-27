import { Link } from '@inertiajs/react';
import { Badge } from '@/components/Badge/Badge';
import { Card } from '@/components/Card/Card';
import { formatDateTime } from '@/utils/formatDate';
import { formatNumber } from '@/utils/grading';
import './NmtHistory.css';

/**
 * Різниця з попередньою спробою того самого тесту; `null` — спроба перша. За шкалою —
 * лише коли поріг подолано обидва рази, інакше в тестових балах.
 */
export function changeOf(attempt) {
    if (attempt.scaled_score !== null && attempt.previous_scaled !== null) {
        return { label: 'За шкалою', value: attempt.scaled_score - attempt.previous_scaled };
    }

    return attempt.previous_score === null
        ? null
        : { label: 'Тестові бали', value: attempt.score - attempt.previous_score };
}

function Change({ attempt }) {
    const change = changeOf(attempt);

    if (change === null) {
        return <Badge>Перша спроба</Badge>;
    }

    if (change.value === 0) {
        return <Badge>Без змін</Badge>;
    }

    return (
        <Badge tone={change.value > 0 ? 'success' : 'danger'}>
            {change.label}: {change.value > 0 ? '+' : '−'}
            {formatNumber(Math.abs(change.value))}
        </Badge>
    );
}

/** Завершені тести НМТ від найновішого. `linked` — назва веде на розбір: він лише для самого учня. */
export function NmtHistory({ attempts, linked = false }) {
    return (
        <ul className="nmt-history">
            {attempts.map((attempt) => (
                <li key={attempt.id}>
                    <span className="nmt-history-test">
                        {linked ? <Link href={`/nmt/attempts/${attempt.id}`}>{attempt.title}</Link> : attempt.title}
                        <span className="nmt-history-muted">
                            {attempt.year} рік · {formatDateTime(attempt.finished_at)}
                        </span>
                    </span>
                    <span className="nmt-history-result">
                        {attempt.scaled_score !== null && <strong>{attempt.scaled_score} зі 200</strong>}
                        {attempt.has_scale && attempt.scaled_score === null && <span>Поріг не подолано</span>}
                        <span className="nmt-history-muted">
                            Тестових балів: {formatNumber(attempt.score)} з {formatNumber(attempt.max_score)}
                        </span>
                        <Change attempt={attempt} />
                    </span>
                </li>
            ))}
        </ul>
    );
}

/** Останні спроби учня очима батьків чи викладача; без спроб (чи з вимкненим розділом) — нічого. */
export function NmtHistoryCard({ attempts }) {
    if (!attempts?.length) {
        return null;
    }

    return (
        <Card aria-label="Підготовка до НМТ" as="section">
            <h3 className="nmt-history-title">Підготовка до НМТ: останні спроби</h3>
            <NmtHistory attempts={attempts} />
        </Card>
    );
}
