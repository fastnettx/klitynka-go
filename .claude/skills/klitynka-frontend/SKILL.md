---
name: klitynka-frontend
description: Використовуй, коли додаєш або змінюєш будь-що в resources/js, resources/css чи resources/views — сторінку Inertia, макет, компонент, форму, стилі, тексти інтерфейсу чи тести. Конвенції фронтенду «Клітинки» (Inertia v3 + React 19, JSX без TypeScript, CSS-токени без Tailwind) — дані з props, форми через useForm, дизайн-система з PHP-версії, тексти українською на «ви», перевірка на 375px.
---

# Фронтенд «Клітинки» на Inertia

Inertia v3 (`@inertiajs/react`), React 19, Vite+ (`vp`). **Лише JavaScript і JSX** —
TypeScript і Tailwind зі стартового набору прибрано свідомо (G0): дизайн-система й
компоненти переносяться з PHP-версії (`../workshop/frontend/src`) майже без змін.

> Скіл фреймворка `inertia-frontend` написаний під TypeScript і Tailwind. Бери з
> нього лише API Inertia (`useForm`, `router`, `<Link>`, shared props, `Head`), а
> мову, стилі й структуру — з цього скіла.

Що будуємо: `docs/TUTORING_PLAN.md` (екрани, бренд). Порядок і стан:
`docs/IMPLEMENTATION_PLAN.md`. Перш ніж робити сторінку, відкрий її PHP-відповідник
(`../workshop/frontend/src/pages/…Page` і `…View`) — вигляд і тексти мають збігтися.

## Як тепер приходять дані

У PHP-версії сторінка сама ходила в API (`services/*.js`, `apiClient`, `useEffect`).
Тут **сервер передає дані в props**, а дії — це форми й візити Inertia:

| Було (SPA) | Стає (Inertia) |
|---|---|
| `XxxPage` вантажить, `XxxView` малює | сторінка отримує props від `inertia.Render`; великий екран можна й далі ділити на сторінку і `View`-компонент для читабельності |
| `services/*Service.js` + `apiClient` | `useForm` (`form.post/put/delete`) або `router.post/visit` |
| react-router, `<NavLink>` | маршрути в `routes/web.go`, посилання `<Link href>` з `@inertiajs/react` |
| `useAuth()` | `usePage().props.auth.user` (shared props із `bootstrap/app.go`) |
| `Toast` після відповіді API | флеш `status` у shared props → `Alert`/`Toast` |
| стани «завантаження / помилка» запиту | дані вже є під час рендеру; лишаються «порожньо» і прогрес форми (`form.processing`) |

`fetch` у компонентах не викликаємо. Файли — `form.post(url, { forceFormData: true })`,
`Content-Type` вручну не задаємо. Шляхи й назви полів звіряй із `routes/web.go` і
структурою вводу в обробнику.

## Структура

| Що | Де |
|---|---|
| Сторінка (назва з `inertia.Render`) | `resources/js/pages/<Розділ>/<Назва>.jsx`, `export default` |
| Макет | `resources/js/layouts/` (`AuthCard`; `AppLayout`, гостьовий і адмінський — з G1) |
| Компонент | `resources/js/components/<Назва>/<Назва>.jsx` + CSS поруч |
| Чиста логіка | `resources/js/utils/` + тест поруч (з G1) |
| Токени, скидання | `resources/css/app.css` |
| HTML-оболонка | `resources/views/app.html` (`lang="uk"`) |

Імпорти — через аліас `@/…` (`@/components/Button/Button`). CSS лежить поруч із
компонентом; глобальне — тільки токени й скидання в `app.css`.

## Дизайн-система

Бренд — «Клітинка»: зошит у клітинку, чорнильний синій, червона ручка викладача.
Шрифт Manrope (`@fontsource-variable/manrope`).

**Токени.** Кольори, відступи, радіуси, тіні, розміри шрифту — тільки CSS-змінні з
`app.css`. Жодних `#hex`, `rgb()` чи «магічних» пікселів у компонентах. Бракує
токена — додай токен. Групи: поверхні й текст (`--bg`, `--surface`, `--text`,
`--text-h`, `--muted`, `--border`), бренд (`--accent`, `--pen`), предмети
(`--subject-*`), статуси здачі (`--status-*`), рівні оцінки (`--level-*`), шкали
(`--space-1..8`, `--radius-*`, `--text-xs..3xl`, `--shadow-1..3`).

Статус і оцінка мають однаковий колір на всіх екранах. Колір ніколи не єдиний носій
змісту: поруч є текст або іконка.

