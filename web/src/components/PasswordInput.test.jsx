import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import PasswordInput from './PasswordInput';

const t = (ru) => ru;

describe('PasswordInput', () => {
  it('renders a password input with a visibility toggle', () => {
    const onChange = vi.fn();
    render(
      <PasswordInput
        id='password'
        t={t}
        value='secret'
        onChange={onChange}
        placeholder='Password'
        autoComplete='current-password'
      />
    );

    const input = screen.getByPlaceholderText('Password');
    expect(input).toHaveAttribute('id', 'password');
    expect(input).toHaveAttribute('type', 'password');
    expect(input).toHaveAttribute('autocomplete', 'current-password');
    expect(input).toHaveValue('secret');

    const toggle = screen.getByRole('button', { name: 'Показать пароль' });
    expect(toggle).toHaveAttribute('aria-pressed', 'false');
    expect(toggle.querySelector('i')).toHaveClass('fas', 'fa-eye');

    fireEvent.click(toggle);
    expect(input).toHaveAttribute('type', 'text');
    expect(toggle).toHaveAccessibleName('Скрыть пароль');
    expect(toggle).toHaveAttribute('aria-pressed', 'true');
    expect(toggle.querySelector('i')).toHaveClass('fas', 'fa-eye-slash');

    fireEvent.click(toggle);
    expect(input).toHaveAttribute('type', 'password');
    expect(toggle).toHaveAccessibleName('Показать пароль');
    expect(toggle).toHaveAttribute('aria-pressed', 'false');

    fireEvent.change(input, { target: { value: 'new-secret' } });
    expect(onChange).toHaveBeenCalledTimes(1);
  });
});
