import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BrowserRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AppProvider, useApp } from '../contexts/AppContext';
import Profile from './Profile';

vi.mock('../contexts/AppContext', async () => {
  const actual = await vi.importActual('../contexts/AppContext');
  return {
    ...actual,
    useApp: vi.fn(),
  };
});

const baseContext = (overrides = {}) => ({
  state: {
    screen: 'profile',
    theme: 'dark',
    highContrast: false,
    language: 'ru',
    activeDays: 12,
    onlineUsers: 8,
    profile: {
      name: 'Михаил',
      email: 'mih@example.com',
      twoFactor: false,
      devices: [],
    },
    friends: [],
    achievements: [],
    ...overrides.state,
  },
  t: (ru) => ru,
  canEdit: true,
  go: vi.fn(),
  openLegal: vi.fn(),
  toggleLanguage: vi.fn(),
  toggleTheme: vi.fn(),
  toggleHighContrast: vi.fn(),
  load2FAStatus: vi.fn(),
  setup2FA: vi.fn(),
  disable2FA: vi.fn().mockResolvedValue({}),
  loadProfile: vi.fn(),
  loadFriends: vi.fn(),
  loadAchievements: vi.fn().mockResolvedValue(undefined),
  addFriend: vi.fn().mockResolvedValue(true),
  loadFriendRequests: vi.fn().mockResolvedValue(undefined),
  searchUsers: vi.fn(),
  sendFriendRequest: vi.fn().mockResolvedValue(true),
  respondFriendRequest: vi.fn().mockResolvedValue(undefined),
  changePassword: vi.fn(),
  deleteAccount: vi.fn().mockReturnValue(true),
  uploadPhoto: vi.fn(),
  editProfile: vi.fn(),
  showDevices: vi.fn(),
  showRestrictions: vi.fn(),
  nutritionSettings: vi.fn(),
  searchFriends: vi.fn(),
  openFriendProfile: vi.fn(),
  showAchievement: vi.fn(),
  resumeSurvey: vi.fn(),
  ...overrides,
});

function renderProfile(context) {
  useApp.mockReturnValue(context);
  return render(
    <BrowserRouter>
      <AppProvider>
        <Profile />
      </AppProvider>
    </BrowserRouter>
  );
}

