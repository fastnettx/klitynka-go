// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { translateFormErrors } from '@/i18n/errors.uk';
import { specialtiesToText } from '@/pages/Admin/Nmt/Coefficients';
import Calculator from '@/pages/Nmt/Calculator';
import { resetInertia, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

const specialty = (overrides = {}) => ({
    code: 'E7',
    name: 'Математика',
    ukrainian: 0.3,
    math: 0.5,
    history: 0.2,
    electives: { foreign: 0.3, biology: 0.2, physics: 0.4, chemistry: 0.3, literature: 0.2, geography: 0.2 },
    creative: 0,
    supported: true,
    ...overrides,
});

const show = () =>
    render(
        <ToastProvider>
            <Calculator
                source="Наказ № 373"
                specialties={[specialty(), specialty({ code: 'F1', name: 'Прикладна математика', supported: false })]}
                support_factor={1.02}
                year={2026}
            />
        </ToastProvider>,
    );

const type = (label, value) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

const fill = () => {
    type('Спеціальність', '0');
    type('Українська мова', '160');
    type('Математика', '180');
    type('Історія України', '150');
    type('Предмет на вибір', 'physics');
    type('Бал: фізика', '170');
};

describe('калькулятор конкурсного бала', () => {
    beforeEach(resetInertia);

    it('рахує в браузері й нічого не надсилає', () => {
        show();
        expect(screen.getByText('Оберіть спеціальність і введіть бали.')).toBeTruthy();

        fill();
        expect(screen.getByText('168,571')).toBeTruthy();

        type('Бали за підготовчі курси закладу', '10');
        fireEvent.click(screen.getByLabelText('Заява з пріоритетом 1 або 2'));
        expect(screen.getByText('182,143')).toBeTruthy();
        expect(visits).toEqual([]);
        expect(screen.getByText(/Наказ № 373/)).toBeTruthy();
    });

    it('інша спеціальність без підтримки: бали за курси й множник не діють', () => {
        show();
        fill();
        type('Бали за підготовчі курси закладу', '10');
        fireEvent.click(screen.getByLabelText('Заява з пріоритетом 1 або 2'));
        type('Спеціальність', '1');

        expect(screen.queryByLabelText('Бали за підготовчі курси закладу')).toBeNull();
        expect(screen.getByText('168,571')).toBeTruthy();
    });

    it('бал поза шкалою — помилка під полем, а не результат', () => {
        show();
        fill();
        type('Математика', '99');

        expect(screen.getByText('Від 100 до 200.')).toBeTruthy();
        expect(screen.queryByText('168,571')).toBeNull();
    });
});

describe('коефіцієнти в адмінці', () => {
    it('набір повертається у форму тим самим текстом', () => {
        expect(specialtiesToText([specialty(), specialty({ creative: 0.7, supported: false })])).toBe(
            [
                'E7; Математика; 0,3; 0,5; 0,2; 0,3; 0,2; 0,4; 0,3; 0,2; 0,2; -; +',
                'E7; Математика; 0,3; 0,5; 0,2; 0,3; 0,2; 0,4; 0,3; 0,2; 0,2; 0,7',
            ]
                .join('\n')
                .replaceAll('; ', '\t'),
        );
    });

    it('помилки перекладено', () => {
        const errors = translateFormErrors({
            rows: 'Line 3: write the code, the name and 10 coefficients separated by semicolons or tabs.',
            support_factor: 'The support factor field must be between 1 and 1.5.',
        });

        expect(errors.rows).toMatch(/^Рядок 3:/);
        expect(errors.support_factor).toBe('Від 1 до 1,5.');
    });
});
