import { SUBMISSION_STATUSES } from '../../constants/submissionStatuses'
import { Badge } from '../Badge/Badge'

/** Статус здачі. Невідомий статус показується як є, сірим, а не зникає. */
export function StatusPill({ late = false, status }) {
  const known = SUBMISSION_STATUSES[status]

  return (
    <Badge color={known?.color} dot>
      {known?.label ?? status}
      {late && ' · із запізненням'}
    </Badge>
  )
}
