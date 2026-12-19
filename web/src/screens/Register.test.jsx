import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Register from './Register';

vi.mock('../contexts/AppContext', () => ({ useApp: vi.fn() }));
vi.mock('../components/AuthLayout', () => ({ default: ({ children }) => <div>{children}</div> }));

describe('Register', () => {
  it('shows inline validation then submits valid form', async () => {
    const doRegister = vi.fn().mockResolvedValue(null);
    const socialLogin = vi.fn();
    const go = vi.fn();
    const openLegal = vi.fn();
    useApp.mockReturnValue({ t: (ru) => ru, doRegister, socialLogin, go, openLegal });
    render(<Register />);

    fireEvent.click(screen.getByRole('button', { name: 'Зарегистрироваться' }));
    expect(doRegister).not.toHaveBeenCalled();
    expect(screen.getByText('Укажите имя')).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText('Имя'), { target: { value: 'Test User' } });
    fireEvent.change(screen.getByLabelText('Электронная почта'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.change(screen.getByLabelText('Подтверждение пароля'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.click(screen.getByLabelText(/Пользовательским соглашением/));
    fireEvent.click(screen.getByLabelText(/обработку специальных категорий/));
    fireEvent.click(screen.getByRole('button', { name: 'Зарегистрироваться' }));

    await waitFor(() => expect(doRegister).toHaveBeenCalled());
    expect(doRegister).toHaveBeenCalledWith(expect.objectContaining({
      fullName: 'Test User',
      email: 'user@example.com',
      password: 'Xj7#mQ2!vR',
      confirm: 'Xj7#mQ2!vR',
      consent: true,
      consentSpecial: true,
    }));

    fireEvent.click(screen.getByText('Соглашение'));
    expect(openLegal).toHaveBeenCalledWith('terms');
    fireEvent.click(screen.getByText('Войти'));
    expect(go).toHaveBeenCalledWith('login');
    fireEvent.click(screen.getByText(/Яндекс/));
    expect(socialLogin).toHaveBeenCalledWith('yandex');
  });

  it('shows backend email error', async () => {
    const doRegister = vi.fn().mockResolvedValue({ field: 'email', message: 'Пользователь с такой почтой уже зарегистрирован' });
    useApp.mockReturnValue({ t: (ru) => ru, doRegister, socialLogin: vi.fn(), go: vi.fn(), openLegal: vi.fn() });
    render(<Register />);
    fireEvent.change(screen.getByLabelText('Имя'), { target: { value: 'Test' } });
    fireEvent.change(screen.getByLabelText('Электронная почта'), { target: { value: 'user@example.com' } });
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.change(screen.getByLabelText('Подтверждение пароля'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.click(screen.getByLabelText(/Пользовательским соглашением/));
    fireEvent.click(screen.getByLabelText(/обработку специальных категорий/));
    fireEvent.click(screen.getByRole('button', { name: 'Зарегистрироваться' }));
    expect(await screen.findByText('Пользователь с такой почтой уже зарегистрирован')).toBeInTheDocument();
  });
});
