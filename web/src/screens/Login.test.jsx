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
  it('shows inline validation and submits valid credentials', async () => {
    const doLogin = vi.fn().mockResolvedValue(null);
    const socialLogin = vi.fn();
    const forgotPassword = vi.fn();
    const go = vi.fn();
    const openLegal = vi.fn();
    useApp.mockReturnValue({ t: (ru) => ru, doLogin, socialLogin, forgotPassword, go, openLegal });
    render(<Login />);

    fireEvent.click(screen.getByText('Войти'));
    expect(doLogin).not.toHaveBeenCalled();
    expect(screen.getByText('Введите корректный email')).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText('Электронная почта'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByText('Войти'));
    expect(doLogin).toHaveBeenCalledWith({ email: 'user@example.com', password: 'secret' });

    fireEvent.click(screen.getByText('Зарегистрироваться'));
    expect(go).toHaveBeenCalledWith('register');
    fireEvent.click(screen.getByText('Забыли пароль?'));
    expect(forgotPassword).toHaveBeenCalled();
    fireEvent.click(screen.getByText('Пользовательское соглашение'));
    expect(openLegal).toHaveBeenCalledWith('terms');
    fireEvent.click(screen.getByText(/Яндекс/));
    expect(socialLogin).toHaveBeenCalledWith('yandex');
  });

  it('opens consent legal page', async () => {
    const openLegal = vi.fn();
    useApp.mockReturnValue({ t: (ru) => ru, doLogin: vi.fn(), socialLogin: vi.fn(), forgotPassword: vi.fn(), go: vi.fn(), openLegal });
    render(<Login />);
    fireEvent.click(screen.getByText('Соглашение об использовании персональных данных'));
    expect(openLegal).toHaveBeenCalledWith('consent');
  });

  it('opens privacy legal page', async () => {
    const openLegal = vi.fn();
    useApp.mockReturnValue({ t: (ru) => ru, doLogin: vi.fn(), socialLogin: vi.fn(), forgotPassword: vi.fn(), go: vi.fn(), openLegal });
    render(<Login />);
    fireEvent.click(screen.getByText('Политику конфиденциальности'));
    expect(openLegal).toHaveBeenCalledWith('privacy');
  });

  it('shows backend field error', async () => {
    const doLogin = vi.fn().mockResolvedValue({ field: 'email', message: 'Email не зарегистрирован' });
    useApp.mockReturnValue({ t: (ru) => ru, doLogin, socialLogin: vi.fn(), forgotPassword: vi.fn(), go: vi.fn(), openLegal: vi.fn() });
    render(<Login />);
    fireEvent.change(screen.getByLabelText('Электронная почта'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByText('Войти'));
    expect(await screen.findByText('Email не зарегистрирован')).toBeInTheDocument();
  });
});
