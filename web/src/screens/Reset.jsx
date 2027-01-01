import { useState } from 'react';
import ButtonGroup from '../components/ButtonGroup';
import PageContainer from '../components/PageContainer';
import PasswordInput from '../components/PasswordInput';
import { useApp } from '../contexts/AppContext';
import { validateEmailFormat } from '../services/api';
import { validatePassword } from '../utils/passwordPolicy';

const fieldErrorStyle = {
  fontSize: 10,
  marginTop: 4,
  color: 'var(--color-red)',
};

export default function Reset({ initialResetting = false }) {
  const { state, t, submitResetEmail, submitResetCode, submitNewPassword, go } =
    useApp();
  const step = state.resetStep || 0;
  const [email, setEmail] = useState(state.resetEmail || '');
  const [code, setCode] = useState('');
  const [newPass, setNewPass] = useState('');
  const [confirmPass, setConfirmPass] = useState('');
  const [sending, setSending] = useState(false);
  const [resetting] = useState(initialResetting);
  const [errors, setErrors] = useState({});

  const setFieldError = (field, message) =>
    setErrors((prev) => ({ ...prev, [field]: message || '' }));

  if (step === 0) {
    return (
      <PageContainer>
        <section className='auth'>
          <div className='auth-brand'>
            <h1>{t('Восстановление', 'Recovery')}</h1>
            <p>
              {t(
                'Укажите email для получения кода',
                'Enter your email to receive a code'
              )}
            </p>
          </div>
          <div className='field'>
            <label htmlFor='resetEmail'>Email</label>
            <input
              id='resetEmail'
              type='email'
              placeholder='example@mail.com'
              value={email}
              onChange={(e) => {
                setEmail(e.target.value);
                setFieldError('email', '');
              }}
            />
            {errors.email ? (
              <p className='err-text' style={fieldErrorStyle}>
                {errors.email}
              </p>
            ) : null}
          </div>
          <button
            type='button'
            className='primary full'
            onClick={async () => {
              const normalized = email.trim().toLowerCase();
              if (!validateEmailFormat(normalized)) {
                setFieldError(
                  'email',
                  t('Введите корректный email', 'Enter a valid email')
                );
                return;
              }
              setSending(true);
              const err = await submitResetEmail(normalized);
              setSending(false);
              if (err) setFieldError('email', err);
            }}
            disabled={sending}
          >
            {sending
              ? t('Отправка...', 'Sending...')
              : t('Получить код', 'Get code')}
          </button>
          <ButtonGroup className='auth-actions'>
            <button
              type='button'
              className='secondary'
              onClick={() => go('login')}
            >
              {t('Другие варианты входа', 'Other sign-in options')}
            </button>
          </ButtonGroup>
        </section>
      </PageContainer>
    );
  }
  if (step === 1) {
    return (
      <PageContainer>
        <section className='auth'>
          <div className='auth-brand'>
            <h1>{t('Код из письма', 'Email code')}</h1>
            <p>{state.resetEmail || ''}</p>
          </div>
          <div className='field'>
            <label htmlFor='resetCode'>{t('Код', 'Code')}</label>
            <input
              id='resetCode'
              inputMode='numeric'
              maxLength={6}
              value={code}
              onChange={(e) => {
                const next = e.target.value.replace(/\D/g, '').slice(0, 6);
                setCode(next);
                setFieldError('code', '');
              }}
            />
            {errors.code ? (
              <p className='err-text' style={fieldErrorStyle}>
                {errors.code}
              </p>
            ) : null}
          </div>
          <button
            type='button'
            className='primary full'
            onClick={() => {
              const normalized = code.trim();
              if (!/^\d{6}$/.test(normalized)) {
                setFieldError(
                  'code',
                  t('Код должен состоять из 6 цифр', 'Code must be 6 digits')
                );
                return;
              }
              const err = submitResetCode(normalized);
              if (err) setFieldError('code', err);
            }}
          >
            {t('Продолжить', 'Continue')}
          </button>
          <ButtonGroup className='auth-actions'>
            <button
              type='button'
              className='secondary'
              onClick={() => go('login')}
            >
              {t('Назад', 'Back')}
            </button>
          </ButtonGroup>
        </section>
      </PageContainer>
    );
  }
  return (
    <PageContainer>
      <section className='auth'>
        <div className='auth-brand'>
          <h1>{t('Новый пароль', 'New password')}</h1>
        </div>
        <div className='field'>
          <label htmlFor='newPassword'>
            {t('Новый пароль', 'New password')}
          </label>
          <PasswordInput
            id='newPassword'
            t={t}
            value={newPass}
            onChange={(e) => {
              setNewPass(e.target.value);
              setFieldError('password', '');
            }}
          />
          <p className='muted' style={{ fontSize: 10, marginTop: 4 }}>
            {t(
              'Минимум 8 символов: заглавная и строчная буквы, цифра и спецсимвол. Не используйте последовательности, слова и даты.',
              'At least 8 characters: uppercase and lowercase letters, a digit and a symbol. Avoid sequences, common words and dates.'
            )}
          </p>
          {errors.password ? (
            <p className='err-text' style={fieldErrorStyle}>
              {errors.password}
            </p>
          ) : null}
        </div>
        <div className='field'>
          <label htmlFor='newPasswordConfirm'>
            {t('Подтверждение пароля', 'Confirm password')}
          </label>
          <PasswordInput
            id='newPasswordConfirm'
            t={t}
            value={confirmPass}
            onChange={(e) => {
              setConfirmPass(e.target.value);
              setFieldError('confirm', '');
            }}
          />
          {(confirmPass && confirmPass !== newPass) || errors.confirm ? (
            <p className='err-text' style={fieldErrorStyle}>
              {errors.confirm ||
                t('Пароли не совпадают', 'Passwords do not match')}
            </p>
          ) : null}
        </div>
        {errors.code ? (
          <p className='err-text' style={fieldErrorStyle}>
            {errors.code}
          </p>
        ) : null}
        {errors.form ? (
          <p className='err-text' style={fieldErrorStyle}>
            {errors.form}
          </p>
        ) : null}
        <button
          type='button'
          className='primary full'
          onClick={async () => {
            const passwordError = validatePassword(newPass);
            if (passwordError) {
              setFieldError('password', passwordError);
              return;
            }
            if (newPass !== confirmPass) {
              setFieldError(
                'confirm',
                t('Пароли не совпадают', 'Passwords do not match')
              );
              return;
            }
            setSending(true);
            const err = await submitNewPassword(newPass, confirmPass, code);
            setSending(false);
            if (err?.field === 'code') {
              setFieldError('code', err.message);
            } else if (err?.field === 'password') {
              setFieldError('password', err.message);
            } else if (err?.message) {
              setFieldError('form', err.message);
            }
          }}
          disabled={resetting || sending}
        >
          {resetting || sending
            ? t('Сохранение...', 'Saving...')
            : t('Сохранить', 'Save')}
        </button>
      </section>
    </PageContainer>
  );
}
