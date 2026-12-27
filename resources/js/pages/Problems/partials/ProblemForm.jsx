import { useForm } from '@inertiajs/react';
import { useRef, useState } from 'react';
import { Alert } from '@/components/Alert/Alert';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Input } from '@/components/Input/Input';
import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { MathText } from '@/components/MathText/MathText';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { Select } from '@/components/Select/Select';
import { Textarea } from '@/components/Textarea/Textarea';
import { ANSWER_TYPES, DIFFICULTIES, OPTION_LETTERS, PROBLEM_LIMITS } from '@/constants/problems';
import { SUBJECTS } from '@/constants/subjects';
import { FALLBACK_MESSAGE, translateFormErrors } from '@/i18n/errors.uk';
import { AnswerSpecFields } from './AnswerSpecFields';
import { FiguresField } from './FiguresField';
import { FormulaDialog } from './FormulaDialog';
import { formToPayload, PROBLEM_FIELDS, problemToForm } from './problemPayload';
import { TagsField } from './TagsField';

const SUBJECT_OPTIONS = SUBJECTS.map((subject) => ({ value: subject.id, label: subject.label }));
const DIFFICULTY_OPTIONS = [
    { value: '', label: 'Не вказано' },
    ...DIFFICULTIES.map((item) => ({ ...item, value: String(item.value) })),
];
const ANSWER_TYPE_OPTIONS = ANSWER_TYPES.map(({ label, value }) => ({ label, value }));
const ANSWER_FIELDS = PROBLEM_FIELDS.filter((field) => field.startsWith('answer_spec.'));

const isTagKey = (key) => key === 'tags' || key.startsWith('tags.');
/** Помилка під ключем, якого форма не показує (`answer_spec` для виданої задачі тощо). */
const isHiddenKey = (key) => !PROBLEM_FIELDS.includes(key) && !isTagKey(key);

/** Як побачить учень: умова, малюнки, а для вибору — самі варіанти без позначок. */
function Preview({ answer, figures, statement, type }) {
    const options =
        type === 'choice' || type === 'multi_choice' ? answer.options.filter((option) => option.trim() !== '') : [];

    return (
        <Card aria-label="Попередній перегляд" as="aside" className="problem-preview">
            <h2 className="problem-editor-heading">Як побачить учень</h2>

            {statement.trim() ? (
                <ProblemStatement figures={figures} statement={statement} />
            ) : (
                <p className="field-hint">Тут зʼявиться умова з формулами.</p>
            )}

            {type === 'matching' && <MatchingTexts options={answer.options} rows={answer.rows} />}

            {options.length > 0 && (
                <ol className="problem-preview-options">
                    {options.map((option, index) => (
                        <li key={index}>
                            <span className="problem-option-letter">{OPTION_LETTERS[index]}</span>
                            <MathText inline>{option}</MathText>
                        </li>
                    ))}
                </ol>
            )}
        </Card>
    );
}

/**
 * Форма задачі з живим переглядом. Помилки сервера (Inertia `errors`, ключ —
 * поле, як `answer_spec.value`) стоять під полями; поле, яке змінили, свою
 * помилку прибирає.
 */
