import { Skeleton, SkeletonGroup } from '../Skeleton/Skeleton'
import './PageSkeleton.css'

/** Поки вантажиться код сторінки: форма сторінки замість порожнього екрана. */
export function PageSkeleton() {
  return (
    <div className="page-skeleton">
      <SkeletonGroup>
        <Skeleton height="var(--space-8)" variant="block" width="40%" />
        <Skeleton lines={4} />
        <Skeleton height="calc(var(--space-8) * 4)" variant="block" />
      </SkeletonGroup>
    </div>
  )
}
