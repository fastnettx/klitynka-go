// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vite-plus/test';
import { AnswerSpecFields } from '@/pages/Problems/partials/AnswerSpecFields';
import { AnswerDisplay } from '@/pages/Submissions/partials/AnswerDisplay';
import { AnswerField } from '@/pages/Submissions/partials/AnswerField';

vi.mock('mathlive', () => ({ MathfieldElement: {} }));

const problem = { answer_type: 'matching', rows: ['перший', 'другий'], options: ['один', 'два', 'три'] };

describe('відповідність', () => {
    it('учень обирає по одному варіанту в рядку', () => {
        const onChange = vi.fn();
        render(<AnswerField number={4} onChange={onChange} problem={problem} value={[1, null]} />);

        expect(screen.getByRole('radio', { name: 'Рядок 1, варіант Б' }).checked).toBe(true);
        fireEvent.click(screen.getByRole('radio', { name: 'Рядок 2, варіант В' }));
        expect(onChange).toHaveBeenCalledWith([1, 2]);
    });

    it('відповідь для читання: пари й рядок без відповіді', () => {
        render(<AnswerDisplay problem={problem} value={[2, null]} />);

        expect(screen.getByText('1 — В')).toBeTruthy();
        expect(screen.getByText('три')).toBeTruthy();
        expect(screen.getByText('без відповіді')).toBeTruthy();
    });

    it('редактор: рядок, його варіант і помилка сервера', () => {
        const onChange = vi.fn();
        function Harness() {
            const [answer, setAnswer] = useState({ rows: ['a', 'b'], options: ['1', '2'], correct: [null, null] });
            return (
                <AnswerSpecFields
                    answer={answer}
                    errors={{ 'answer_spec.correct': 'Вкажіть правильний варіант для кожного рядка.' }}
                    onChange={(next) => {
                        setAnswer(next);
                        onChange(next);
                    }}
                    type="matching"
                />
            );
        }
        render(<Harness />);

        fireEvent.change(screen.getByLabelText('Правильний варіант для рядка 2'), { target: { value: '1' } });
        expect(onChange.mock.calls.at(-1)[0].correct).toEqual([null, 1]);
        fireEvent.click(screen.getByRole('button', { name: 'Додати рядок' }));
        expect(onChange.mock.calls.at(-1)[0]).toMatchObject({ rows: ['a', 'b', ''], correct: [null, 1, null] });
        expect(screen.getByText('Вкажіть правильний варіант для кожного рядка.')).toBeTruthy();
    });
});
