import { act, renderHook, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as api from '../services/api';
import { useProfile } from './useProfile';

vi.mock('../services/api', () => ({
  saveProfile: vi.fn(),
  changePassword: vi.fn(),
  deleteAccount: vi.fn(),
  loadProfile: vi.fn(),
  loadFriends: vi.fn(),
  addFriend: vi.fn(),
  removeFriend: vi.fn(),
  loadLeaderboard: vi.fn(),
  syncLeaderboard: vi.fn(),
  searchUsers: vi.fn(),
  sendFriendRequest: vi.fn(),
  loadFriendRequests: vi.fn(),
  respondFriendRequest: vi.fn(),
  reportUser: vi.fn(),
  changeEmail: vi.fn(),
}));

function makeState(overrides = {}) {
  return {
    profile: {
      name: 'Михаил',
      email: 'mih@example.com',
      gender: 'male',
      status: 'Активен',
      bio: '',
      phone: '',
      devices: [],
    },
    friends: [],
    achievements: [],
    ...overrides,
  };
}

let state;
let update;
let notify;
let result;

function setup(overrides = {}) {
  state = makeState(overrides);
  update = vi.fn();
  notify = vi.fn();
  result = renderHook(() => useProfile({ state, update, notify })).result;
}

function setValue(id, value) {
  const el = document.getElementById(id);
  if (el) el.value = value;
}

beforeEach(() => {
  vi.resetAllMocks();
  for (const id of ['oldPass', 'newPass', 'newPass2']) {
    const el = document.createElement('input');
    el.id = id;
    document.body.appendChild(el);
  }
  api.deleteAccount.mockResolvedValue(true);
});

describe('useProfile', () => {
  it('returns all profile callbacks', () => {
    setup();
    expect(Object.keys(result.current).sort()).toEqual([
      'addFriend',
      'changeEmail',
      'changePassword',
      'deleteAccount',
      'editProfile',
      'loadFriendRequests',
      'loadFriends',
      'loadLeaderboard',
      'loadProfile',
      'openFriendProfile',
      'removeFriendById',
      'removePhoto',
      'reportUser',
      'respondFriendRequest',
      'saveProfile',
      'searchFriends',
      'searchUsers',
      'sendFriendRequest',
      'showAchievement',
      'showAchievementsList',
      'showDevices',
      'syncLeaderboard',
      'toggleFriendAdded',
      'uploadPhoto',
    ]);
  });

  it('editProfile stops when name prompt is cancelled', async () => {
    setup();
    window.prompt = vi.fn().mockReturnValue(null);
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).not.toHaveBeenCalled();
    expect(update).not.toHaveBeenCalled();
  });

  it('editProfile stops when status prompt is cancelled', async () => {
    setup();
    window.prompt = vi
      .fn()
      .mockReturnValueOnce('Новое имя')
      .mockReturnValueOnce(null);
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).not.toHaveBeenCalled();
  });

  it('editProfile stops when bio prompt is cancelled', async () => {
    setup();
    window.prompt = vi
      .fn()
      .mockReturnValueOnce('Новое имя')
      .mockReturnValueOnce('Новый статус')
      .mockReturnValueOnce(null);
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).not.toHaveBeenCalled();
  });

  it('editProfile stops when phone prompt is cancelled', async () => {
    setup();
    window.prompt = vi
      .fn()
      .mockReturnValueOnce('Новое имя')
      .mockReturnValueOnce('Новый статус')
      .mockReturnValueOnce('О себе')
      .mockReturnValueOnce(null);
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).not.toHaveBeenCalled();
  });

  it('editProfile saves profile', async () => {
    setup({ profile: { ...makeState().profile, bio: 'Бегун', phone: '123' } });
    window.prompt = vi
      .fn()
      .mockReturnValueOnce(' Новое имя ')
      .mockReturnValueOnce(' Новый статус ')
      .mockReturnValueOnce(' Новое обо мне ')
      .mockReturnValueOnce(' 999 ');
    api.saveProfile.mockResolvedValue({});
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).toHaveBeenCalledWith({
      full_name: ' Новое имя ',
      gender: 'male',
      phone: ' 999 ',
      bio: ' Новое обо мне ',
      status: ' Новый статус ',
    });
    expect(update).toHaveBeenCalledWith({
      profile: {
        name: 'Новое имя',
        email: 'mih@example.com',
        gender: 'male',
        status: 'Новый статус',
        bio: 'Новое обо мне',
        phone: '999',
        devices: [],
      },
    });
    expect(notify).toHaveBeenCalledWith('Профиль обновлён');
  });

  it('editProfile keeps previous name when blank', async () => {
    setup();
    window.prompt = vi
      .fn()
      .mockReturnValueOnce('   ')
      .mockReturnValueOnce('   ')
      .mockReturnValueOnce('')
      .mockReturnValueOnce('');
    api.saveProfile.mockResolvedValue({});
    await act(async () => {
      await result.current.editProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profile: expect.objectContaining({
        name: 'Михаил',
        status: '',
        bio: '',
        phone: '',
      }),
    });
  });

  it('editProfile notifies on failure', async () => {
    setup();
    window.prompt = vi.fn().mockReturnValue('value');
    api.saveProfile.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.editProfile();
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Ошибка обновления профиля');
  });

  it('changePassword updates profile', async () => {
    setup();
    setValue('oldPass', 'OldPass1!');
    setValue('newPass', 'Xj7#mQ2!vR');
    setValue('newPass2', 'Xj7#mQ2!vR');
    api.changePassword.mockResolvedValue({ status: 'ok' });

    await result.current.changePassword();

    expect(api.changePassword).toHaveBeenCalledWith(
      'OldPass1!',
      'Xj7#mQ2!vR',
      'Xj7#mQ2!vR'
    );
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, password: '' },
    });
    expect(notify).toHaveBeenCalled();
  });

  it('changePassword surfaces validation errors', async () => {
    setup();
    setValue('oldPass', 'OldPass1!');
    setValue('newPass', 'Xj7#mQ2!vR');
    setValue('newPass2', 'Xj7#mQ2!vZ');
    await result.current.changePassword();
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalled();
    expect(api.changePassword).not.toHaveBeenCalled();
  });
  it('deleteAccount clears data when confirmed', () => {
    setup();
    window.confirm = vi.fn().mockReturnValue(true);
    result.current.deleteAccount();
    expect(api.deleteAccount).toHaveBeenCalled();
    expect(update).toHaveBeenCalledWith({
      registered: false,
      guest: false,
      screen: 'login',
    });
    expect(notify).toHaveBeenCalledWith(
      'Аккаунт удалён. Локальные данные очищены.'
    );
  });

  it('deleteAccount does nothing when cancelled', () => {
    setup();
    window.confirm = vi.fn().mockReturnValue(false);
    result.current.deleteAccount();
    expect(api.deleteAccount).not.toHaveBeenCalled();
    expect(update).not.toHaveBeenCalled();
  });

  it('deleteAccount continues when backend call fails', () => {
    setup();
    window.confirm = vi.fn().mockReturnValue(true);
    api.deleteAccount.mockRejectedValue(new Error('boom'));
    expect(() => result.current.deleteAccount()).not.toThrow();
    expect(update).toHaveBeenCalledWith({
      registered: false,
      guest: false,
      screen: 'login',
    });
    expect(notify).toHaveBeenCalledWith(
      'Аккаунт удалён. Локальные данные очищены.'
    );
  });

  it('searchFriends notifies when nothing found', () => {
    setup({ friends: [{ name: 'Анна', id: '1', added: false }] });
    window.prompt = vi.fn().mockReturnValue('zzz');
    result.current.searchFriends();
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Ничего не найдено');
  });

  it('searchFriends stops on empty query', () => {
    setup({ friends: [{ name: 'Анна', id: '1', added: false }] });
    window.prompt = vi.fn().mockReturnValue('');
    result.current.searchFriends();
    expect(update).not.toHaveBeenCalled();
  });

  it('searchFriends toggles friend by name', () => {
    setup({ friends: [{ name: 'Анна', id: '1', added: false }] });
    window.prompt = vi.fn().mockReturnValue('АН');
    result.current.searchFriends();
    expect(update).toHaveBeenCalledWith({
      friends: [{ name: 'Анна', id: '1', added: true }],
      profile: { ...state.profile, friends: 1 },
    });
  });

  it('searchFriends toggles friend by id', () => {
    setup({ friends: [{ name: 'Анна', id: '7', added: true }] });
    window.prompt = vi.fn().mockReturnValue('7');
    result.current.searchFriends();
    expect(update).toHaveBeenCalledWith({
      friends: [{ name: 'Анна', id: '7', added: false }],
      profile: { ...state.profile, friends: 0 },
    });
  });

  it('showDevices adds a device', () => {
    setup();
    window.prompt = vi.fn().mockReturnValue(' Apple Watch ');
    result.current.showDevices();
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, devices: ['Apple Watch'] },
    });
  });

  it('showDevices removes last device', () => {
    setup({ profile: { ...makeState().profile, devices: ['Watch', 'Ring'] } });
    window.prompt = vi.fn().mockReturnValue('');
    result.current.showDevices();
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, devices: ['Watch'] },
    });
  });

  it('showDevices keeps list when empty and blank', () => {
    setup({ profile: { ...makeState().profile, devices: [] } });
    window.prompt = vi.fn().mockReturnValue('');
    result.current.showDevices();
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, devices: [] },
    });
  });

  it('showDevices stops when cancelled', () => {
    setup();
    window.prompt = vi.fn().mockReturnValue(null);
    result.current.showDevices();
    expect(update).not.toHaveBeenCalled();
  });

  it('loadProfile merges backend data', async () => {
    setup({
      profile: {
        name: 'А',
        email: 'a@b.com',
        gender: 'other',
        phone: '1',
        bio: 'x',
        status: 'y',
        devices: ['d'],
      },
    });
    api.loadProfile.mockResolvedValue({
      profile: {
        full_name: 'Михаил Б',
        email: 'new@example.com',
        gender: 'male',
        phone: '999',
        bio: 'Бегун',
        status: 'Активен',
      },
    });
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profile: {
        name: 'Михаил Б',
        email: 'new@example.com',
        gender: 'male',
        age: undefined,
        height_cm: undefined,
        weight_kg: undefined,
        status: 'Активен',
        bio: 'Бегун',
        phone: '999',
        devices: ['d'],
      },
      profileLoaded: true,
      authenticated: true,
      registered: true,
    });
  });

  it('loadProfile falls back to existing fields', async () => {
    setup();
    api.loadProfile.mockResolvedValue({ profile: { full_name: 'Другое' } });
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profile: expect.objectContaining({
        name: 'Другое',
        email: 'mih@example.com',
      }),
      profileLoaded: true,
      authenticated: true,
      registered: true,
    });
  });

  it('loadProfile marks loaded when payload empty', async () => {
    setup();
    api.loadProfile.mockResolvedValue({});
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profileLoaded: true,
      authenticated: true,
      registered: true,
    });
  });

  it('loadProfile marks loaded on error', async () => {
    setup();
    api.loadProfile.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profileLoaded: true,
      authenticated: false,
    });
  });

  it('saveProfile notifies on success', async () => {
    setup();
    api.saveProfile.mockResolvedValue({});
    let ok;
    await act(async () => {
      ok = await result.current.saveProfile({ full_name: 'Михаил' });
    });
    expect(api.saveProfile).toHaveBeenCalledWith({ full_name: 'Михаил' });
    expect(notify).toHaveBeenCalledWith('Профиль сохранён');
    expect(ok).toBe(true);
  });

  it('saveProfile notifies on failure', async () => {
    setup();
    api.saveProfile.mockRejectedValue(new Error('boom'));
    let ok;
    await act(async () => {
      ok = await result.current.saveProfile({});
    });
    expect(notify).toHaveBeenCalledWith('Ошибка сохранения профиля');
    expect(ok).toBe(false);
  });

  it('uploadPhoto ignores missing file', () => {
    setup();
    result.current.uploadPhoto({ target: { files: [] } });
    expect(update).not.toHaveBeenCalled();
  });

  it('uploadPhoto stores data url', async () => {
    setup();
    const file = new File(['binary'], 'photo.png', { type: 'image/png' });
    await act(async () => {
      result.current.uploadPhoto({ target: { files: [file] } });
    });
    await waitFor(() => expect(update).toHaveBeenCalled());
    expect(update).toHaveBeenCalledWith({
      profileImage: expect.stringContaining('data:'),
    });
  });

  it('removePhoto clears the profile image', () => {
    setup();
    act(() => {
      result.current.removePhoto();
    });
    expect(update).toHaveBeenCalledWith({ profileImage: '' });
    expect(notify).toHaveBeenCalled();
  });

  it('toggleFriendAdded toggles by name', () => {
    setup({
      friends: [
        { name: 'Анна', id: '1', added: false },
        { name: 'Иван', id: '2', added: true },
      ],
    });
    result.current.toggleFriendAdded('Анна');
    expect(update).toHaveBeenCalledWith({
      friends: [
        { name: 'Анна', id: '1', added: true },
        { name: 'Иван', id: '2', added: true },
      ],
      profile: { ...state.profile, friends: 2 },
    });
  });

  it('toggleFriendAdded toggles by id when value is string id', () => {
    setup({
      friends: [
        { name: 'Анна', id: '1', added: false },
        { name: 'Иван', id: '2', added: true },
      ],
    });
    result.current.toggleFriendAdded('2');
    expect(update).toHaveBeenCalledWith({
      friends: [
        { name: 'Анна', id: '1', added: false },
        { name: 'Иван', id: '2', added: false },
      ],
      profile: { ...state.profile, friends: 0 },
    });
  });

  it('toggleFriendAdded toggles by index', () => {
    setup({
      friends: [
        { name: 'Анна', id: '1', added: false },
        { name: 'Иван', id: '2', added: true },
      ],
    });
    result.current.toggleFriendAdded(1);
    expect(update).toHaveBeenCalledWith({
      friends: [
        { name: 'Анна', id: '1', added: false },
        { name: 'Иван', id: '2', added: false },
      ],
      profile: { ...state.profile, friends: 0 },
    });
  });

  it('toggleFriendAdded ignores unknown friend', () => {
    setup({ friends: [] });
    result.current.toggleFriendAdded('Анна');
    expect(update).not.toHaveBeenCalled();
  });

  it('openFriendProfile selects friend by name', () => {
    const friend = { name: 'Анна', id: '1' };
    setup({ friends: [friend] });
    result.current.openFriendProfile('Анна');
    expect(update).toHaveBeenCalledWith({ selectedFriend: friend });
  });

  it('openFriendProfile selects friend by object', () => {
    const friend = { name: 'Анна', id: '1' };
    setup({ friends: [] });
    result.current.openFriendProfile(friend);
    expect(update).toHaveBeenCalledWith({ selectedFriend: friend });
  });

  it('openFriendProfile notifies when missing', () => {
    setup({ friends: [] });
    result.current.openFriendProfile('Нет');
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Пользователь не найден');
  });

  it('showAchievement selects achievement', () => {
    const ach = { name: 'Водный баланс' };
    setup({ achievements: [ach] });
    result.current.showAchievement('Водный баланс');
    expect(update).toHaveBeenCalledWith({ selectedAchievement: ach });
  });

  it('showAchievement ignores unknown achievement', () => {
    setup({ achievements: [] });
    result.current.showAchievement('Нет');
    expect(update).not.toHaveBeenCalled();
  });

  it('showAchievementsList clears selection', () => {
    setup();
    result.current.showAchievementsList();
    expect(update).toHaveBeenCalledWith({ selectedAchievement: null });
  });

  it('changePassword with empty inputs notifies nothing extra', async () => {
    setup();
    for (const id of ['oldPass', 'newPass', 'newPass2']) {
      const el = document.getElementById(id);
      if (el) el.value = '';
    }
    api.changePassword.mockResolvedValue({ status: 'ok' });

    await result.current.changePassword();

    expect(notify).toHaveBeenCalled();
    expect(api.changePassword).not.toHaveBeenCalled();
  });
  it('showDevices pops when empty name', () => {
    window.prompt = vi.fn().mockReturnValue('   ');
    setup({ profile: { name: 'M', devices: ['dev1'] } });
    result.current.showDevices();
    expect(update).toHaveBeenCalledWith({
      profile: { name: 'M', devices: [] },
    });
  });

  it('showDevices pushes when name provided', () => {
    window.prompt = vi.fn().mockReturnValue('dev2');
    setup({ profile: { name: 'M', devices: [] } });
    result.current.showDevices();
    expect(update).toHaveBeenCalledWith({
      profile: { name: 'M', devices: ['dev2'] },
    });
  });

  it('toggleFriendAdded ignores missing friend', () => {
    setup({ friends: [] });
    result.current.toggleFriendAdded('nobody');
    expect(update).not.toHaveBeenCalled();
  });

  it('openFriendProfile notifies when not found', () => {
    setup({ friends: [] });
    result.current.openFriendProfile('nobody');
    expect(notify).toHaveBeenCalledWith('Пользователь не найден');
  });

  it('showAchievement does nothing when not found', () => {
    setup({ achievements: [] });
    result.current.showAchievement('nope');
    expect(update).not.toHaveBeenCalled();
  });

  it('searchFriends reports nothing found', () => {
    window.prompt = vi.fn().mockReturnValue('zzz');
    setup({ friends: [{ id: 1, name: 'Alice', added: false }] });
    result.current.searchFriends();
    expect(notify).toHaveBeenCalledWith('Ничего не найдено');
  });

  it('loadProfile updates with partial data', async () => {
    api.loadProfile.mockResolvedValue({ profile: { full_name: 'NewName' } });
    setup({
      profile: {
        name: 'Old',
        email: 'e@e.com',
        gender: 'm',
        phone: '1',
        bio: 'b',
        status: 's',
      },
    });
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith(
      expect.objectContaining({ profileLoaded: true })
    );
  });

  it('loadProfile handles missing profile data', async () => {
    api.loadProfile.mockResolvedValue({});
    setup();
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profileLoaded: true,
      authenticated: true,
      registered: true,
    });
  });

  it('loadProfile handles error', async () => {
    api.loadProfile.mockRejectedValue(new Error('boom'));
    setup();
    await act(async () => {
      await result.current.loadProfile();
    });
    expect(update).toHaveBeenCalledWith({
      profileLoaded: true,
      authenticated: false,
    });
  });

  it('editProfile evaluates status fallback when status missing', async () => {
    window.prompt = vi
      .fn()
      .mockReturnValueOnce('NewName')
      .mockReturnValueOnce(null);
    setup({
      profile: {
        name: 'M',
        status: '',
        email: 'e@e.com',
        gender: 'm',
        phone: '',
        bio: '',
        devices: [],
      },
    });
    await act(async () => {
      await result.current.editProfile();
    });
    expect(api.saveProfile).not.toHaveBeenCalled();
  });

  it('searchFriends matches friend by id when name missing', () => {
    window.prompt = vi.fn().mockReturnValue('42');
    setup({
      friends: [{ id: 42, name: '', added: false }],
      profile: {
        name: 'M',
        friends: 0,
        email: 'e@e.com',
        gender: 'm',
        phone: '',
        bio: '',
        status: 's',
        devices: [],
      },
    });
    result.current.searchFriends();
    expect(update).toHaveBeenCalled();
  });

  it('toggleFriendAdded by numeric index', () => {
    setup({
      friends: [{ id: 1, name: 'A', added: false }],
      profile: {
        name: 'M',
        friends: 0,
        email: 'e@e.com',
        gender: 'm',
        phone: '',
        bio: '',
        status: 's',
        devices: [],
      },
    });
    result.current.toggleFriendAdded(0);
    expect(update).toHaveBeenCalled();
  });

  it('openFriendProfile finds by object', () => {
    const friend = { id: 2, name: 'Bob', added: true };
    setup({
      friends: [friend],
      profile: {
        name: 'M',
        friends: 1,
        email: 'e@e.com',
        gender: 'm',
        phone: '',
        bio: '',
        status: 's',
        devices: [],
      },
    });
    result.current.openFriendProfile(friend);
    expect(update).toHaveBeenCalledWith({ selectedFriend: friend });
  });

  it('searchFriends handles a missing friends list', () => {
    setup({ friends: undefined, profile: { name: 'Михаил' } });
    window.prompt = vi.fn().mockReturnValueOnce('Анна');

    result.current.searchFriends();

    expect(notify).toHaveBeenCalledWith('Ничего не найдено');
  });

  it('searchFriends matches by id when the name does not match', () => {
    setup({
      friends: [{ name: 'Анна', id: 7 }],
      profile: { name: 'Михаил' },
    });
    window.prompt = vi.fn().mockReturnValueOnce('7');

    result.current.searchFriends();

    expect(update).toHaveBeenCalled();
  });

  it('showDevices handles a profile without devices', () => {
    setup({ profile: { name: 'Михаил' } });
    window.prompt = vi.fn().mockReturnValueOnce('Телефон');

    result.current.showDevices();

    expect(update).toHaveBeenCalledWith({
      profile: { name: 'Михаил', devices: ['Телефон'] },
    });
  });

  it('loadProfile falls back to the current name when the payload has none', async () => {
    api.loadProfile.mockResolvedValue({
      profile: { email: 'new@example.com' },
    });
    setup();

    await act(async () => {
      await result.current.loadProfile();
    });

    expect(update.mock.calls[0][0].profile).toMatchObject({
      name: 'Михаил',
      email: 'new@example.com',
    });
  });

  it('toggleFriendAdded handles a missing friends list', () => {
    setup({ friends: undefined, profile: { name: 'Михаил' } });

    result.current.toggleFriendAdded('Анна');

    expect(update).not.toHaveBeenCalled();
  });

  it('openFriendProfile handles a missing friends list', () => {
    setup({ friends: undefined, profile: { name: 'Михаил' } });

    result.current.openFriendProfile('Анна');

    expect(notify).toHaveBeenCalledWith('Пользователь не найден');
  });

  it('showAchievement handles a missing achievements list', () => {
    setup({ achievements: undefined, profile: { name: 'Михаил' } });

    result.current.showAchievement('Первая цель');

    expect(update).not.toHaveBeenCalled();
  });
});

