import { useState } from 'react';
import AuthLayout from '../components/AuthLayout';
import ButtonGroup from '../components/ButtonGroup';
import Captcha from '../components/Captcha';
import PageContainer from '../components/PageContainer';
import PasswordInput from '../components/PasswordInput';
import { useApp } from '../contexts/AppContext';
import { validateEmailFormat } from '../services/api';
import { setCaptchaToken } from '../utils/backendRequest';

const errStyle = { fontSize: 10, marginTop: 4, color: 'var(--color-red)' };

export default function Login() {
  const { t, doLogin, socialLogin, forgotPassword, go, openLegal } = useApp();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState({});

  const submit = async () => {
    const e = String(email).trim().toLowerCase();
    const p = String(password);
    const next = {};
    if (!e || !validateEmailFormat(e))
      next.email = t('Введите корректный email', 'Enter a valid email');
    if (!p.trim()) next.password = t('Укажите пароль', 'Enter password');
    setErrors(next);
    if (Object.keys(next).length) return;
    const res = await doLogin({ email: e, password: p });
    if (res?.field) setErrors({ [res.field]: res.message });
    else if (res?.message) setErrors({ form: res.message });
  };

  return (
    <AuthLayout>
      <PageContainer>
        <div className='field'>
          <label htmlFor='loginEmail'>{t('Электронная почта', 'Email')}</label>
          <input
            id='loginEmail'
            type='email'
            autoComplete='email'
            placeholder={t('you@example.com', 'you@example.com')}
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              setErrors((p) => ({ ...p, email: '', form: '' }));
            }}
          />
          {errors.email ? (
            <p className='err-text' style={errStyle}>
              {errors.email}
            </p>
          ) : null}
        </div>
        <div className='field'>
          <label htmlFor='loginPassword'>{t('Пароль', 'Password')}</label>
          <PasswordInput
            id='loginPassword'
            t={t}
            autoComplete='current-password'
            placeholder={t('Введите пароль', 'Enter password')}
            value={password}
            onChange={(e) => {
              setPassword(e.target.value);
              setErrors((p) => ({ ...p, password: '', form: '' }));
            }}
          />
          {errors.password ? (
            <p className='err-text' style={errStyle}>
              {errors.password}
            </p>
          ) : null}
        </div>
        {errors.form ? (
          <p className='err-text' style={errStyle}>
            {errors.form}
          </p>
        ) : null}
        <Captcha onToken={setCaptchaToken} />
        <button type='button' className='primary full' onClick={submit}>
          {t('Войти', 'Sign in')}
        </button>
        <ButtonGroup className='auth-actions'>
          <button
            type='button'
            className='secondary'
            onClick={() => go('register')}
          >
            {t('Зарегистрироваться', 'Register')}
          </button>
          <button type='button' className='secondary' onClick={forgotPassword}>
            {t('Забыли пароль?', 'Forgot password?')}
          </button>
        </ButtonGroup>
        <div className='legal-terms'>
          <p className='legal-text'>
            {t('Продолжая, вы принимаете', 'By continuing, you accept')}
          </p>
          <div className='legal-links'>
            <button
              type='button'
              className='legal-link'
              onClick={() => openLegal('terms')}
            >
              {t('Пользовательское соглашение', 'Terms of Use')}
            </button>
            <button
              type='button'
              className='legal-link'
              onClick={() => openLegal('consent')}
            >
              {t(
                'Соглашение об использовании персональных данных',
                'Personal Data Agreement'
              )}
            </button>
            <button
              type='button'
              className='legal-link'
              onClick={() => openLegal('privacy')}
            >
              {t('Политику конфиденциальности', 'Privacy Policy')}
            </button>
          </div>
        </div>
        <div className='socials'>
          <button
            type='button'
            className='yandex'
            onClick={() => socialLogin('yandex')}
          >
            <i className='fab fa-yandex'></i> {t('Яндекс', 'Yandex')}
          </button>
        </div>
      </PageContainer>
    </AuthLayout>
  );
}
