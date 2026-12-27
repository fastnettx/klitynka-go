// @vitest-environment jsdom
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { ProblemPreviewDialog } from '@/pages/Problems/partials/ProblemPreviewDialog';

vi.mock('@inertiajs/react', () => ({ Link: ({ children }) => <a href="/">{children}</a>, router: {} }));

describe('Перегляд задачі на відповідність', () => {
    it('показує тексти рядків, а не лише номери', () => {
        render(
            <ProblemPreviewDialog
                onArchive={() => {}}
                onClose={() => {}}
                onDuplicate={() => {}}
                problem={{
                    id: 1,
                    title: 'Пари',
                    subject: 'algebra',
                    statement: 'Установіть відповідність.',
                    answer_type: 'matching',
                    answer_spec: { rows: ['квадрат', 'ромб'], options: ['перший', 'другий'], correct: [1, 0] },
                    default_points: 2,
                    figures: [],
                    tags: [],
                }}
            />,
        );

        expect(screen.getByText('квадрат')).toBeTruthy();
        expect(screen.getByText('ромб')).toBeTruthy();
    });
});
