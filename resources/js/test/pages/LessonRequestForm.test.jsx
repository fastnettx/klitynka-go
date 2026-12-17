// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { LessonRequestForm } from '@/components/LessonRequestForm/LessonRequestForm';
import { resetInertia, respondWith, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function fill({ name = 'Ірина', contact = '@irina' } = {}) {
    fireEvent.change(screen.getByLabelText('Імʼя'), { target: { value: name } });
    fireEvent.change(screen.getByLabelText('Як з вами звʼязатися'), { target: { value: contact } });
}

const submit = () => fireEvent.click(screen.getByRole('button', { name: 'Надіслати заявку' }));

describe('Заявка на пробне заняття', () => {
    beforeEach(() => resetInertia());

    it('без імені й контакту не надсилає й підказує, що заповнити', () => {
        render(<LessonRequestForm />);

        fill({ name: '  ', contact: '123' });
        submit();

        expect(screen.getByText('Як до вас звертатися?')).toBeTruthy();
        expect(screen.getByText('Вкажіть телефон, Telegram або пошту.')).toBeTruthy();
        expect(visits).toHaveLength(0);
    });

    it('надсилає обрізані значення, порожні необовʼязкові — null, клас числом', () => {
        render(<LessonRequestForm />);

        fill({ name: '  Ірина  ' });
        fireEvent.change(screen.getByLabelText('Клас'), { target: { value: '9' } });
        submit();

        expect(visits[0]).toEqual({
            method: 'post',
            url: '/lesson-requests',
            data: { name: 'Ірина', contact: '@irina', subject: null, grade_level: 9, comment: null, website: null },
        });
    });

    it('після успіху — «Заявку отримано!», а «Надіслати ще одну» повертає порожню форму', () => {
        respondWith(() => ({ flash: { lessonRequested: 'Ірина' } }));
        render(<LessonRequestForm />);

        fill();
        submit();

        expect(screen.getByText('Заявку отримано!')).toBeTruthy();
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати ще одну' }));

        expect(screen.queryByText('Заявку отримано!')).toBeNull();
        expect(screen.getByLabelText('Імʼя').value).toBe('');
    });

    it('ліміт заявок (помилка поля form) — повідомлення над кнопкою', () => {
        respondWith(() => ({ errors: { form: 'Too many requests today.' } }));
        render(<LessonRequestForm />);

        fill();
        submit();

        expect(screen.getByRole('alert').textContent).toContain('Сьогодні з цієї мережі вже надіслали забагато заявок');
    });
});
