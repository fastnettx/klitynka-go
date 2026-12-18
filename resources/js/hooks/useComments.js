import { useCallback, useMemo, useState } from 'react';
import { addComment } from '@/components/CommentThread/commentRequests';

/**
 * Розмова про роботу: усі коментарі через усі спроби (`initial` — prop
 * `comments` від сервера, найстаріші першими) і надсилання нового без
 * перезавантаження сторінки.
 *
 * Надіслані тут коментарі зберігаються окремо й зливаються зі списком сервера
 * за `id`: перечитані props (з цим коментарем чи без) не задублюють і не зітруть його.
 */
export function useComments(submissionId, initial = []) {
    const [sent, setSent] = useState({ key: submissionId, list: [] });

    const send = useCallback(
        async (body, problemId = null) => {
            const comment = await addComment(submissionId, body, problemId);

            setSent((current) => ({
                key: submissionId,
                list: [...(current.key === submissionId ? current.list : []), comment],
            }));

            return comment;
        },
        [submissionId],
    );

    const sentHere = sent.key === submissionId ? sent.list : null;
    const comments = useMemo(() => {
        const list = initial ?? [];
        const known = new Set(list.map((comment) => comment.id));

        return [...list, ...(sentHere ?? []).filter((comment) => !known.has(comment.id))];
    }, [initial, sentHere]);

    return {
        comments,
        forProblem: (problemId) => comments.filter((comment) => (comment.problem_id ?? null) === problemId),
        send,
    };
}