describe('useProfile — social, leaderboard and reports', () => {
  it('loadFriends stores friends', async () => {
    api.loadFriends.mockResolvedValue({ friends: [{ id: 'f1' }] });
    await act(async () => {
      await result.current.loadFriends();
    });
    expect(update).toHaveBeenCalledWith({ friends: [{ id: 'f1' }] });
  });

  it('loadFriends ignores backend errors', async () => {
    api.loadFriends.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.loadFriends();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('addFriend validates the name', async () => {
    let ok = true;
    await act(async () => {
      ok = await result.current.addFriend('   ');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Введите имя друга');
    expect(api.addFriend).not.toHaveBeenCalled();
  });

  it('addFriend posts, notifies and reloads', async () => {
    api.addFriend.mockResolvedValue({});
    api.loadFriends.mockResolvedValue({ friends: [] });
    let ok = false;
    await act(async () => {
      ok = await result.current.addFriend('Иван');
    });
    expect(ok).toBe(true);
    expect(api.addFriend).toHaveBeenCalledWith('Иван', '', 'offline');
    expect(notify).toHaveBeenCalledWith('Друг добавлен');
    expect(api.loadFriends).toHaveBeenCalled();
  });

  it('addFriend handles errors', async () => {
    api.addFriend.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.addFriend('Иван');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Не удалось добавить друга');
  });

  it('removeFriendById notifies and reloads', async () => {
    api.removeFriend.mockResolvedValue({});
    api.loadFriends.mockResolvedValue({ friends: [] });
    await act(async () => {
      await result.current.removeFriendById('f1');
    });
    expect(api.removeFriend).toHaveBeenCalledWith('f1');
    expect(notify).toHaveBeenCalledWith('Друг удалён');
  });

  it('removeFriendById handles errors', async () => {
    api.removeFriend.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.removeFriendById('f1');
    });
    expect(notify).toHaveBeenCalledWith('Не удалось удалить друга');
  });

  it('loadLeaderboard stores the leaderboard', async () => {
    api.loadLeaderboard.mockResolvedValue({ leaderboard: [{ id: 'u1' }] });
    await act(async () => {
      await result.current.loadLeaderboard();
    });
    expect(update).toHaveBeenCalledWith({ leaderboard: [{ id: 'u1' }] });
  });

  it('loadLeaderboard ignores malformed payloads', async () => {
    api.loadLeaderboard.mockResolvedValue({});
    await act(async () => {
      await result.current.loadLeaderboard();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('loadLeaderboard ignores errors', async () => {
    api.loadLeaderboard.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.loadLeaderboard();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('syncLeaderboard sends stats then reloads', async () => {
    api.syncLeaderboard.mockResolvedValue({});
    api.loadLeaderboard.mockResolvedValue({ leaderboard: [] });
    await act(async () => {
      await result.current.syncLeaderboard();
    });
    expect(api.syncLeaderboard).toHaveBeenCalledWith({
      display_name: 'Михаил',
      points: 0,
      xp: 0,
      workouts: 0,
    });
    expect(api.loadLeaderboard).toHaveBeenCalled();
  });

  it('syncLeaderboard swallows errors', async () => {
    api.syncLeaderboard.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.syncLeaderboard();
    });
    expect(api.loadLeaderboard).not.toHaveBeenCalled();
  });

  it('searchUsers clears results for a short query', async () => {
    await act(async () => {
      await result.current.searchUsers('a');
    });
    expect(update).toHaveBeenCalledWith({ userSearchResults: [] });
    expect(api.searchUsers).not.toHaveBeenCalled();
  });

  it('searchUsers stores the users list', async () => {
    api.searchUsers.mockResolvedValue({ users: [{ id: 'u1' }] });
    await act(async () => {
      await result.current.searchUsers('иван');
    });
    expect(update).toHaveBeenCalledWith({ userSearchResults: [{ id: 'u1' }] });
  });

  it('searchUsers clears results on error', async () => {
    api.searchUsers.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.searchUsers('иван');
    });
    expect(update).toHaveBeenCalledWith({ userSearchResults: [] });
  });

  it('sendFriendRequest notifies on success', async () => {
    api.sendFriendRequest.mockResolvedValue({});
    let ok = false;
    await act(async () => {
      ok = await result.current.sendFriendRequest('u2');
    });
    expect(ok).toBe(true);
    expect(notify).toHaveBeenCalledWith('Заявка отправлена');
  });

  it('sendFriendRequest notifies on failure', async () => {
    api.sendFriendRequest.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.sendFriendRequest('u2');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Не удалось отправить заявку');
  });

  it('loadFriendRequests stores requests', async () => {
    api.loadFriendRequests.mockResolvedValue({ requests: [{ id: 'r1' }] });
    await act(async () => {
      await result.current.loadFriendRequests();
    });
    expect(update).toHaveBeenCalledWith({ friendRequests: [{ id: 'r1' }] });
  });

  it('loadFriendRequests ignores errors', async () => {
    api.loadFriendRequests.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.loadFriendRequests();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('respondFriendRequest accepts and refreshes lists', async () => {
    api.respondFriendRequest.mockResolvedValue({});
    api.loadFriendRequests.mockResolvedValue({ requests: [] });
    api.loadFriends.mockResolvedValue({ friends: [] });
    await act(async () => {
      await result.current.respondFriendRequest('r1', 'accept');
    });
    expect(notify).toHaveBeenCalledWith('Заявка принята');
    expect(api.loadFriendRequests).toHaveBeenCalled();
    expect(api.loadFriends).toHaveBeenCalled();
  });

  it('respondFriendRequest declines', async () => {
    api.respondFriendRequest.mockResolvedValue({});
    api.loadFriendRequests.mockResolvedValue({ requests: [] });
    api.loadFriends.mockResolvedValue({ friends: [] });
    await act(async () => {
      await result.current.respondFriendRequest('r1', 'decline');
    });
    expect(notify).toHaveBeenCalledWith('Заявка отклонена');
  });

  it('respondFriendRequest handles errors', async () => {
    api.respondFriendRequest.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.respondFriendRequest('r1', 'accept');
    });
    expect(notify).toHaveBeenCalledWith('Не удалось обработать заявку');
  });

  it('reportUser notifies on success', async () => {
    api.reportUser.mockResolvedValue({});
    let ok = false;
    await act(async () => {
      ok = await result.current.reportUser('u1');
    });
    expect(ok).toBe(true);
    expect(notify).toHaveBeenCalledWith('Жалоба отправлена');
  });

  it('reportUser notifies on failure', async () => {
    api.reportUser.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.reportUser('u1');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Не удалось отправить жалобу');
  });


  it('changePassword uses fallback message when error has no message', async () => {
    setup();
    setValue('oldPass', 'OldPass1!');
    setValue('newPass', 'Xj7#mQ2!vR');
    setValue('newPass2', 'Xj7#mQ2!vR');
    api.changePassword.mockRejectedValue({});
    let ok = true;
    await act(async () => {
      ok = await result.current.changePassword();
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalled();
  });
  it('searchFriends handles friends without name/id and missing list', () => {
    setup({ friends: undefined });
    window.prompt = vi.fn().mockReturnValue('x');
    result.current.searchFriends();
    expect(notify).toHaveBeenCalledWith('Ничего не найдено');

    setup({ friends: [{ added: false }] });
    window.prompt = vi.fn().mockReturnValue('x');
    result.current.searchFriends();
    expect(notify).toHaveBeenCalledWith('Ничего не найдено');
  });


  it('loadFriends ignores responses without friends array', async () => {
    api.loadFriends.mockResolvedValue({});
    await act(async () => {
      await result.current.loadFriends();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('addFriend handles undefined name', async () => {
    let ok = true;
    await act(async () => {
      ok = await result.current.addFriend(undefined);
    });
    expect(ok).toBe(false);
    expect(api.addFriend).not.toHaveBeenCalled();
  });

  it('syncLeaderboard uses empty display name fallback', async () => {
    setup({ profile: {}, points: 0, xp: 0, dailyCompleted: 0 });
    api.syncLeaderboard.mockResolvedValue({});
    api.loadLeaderboard.mockResolvedValue({ leaderboard: [] });
    await act(async () => {
      await result.current.syncLeaderboard();
    });
    expect(api.syncLeaderboard).toHaveBeenCalledWith({
      display_name: '',
      points: 0,
      xp: 0,
      workouts: 0,
    });
  });

  it('searchUsers handles undefined query and non-array users response', async () => {
    await act(async () => {
      await result.current.searchUsers(undefined);
    });
    expect(update).toHaveBeenCalledWith({ userSearchResults: [] });

    api.searchUsers.mockResolvedValue({ users: 'bad' });
    await act(async () => {
      await result.current.searchUsers('ab');
    });
    expect(update).toHaveBeenCalledWith({ userSearchResults: [] });
  });

  it('loadFriendRequests ignores non-array responses', async () => {
    api.loadFriendRequests.mockResolvedValue({ requests: {} });
    await act(async () => {
      await result.current.loadFriendRequests();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('uploadPhoto rejects oversized files and handles non-string reader result', () => {
    setup();
    result.current.uploadPhoto({ target: { files: [{ size: 300001 }] } });
    expect(notify).toHaveBeenCalled();
    expect(update).not.toHaveBeenCalled();

    const OriginalFileReader = globalThis.FileReader;
    class MockFileReader {
      readAsDataURL() {
        this.result = new ArrayBuffer(0);
        this.onload();
      }
    }
    globalThis.FileReader = MockFileReader;
    try {
      result.current.uploadPhoto({ target: { files: [{ size: 10 }] } });
      expect(update).toHaveBeenCalledWith({ profileImage: '' });
    } finally {
      globalThis.FileReader = OriginalFileReader;
    }
  });

  it('toggleFriendAdded handles missing friends list and missing name/id fields', () => {
    setup({ friends: undefined });
    result.current.toggleFriendAdded('ghost');
    expect(update).not.toHaveBeenCalled();

    setup({ friends: [{ added: false }] });
    result.current.toggleFriendAdded('');
    expect(update).toHaveBeenCalledWith({
      friends: [{ added: true }],
      profile: { ...state.profile, friends: 1 },
    });
  });

  it('changeEmail returns success and handles errors', async () => {
    setup();
    api.changeEmail.mockResolvedValue({ message: 'ok' });
    let ok = false;
    await act(async () => {
      ok = await result.current.changeEmail('new@example.com', 'pass');
    });
    expect(ok).toBe(true);
    expect(api.changeEmail).toHaveBeenCalledWith('new@example.com', 'pass');
    expect(notify).toHaveBeenCalledWith('ok');

    api.changeEmail.mockResolvedValue({});
    await act(async () => {
      ok = await result.current.changeEmail('new2@example.com', 'pass');
    });
    expect(ok).toBe(true);
    expect(notify).toHaveBeenCalledWith('Email изменён');

    api.changeEmail.mockRejectedValue({});
    await act(async () => {
      ok = await result.current.changeEmail('new3@example.com', 'pass');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Не удалось сменить email');
  });

});
