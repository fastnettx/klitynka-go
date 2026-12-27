import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { EmptyState } from '@/components/EmptyState/EmptyState';
import { NmtHistory } from '@/components/NmtHistory/NmtHistory';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { NmtLayout } from './partials/NmtLayout';

/** Мої спроби (`/nmt/history`): завершені тести учня й зміна проти попередньої спроби. */
export default function History({ attempts, limit }) {
    return (
        <NmtLayout title="Мої спроби НМТ">
            <div className="nmt-page">
                <PageHeader
                    back={{ label: 'Усі тести', to: '/nmt' }}
                    description="Різницю рахуємо з попередньою спробою того самого тесту."
                    title="Мої спроби"
                />
                {attempts.length === 0 ? (
                    <EmptyState
                        action={
                            <Button to="/nmt" variant="primary">
                                Обрати тест
                            </Button>
                        }
                        title="Ви ще не завершили жодного тесту"
                    >
                        Пройдіть перший — і тут зʼявиться результат.
                    </EmptyState>
                ) : (
                    <Card aria-label="Завершені тести" as="section">
                        <NmtHistory attempts={attempts} linked />
                    </Card>
                )}
                {attempts.length === limit && <p className="nmt-muted">Показуємо {limit} останніх спроб.</p>}
            </div>
        </NmtLayout>
    );
}
