/**
 * Причини, з якими бекенд повертає з Google на `/auth/callback?error=…`
 * чи `/profile?error=…`. Значення — `App\Enums\GoogleAuthError` на бекенді.
 */
export const GOOGLE_AUTH_ERRORS = {
    google_not_configured: 'Вхід через Google ще не налаштовано. Увійдіть поштою й паролем.',
    google_denied: 'Ви скасували вхід через Google.',
    google_state: 'Посилання для входу застаріло. Спробуйте ще раз.',
    google_failed: 'Google не відповів. Спробуйте ще раз за хвилину.',
    google_email_unverified:
        'Google не підтверджує цю пошту. Оберіть інший акаунт Google або увійдіть поштою й паролем.',
    google_taken: 'Цей акаунт Google уже привʼязаний до іншого користувача.',
    google_already_linked: 'До вашого акаунта вже привʼязаний інший Google. Спершу відвʼяжіть його.',
    account_inactive: 'Цей акаунт вимкнено. Зверніться до адміністратора.',
};

export function googleAuthErrorMessage(code) {
    return GOOGLE_AUTH_ERRORS[code] ?? 'Не вдалося увійти через Google. Спробуйте ще раз.';
}
