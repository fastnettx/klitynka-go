import { useState } from 'react';
import { Card } from '@/components/Card/Card';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { MatchingTexts } from '@/components/MatchingTexts/MatchingTexts';
import { MathText } from '@/components/MathText/MathText';
import { ProblemAnswer } from '@/components/ProblemAnswer/ProblemAnswer';
import { ProblemStatement } from '@/components/ProblemStatement/ProblemStatement';
import { AnswerDisplay } from '@/pages/Submissions/partials/AnswerDisplay';
import { AnswerResult } from '@/pages/Submissions/partials/AnswerResult';
import { formatNumber } from '@/utils/grading';
import { plural } from '@/utils/plural';

function ResultProblem({ figures, number, problem }) {
    const id = `nmt-problem-${problem.problem_id}`;

    return (
        <Card aria-labelledby={id} as="article" className="nmt-problem">
            <header className="nmt-problem-header">
                <h3 id={id}>Задача {number}</h3>
                <span className="nmt-muted">
                    {formatNumber(problem.earned)} з {plural(problem.points, 'бала', 'балів', 'балів')}
                </span>
            </header>
            {problem.topic_name && <p className="nmt-muted">Тема: {problem.topic_name}</p>}

            <ProblemStatement figures={figures} statement={problem.statement} />
            {problem.answer_type === 'matching' && (
                <MatchingTexts options={problem.options ?? []} rows={problem.rows ?? []} />
            )}

            <div className="submission-answer">
                <p className="field-label">Ваша відповідь</p>
                <AnswerDisplay problem={problem} value={problem.value} />
                <AnswerResult result={problem.result} />
            </div>
            <div className="submission-correct">
                <p className="field-label">Правильна відповідь</p>
                <ProblemAnswer spec={problem.correct_answer} type={problem.answer_type} />
            </div>
            {problem.solution && (
                <div className="nmt-solution">
                    <p className="field-label">Розвʼязок</p>
                    <MathText>{problem.solution}</MathText>
                </div>
            )}
        </Card>
    );
}

/** Розбір: спершу лише помилки — по них і прийшли; решту відкриває прапорець. */
export function ResultProblems({ figures, problems }) {
    const mistakes = problems.filter((problem) => problem.result !== 'correct').length;
    const [onlyMistakes, setOnlyMistakes] = useState(mistakes > 0);

    return (
        <section aria-labelledby="nmt-problems" className="nmt-year">
            <h2 id="nmt-problems">Розбір задач</h2>
            {mistakes === 0 ? (
                <p className="nmt-muted">Усі відповіді правильні.</p>
            ) : (
                <Checkbox
                    checked={onlyMistakes}
                    hint={`Помилок і пропусків: ${mistakes} з ${problems.length}.`}
                    label="Лише помилки"
                    onChange={(event) => setOnlyMistakes(event.target.checked)}
                />
            )}
            {problems.map(
                (problem, index) =>
                    (!onlyMistakes || problem.result !== 'correct') && (
                        <ResultProblem
                            figures={figures[problem.problem_id]}
                            key={problem.problem_id}
                            number={index + 1}
                            problem={problem}
                        />
                    ),
            )}
        </section>
    );
}
