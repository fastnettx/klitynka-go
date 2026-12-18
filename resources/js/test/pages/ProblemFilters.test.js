import { describe, expect, it } from 'vite-plus/test';
import {
    filtersFromProps,
    filtersToParams,
    hasActiveFilters,
    nextParams,
    problemsUrl,
} from '@/pages/Problems/partials/problemFilters';

describe('problemFilters', () => {
    it('читає фільтри з props і будує з них адресу', () => {
        const filters = filtersFromProps(
            { search: 'кут', subject: 'geometry', answer_type: '', difficulty: 3, tags: ['кути'], archived: true },
            2,
        );

        expect(filters).toEqual({
            search: 'кут',
            subject: 'geometry',
            answer_type: '',
            difficulty: '3',
            tag: 'кути',
            archived: true,
            page: 2,
        });
        expect(filtersToParams(filters).toString()).toBe(
            new URLSearchParams('search=кут&subject=geometry&difficulty=3&tag=кути&archived=1&page=2').toString(),
        );
    });

    it('без фільтрів — активні задачі, перша сторінка, без тегів', () => {
        const filters = filtersFromProps({ search: '', subject: '', answer_type: '', tags: [], archived: false }, 1);

        expect(filters.archived).toBe(false);
        expect(filters.page).toBe(1);
        expect(filters.difficulty).toBe('');
        expect(filters.tag).toBe('');
        expect(problemsUrl(filtersToParams(filters))).toBe('/problems');
        expect(hasActiveFilters(filters)).toBe(false);
    });

    it('зміна фільтра повертає на першу сторінку, порожнє значення прибирає параметр', () => {
        const params = new URLSearchParams('subject=algebra&page=3');

        expect(nextParams(params, 'difficulty', '2').toString()).toBe('subject=algebra&difficulty=2');
        expect(nextParams(params, 'subject', '').toString()).toBe('');
        expect(nextParams(params, 'page', 4).toString()).toBe('subject=algebra&page=4');
        expect(nextParams(params, 'archived', true).get('archived')).toBe('1');
        expect(nextParams(new URLSearchParams('archived=1'), 'archived', false).toString()).toBe('');
    });

    it('архів сам по собі не вважається фільтром', () => {
        expect(hasActiveFilters(filtersFromProps({ archived: true, tags: [] }))).toBe(false);
        expect(hasActiveFilters(filtersFromProps({ archived: false, tags: ['кути'] }))).toBe(true);
    });
});
