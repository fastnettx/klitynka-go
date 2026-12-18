import { router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import { Badge } from '@/components/Badge/Badge';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { ASSIGNMENT_STATUSES, assignmentKindLabel } from '@/constants/assignments';
import { FALLBACK_MESSAGE } from '@/i18n/errors.uk';
import { AppLayout } from '@/layouts/AppLayout';
import { formatDeadline } from '@/utils/formatDate';
import { firstError } from '@/utils/inertiaVisit';
import { assignmentToForm, emptyAssignmentForm } from './partials/assignmentPayload';
import { AssignmentForm } from './partials/AssignmentForm';
import './Assignments.css';

const EMPTY_BANK = { data: [], current_page: 1, last_page: 1 };

function Meta({ assignment }) {
    const status = ASSIGNMENT_STATUSES[assignment.status];

    return (
        <p className="assignment-meta">
            <Badge dot tone={status?.tone}>
                {status?.label ?? assignment.status}
            </Badge>
            <span>{assignmentKindLabel(assignment.kind)}</span>
            {assignment.due_at && <span>до {formatDeadline(assignment.due_at)}</span>}
            {assignment.status !== 'draft' && (
                <span>
                    здали {assignment.submitted_count}/{assignment.submissions_count}
                </span>
            )}
            {assignment.author && <span>Автор: {assignment.author.name}</span>}
        </p>
    );
}

/**
 * Сторінка задач із банку для діалогу вибору: частковий перезапит лише
 * пропа `bank` (20 активних задач людини, пошук як у банку).
 */
function loadBank({ page, search }) {
    return new Promise((resolve, reject) => {
        let settled = false;

        router.reload({
            only: ['bank'],
            data: { bank_search: search, bank_page: page },
            onSuccess: (nextPage) => {
                settled = true;
                resolve(nextPage.props.bank ?? EMPTY_BANK);
            },
            onError: (errors) => {
                settled = true;
                reject(new Error(firstError(errors) || FALLBACK_MESSAGE));
            },
            // Обрив чи сторінка помилки — діалог показує «Спробувати ще раз», а не висить.
            onFinish: () => {
                if (!settled) {
                    reject(new Error(FALLBACK_MESSAGE));
                }
            },
        });
    });
}

function hasPublishFlag(url) {
    return new URL(url, 'http://localhost').searchParams.get('publish') === '1';
}

function withoutPublishFlag(url) {
    const parsed = new URL(url, 'http://localhost');

    parsed.searchParams.delete('publish');

    return parsed.pathname + parsed.search + parsed.hash;
}

/**
 * Редактор завдання: нове (`/courses/{id}/assignments/new`, `assignment: null`)
 * або наявне. Теми, групи, учні й права приходять від сервера; `defaults` —
 * тема й група з адреси («Нове завдання» з теми чи групи).
 */
export default function Editor({
    assignment = null,
    can = {},
    course,
    defaults = {},
    groups = [],
    students = null,
    topics = [],
}) {
    const { url } = usePage();
    const isNew = !assignment;
    const title = isNew ? 'Нове завдання' : assignment.title;
    const back = { label: 'До курсу', to: `/courses/${course.id}` };
    const openPublish = !isNew && hasPublishFlag(url);

    // `?publish=1` потрібен лише один раз: після оновлення сторінки діалог не має зʼявлятися знову.
    useEffect(() => {
        if (openPublish) {
            router.replace({
                url: withoutPublishFlag(url),
                preserveScroll: true,
                preserveState: true,
                preserveFlash: true,
            });
        }
    }, [openPublish, url]);

    return (
        <AppLayout title={title}>
            <div className="assignment-editor-page">
                <PageHeader back={back} eyebrow={course.title} title={title}>
                    {!isNew && <Meta assignment={assignment} />}
                </PageHeader>

                <AssignmentForm
                    assignment={assignment}
                    canIssueToAnyone={Boolean(can.issueToAnyone)}
                    courseId={course.id}
                    groups={groups}
                    initialForm={
                        isNew
                            ? emptyAssignmentForm({
                                  topicId: defaults.topic_id ?? '',
                                  groupId: defaults.group_id ?? null,
                              })
                            : assignmentToForm(assignment)
                    }
                    // Збережена нова чернетка, видача чи закриття — форма з даних сервера.
                    key={isNew ? 'new' : `${assignment.id}-${assignment.status}`}
                    onLoadProblems={loadBank}
                    openPublish={openPublish}
                    students={students}
                    topics={topics}
                />
            </div>
        </AppLayout>
    );
}
