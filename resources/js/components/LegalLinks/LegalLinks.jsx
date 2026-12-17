import { Link } from '@inertiajs/react'
import './LegalLinks.css'

export const TERMS_PATH = '/terms'
export const PRIVACY_PATH = '/privacy'

/** Посилання на «Умови» й «Політику»: підвал публічних сторінок і профіль. */
export function LegalLinks({ className = '' }) {
  return (
    <nav aria-label="Документи" className={`legal-links ${className}`.trim()}>
      <Link href={TERMS_PATH}>Умови користування</Link>
      <Link href={PRIVACY_PATH}>Політика конфіденційності</Link>
    </nav>
  )
}