**Темна тема** — на тих самих токенах (`prefers-color-scheme`). Кожну зміну стилів
перевіряй в обох темах.

**Компоненти.** Уже перенесено: `Alert`, `Button` (із `to` — це `<Link>` Inertia),
`Card`, `Field`, `Icon`, `Input`, `Logo`. Решта (`Modal`, `Toast`, `Badge`,
`StatusPill`, `GradeBadge`, `Select`, `Tabs`, `EmptyState`, `PageHeader`…) — переносимо
з `../workshop/frontend/src/components/` **без змін**, коли знадобляться; міняємо
лише навігацію (`react-router` → `@inertiajs/react`). Власну кнопку чи модалку на
сторінці не пишемо; бракує варіанта — додай його в компонент і на вітрину `/dev/ui`
(з G1).

**Оцінка** — лише через `GradeBadge`: `14/18 · 78% · 9 (достатній)`. Обчислює сервер,
фронт оцінку не рахує.

**Формули** — тільки `MathText` (KaTeX) для показу й `MathInput` (MathLive) для вводу
(G4). Умову задачі не вставляємо як HTML: лише Markdown без сирого HTML.

**Мобільна версія.** Учні працюють з телефона: кожна сторінка на 375px без
горизонтального скролу, зони натискання не менші за 44px.

**Доступність.** Усе досяжне з клавіатури, фокус видно, у полів є `label` (через
`Field`/`Input`), у кнопок-іконок — `aria-label`, модалка тримає фокус і закривається
по Esc.

## Форми

```jsx
const form = useForm({ name: '' });
form.post('/courses', { onSuccess: () => form.reset() });
<Input error={form.errors.name} label="Назва курсу" value={form.data.name}
       onChange={(e) => form.setData('name', e.target.value)} />
<Button loading={form.processing} type="submit">Створити курс</Button>
```

Помилки приходять у `form.errors` з ключем поля — і правила валідації, і бізнес-
помилки (`web.Invalid`). Сервер віддає англійські коди та тексти; фронт перекладає їх
словником `errors.uk.js` (з G1, перенести з PHP-версії). Нове повідомлення на сервері —
новий рядок у словнику. Англійський текст на екрані — помилка.

## Ролі

Інтерфейс не показує того, що сервер однаково заборонить: роль і права — із shared
props `auth`. Це зручність, а не захист. Учень ніколи не бачить імен, оцінок чи
списку однокласників — таких даних не має бути навіть у props.

## Тексти

- Українською, на «ви», коротко, без канцеляриту.
- Назви: **курс**, **тема**, **група**, **завдання**, **задача**, **здача**,
  **оцінка**. Слова «проєкт», «етап», «картка», «тікет» в інтерфейсі не вживаються.
- Кнопка називає дію: «Видати завдання», «Здати», «Повернути на доопрацювання».
  Та сама дія називається однаково всюди.
- Помилка каже, що сталося і що робити. Без «Упс».
- Дати: `5 грудня`, `до 18:00`, `вчора`. Числа з комою: `0,75`.
- Заголовок вкладки — `<Head title="…" />` на кожній сторінці.

## Залежності

Нова залежність — лише коли без неї не обійтися, з поясненням у коміті. Дозволені за
планом: `katex`, `mathlive`, `react-markdown`, `remark-math`, `rehype-katex`,
`recharts`, `@dnd-kit/*`, `vitest`, `@testing-library/react`, `jsdom`.
TypeScript і Tailwind не повертаємо.

## Тести

- Сторінки перевіряє сервер: `AssertInertia("Сторінка")` і `AssertProp` у
  `go test` (скіл `klitynka-backend`).
- Компоненти й чиста логіка — Vitest (переноситься з PHP-версії в G1): `*.test.jsx` з
  `@testing-library/react`, перший рядок `// @vitest-environment jsdom`. Перевіряй
  поведінку очима користувача (роль, текст), а не внутрішній стан.

## Перед тим як сказати «готово»

1. `npm run check` — зелено (форматування й лінт, попередження = помилка).
2. `npm run build` — якщо мінялись сторінки, залежності чи збірка.
3. Змінився конфіг Vite — перезапусти `laravel dev`, інакше він працює зі старим.
4. Сторінку переглянуто в браузері: світла й темна теми, 375px, клавіатура (скіл
   `klitynka-verify`).
5. Крок відмічено `[x]` у `docs/IMPLEMENTATION_PLAN.md`.
