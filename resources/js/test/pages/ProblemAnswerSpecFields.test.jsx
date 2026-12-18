// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vite-plus/test';
import { AnswerSpecFields } from '@/pages/Problems/partials/AnswerSpecFields';

vi.mock('mathlive', () => ({ MathfieldElement: {} }));

/** Поле з власним станом — як у формі; `onChange` бачить кожну зміну. */
function Harness({ errors = {}, initial, onChange = () => {}, type }) {
    const [answer, setAnswer] = useState(initial);

    return (
        <AnswerSpecFields
            answer={answer}
            errors={errors}
            onChange={(next) => {
                setAnswer(next);
                onChange(next);
            }}
            type={type}
        />
    );
}

const lastCall = (mock) => mock.mock.calls.at(-1)[0];

describe('AnswerSpecFields', () => {
    it('число: відповідь і похибка, помилки під полями', () => {
        const onChange = vi.fn();

        render(
            <Harness
                errors={{ 'answer_spec.value': 'Введіть відповідь числом.' }}
                initial={{ value: '', tolerance: '' }}
                onChange={onChange}
                type="number"
            />,
        );

        fireEvent.change(screen.getByLabelText('Правильна відповідь'), { target: { value: '3/4' } });
        fireEvent.change(screen.getByLabelText('Допустима похибка'), { target: { value: '0,01' } });

        expect(lastCall(onChange)).toEqual({ value: '3/4', tolerance: '0,01' });
        expect(screen.getByText('Введіть відповідь числом.')).toBeTruthy();
    });

    it('вираз: поле формули з клавіатурою', async () => {
        const onChange = vi.fn();

        render(<Harness initial={{ value: 'x' }} onChange={onChange} type="expression" />);

        const field = screen.getByLabelText('Правильна відповідь');

        expect(field.tagName.toLowerCase()).toBe('math-field');
        await waitFor(() => expect(field.value).toBe('x'));

        field.value = '2x+1';
        fireEvent(field, new Event('input'));

        expect(lastCall(onChange)).toEqual({ value: '2x+1' });
    });

    it('один варіант: додати, позначити правильний, видалити зі зсувом позначки', () => {
        const onChange = vi.fn();

        render(<Harness initial={{ options: ['', ''], correct: null }} onChange={onChange} type="choice" />);

        expect(screen.getByRole('button', { name: 'Видалити варіант А' }).disabled).toBe(true);

        fireEvent.click(screen.getByRole('button', { name: 'Додати варіант' }));

        // Новий варіант одразу у фокусі.
        expect(document.activeElement).toBe(screen.getByLabelText('Варіант В'));

        fireEvent.change(screen.getByLabelText('Варіант А'), { target: { value: '1' } });
        fireEvent.change(screen.getByLabelText('Варіант Б'), { target: { value: '2' } });
        fireEvent.change(screen.getByLabelText('Варіант В'), { target: { value: '$\\frac{1}{2}$' } });
        fireEvent.click(screen.getByLabelText('Варіант В правильний'));

        expect(lastCall(onChange)).toEqual({ options: ['1', '2', '$\\frac{1}{2}$'], correct: 2 });

        fireEvent.click(screen.getByRole('button', { name: 'Видалити варіант А' }));

        expect(lastCall(onChange)).toEqual({ options: ['2', '$\\frac{1}{2}$'], correct: 1 });
        expect(screen.getByLabelText('Варіант Б правильний').checked).toBe(true);
    });

    it('один варіант: не більше 8', () => {
        render(<Harness initial={{ options: Array(8).fill('x'), correct: 0 }} type="choice" />);

        expect(screen.getByRole('button', { name: 'Додати варіант' }).disabled).toBe(true);
    });

    it('кілька варіантів: позначки вмикаються й вимикаються, помилки показуються', () => {
        const onChange = vi.fn();

        render(
            <Harness
                errors={{ 'answer_spec.correct': 'Позначте хоча б один правильний варіант.' }}
                initial={{ options: ['a', 'b', 'c'], correct: [] }}
                onChange={onChange}
                type="multi_choice"
            />,
        );

        expect(screen.getByText('Позначте хоча б один правильний варіант.')).toBeTruthy();

        fireEvent.click(screen.getByLabelText('Варіант В правильний'));
        fireEvent.click(screen.getByLabelText('Варіант А правильний'));

        expect(lastCall(onChange).correct).toEqual([0, 2]);

        fireEvent.click(screen.getByLabelText('Варіант В правильний'));

        expect(lastCall(onChange).correct).toEqual([0]);
        expect(screen.getByLabelText('Варіант А правильний').type).toBe('checkbox');
    });

    it('текст: необовʼязковий зразок відповіді', () => {
        const onChange = vi.fn();

        render(<Harness initial={{ sample: '' }} onChange={onChange} type="text" />);

        fireEvent.change(screen.getByLabelText('Зразок відповіді'), { target: { value: 'Кут прямий' } });

        expect(lastCall(onChange)).toEqual({ sample: 'Кут прямий' });
    });

    it('файл: правильної відповіді немає, лише пояснення', () => {
        render(<Harness initial={{}} type="file" />);

        expect(screen.getByText(/завантажить розвʼязок/)).toBeTruthy();
        expect(screen.queryByRole('textbox')).toBeNull();
    });
});