export function ProblemForm({
    answerLocked = false,
    figureHandlers,
    figures,
    initialForm,
    problemId,
    submitLabel,
    tagSuggestions,
}) {
    const form = useForm(initialForm);
    const [formulaAt, setFormulaAt] = useState(null);
    const statementRef = useRef(null);
    const statementSelectionRef = useRef(null);
    const isSaving = form.processing;
    const data = form.data;
    const errors = translateFormErrors(form.errors);

    // Поле змінили — прибираємо його помилку й загальне повідомлення під формою.
    const clearErrors = (matches) => {
        const keys = Object.keys(form.errors).filter((key) => matches(key) || isHiddenKey(key));

        if (keys.length > 0) {
            form.clearErrors(...keys);
        }
    };

    const setField = (name, value) => {
        form.setData(name, value);
        clearErrors((key) => key === name);
    };

    const handleChange = (event) => setField(event.target.name, event.target.value);

    const handleAnswerChange = (answer) => {
        form.setData('answers', { ...data.answers, [data.answer_type]: answer });
        clearErrors((key) => ANSWER_FIELDS.includes(key));
    };

    const handleTagsChange = (tags) => {
        form.setData('tags', tags);
        clearErrors(isTagKey);
    };

    // Куди вставити формулу: туди, де людина востаннє ставила курсор. Якщо в
    // полі ще не клацали — у кінець, а не на початок (там курсор за замовчуванням).
    // Запамʼятовуємо до відкриття діалогу: фокус піде в поле формули.
    const openFormula = () => {
        const end = data.statement.length;

        setFormulaAt(statementSelectionRef.current ?? [end, end]);
    };

    const handleStatementSelect = (event) => {
        statementSelectionRef.current = [event.target.selectionStart, event.target.selectionEnd];
    };

    const insertFormula = (latex, isBlock) => {
        const [start, end] = formulaAt;
        const snippet = isBlock ? `\n$$\n${latex}\n$$\n` : `$${latex}$`;
        const cursor = start + snippet.length;

        setField('statement', data.statement.slice(0, start) + snippet + data.statement.slice(end));
        setFormulaAt(null);
        statementSelectionRef.current = [cursor, cursor];

        requestAnimationFrame(() => {
            statementRef.current?.focus();
            statementRef.current?.setSelectionRange(cursor, cursor);
        });
    };

    const handleSubmit = (event) => {
        event.preventDefault();
        form.transform(formToPayload);

        if (problemId) {
            // Сервер нормалізує теги й відповідь (обрізає, прибирає повтори, «− 3 / 4» → «-3/4»):
            // після збереження форма показує збережене, а не введене.
            form.put(`/problems/${problemId}`, {
                preserveScroll: true,
                onSuccess: (page) => {
                    if (page.props.problem) {
                        const saved = problemToForm(page.props.problem);
                        form.setData(saved);
                        form.setDefaults(saved);
                    }
                },
            });
        } else {
            // Сервер відкриє нову задачу на редагування — там уже можна додати малюнки.
            form.post('/problems');
        }
    };

    const tagError = errors.tags ?? Object.entries(errors).find(([key]) => isTagKey(key))?.[1];
    const answerHint = ANSWER_TYPES.find((type) => type.value === data.answer_type)?.hint;
    const hasFieldErrors = PROBLEM_FIELDS.some((field) => errors[field]) || Boolean(tagError);
    const hiddenKey = Object.keys(errors).find(isHiddenKey);
    const message = hasFieldErrors
        ? 'Перевірте поля, позначені червоним.'
        : hiddenKey
          ? errors[hiddenKey] || FALLBACK_MESSAGE
          : '';

    return (
        <div className="problem-editor">
            <form className="problem-editor-form" noValidate onSubmit={handleSubmit}>
                <Card as="section">
                    <div className="form-stack">
                        <h2 className="problem-editor-heading">Умова</h2>

                        <Input
                            disabled={isSaving}
                            error={errors.title}
                            hint="Необовʼязково — щоб легше знайти в банку."
                            label="Коротка назва"
                            maxLength={PROBLEM_LIMITS.title}
                            name="title"
                            onChange={handleChange}
                            value={data.title}
                        />

                        <div className="problem-statement-field">
                            <Textarea
                                disabled={isSaving}
                                error={errors.statement}
                                hint="Формула в рядку — між $…$, наприклад $\frac{3}{4}$. Окремим рядком — між $$…$$."
                                label="Текст умови"
                                maxLength={PROBLEM_LIMITS.text}
                                name="statement"
                                onChange={handleChange}
                                onSelect={handleStatementSelect}
                                ref={statementRef}
                                rows={6}
                                value={data.statement}
                            />
                            <Button disabled={isSaving} icon="sigma" onClick={openFormula} size="sm">
                                Вставити формулу
                            </Button>
                        </div>

                        <div className="problem-figures-field">
                            <span className="field-label">Малюнки</span>
                            <FiguresField
                                disabled={isSaving}
                                figures={figures}
                                onDelete={figureHandlers.onDelete}
                                onUpload={figureHandlers.onUpload}
                                problemId={problemId}
                            />
                        </div>
                    </div>
                </Card>

                <Card as="section">
                    <div className="form-stack">
                        <h2 className="problem-editor-heading">Відповідь</h2>

                        {answerLocked && (
                            <Alert>
                                Задача вже є у виданому завданні або в тесті НМТ, тож тип і правильну відповідь змінити
                                не можна — інакше оцінки учнів перестануть збігатися. Умову й розвʼязок виправити можна.
                                Щоб змінити відповідь, дублюйте задачу в банку й редагуйте копію.
                            </Alert>
                        )}

                        <Select
                            disabled={isSaving || answerLocked}
                            error={errors.answer_type}
                            hint={answerHint}
                            label="Тип відповіді"
                            name="answer_type"
                            onChange={handleChange}
                            options={ANSWER_TYPE_OPTIONS}
                            value={data.answer_type}
                        />

                        <AnswerSpecFields
                            answer={data.answers[data.answer_type]}
                            disabled={isSaving || answerLocked}
                            errors={errors}
                            onChange={handleAnswerChange}
                            type={data.answer_type}
                        />

                        <Textarea
                            disabled={isSaving}
                            error={errors.solution}
                            hint="Необовʼязково. Учні його не бачать."
                            label="Розвʼязок для викладача"
                            maxLength={PROBLEM_LIMITS.text}
                            name="solution"
                            onChange={handleChange}
                            rows={4}
                            value={data.solution}
                        />
                    </div>
                </Card>

                <Card as="section">
                    <div className="form-stack">
                        <h2 className="problem-editor-heading">Для банку</h2>

                        <div className="answer-grid">
                            <Select
                                disabled={isSaving}
                                error={errors.subject}
                                label="Предмет"
                                name="subject"
                                onChange={handleChange}
                                options={SUBJECT_OPTIONS}
                                value={data.subject}
                            />
                            <Select
                                disabled={isSaving}
                                error={errors.difficulty}
                                label="Складність"
                                name="difficulty"
                                onChange={handleChange}
                                options={DIFFICULTY_OPTIONS}
                                value={data.difficulty}
                            />
                            <Input
                                disabled={isSaving}
                                error={errors.default_points}
                                hint="Від 1 до 100. У завданні можна змінити."
                                inputMode="numeric"
                                label="Бали за замовчуванням"
                                max={PROBLEM_LIMITS.points}
                                min={1}
                                name="default_points"
                                onChange={handleChange}
                                type="number"
                                value={data.default_points}
                            />
                        </div>

                        <TagsField
                            disabled={isSaving}
                            error={tagError}
                            onChange={handleTagsChange}
                            suggestions={tagSuggestions}
                            tags={data.tags}
                        />
                    </div>
                </Card>

                {message && <Alert tone="error">{message}</Alert>}

                <div className="form-actions">
                    <Button disabled={isSaving} to="/problems">
                        Скасувати
                    </Button>
                    <Button loading={isSaving} loadingText="Зберігаємо…" type="submit" variant="primary">
                        {submitLabel}
                    </Button>
                </div>
            </form>

            <Preview
                answer={data.answers[data.answer_type]}
                figures={figures}
                statement={data.statement}
                type={data.answer_type}
            />

            {formulaAt && <FormulaDialog onClose={() => setFormulaAt(null)} onInsert={insertFormula} />}
        </div>
    );
}
