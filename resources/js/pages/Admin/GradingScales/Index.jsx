import { Badge } from '@/components/Badge/Badge';
import { Button } from '@/components/Button/Button';
import { DataTable } from '@/components/DataTable/DataTable';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { AdminLayout } from '@/layouts/AdminLayout';
import { formatDateTime } from '@/utils/formatDate';
import { DASH } from '../partials/cells';

const KIND_OPTIONS = [
    { value: 'system', label: 'Системна' },
    { value: 'course', label: 'Шкали курсів' },
];

/**
 * Шкали «відсоток → оцінка 1–12» (`/admin/grading-scales`). Системну адмін
 * редагує — нові пороги отримають нові курси; шкали курсів — лише перегляд:
 * їх змінює викладач у курсі. Без сторінок: шкал небагато.
 */
export default function Index({ filters = {}, items = [], sort }) {
    const rows = Array.isArray(items) ? items : (items?.data ?? []);

    const columns = [
        { key: 'name', label: 'Назва', primary: true, render: (scale) => scale.name },
        {
            key: 'kind',
            label: 'Тип',
            render: (scale) => (scale.kind === 'system' ? <Badge tone="accent">Системна</Badge> : <Badge>Курсу</Badge>),
        },
        { key: 'course', label: 'Курс', render: (scale) => scale.course ?? 'Нові курси' },
        { key: 'owner', label: 'Викладач', render: (scale) => scale.owner ?? DASH },
        { key: 'summary', label: 'Пороги', wide: true, render: (scale) => scale.summary },
        { key: 'updated_at', label: 'Змінено', render: (scale) => formatDateTime(scale.updated_at) },
    ];

    const hasEditable = rows.some((scale) => scale.can_edit);

    return (
        <AdminLayout title="Шкали оцінок">
            <PageHeader eyebrow="Адмінка" title="Шкали оцінок" />

            <DataTable
                actions={
                    hasEditable
                        ? (scale) =>
                              scale.can_edit ? (
                                  <Button icon="pencil" size="sm" to={`/admin/grading-scales/${scale.id}/edit`}>
                                      Змінити пороги
                                  </Button>
                              ) : null
                        : undefined
                }
                columns={columns}
                empty={{ title: 'Шкал поки немає' }}
                filterControls={[{ name: 'kind', label: 'Тип', options: KIND_OPTIONS }]}
                filters={filters}
                label="Шкали оцінок"
                rows={rows}
                search="Пошук за назвою"
                sort={sort}
            />
        </AdminLayout>
    );
}
