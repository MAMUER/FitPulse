import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Reset from './Reset';

vi.mock('../contexts/AppContext', () => ({ useApp: vi.fn() }));

describe('Reset', () => {
  it('handles step 0 with inline validation', async () => {
    const submitResetEmail = vi.fn().mockResolvedValue(null);
    const go = vi.fn();
    useApp.mockReturnValue({ state: { resetStep: 0 }, t: (ru) => ru, submitResetEmail, submitResetCode: vi.fn(), submitNewPassword: vi.fn(), go });
    render(<Reset />);
    fireEvent.click(screen.getByText('Получить код'));
    expect(submitResetEmail).not.toHaveBeenCalled();
    expect(screen.getByText('Введите корректный email')).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'user@example.com' } });
    fireEvent.click(screen.getByText('Получить код'));
    await waitFor(() => expect(submitResetEmail).toHaveBeenCalledWith('user@example.com'));
  });

  it('handles step 1 with 6-digit validation', () => {
    const submitResetCode = vi.fn().mockReturnValue(null);
    useApp.mockReturnValue({ state: { resetStep: 1, resetEmail: 'a@b.com' }, t: (ru) => ru, submitResetEmail: vi.fn(), submitResetCode, submitNewPassword: vi.fn(), go: vi.fn() });
    render(<Reset />);
    fireEvent.change(screen.getByLabelText('Код'), { target: { value: 'abc' } });
    fireEvent.click(screen.getByText('Продолжить'));
    expect(submitResetCode).not.toHaveBeenCalled();
    expect(screen.getByText('Код должен состоять из 6 цифр')).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText('Код'), { target: { value: '123456' } });
    fireEvent.click(screen.getByText('Продолжить'));
    expect(submitResetCode).toHaveBeenCalledWith('123456');
  });

  it('handles step 2 and shows backend code error', async () => {
    const submitNewPassword = vi.fn().mockResolvedValue({ field: 'code', message: 'Неверный или истёкший код' });
    useApp.mockReturnValue({ state: { resetStep: 2, resetEmail: 'a@b.com' }, t: (ru) => ru, submitResetEmail: vi.fn(), submitResetCode: vi.fn(), submitNewPassword, go: vi.fn() });
    render(<Reset />);
    fireEvent.change(screen.getByLabelText('Новый пароль'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.change(screen.getByLabelText('Подтверждение пароля'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.click(screen.getByText('Сохранить'));
    await waitFor(() => expect(submitNewPassword).toHaveBeenCalled());
    expect(await screen.findByText('Неверный или истёкший код')).toBeInTheDocument();
  });

  it('shows mismatch warning before submit', () => {
    const submitNewPassword = vi.fn();
    useApp.mockReturnValue({ state: { resetStep: 2 }, t: (ru) => ru, submitResetEmail: vi.fn(), submitResetCode: vi.fn(), submitNewPassword, go: vi.fn() });
    render(<Reset />);
    fireEvent.change(screen.getByLabelText('Новый пароль'), { target: { value: 'Xj7#mQ2!vR' } });
    fireEvent.change(screen.getByLabelText('Подтверждение пароля'), { target: { value: 'Xj7#mQ2!vX' } });
    fireEvent.click(screen.getByText('Сохранить'));
    expect(screen.getAllByText('Пароли не совпадают').length).toBeGreaterThan(0);
    expect(submitNewPassword).not.toHaveBeenCalled();
  });
});
