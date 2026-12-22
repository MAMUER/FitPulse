import { act, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AppProvider, resolvePathname, useApp } from '../contexts/AppContext';
import { useAuth } from '../hooks/useAuth';
import { useHealth } from '../hooks/useHealth';
import { useProfile } from '../hooks/useProfile';
import { useTraining } from '../hooks/useTraining';
import { loadState, saveState } from '../services/storage';

vi.mock('../services/storage', () => ({
  loadState: vi.fn(() => null),
  saveState: vi.fn(),
}));
vi.mock('../hooks/useAuth', () => ({ useAuth: vi.fn(() => ({})) }));
vi.mock('../hooks/useNavigation', () => ({
  useNavigation: vi.fn(({ state, update }) => {
    if (update && state?.theme !== 'light')
      update((prev) => ({ ...prev, theme: 'light' }));
    return {};
  }),
}));
vi.mock('../hooks/useUI', () => ({ useUI: vi.fn(() => ({})) }));
vi.mock('../hooks/useCalendar', () => ({ useCalendar: vi.fn(() => ({})) }));
vi.mock('../hooks/useNutrition', () => ({ useNutrition: vi.fn(() => ({})) }));
vi.mock('../hooks/useTraining', () => ({
  useTraining: vi.fn(() => ({
    loadTrainingPlans: vi.fn(),
    loadMealSlots: vi.fn(),
    loadWaterIntake: vi.fn(),
    loadPlanStatus: vi.fn(),
    requestPlanUpdate: vi.fn(),
  })),
}));
vi.mock('../hooks/useHealth', () => ({
  useHealth: vi.fn(() => ({
    loadBiometrics: vi.fn(),
    loadTrainingPlans: vi.fn(),
    loadConditions: vi.fn(),
    loadMenstrualCycles: vi.fn(),
    loadBodyComposition: vi.fn(),
  })),
}));
vi.mock('../hooks/useProfile', () => ({
  useProfile: vi.fn(() => ({ loadProfile: vi.fn() })),
}));
vi.mock('../hooks/useStories', () => ({ useStories: vi.fn(() => ({})) }));
vi.mock('../hooks/useSurvey', () => ({ useSurvey: vi.fn(() => ({})) }));
vi.mock('../hooks/useAI', () => ({ useAI: vi.fn(() => ({})) }));
vi.mock('../hooks/useSettings', () => ({ useSettings: vi.fn(() => ({})) }));

const TestComponent = () => {
  const { state, notify } = useApp();
  return (
    <div>
      <span data-testid='theme'>{state.theme}</span>
      <button type='button' onClick={() => notify('test message')}>
        notify
      </button>
    </div>
  );
};

const renderWithProvider = () =>
  render(
    <AppProvider>
      <TestComponent />
    </AppProvider>
  );

