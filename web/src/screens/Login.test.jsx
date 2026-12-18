import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Login from './Login';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

vi.mock('../components/AuthLayout', () => ({
  default: ({ children }) => <div>{children}</div>,
}));

describe('Login', () => {
  it('handles actions', () => {
    const doLogin = vi.fn();
    const socialLogin = vi.fn();
    const forgotPassword = vi.fn();
    const go = vi.fn();
    const openLegal = vi.fn();
    useApp.mockReturnValue({
      t: (ru, _en) => ru,
      doLogin,
      socialLogin,
      forgotPassword,
      go,
      openLegal,
    });
    render(<Login />);
    fireEvent.click(screen.getByText('Войти'));
    expect(doLogin).toHaveBeenCalled();
    fireEvent.click(screen.getByText('Зарегистрироваться'));
    expect(go).toHaveBeenCalledWith('register');
    fireEvent.click(screen.getByText('Забыли пароль?'));
    expect(forgotPassword).toHaveBeenCalled();
    fireEvent.click(screen.getByText('Пользовательское соглашение'));
    expect(openLegal).toHaveBeenCalledWith('terms');
    fireEvent.click(
      screen.getByText('Соглашение об использовании персональных данных')
    );
    expect(openLegal).toHaveBeenCalledWith('consent');
    fireEvent.click(screen.getByText('Политику конфиденциальности'));
    expect(openLegal).toHaveBeenCalledWith('privacy');
    fireEvent.click(screen.getByText(/Яндекс/));
    expect(socialLogin).toHaveBeenCalledWith('yandex');
  });

  it('toggles password visibility', () => {
    useApp.mockReturnValue({
      t: (ru, _en) => ru,
      doLogin: vi.fn(),
      socialLogin: vi.fn(),
      forgotPassword: vi.fn(),
      go: vi.fn(),
      openLegal: vi.fn(),
    });
    render(<Login />);

    const password = screen.getByLabelText('Пароль');
    expect(password).toHaveAttribute('type', 'password');

    const toggle = screen.getByRole('button', { name: 'Показать пароль' });
    expect(toggle).toBeInTheDocument();

    fireEvent.click(toggle);
    expect(password).toHaveAttribute('type', 'text');
    expect(
      screen.getByRole('button', { name: 'Скрыть пароль' })
    ).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Скрыть пароль' }));
    expect(password).toHaveAttribute('type', 'password');
  });
});
