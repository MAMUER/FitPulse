import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import CookieConsent from './CookieConsent';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

describe('CookieConsent', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    localStorage.clear();
    sessionStorage.clear();
    document.cookie.split(';').forEach((cookie) => {
      const name = cookie.split('=')[0]?.trim();
      if (name) document.cookie = name + '=; Max-Age=0; path=/';
    });
  });

  it('shows when no decision and accept stores consent', async () => {
    useApp.mockReturnValue({ t: (ru, _en) => ru });
    render(<CookieConsent />);
    await screen.findByText('Принять');
    fireEvent.click(screen.getByText('Принять'));
    expect(localStorage.getItem('cookie-consent')).toBe('accepted');
  });

  it('decline stores consent and clears non-essential local data', async () => {
    useApp.mockReturnValue({ t: (_ru, en) => en });
    localStorage.setItem('fitpulse-merged-v1', '{"screen":"home"}');
    sessionStorage.setItem('fitpulse-temp', '1');
    document.cookie = 'marketing=1; path=/';
    render(<CookieConsent />);
    await screen.findByText('Decline');
    fireEvent.click(screen.getByText('Decline'));
    expect(localStorage.getItem('cookie-consent')).toBe('declined');
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(sessionStorage.getItem('fitpulse-temp')).toBeNull();
    expect(document.cookie).not.toContain('marketing=');
  });

  it('does not show when accepted', () => {
    useApp.mockReturnValue({ t: (ru, _en) => ru });
    localStorage.setItem('cookie-consent', 'accepted');
    const { container } = render(<CookieConsent />);
    expect(container.firstChild).toBeNull();
  });

  it('does not show when declined', () => {
    useApp.mockReturnValue({ t: (ru, _en) => ru });
    localStorage.setItem('fitpulse-merged-v1', '{"screen":"home"}');
    localStorage.setItem('cookie-consent', 'declined');
    const { container } = render(<CookieConsent />);
    expect(container.firstChild).toBeNull();
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(localStorage.getItem('cookie-consent')).toBe('declined');
  });

  it('returns true when localStorage throws on init', () => {
    useApp.mockReturnValue({ t: (ru, _en) => ru });
    const orig = localStorage.getItem;
    localStorage.getItem = () => {
      throw new Error('boom');
    };
    const { container } = render(<CookieConsent />);
    localStorage.getItem = orig;
    expect(container.firstChild).toBeNull();
  });
});
