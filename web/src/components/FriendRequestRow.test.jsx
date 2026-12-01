import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import FriendRequestRow from './FriendRequestRow';

const t = (ru, en) => ru;

describe('FriendRequestRow', () => {
  it('renders the display name when provided', () => {
    render(
      <FriendRequestRow
        req={{ id: 'r1', display_name: 'Алексей' }}
        t={t}
        onRespond={vi.fn()}
      />
    );
    expect(screen.getByText('Алексей')).toBeInTheDocument();
  });

  it('falls back to a default label when display_name is missing', () => {
    render(
      <FriendRequestRow req={{ id: 'r2' }} t={t} onRespond={vi.fn()} />
    );
    expect(screen.getByText('Участник')).toBeInTheDocument();
  });

  it('accepts a request on button click', () => {
    const onRespond = vi.fn();
    render(
      <FriendRequestRow
        req={{ id: 'r3', display_name: 'Мария' }}
        t={t}
        onRespond={onRespond}
      />
    );
    fireEvent.click(screen.getByRole('button', { name: 'Принять' }));
    expect(onRespond).toHaveBeenCalledWith('r3', 'accept');
  });

  it('declines a request on button click', () => {
    const onRespond = vi.fn();
    render(
      <FriendRequestRow
        req={{ id: 'r4', display_name: 'Иван' }}
        t={t}
        onRespond={onRespond}
      />
    );
    fireEvent.click(screen.getByRole('button', { name: 'Отклонить' }));
    expect(onRespond).toHaveBeenCalledWith('r4', 'decline');
  });
});