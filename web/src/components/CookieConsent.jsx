import { useEffect, useState } from 'react';
import { useApp } from '../contexts/AppContext';
import {
  CONSENT_ACCEPTED,
  CONSENT_DECLINED,
  applyCookieConsent,
  getCookieConsent,
  hasConsentDecision,
  setCookieConsent,
} from '../services/consent';

function readDecisionMade() {
  try {
    // Probe storage access; safe wrappers would hide access errors and show a banner we cannot persist.
    localStorage.getItem('cookie-consent');
    return hasConsentDecision();
  } catch {
    return true;
  }
}

export default function CookieConsent() {
  const { t } = useApp();
  const [visible, setVisible] = useState(false);
  const [decisionMade] = useState(readDecisionMade);

  useEffect(() => {
    const value = getCookieConsent();
    if (!decisionMade) {
      setVisible(true);
      return;
    }
    if (value === CONSENT_DECLINED) {
      applyCookieConsent(CONSENT_DECLINED);
    }
  }, [decisionMade]);

  const handleAccept = () => {
    setCookieConsent(CONSENT_ACCEPTED);
    applyCookieConsent(CONSENT_ACCEPTED);
    setVisible(false);
  };

  const handleDecline = () => {
    setCookieConsent(CONSENT_DECLINED);
    applyCookieConsent(CONSENT_DECLINED);
    setVisible(false);
  };

  if (!visible) return null;

  return (
    <dialog open className='cookie-consent' aria-label={t('Согласие на cookie', 'Cookie consent')}>
      <div className='cookie-consent-body'>
        <p>
          {t(
            'Мы используем файлы cookie и локальное хранилище браузера для работы сервиса и сохранения ваших настроек. Продолжая использовать FitPulse, вы соглашаетесь с нашей ',
            'We use cookies and browser local storage to operate the service and save your settings. By continuing to use FitPulse, you agree to our '
          )}
          <a
            className='legal-link'
            href='/privacy'
            target='_blank'
            rel='noreferrer'
          >
            {t('Политикой конфиденциальности', 'Privacy Policy')}.
          </a>
        </p>
        <p className='cookie-consent-note'>
          {t(
            'При отклонении необязательные данные браузера (локальные настройки/кэш) удаляются; необходимые cookies авторизации могут использоваться для входа в аккаунт.',
            'If you decline, optional browser data (local settings/cache) is removed; essential authentication cookies may still be used to sign you in.'
          )}
        </p>
        <div className='cookie-consent-actions'>
          <button type='button' className='primary' onClick={handleAccept}>
            {t('Принять', 'Accept')}
          </button>
          <button type='button' className='secondary' onClick={handleDecline}>
            {t('Отклонить', 'Decline')}
          </button>
        </div>
      </div>
    </dialog>
  );
}
