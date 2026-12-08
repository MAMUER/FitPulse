import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Integrations from './Integrations';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

describe('Integrations', () => {
  it('loads, disconnects and handles errors', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([
      {
        source: 'withings',
        source_name: 'Withings',
        connected: true,
        connected_at: '2026-01-01T00:00:00Z',
      },
    ]);
    const disconnectIntegration = vi
      .fn()
      .mockResolvedValueOnce({})
      .mockRejectedValueOnce(new Error('fail'));
    const notify = vi.fn();
    useApp.mockReturnValue({
      notify,
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });

    render(<Integrations />);
    await screen.findByText('Отключить');
    fireEvent.click(screen.getByText('Отключить'));
    await waitFor(() =>
      expect(disconnectIntegration).toHaveBeenCalledWith('withings')
    );
    await waitFor(() =>
      expect(notify).toHaveBeenCalledWith('Интеграция отключена')
    );
  });

  it('shows fallback providers when none are returned', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([]);
    const disconnectIntegration = vi.fn();
    useApp.mockReturnValue({
      notify: vi.fn(),
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });
    render(<Integrations />);
    await screen.findByText('Garmin');
    expect(screen.queryByText('Отключить')).not.toBeInTheDocument();
  });

  it('shows fallback providers on load error', async () => {
    const loadIntegrationProviders = vi
      .fn()
      .mockRejectedValue(new Error('fail'));
    const disconnectIntegration = vi.fn();
    useApp.mockReturnValue({
      notify: vi.fn(),
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });
    render(<Integrations />);
    await screen.findByText('Garmin');
    expect(loadIntegrationProviders).toHaveBeenCalled();
  });

  it('notifies on toggle failure', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([
      {
        source: 'withings',
        source_name: 'Withings',
        connected: true,
        connected_at: null,
      },
    ]);
    const disconnectIntegration = vi.fn().mockRejectedValue(new Error('fail'));
    const notify = vi.fn();
    useApp.mockReturnValue({
      notify,
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });

    render(<Integrations />);
    await screen.findByText('Отключить');
    fireEvent.click(screen.getByText('Отключить'));
    await waitFor(() =>
      expect(notify).toHaveBeenCalledWith('Не удалось изменить интеграцию')
    );
  });

  it('uses source as title when source_name missing', async () => {
    const loadIntegrationProviders = vi
      .fn()
      .mockResolvedValue([
        { source: 'garmin', connected: false, connected_at: null },
      ]);
    const disconnectIntegration = vi.fn();
    useApp.mockReturnValue({
      notify: vi.fn(),
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });
    render(<Integrations />);
    await screen.findByText('garmin');
    expect(screen.getByText('garmin')).toBeInTheDocument();
  });

  it('leaves other providers unchanged when toggling one', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([
      { source: 'a', source_name: 'A', connected: true, connected_at: null },
      { source: 'b', source_name: 'B', connected: true, connected_at: null },
    ]);
    const disconnectIntegration = vi.fn().mockResolvedValue({});
    const notify = vi.fn();
    useApp.mockReturnValue({
      notify,
      t: (ru, _en) => ru,
      loadIntegrationProviders,
      disconnectIntegration,
    });
    render(<Integrations />);
    await screen.findAllByText('Отключить');
    const buttons = screen.getAllByText('Отключить');
    fireEvent.click(buttons[0]);
    await waitFor(() =>
      expect(notify).toHaveBeenCalledWith('Интеграция отключена')
    );
    expect(screen.getAllByText('Отключить')).toHaveLength(1);
  });

  it('opens OpenWearables for disconnected provider and notifies', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([
      { source: 'garmin', connected: false, connected_at: null },
    ]);
    const disconnectIntegration = vi.fn();
    const notify = vi.fn();
    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null);
    const prev = import.meta.env.VITE_OPEN_WEARABLES_URL;
    import.meta.env.VITE_OPEN_WEARABLES_URL = 'https://ow.example.com/';

    try {
      useApp.mockReturnValue({
        notify,
        t: (ru, _en) => ru,
        loadIntegrationProviders,
        disconnectIntegration,
      });
      render(<Integrations />);
      await screen.findByText('garmin');
      fireEvent.click(screen.getByRole('button', { name: 'Подключить' }));

      expect(openSpy).toHaveBeenCalledWith(
        'https://ow.example.com?source=garmin',
        '_blank',
        'noopener,noreferrer'
      );
      expect(notify).toHaveBeenCalledWith(
        'Открываем OpenWearables для подключения «garmin».'
      );
      expect(disconnectIntegration).not.toHaveBeenCalled();
    } finally {
      import.meta.env.VITE_OPEN_WEARABLES_URL = prev;
      openSpy.mockRestore();
    }
  });

  it('opens OpenWearables from cloud chip and uses default base when env is empty', async () => {
    const loadIntegrationProviders = vi.fn().mockResolvedValue([]);
    const notify = vi.fn();
    const openSpy = vi.spyOn(window, 'open').mockImplementation(() => null);
    const prev = import.meta.env.VITE_OPEN_WEARABLES_URL;
    import.meta.env.VITE_OPEN_WEARABLES_URL = '';

    try {
      useApp.mockReturnValue({
        notify,
        t: (ru, _en) => ru,
        loadIntegrationProviders,
        disconnectIntegration: vi.fn(),
      });
      render(<Integrations />);
      await screen.findByRole('button', { name: 'Garmin' });
      fireEvent.click(screen.getByRole('button', { name: 'Garmin' }));

      expect(openSpy).toHaveBeenCalledWith(
        '/open-wearables?source=garmin',
        '_blank',
        'noopener,noreferrer'
      );
      expect(notify).toHaveBeenCalledWith(
        'Открываем OpenWearables для подключения «Garmin».'
      );
    } finally {
      import.meta.env.VITE_OPEN_WEARABLES_URL = prev;
      openSpy.mockRestore();
    }
  });
});