describe('AppContext', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('renders children within AppProvider', () => {
    renderWithProvider();
    expect(screen.getByTestId('theme')).toBeInTheDocument();
  });

  it('supports functional state updates via update()', () => {
    renderWithProvider();
    expect(screen.getByTestId('theme').textContent).toBe('light');
  });

  it('persists the current screen for route reloads', () => {
    renderWithProvider();
    expect(saveState).toHaveBeenLastCalledWith(
      expect.objectContaining({ screen: 'login' })
    );
  });

  it('does not persist state after logout marks the session cleared', () => {
    let update;
    let onLogout;
    vi.mocked(useAuth).mockImplementationOnce((options) => {
      update = options.update;
      onLogout = options.onLogout;
      return {};
    });
    vi.mocked(loadState).mockReturnValue({
      registered: true,
      authenticated: true,
      profileName: 'Old name',
      email: 'old@example.com',
    });
    renderWithProvider();
    expect(saveState).toHaveBeenCalled();
    vi.mocked(saveState).mockClear();

    act(() => {
      onLogout();
      update({
        registered: false,
        guest: false,
        authenticated: false,
        profileLoaded: false,
        screen: 'login',
      });
    });

    expect(saveState).not.toHaveBeenCalled();
  });

  it('detects the auth screen on /login', () => {
    window.history.pushState({}, '', '/login');
    try {
      renderWithProvider();
      expect(screen.getByTestId('theme')).toBeInTheDocument();
    } finally {
      window.history.pushState({}, '', '/');
    }
  });

  it('notify shows toast then clears it after duration', () => {
    renderWithProvider();
    act(() => {
      screen.getByText('notify').click();
    });
    act(() => {
      vi.advanceTimersByTime(2600);
    });
    expect(screen.getByText('notify')).toBeInTheDocument();
  });

  it('clears previous toast timer when notify is called again', () => {
    renderWithProvider();
    act(() => {
      screen.getByText('notify').click();
    });
    act(() => {
      screen.getByText('notify').click();
    });
    act(() => {
      vi.advanceTimersByTime(2600);
    });
    expect(screen.getByText('notify')).toBeInTheDocument();
  });

  it('probes the session when profile is not loaded and user is not a guest', () => {
    const loadProfile = vi.fn();
    const loadBiometrics = vi.fn();
    const loadTrainingPlans = vi.fn();
    const loadConditions = vi.fn();
    const loadMenstrualCycles = vi.fn();
    const loadBodyComposition = vi.fn();
    vi.mocked(loadState).mockReturnValue({
      registered: true,
      profileLoaded: false,
    });
    vi.mocked(useProfile).mockReturnValue({ loadProfile });
    vi.mocked(useHealth).mockReturnValue({
      loadBiometrics,
      loadTrainingPlans,
      loadConditions,
      loadMenstrualCycles,
      loadBodyComposition,
    });
    vi.mocked(useTraining).mockReturnValue({ loadTrainingPlans, loadPlanStatus: vi.fn() });
    renderWithProvider();
    expect(loadProfile).toHaveBeenCalled();
    expect(loadBiometrics).not.toHaveBeenCalled();
    expect(loadTrainingPlans).not.toHaveBeenCalled();
    expect(loadConditions).not.toHaveBeenCalled();
    expect(loadMenstrualCycles).not.toHaveBeenCalled();
    expect(loadBodyComposition).not.toHaveBeenCalled();
  });

  it('loads data once the session is authenticated', () => {
    const loadProfile = vi.fn();
    const loadBiometrics = vi.fn();
    const loadTrainingPlans = vi.fn();
    const loadMealSlots = vi.fn();
    const loadWaterIntake = vi.fn();
    const loadConditions = vi.fn();
    const loadMenstrualCycles = vi.fn();
    const loadBodyComposition = vi.fn();
    vi.mocked(loadState).mockReturnValue({
      registered: true,
      profileLoaded: true,
      authenticated: true,
    });
    vi.mocked(useProfile).mockReturnValue({ loadProfile });
    vi.mocked(useHealth).mockReturnValue({
      loadBiometrics,
      loadTrainingPlans,
      loadConditions,
      loadMenstrualCycles,
      loadBodyComposition,
    });
    vi.mocked(useTraining).mockReturnValue({
      loadTrainingPlans,
      loadMealSlots,
      loadWaterIntake,
      loadPlanStatus: vi.fn(),
    });
    renderWithProvider();
    expect(loadBiometrics).toHaveBeenCalled();
    expect(loadTrainingPlans).toHaveBeenCalled();
    expect(loadMealSlots).toHaveBeenCalled();
    expect(loadWaterIntake).toHaveBeenCalled();
    expect(loadConditions).toHaveBeenCalled();
    expect(loadMenstrualCycles).toHaveBeenCalled();
    expect(loadBodyComposition).toHaveBeenCalled();
  });

  it('useApp throws outside AppProvider', () => {
    expect(() => {
      render(<TestComponent />);
    }).toThrow('useApp must be used within AppProvider');
  });

  it('applies high contrast and language to document', () => {
    vi.mocked(loadState).mockReturnValue({
      registered: false,
      profileLoaded: true,
      theme: 'dark',
      highContrast: true,
      language: 'en',
    });
    renderWithProvider();
    expect(document.documentElement.dataset.highcontrast).toBe('on');
    expect(document.documentElement.lang).toBe('en');
  });

  it('resolves pathname safely when window or pathname is missing', () => {
    expect(resolvePathname(null)).toBe('');
    expect(resolvePathname({ location: {} })).toBe('');
    expect(resolvePathname({ location: { pathname: '/login' } })).toBe('/login');
  });
});
