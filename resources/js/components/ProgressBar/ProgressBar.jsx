import { formatPercent } from '../../utils/grading'
import './ProgressBar.css'

/** Смуга прогресу з підписом і числом поруч — не лише колір і довжина. */
export function ProgressBar({ label, max = 100, showValue = true, tone = 'accent', value }) {
  const safeMax = max > 0 ? max : 1
  const percent = Math.min(Math.max((value / safeMax) * 100, 0), 100)

  return (
    <div className={`progress progress--${tone}`}>
      {(label || showValue) && (
        <div className="progress-header">
          {label && <span>{label}</span>}
          {showValue && <span className="progress-value">{formatPercent(percent)}</span>}
        </div>
      )}
      <div
        aria-label={label}
        aria-valuemax={safeMax}
        aria-valuemin={0}
        aria-valuenow={value}
        className="progress-track"
        role="progressbar"
      >
        <div className="progress-fill" style={{ width: `${percent}%` }} />
      </div>
    </div>
  )
}
