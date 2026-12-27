import { formatNumber, OPTION_LETTERS } from '../../constants/problems'
import { Icon } from '../Icon/Icon'
import { MatchingPairs } from '../MatchingTexts/MatchingTexts'
import { MathText } from '../MathText/MathText'
import './ProblemAnswer.css'

function Options({ correct, options }) {
  const isCorrect = (index) => (Array.isArray(correct) ? correct.includes(index) : correct === index)

  return (
    <ol className="problem-answer-options">
      {options.map((option, index) => (
        <li className={isCorrect(index) ? 'is-correct' : undefined} key={index}>
          <span className="problem-answer-letter">{OPTION_LETTERS[index]}</span>
          <MathText inline>{option}</MathText>
          {isCorrect(index) && (
            <span className="problem-answer-mark">
              <Icon name="check" size={16} />
              правильна
            </span>
          )}
        </li>
      ))}
    </ol>
  )
}

/**
 * Правильна відповідь задачі — для викладача. Колір не єдиний знак: поруч із
 * правильним варіантом стоїть галочка й слово «правильна».
 */
export function ProblemAnswer({ spec = {}, type }) {
  switch (type) {
    case 'number':
      return (
        <p className="problem-answer">
          <strong>{formatNumber(spec.value)}</strong>
          {Number(spec.tolerance) > 0 && <span> (допустима похибка {formatNumber(spec.tolerance)})</span>}
        </p>
      )
    case 'expression':
      return (
        <p className="problem-answer">
          <MathText inline>{`$${spec.value ?? ''}$`}</MathText>
        </p>
      )
    case 'matching':
      return <MatchingPairs options={spec.options ?? []} value={spec.correct ?? []} />
    case 'choice':
    case 'multi_choice':
      return <Options correct={spec.correct} options={spec.options ?? []} />
    case 'text':
      return spec.sample ? (
        <MathText className="problem-answer">{spec.sample}</MathText>
      ) : (
        <p className="problem-answer problem-answer--muted">Розгорнута відповідь, перевіряєте ви.</p>
      )
    default:
      return <p className="problem-answer problem-answer--muted">Учень завантажує файл, перевіряєте ви.</p>
  }
}
