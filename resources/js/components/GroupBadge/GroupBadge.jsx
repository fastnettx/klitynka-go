import { groupColor, groupLabel } from '../../constants/groups'
import { Badge } from '../Badge/Badge'

/**
 * Група учня: кольорова крапка й назва, або «Індивідуально» без групи.
 * Колір лише підказка — назва завжди поруч.
 */
export function GroupBadge({ group }) {
  return group ? (
    <Badge color={groupColor(group.color)} dot>
      {groupLabel(group)}
    </Badge>
  ) : (
    <Badge>{groupLabel(group)}</Badge>
  )
}