describe('Profile', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the profile card, achievements, friends, and settings', () => {
    renderProfile(
      baseContext({
        state: {
          profile: { name: 'Михаил', email: 'mih@example.com', devices: [] },
          achievements: [{ name: 'Первое достижение', done: true }],
          friends: [{ id: 1, name: 'Анна', online: true, status: 'gym' }],
        },
      })
    );

    expect(screen.getByText('FITPULSE IDENTITY')).toBeInTheDocument();
    expect(screen.getByText('Михаил')).toBeInTheDocument();
    expect(screen.getByText('Первое достижение')).toBeInTheDocument();
    expect(screen.getByText('Анна')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Тема/ })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Язык/ })).toBeInTheDocument();
    expect(screen.getByText('Удалить аккаунт')).toBeInTheDocument();
  });

  it('loads profile and two-factor status on mount', () => {
    const loadProfile = vi.fn();
    const load2FAStatus = vi.fn();
    renderProfile(baseContext({ loadProfile, load2FAStatus }));
    expect(loadProfile).toHaveBeenCalledTimes(1);
    expect(load2FAStatus).toHaveBeenCalledTimes(1);
  });

  it('opens the password form from the settings item', async () => {
    const user = userEvent.setup();
    renderProfile(baseContext());

    await user.click(
      screen.getAllByRole('button', { name: /Изменить пароль/ })[0]
    );

    expect(screen.getByRole('dialog', { name: 'Смена пароля' })).toBeVisible();
    expect(screen.getByLabelText('Текущий пароль')).toBeInTheDocument();
  });

  it('routes theme, language, contrast, and documents to their existing actions', () => {
    const context = baseContext();
    renderProfile(context);

    fireEvent.click(screen.getByRole('button', { name: /Тема/ }));
    fireEvent.click(screen.getByRole('button', { name: /Язык/ }));
    fireEvent.click(
      screen.getByRole('button', { name: /Режим высокой контрастности/ })
    );
    fireEvent.click(screen.getByRole('button', { name: 'Соглашение' }));

    expect(context.toggleTheme).toHaveBeenCalled();
    expect(context.toggleLanguage).toHaveBeenCalled();
    expect(context.toggleHighContrast).toHaveBeenCalled();
    expect(context.openLegal).toHaveBeenCalledWith('terms');
  });

  it('sets up two-factor authentication when disabled', async () => {
    const user = userEvent.setup();
    const setup2FA = vi.fn();
    renderProfile(baseContext({ setup2FA }));

    await user.click(screen.getByRole('button', { name: 'Включить' }));

    expect(setup2FA).toHaveBeenCalled();
  });

  it('disables two-factor authentication with the entered code', async () => {
    const user = userEvent.setup();
    const disable2FA = vi.fn().mockResolvedValue({});
    renderProfile(
      baseContext({
        state: { profile: { twoFactor: true, devices: [] } },
        disable2FA,
      })
    );

    await user.type(screen.getByLabelText('Код для отключения'), '123456');
    await user.click(screen.getByRole('button', { name: 'Отключить' }));

    await waitFor(() => {
      expect(disable2FA).toHaveBeenCalledWith('123456');
    });
  });

  it('confirms account deletion before navigating to login', async () => {
    const user = userEvent.setup();
    const context = baseContext();
    renderProfile(context);

    await user.click(screen.getByRole('button', { name: /Удалить аккаунт/ }));

    expect(context.deleteAccount).toHaveBeenCalled();
    expect(context.go).toHaveBeenCalledWith('login');
  });

  it('counts events coming from calendarEvents', () => {
    renderProfile(
      baseContext({
        state: {
          calendarEvents: {
            '2026-05-01': [{ title: 'A' }, { title: 'B' }],
            '2026-05-02': [{ title: 'C' }],
          },
        },
      })
    );

    const stat = screen.getByText('Событий').closest('button');
    expect(stat.querySelector('b').textContent).toBe('3');
  });

  it('saves the password and closes the modal', async () => {
    const context = baseContext();
    context.changePassword = vi.fn(() => Promise.resolve(true));
    renderProfile(context);

    fireEvent.click(
      screen.getAllByRole('button', { name: 'Изменить пароль', exact: true })[0]
    );
    expect(screen.getByRole('dialog', { name: 'Смена пароля' })).toBeVisible();

    fireEvent.click(
      screen.getByRole('button', { name: 'Сохранить', exact: true })
    );

    await waitFor(() => {
      expect(context.changePassword).toHaveBeenCalled();
      expect(screen.queryByRole('dialog', { name: 'Смена пароля' })).toBeNull();
    });
  });

  it('closes the password modal with the close button', () => {
    renderProfile(baseContext());

    fireEvent.click(
      screen.getAllByRole('button', { name: 'Изменить пароль', exact: true })[0]
    );
    fireEvent.click(screen.getByLabelText('Закрыть'));

    expect(screen.queryByRole('dialog', { name: 'Смена пароля' })).toBeNull();
  });

  it('closes the password modal from the backdrop', () => {
    renderProfile(baseContext());

    fireEvent.click(
      screen.getAllByRole('button', { name: 'Изменить пароль', exact: true })[0]
    );
    fireEvent.click(document.querySelector('.fp-modal-backdrop'));

    expect(screen.queryByRole('dialog', { name: 'Смена пароля' })).toBeNull();
  });

  it('opens achievements, friends and the survey', () => {
    const context = baseContext({
      state: {
        surveyDeferred: true,
        surveyCompleted: false,
        achievements: [{ name: 'Первый шаг', done: true, icon: 'fa-check' }],
        friends: [{ id: 1, name: 'Анна', added: true, status: 'online' }],
      },
    });
    renderProfile(context);

    fireEvent.click(screen.getByText('Первый шаг'));
    expect(context.showAchievement).toHaveBeenCalledWith('Первый шаг');

    fireEvent.click(screen.getByText('Анна'));
    expect(context.openFriendProfile).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'Анна' })
    );

    fireEvent.click(screen.getByText('Продолжить опрос'));
    expect(context.go).toHaveBeenCalledWith('survey');
  });

  it('opens the legal pages from the settings', () => {
    const context = baseContext();
    renderProfile(context);

    fireEvent.click(screen.getByRole('button', { name: 'Конфиденциальность' }));
    expect(context.openLegal).toHaveBeenLastCalledWith('privacy');

    fireEvent.click(
      screen.getByRole('button', { name: 'Персональные данные' })
    );
    expect(context.openLegal).toHaveBeenLastCalledWith('consent');
  });

  it('opens the edit-profile modal prefilled from state and saves the profile', async () => {
    const saveProfile = vi.fn().mockResolvedValue(true);
    const context = baseContext({
      state: {
        profile: {
          name: 'Михаил',
          email: 'mih@example.com',
          gender: 'male',
          age: 30,
          height_cm: 180,
          weight_kg: 75,
          devices: [],
        },
      },
      saveProfile,
    });
    renderProfile(context);

    fireEvent.click(
      screen.getByRole('button', { name: /Редактировать профиль/ })
    );
    expect(screen.getByRole('dialog', { name: 'Редактировать профиль' })).toBeVisible();
    expect(screen.getByLabelText('Имя')).toHaveValue('Михаил');

    fireEvent.change(screen.getByLabelText('Имя'), {
      target: { value: 'Михаил2' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить' }));

    await waitFor(() => {
      expect(saveProfile).toHaveBeenCalledWith(
        expect.objectContaining({ full_name: 'Михаил2' })
      );
      expect(
        screen.queryByRole('dialog', { name: 'Редактировать профиль' })
      ).toBeNull();
    });
  });

  it('changes the email from the edit-profile modal', async () => {
    const changeEmail = vi.fn().mockResolvedValue(true);
    const context = baseContext({ changeEmail });
    renderProfile(context);

    fireEvent.click(
      screen.getByRole('button', { name: /Редактировать профиль/ })
    );
    fireEvent.change(screen.getByLabelText('Новый email'), {
      target: { value: 'new@example.com' },
    });
    fireEvent.change(screen.getByLabelText('Текущий пароль'), {
      target: { value: 'secret' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Сменить email' }));

    await waitFor(() => {
      expect(changeEmail).toHaveBeenCalledWith('new@example.com', 'secret');
    });
  });

  it('shows the profile image and remove-photo action when a photo exists', () => {
    const removePhoto = vi.fn();
    renderProfile(
      baseContext({ state: { profileImage: 'photo.png' }, removePhoto })
    );

    expect(screen.getByRole('img', { name: 'Фото профиля' })).toHaveAttribute(
      'src',
      'photo.png'
    );
    fireEvent.click(screen.getByRole('button', { name: /Удалить фото/ }));
    expect(removePhoto).toHaveBeenCalled();
  });

  it('prefers backend achievements when present', () => {
    renderProfile(
      baseContext({
        state: {
          achievementsBackend: [{ name: 'Backend Award', done: true }],
          achievements: [{ name: 'Local Award', done: false }],
        },
      })
    );
    expect(screen.getByText('Backend Award')).toBeInTheDocument();
    expect(screen.queryByText('Local Award')).toBeNull();
  });

  it('falls back to the default online label for an unknown friend status', () => {
    renderProfile(
      baseContext({
        state: {
          friends: [{ id: 9, name: 'Олег', online: true, status: 'weird' }],
        },
      })
    );
    expect(screen.getByText('В сети')).toBeInTheDocument();
  });

  it('does not navigate when account deletion is declined', () => {
    const context = baseContext({ deleteAccount: vi.fn().mockReturnValue(false) });
    renderProfile(context);
    fireEvent.click(screen.getByRole('button', { name: /Удалить аккаунт/ }));
    expect(context.go).not.toHaveBeenCalledWith('login');
  });

  it('hides the add-friend button when the user cannot edit', () => {
    renderProfile(baseContext({ canEdit: false }));
    expect(
      screen.queryByRole('button', { name: /Добавить/ })
    ).toBeNull();
  });

  it('navigates to nutrition and reflects high-contrast state', () => {
    const context = baseContext({ state: { highContrast: true } });
    renderProfile(context);
    fireEvent.click(screen.getByRole('button', { name: /Питание/ }));
    expect(context.go).toHaveBeenCalledWith('nutrition');
    expect(screen.getByText('Вкл')).toBeInTheDocument();
  });

  it('searches friends, lists requests and sends a friend request', async () => {
    const searchUsers = vi.fn();
    const sendFriendRequest = vi.fn().mockResolvedValue(true);
    const context = baseContext({
      state: {
        friendRequests: [{ id: 'req1', display_name: 'Анна' }],
        userSearchResults: [{ user_id: 'u2', display_name: 'Иван', points: 50 }],
      },
      searchUsers,
      sendFriendRequest,
    });
    renderProfile(context);

    fireEvent.click(screen.getByRole('button', { name: /Добавить/ }));
    const dialog = screen.getByRole('dialog', { name: 'Друзья' });
    expect(dialog).toBeVisible();

    fireEvent.change(screen.getByLabelText('Поиск по имени'), {
      target: { value: 'Ив' },
    });
    expect(searchUsers).toHaveBeenCalledWith('Ив');

    fireEvent.click(within(dialog).getByRole('button', { name: 'Добавить' }));
    expect(sendFriendRequest).toHaveBeenCalledWith('u2');
  });

  it('shows search hints when there are no results', () => {
    renderProfile(
      baseContext({ state: { userSearchResults: [] } })
    );
    fireEvent.click(screen.getByRole('button', { name: /Добавить/ }));
    expect(screen.getByText('Введите минимум 2 символа')).toBeInTheDocument();
  });

  it('edits every profile field and closes the modal via the close button', () => {
    renderProfile(baseContext());
    fireEvent.click(
      screen.getByRole('button', { name: /Редактировать профиль/ })
    );
    fireEvent.change(screen.getByLabelText('Пол'), {
      target: { value: 'female' },
    });
    fireEvent.change(screen.getByLabelText('Возраст'), {
      target: { value: '25' },
    });
    fireEvent.change(screen.getByLabelText('Рост (см)'), {
      target: { value: '170' },
    });
    fireEvent.change(screen.getByLabelText('Вес (кг)'), {
      target: { value: '60' },
    });
    fireEvent.click(screen.getByLabelText('Закрыть'));
    expect(
      screen.queryByRole('dialog', { name: 'Редактировать профиль' })
    ).toBeNull();
  });

  it('closes the friends modal via the close button', () => {
    renderProfile(baseContext());
    fireEvent.click(screen.getByRole('button', { name: /Добавить/ }));
    fireEvent.click(screen.getByLabelText('Закрыть'));
    expect(screen.queryByRole('dialog', { name: 'Друзья' })).toBeNull();
  });
});
