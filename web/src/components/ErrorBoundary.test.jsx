import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import ErrorBoundary from './ErrorBoundary';

function Boom({ when }) {
  if (when) throw new Error('boom');
  return <div>safe content</div>;
}

describe('ErrorBoundary', () => {
  it('renders children when no error occurs', () => {
    render(
      <ErrorBoundary>
        <Boom when={false} />
      </ErrorBoundary>
    );
    expect(screen.getByText('safe content')).toBeInTheDocument();
  });

  it('renders fallback UI when a child throws', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
    render(
      <ErrorBoundary>
        <Boom when />
      </ErrorBoundary>
    );
    expect(screen.getByText(/что-то пошло не так/i)).toBeInTheDocument();
    spy.mockRestore();
  });

  it('uses translations from the t prop when provided', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
    const t = (ru, en) => en;
    render(
      <ErrorBoundary t={t}>
        <Boom when />
      </ErrorBoundary>
    );
    expect(screen.getByText(/something went wrong/i)).toBeInTheDocument();
    expect(
      screen.getByText(/reload the page or go back home/i)
    ).toBeInTheDocument();
    spy.mockRestore();
  });

  it('navigates home when the button is clicked', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
    render(
      <ErrorBoundary>
        <Boom when />
      </ErrorBoundary>
    );
    fireEvent.click(screen.getByRole('button', { name: /на главную/i }));
    expect(window.location.pathname).toBe('/');
    spy.mockRestore();
  });
});
