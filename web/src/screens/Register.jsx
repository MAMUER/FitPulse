import { useState } from 'react';
import AuthLayout from '../components/AuthLayout';
import ButtonGroup from '../components/ButtonGroup';
import Captcha from '../components/Captcha';
import PageContainer from '../components/PageContainer';
import PasswordInput from '../components/PasswordInput';
import { useApp } from '../contexts/AppContext';
import { validateEmailFormat } from '../services/api';
import { setCaptchaToken } from '../utils/backendRequest';
import { validatePassword } from '../utils/passwordPolicy';
import { containsProfanity } from '../utils/profanity';

const errStyle = { fontSize: 10, marginTop: 4, color: 'var(--color-red)' };

export default function Register() {
  const { t, doRegister, socialLogin, go, openLegal } = useApp();
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    confirm: '',
    consent: false,
    consentSpecial: false,
  });
  const [errors, setErrors] = useState({});
  const [submitting, setSubmitting] = useState(false);

  const setField = (key, value) => {
    setForm((prev) => ({ ...prev, [key]: value }));
    setErrors((prev) => ({ ...prev, [key]: '', form: '' }));
  };

  const validate = () => {
    const next = {};
    const name = form.name.trim();
    const email = form.email.trim().toLowerCase();
    if (!name) next.name = t('Укажите имя', 'Enter your name');
    else if (containsProfanity(name))
      next.name = t(
        'Имя содержит недопустимые слова',
        'Name contains inappropriate words'
      );
    if (!email || !validateEmailFormat(email))
      next.email = t('Введите корректный email', 'Enter a valid email');
    const passwordError = validatePassword(form.password);
    if (!form.password) next.password = t('Укажите пароль', 'Enter password');
    else if (passwordError) next.password = passwordError;
    if (!form.confirm)
      next.confirm = t('Подтвердите пароль', 'Confirm password');
    else if (form.password !== form.confirm)
      next.confirm = t('Пароли не совпадают', 'Passwords do not match');
    if (!form.consent)
      next.consent = t(
        'Подтвердите согласие с документами.',
        'Please accept the terms.'
      );
    if (!form.consentSpecial)
      next.consentSpecial = t(
        'Подтвердите согласие на обработку специальных категорий данных.',
        'Please consent to special category data processing.'
      );
    return next;
  };

  const submit = async () => {
    const next = validate();
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    setSubmitting(true);
    const res = await doRegister({
      fullName: form.name.trim(),
      email: form.email.trim().toLowerCase(),
      password: form.password,
      confirm: form.confirm,
      consent: form.consent,
      consentSpecial: form.consentSpecial,
    });
    setSubmitting(false);
    if (!res) return;
    if (res.field) setErrors((prev) => ({ ...prev, [res.field]: res.message }));
    else
      setErrors((prev) => ({
        ...prev,
        form: res.message || t('Ошибка регистрации', 'Registration error'),
      }));
  };

  return (
    <AuthLayout>
      <PageContainer>
        <div className='field'>
          <label htmlFor='regName'>{t('Имя', 'Name')}</label>
          <input
            id='regName'
            type='text'
            autoComplete='name'
            placeholder={t('Как к вам обращаться', 'What should we call you')}
            value={form.name}
            onChange={(e) => setField('name', e.target.value)}
          />
          {errors.name ? (
            <p className='err-text' style={errStyle}>
              {errors.name}
            </p>
          ) : null}
        </div>
        <div className='field'>
          <label htmlFor='regEmail'>{t('Электронная почта', 'Email')}</label>
          <input
            id='regEmail'
            type='email'
            autoComplete='email'
            placeholder='example@mail.com'
            value={form.email}
            onChange={(e) => setField('email', e.target.value)}
          />
          {errors.email ? (
            <p className='err-text' style={errStyle}>
              {errors.email}
            </p>
          ) : null}
        </div>
        <div className='field'>
          <label htmlFor='regPassword'>{t('Пароль', 'Password')}</label>
          <PasswordInput
            id='regPassword'
            t={t}
            autoComplete='new-password'
            placeholder={t('Минимум 8 символов', 'At least 8 characters')}
            value={form.password}
            onChange={(e) => setField('password', e.target.value)}
          />
          <small className='pw-hint'>
            {t(
              'Минимум 8 символов: заглавная и строчная буквы, цифра и спецсимвол. Не используйте последовательности, слова и даты.',
              'At least 8 characters: uppercase and lowercase letters, a digit and a symbol. Avoid sequences, common words and dates.'
            )}
          </small>
          {errors.password ? (
            <p className='err-text' style={errStyle}>
              {errors.password}
            </p>
          ) : null}
        </div>
        <div className='field'>
          <label htmlFor='regConfirm'>
            {t('Подтверждение пароля', 'Confirm password')}
          </label>
          <PasswordInput
            id='regConfirm'
            t={t}
            autoComplete='new-password'
            placeholder={t('Повторите пароль', 'Repeat password')}
            value={form.confirm}
            onChange={(e) => setField('confirm', e.target.value)}
          />
          {errors.confirm ? (
            <p className='err-text' style={errStyle}>
              {errors.confirm}
            </p>
          ) : null}
        </div>
        <label className='consent-row'>
          <input
            id='regConsent'
            type='checkbox'
            checked={form.consent}
            onChange={(e) => setField('consent', e.target.checked)}
          />{' '}
          <span>
            {t(
              'Я согласен(на) с Пользовательским соглашением и Политикой конфиденциальности.',
              'I agree to the Terms of Use and Privacy Policy.'
            )}{' '}
            <button
              type='button'
              className='legal-link'
              onClick={() => openLegal('terms')}
            >
              {t('Соглашение', 'Terms')}
            </button>{' '}
            ·{' '}
            <button
              type='button'
              className='legal-link'
              onClick={() => openLegal('consent')}
            >
              {t('Персональные данные', 'Personal Data')}
            </button>{' '}
            ·{' '}
            <button
              type='button'
              className='legal-link'
              aria-label='Политика'
              onClick={() => openLegal('privacy')}
            >
              {t('Политика', 'Privacy')}
            </button>
          </span>
        </label>
        {errors.consent ? (
          <p className='err-text' style={errStyle}>
            {errors.consent}
          </p>
        ) : null}
        <label className='consent-row'>
          <input
            id='regConsentSpecial'
            type='checkbox'
            checked={form.consentSpecial}
            onChange={(e) => setField('consentSpecial', e.target.checked)}
          />{' '}
          <span>
            {t(
              'Я даю согласие на обработку специальных категорий персональных данных (сведения о здоровье, менструальном цикле) в соответствии с Политикой конфиденциальности.',
              'I consent to the processing of special categories of personal data (health information, menstrual cycle) in accordance with the Privacy Policy.'
            )}
          </span>
        </label>
        {errors.consentSpecial ? (
          <p className='err-text' style={errStyle}>
            {errors.consentSpecial}
          </p>
        ) : null}
        <p className='medical-disclaimer'>
          {t(
            'FitPulse не является медицинским сервисом и не ставит диагнозов. При заболеваниях или травмах проконсультируйтесь с врачом.',
            'FitPulse is not a medical service and does not provide diagnoses. Consult a doctor for medical conditions or injuries.'
          )}
        </p>
        {errors.form ? (
          <p className='err-text' style={errStyle}>
            {errors.form}
          </p>
        ) : null}
        <Captcha onToken={setCaptchaToken} />
        <button
          type='button'
          className='primary full'
          onClick={submit}
          disabled={submitting}
        >
          {submitting
            ? t('Регистрация...', 'Registering...')
            : t('Зарегистрироваться', 'Register')}
        </button>
        <ButtonGroup className='auth-actions'>
          <button
            type='button'
            className='secondary'
            onClick={() => go('login')}
          >
            {t('Войти', 'Sign in')}
          </button>
        </ButtonGroup>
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
