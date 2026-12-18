import { MathText } from '../MathText/MathText'
import './ProblemStatement.css'

/**
 * Умова задачі так, як її бачить учень: текст із формулами й малюнки під ним.
 * Малюнок відкривається в новій вкладці — на телефоні так його можна збільшити.
 */
export function ProblemStatement({ figures = [], statement }) {
  return (
    <div className="problem-statement">
      <MathText>{statement}</MathText>

      {figures.length > 0 && (
        <ul className="problem-figures" aria-label="Малюнки до задачі">
          {figures.map((figure, index) => (
            <li key={figure.id}>
              {figure.url ? (
                <a href={figure.url} rel="noopener noreferrer" target="_blank">
                  <img alt={`Малюнок ${index + 1}`} loading="lazy" src={figure.url} />
                </a>
              ) : (
                <span className="problem-figure-missing">Малюнок {index + 1} зараз недоступний</span>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
