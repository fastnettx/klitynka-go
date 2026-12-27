// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import TeacherApplication from '@/pages/Onboarding/TeacherApplication';
import { resetInertia, respondWith, visits } from '@/test/inertia';

vi.mock('@inertiajs/react', () => import('@/test/inertia'));

function renderPage(props = {}) {
    return render(
        <ToastProvider>
            <TeacherApplication email="olena@example.com" hasApplication={false} {...props} />
        </ToastProvider>,
    );
}

describe('Анкета викладача', () => {
    beforeEach(() => resetInertia());

    it('порожні предмети — «Оберіть хоча б один предмет.» під групою', () => {
        respondWith(() => ({ errors: { subjects: 'The subjects field is required.' } }));
        renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Надіслати заявку' }));

        expect(screen.getByText('Оберіть хоча б один предмет.')).toBeTruthy();
    });

    it('помилка під subjects.0 теж показується під групою предметів', () => {
        respondWith(() => ({ errors: { 'subjects.0': 'The selected subjects.0 is invalid.' } }));
        renderPage();

        fireEvent.click(screen.getByRole('button', { name: 'Надіслати заявку' }));

        expect(screen.getByText('Оберіть значення зі списку.').id).toBe('subjects-error');
    });

    it('надсилає обрані предмети, а порожній контакт — null', () => {
        renderPage();

        fireEvent.click(screen.getByLabelText('Алгебра'));
        fireEvent.change(screen.getByLabelText('Досвід'), { target: { value: '5 років' } });
        fireEvent.change(screen.getByLabelText('Освіта'), { target: { value: 'Університет' } });
        fireEvent.change(screen.getByLabelText('Посилання на диплом чи профіль'), {
            target: { value: ' example.com/olena ' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'Надіслати заявку' }));

        expect(visits[0]).toEqual({
            method: 'post',
            url: '/teacher-application',
            data: {
                subjects: ['algebra'],
                education: 'Університет',
                experience: '5 років',
                profile_url: 'https://example.com/olena',
                contact: null,
                wants_open_reviews: false,
            },
        });
    });

    it('«Назад» веде на статус, якщо заявка вже є', () => {
        renderPage({ hasApplication: true });

        expect(screen.getByRole('link', { name: 'Назад' }).getAttribute('href')).toBe('/application');
    });
});
