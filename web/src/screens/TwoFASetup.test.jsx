import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import TwoFASetup from './TwoFASetup';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

describe('TwoFASetup', () => {
  it('renders and starts 2FA confirmation', async () => {
    const confirm2FA = vi.fn().mockResolvedValue({});
    useApp.mockReturnValue({
      state: { twoFactorSetup: { secret: 'SECRET', backupCodes: [] } },
      confirm2FA,
      t: (ru, _en) => ru,
    });

    render(<TwoFASetup />);
    expect(screen.getByText('Настройка 2FA')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Код подтверждения'), {
      target: { value: '123456' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Подтвердить' }));
    await waitFor(() => expect(confirm2FA).toHaveBeenCalled());
    expect(confirm2FA).toHaveBeenCalledWith('123456', 'SECRET', []);
  });

  it('covers secret input rendering', () => {
    const confirm2FA = vi.fn();
    useApp.mockReturnValue({
      state: { twoFactorSetup: { secret: 'ABC' } },
      confirm2FA,
      t: (ru, _en) => ru,
    });
    render(<TwoFASetup />);
    expect(screen.getByLabelText('Секрет')).toHaveValue('ABC');
  });

  it('renders QR code when provided via state', () => {
    const confirm2FA = vi.fn();
    useApp.mockReturnValue({
      state: { twoFactorSetup: { qrCodeBase64: 'AAAA' } },
      confirm2FA,
      t: (ru, _en) => ru,
    });
    render(<TwoFASetup />);
    expect(screen.getByAltText('QR')).toBeInTheDocument();
  });

  it('renders QR code fallback when base64 is missing but URL exists', () => {
    const confirm2FA = vi.fn();
    useApp.mockReturnValue({
      state: {
        twoFactorSetup: {
          qrCodeBase64: '',
          qrCodeUrl: 'otpauth://totp/FitPulse:test?secret=SECRET',
        },
      },
      confirm2FA,
      t: (ru, _en) => ru,
    });
    render(<TwoFASetup />);
    expect(screen.getByText('QR-код не удалось сгенерировать, но есть ссылка для приложения')).toBeInTheDocument();
    expect(screen.getByText('otpauth://totp/FitPulse:test?secret=SECRET')).toBeInTheDocument();
  });

  it('falls back to empty setup when twoFactorSetup is missing', () => {
    const confirm2FA = vi.fn();
    useApp.mockReturnValue({
      state: undefined,
      confirm2FA,
      t: (ru, _en) => ru,
    });
    render(<TwoFASetup />);
    expect(screen.getByLabelText('Секрет')).toHaveValue('');
    expect(screen.queryByAltText('QR')).not.toBeInTheDocument();
  });
});