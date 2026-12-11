import { useState } from 'react';
import { useApp } from '../contexts/AppContext';

export default function TwoFASetup() {
  const { state, confirm2FA, t } = useApp();
  const setup = state?.twoFactorSetup || {};
  const secret = setup.secret || '';
  const qrCodeBase64 = setup.qrCodeBase64 || '';
  const qrCodeUrl = setup.qrCodeUrl || '';
  const backupCodes = setup.backupCodes || [];
  const [passcode, setPasscode] = useState('');
  const [loading, setLoading] = useState(false);

  const start = async () => {
    setLoading(true);
    await confirm2FA(passcode, secret, backupCodes);
    setLoading(false);
  };

  return (
    <section className='twofa'>
      <div className='panel'>
        <div className='panel-head'>
          <div className='panel-title'>{t('Настройка 2FA', 'Setup 2FA')}</div>
          <div className='panel-sub'>
            {t('Сканируйте QR-код и введите код', 'Scan QR and enter code')}
          </div>
        </div>
        <div className='panel-body'>
          {qrCodeBase64 && (
            <img
              src={`data:image/png;base64,${qrCodeBase64}`}
              alt='QR'
              className='qr-code'
            />
          )}
          {!qrCodeBase64 && qrCodeUrl && (
            <div className='qr-code-fallback'>
              <p>{t('QR-код не удалось сгенерировать, но есть ссылка для приложения', 'QR code failed to generate, but there is a link for the app')}</p>
              <code>{qrCodeUrl}</code>
            </div>
          )}
          <div className='field'>
            <label htmlFor='secret'>{t('Секрет', 'Secret')}</label>
            <input
              id='secret'
              value={secret}
              readOnly
            />
          </div>
          <div className='field'>
            <label htmlFor='passcode'>
              {t('Код подтверждения', 'Confirmation code')}
            </label>
            <input
              id='passcode'
              value={passcode}
              onChange={(e) => setPasscode(e.target.value)}
              maxLength={6}
            />
          </div>
          <button
            type='button'
            className='primary full'
            onClick={start}
            disabled={loading || !passcode}
          >
            {loading
              ? t('Проверка...', 'Verifying...')
              : t('Подтвердить', 'Confirm')}
          </button>
        </div>
      </div>
    </section>
  );
}
