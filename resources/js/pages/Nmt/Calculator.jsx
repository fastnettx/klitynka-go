import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { Input } from '@/components/Input/Input';
import { PageHeader } from '@/components/PageHeader/PageHeader';
import { Select } from '@/components/Select/Select';
import { NMT_ELECTIVES, toOptions } from '@/constants/nmt';
import { competitiveScore, COURSES_MAX, parseScore, SCORE_MAX, SCORE_MIN } from '@/utils/competitiveScore';
import { NmtLayout } from './partials/NmtLayout';

const decimal = (value, digits = 3) => value.toLocaleString('uk-UA', { maximumFractionDigits: digits });
const weight = (value) => `Коефіцієнт ${decimal(value)}`;

/** Помилка — лише в заповненому полі: порожнє просто ще не дописали. */
function rangeError(text, min, max) {
    const value = parseScore(text);

    return text.trim() !== '' && (value === null || value < min || value > max) ? `Від ${min} до ${max}.` : undefined;
}

/**
 * Калькулятор конкурсного бала (`/nmt/calculator`). Рахує браузер: введене нікуди не
 * надсилається. Коефіцієнти, рік і джерело — з адмінки.
 */
export default function Calculator({ source, specialties, support_factor: supportFactor, year }) {
    const [index, setIndex] = useState('');
    const [elective, setElective] = useState('foreign');
    const [texts, setTexts] = useState({ ukrainian: '', math: '', history: '', elective: '', creative: '' });
    const [courses, setCourses] = useState('');
    const [priority, setPriority] = useState(false);

    const specialty = index === '' ? null : specialties[Number(index)];
    const supported = Boolean(specialty?.supported);
    const extra = supported && courses.trim() !== '' ? parseScore(courses) : 0;
    const factor = supported && priority ? supportFactor : 1;
    const result =
        specialty &&
        competitiveScore({
            courses: extra,
            elective,
            factor,
            scores: Object.fromEntries(Object.entries(texts).map(([key, text]) => [key, parseScore(text)])),
            specialty,
        });

    const scoreField = (key, label, hint) => (
        <Input
            autoComplete="off"
            error={rangeError(texts[key], SCORE_MIN, SCORE_MAX)}
            hint={hint}
            inputMode="decimal"
            label={label}
            onChange={(event) => setTexts((current) => ({ ...current, [key]: event.target.value }))}
            value={texts[key]}
        />
    );

    return (
        <NmtLayout>
            <div className="nmt-page nmt-page--narrow">
                <PageHeader
                    back={{ label: 'Підготовка до НМТ', to: '/nmt' }}
                    description={`Оберіть спеціальність і введіть бали НМТ — порахуємо за правилами прийому ${year} року. Введене нікуди не надсилається.`}
                    title="Калькулятор конкурсного бала"
                />

                <Card as="section" aria-label="Дані для розрахунку">
                    <div className="nmt-calculator">
                        <div className="nmt-calculator-wide">
                            <Select
                                label="Спеціальність"
                                onChange={(event) => setIndex(event.target.value)}
                                value={index}
                            >
                                <option value="">Оберіть спеціальність</option>
                                {specialties.map((item, position) => (
                                    // Код може повторюватися: G4 має різні коефіцієнти за спеціалізаціями.
                                    <option key={position} value={position}>
                                        {item.code} {item.name}
                                    </option>
                                ))}
                            </Select>
                        </div>
                        {scoreField('ukrainian', 'Українська мова', specialty && weight(specialty.ukrainian))}
                        {scoreField('math', 'Математика', specialty && weight(specialty.math))}
                        {scoreField('history', 'Історія України', specialty && weight(specialty.history))}
                        <Select
                            label="Предмет на вибір"
                            onChange={(event) => setElective(event.target.value)}
                            options={toOptions(NMT_ELECTIVES)}
                            value={elective}
                        />
                        {scoreField(
                            'elective',
                            `Бал: ${NMT_ELECTIVES[elective].toLowerCase()}`,
                            specialty && weight(specialty.electives[elective]),
                        )}
                        {specialty?.creative > 0 &&
                            scoreField('creative', 'Творчий конкурс', weight(specialty.creative))}
                        {supported && (
                            <>
                                <Input
                                    autoComplete="off"
                                    error={rangeError(courses, 0, COURSES_MAX)}
                                    hint="До 10, в окремих випадках до 15. Не були на курсах — лишіть порожнім."
                                    inputMode="decimal"
                                    label="Бали за підготовчі курси закладу"
                                    onChange={(event) => setCourses(event.target.value)}
                                    value={courses}
                                />
                                <div className="nmt-calculator-wide">
                                    <Checkbox
                                        checked={priority}
                                        hint={`Спеціальність має особливу підтримку: для таких заяв бал множиться на ${decimal(supportFactor)}.`}
                                        label="Заява з пріоритетом 1 або 2"
                                        onChange={(event) => setPriority(event.target.checked)}
                                    />
                                </div>
                            </>
                        )}
                    </div>
                </Card>

                <Card as="section" aria-labelledby="nmt-calculator-result">
                    <h2 id="nmt-calculator-result">Конкурсний бал</h2>
                    <div aria-live="polite">
                        {result ? (
                            <>
                                <p className="nmt-calculator-total">
                                    {decimal(result.total)} <span>зі 200</span>
                                </p>
                                <p className="nmt-muted">
                                    Середній зважений бал {decimal(result.average)}
                                    {extra > 0 && ` + ${decimal(extra)} за курси`}
                                    {factor !== 1 && ` × ${decimal(factor)}`}
                                </p>
                            </>
                        ) : (
                            <p className="nmt-muted">
                                {specialty
                                    ? 'Введіть бали з усіх предметів — від 100 до 200.'
                                    : 'Оберіть спеціальність і введіть бали.'}
                            </p>
                        )}
                    </div>
                </Card>

                <section aria-labelledby="nmt-calculator-rules" className="nmt-calculator-rules">
                    <h2 id="nmt-calculator-rules">Як ми рахуємо</h2>
                    <p>
                        Кожен бал множимо на коефіцієнт предмета, суму ділимо на суму коефіцієнтів. Для предмета на
                        вибір у дільник іде середнє між його коефіцієнтом і найбільшим серед предметів на вибір. Більше
                        ніж 200 балів не буває.
                    </p>
                    <p>
                        Це орієнтир, а не офіційний розрахунок: мінімальний бал і перелік конкурсних пропозицій визначає
                        заклад освіти. Бали чемпіонам і призерам змагань тут не враховано.
                    </p>
                    <p className="nmt-muted">
                        Правила прийому {year} року. Джерело: {source}.
                    </p>
                    <p>
                        <Button to="/nmt">Пройти тест НМТ</Button>
                    </p>
                </section>
            </div>
        </NmtLayout>
    );
}
