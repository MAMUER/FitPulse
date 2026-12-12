import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Register from './Register';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

vi.mock('../components/AuthLayout', () => ({
  default: ({ children }) => <div>{children}</div>,
}));

describe('Register', () => {
  it('navigates to legal and logs in', () => {
    const doRegister = vi.fn();
    const socialLogin = vi.fn();
    const go = vi.fn();
    const openLegal = vi.fn();
    useApp.mockReturnValue({
      t: (ru, _en) => ru,
      doRegister,
      socialLogin,
      go,
      openLegal,
    });

    render(<Register />);
    fireEvent.click(screen.getAllByRole('button', { name: 'Соглашение' })[0]);
    expect(openLegal).toHaveBeenCalledWith('terms');
    fireEvent.click(screen.getAllByRole('button', { name: 'Соглашение' })[1]);
    expect(openLegal).toHaveBeenCalledWith('terms');
    fireEvent.click(screen.getByRole('button', { name: 'Персональные данные' }));
    expect(openLegal).toHaveBeenCalledWith('consent');
    fireEvent.click(screen.getByRole('button', { name: 'Политика' }));
    expect(openLegal).toHaveBeenCalledWith('privacy');
    fireEvent.click(screen.getByText('Зарегистрироваться'));
    expect(doRegister).toHaveBeenCalled();
    fireEvent.click(screen.getByText('Войти'));
    expect(go).toHaveBeenCalledWith('login');
    fireEvent.click(screen.getByText(/Яндекс/));
    expect(socialLogin).toHaveBeenCalledWith('yandex');
  });

  it('toggles password and confirm visibility', () => {
    useApp.mockReturnValue({
      t: (ru, _en) => ru,
      doRegister: vi.fn(),
      socialLogin: vi.fn(),
      go: vi.fn(),
      openLegal: vi.fn(),
    });

    render(<Register />);

    const password = screen.getByLabelText('Пароль');
    const confirm = screen.getByLabelText('Подтверждение пароля');
    expect(password).toHaveAttribute('type', 'password');
    expect(confirm).toHaveAttribute('type', 'password');

    const showButtons = screen.getAllByRole('button', { name: 'Показать пароль' });
    expect(showButtons).toHaveLength(2);

    fireEvent.click(showButtons[0]);
    expect(password).toHaveAttribute('type', 'text');
    expect(screen.getAllByRole('button', { name: 'Скрыть пароль' }).length).toBe(1);
    expect(confirm).toHaveAttribute('type', 'password');

    fireEvent.click(showButtons[1]);
    expect(confirm).toHaveAttribute('type', 'text');

    const hideButtons = screen.getAllByRole('button', { name: 'Скрыть пароль' });
    fireEvent.click(hideButtons[0]);
    fireEvent.click(hideButtons[1]);
    expect(password).toHaveAttribute('type', 'password');
    expect(confirm).toHaveAttribute('type', 'password');
  });
});
