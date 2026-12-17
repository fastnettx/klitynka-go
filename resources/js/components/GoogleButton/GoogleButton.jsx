import './GoogleButton.css'

/** Адреса, з якої сервер веде на сторінку згоди Google. */
export const GOOGLE_REDIRECT_PATH = '/auth/google/redirect'

/**
 * «Продовжити з Google» і роздільник «або поштою» над формою. Це звичайне
 * посилання з повним переходом браузера, а не візит Inertia: сервер відповідає
 * редіректом на сайт Google, а XHR туди не піде. Повертається Google на
 * `/auth/google/callback`, а помилку сервер кладе у флеш `google_error`.
 */
export function GoogleButton({ children = 'Продовжити з Google' }) {
  return (
    <div className="google-button">
      <a className="button button--secondary button--md button--block" href={GOOGLE_REDIRECT_PATH}>
        <span>
          <span aria-hidden="true" className="google-button-mark">
            G
          </span>
          {children}
        </span>
      </a>
      <p aria-hidden="true" className="google-button-divider">
        <span>або поштою</span>
      </p>
    </div>
  )
}
