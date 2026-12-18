import { useState } from 'react';

export default function PasswordInput({ id, t, ...inputProps }) {
  const [visible, setVisible] = useState(false);

  return (
    <div className='password-field'>
      <input id={id} type={visible ? 'text' : 'password'} {...inputProps} />
      <button
        type='button'
        className='password-toggle'
        aria-label={
          visible
            ? t('Скрыть пароль', 'Hide password')
            : t('Показать пароль', 'Show password')
        }
        aria-pressed={visible}
        onClick={() => setVisible((current) => !current)}
      >
        <i
          className={`fas ${visible ? 'fa-eye-slash' : 'fa-eye'}`}
          aria-hidden='true'
        />
      </button>
    </div>
  );
}
