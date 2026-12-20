import { beforeEach, describe, expect, it, vi } from 'vitest';
import { backendRequest } from '../utils/backendRequest';
import * as api from './api';

vi.mock('../utils/backendRequest', () => ({ backendRequest: vi.fn() }));

const mocked = vi.mocked(backendRequest);

beforeEach(() => {
  mocked.mockClear();
  mocked.mockResolvedValue({ ok: true });
});

describe('auth', () => {
  it('login posts credentials and returns data', async () => {
    mocked.mockResolvedValue({ token: 'abc' });
    await expect(api.login('user@example.com', 'secret12')).resolves.toEqual({
      token: 'abc',
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/login', {
      method: 'POST',
      body: JSON.stringify({ email: 'user@example.com', password: 'secret12' }),
    });
  });

  it('login propagates errors', async () => {
    mocked.mockRejectedValue(new Error('Backend 500'));
    await expect(api.login('user@example.com', 'secret12')).rejects.toThrow(
      'Backend 500'
    );
  });

  it('logout posts and swallows errors', async () => {
    await expect(api.logout()).resolves.toBeUndefined();
    expect(mocked).toHaveBeenCalledWith('/api/v1/logout', { method: 'POST' });

    mocked.mockClear();
    mocked.mockRejectedValue(new Error('Backend 500'));
    await expect(api.logout()).resolves.toBeUndefined();
  });

  it('register posts and returns data', async () => {
    mocked.mockResolvedValue({ status: 'ok' });
    await expect(api.register('a@b.com', 'Xk7#mQ2!', 'Alice')).resolves.toEqual(
      {
        status: 'ok',
      }
    );
    expect(mocked).toHaveBeenCalledWith('/api/v1/register', {
      method: 'POST',
      body: JSON.stringify({
        email: 'a@b.com',
        password: 'Xk7#mQ2!',
        full_name: 'Alice',
        role: 'client',
      }),
    });
  });

  it('register validates fields', async () => {
    await expect(api.register('', 'secret12', 'Alice')).rejects.toThrow(
      'Заполните все поля'
    );
    await expect(api.register('a@b.com', '', 'Alice')).rejects.toThrow(
      'Заполните все поля'
    );
    await expect(api.register('a@b.com', 'secret12', '')).rejects.toThrow(
      'Заполните все поля'
    );
    await expect(api.register('a@b.com', '12345', 'Alice')).rejects.toThrow(
      'Пароль должен содержать минимум 8 символов'
    );
    expect(mocked).not.toHaveBeenCalled();
  });

  it('register accepts an eight character password', async () => {
    mocked.mockResolvedValue({ status: 'ok' });
    await expect(api.register('a@b.com', 'Xk7#mQ2!', 'Alice')).resolves.toEqual(
      {
        status: 'ok',
      }
    );
    expect(mocked).toHaveBeenCalledWith(
      '/api/v1/register',
      expect.objectContaining({ method: 'POST' })
    );
  });

  it('forgotPassword validates email', async () => {
    mocked.mockResolvedValue({ email: 'a@b.com' });
    await expect(api.forgotPassword(' A@B.com ')).resolves.toEqual({
      email: 'a@b.com',
    });
    await expect(api.forgotPassword('')).rejects.toThrow(
      'Введите корректный email'
    );
    await expect(api.forgotPassword('ab.com')).rejects.toThrow(
      'Введите корректный email'
    );
    await expect(api.forgotPassword()).rejects.toThrow(
      'Введите корректный email'
    );
  });

  it('submitResetEmail returns data', async () => {
    mocked.mockResolvedValue({ sent: true });
    await expect(api.submitResetEmail('a@b.com')).resolves.toEqual({
      sent: true,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/forgot-password', {
      method: 'POST',
      body: JSON.stringify({ email: 'a@b.com' }),
    });
  });

  it('submitResetEmail propagates errors', async () => {
    mocked.mockRejectedValue(new Error('Backend 500'));
    await expect(api.submitResetEmail('a@b.com')).rejects.toThrow(
      'Backend 500'
    );
  });

  it('submitResetCode validates code', () => {
    expect(api.submitResetCode('123456')).toEqual({ code: '123456' });
    expect(() => api.submitResetCode('')).toThrow(
      'Код должен состоять из 6 цифр'
    );
  });

  it('submitNewPassword validates and posts', async () => {
    mocked.mockResolvedValue({ done: true });
    await expect(
      api.submitNewPassword('a@b.com', '123456', 'Xk7#mQ2!')
    ).resolves.toEqual({ done: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/reset', {
      method: 'POST',
      body: JSON.stringify({
        email: 'a@b.com',
        code: '123456',
        new_password: 'Xk7#mQ2!',
      }),
    });
    await expect(
      api.submitNewPassword('a@b.com', '123456', '12345')
    ).rejects.toThrow('Пароль должен содержать минимум 8 символов');
  });

  it('continueAsGuest returns guest payload', () => {
    expect(api.continueAsGuest()).toEqual({ guest: true });
  });

  it('socialLogin supports yandex only', () => {
    expect(api.socialLogin('yandex')).toEqual({
      redirect: '/api/v1/auth/yandex',
    });
    expect(() => api.socialLogin('google')).toThrow(
      'Интеграция google не поддерживается'
    );
  });

  it('confirmEmail posts token', async () => {
    mocked.mockResolvedValue({ confirmed: true });
    await expect(api.confirmEmail('tok')).resolves.toEqual({ confirmed: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/confirm', {
      method: 'POST',
      body: JSON.stringify({ token: 'tok' }),
    });
  });
});

describe('two factor', () => {
  it('createCriticalSession returns the step-up token', async () => {
    mocked.mockResolvedValue({ critical_session_token: 'crit-1' });
    await expect(api.createCriticalSession()).resolves.toBe('crit-1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/critical-session', {
      method: 'POST',
    });
  });

  it('createCriticalSession returns empty string when token is missing', async () => {
    mocked.mockResolvedValue({});
    await expect(api.createCriticalSession()).resolves.toBe('');
  });

  it('setup2FA posts and returns data with the critical-session header', async () => {
    mocked.mockResolvedValue({ secret: 's' });
    await expect(api.setup2FA('crit-1')).resolves.toEqual({ secret: 's' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/setup', {
      method: 'POST',
      headers: { 'X-Critical-Session-Token': 'crit-1' },
    });
  });

  it('setup2FA omits the header when no critical token is given', async () => {
    mocked.mockResolvedValue({ secret: 's' });
    await api.setup2FA();
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/setup', {
      method: 'POST',
      headers: {},
    });
  });

  it('confirm2FA posts passcode payload', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(
      api.confirm2FA('111111', 'secret', ['code-1'], 'crit-1')
    ).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/confirm', {
      method: 'POST',
      headers: { 'X-Critical-Session-Token': 'crit-1' },
      body: JSON.stringify({
        passcode: '111111',
        temp_secret: 'secret',
        backup_codes: ['code-1'],
      }),
    });
  });

  it('verify2FA defaults isBackupCode to false', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.verify2FA('temp', '111111')).resolves.toEqual({
      ok: true,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/verify', {
      method: 'POST',
      body: JSON.stringify({
        temp_token: 'temp',
        passcode: '111111',
        is_backup_code: false,
      }),
    });
  });

  it('verify2FA accepts backup code flag', async () => {
    await api.verify2FA('temp', 'code-1', true);
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/verify', {
      method: 'POST',
      body: JSON.stringify({
        temp_token: 'temp',
        passcode: 'code-1',
        is_backup_code: true,
      }),
    });
  });

  it('disable2FA posts passcode with the critical-session header', async () => {
    await api.disable2FA('111111', 'crit-1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/disable', {
      method: 'POST',
      headers: { 'X-Critical-Session-Token': 'crit-1' },
      body: JSON.stringify({ passcode: '111111' }),
    });
  });

  it('load2FAStatus gets status', async () => {
    mocked.mockResolvedValue({ enabled: false });
    await expect(api.load2FAStatus()).resolves.toEqual({ enabled: false });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/2fa/status');
  });
});

describe('profile', () => {
  it('loadProfile returns data', async () => {
    mocked.mockResolvedValue({ name: 'Михаил' });
    await expect(api.loadProfile()).resolves.toEqual({ name: 'Михаил' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/profile');
  });

  it('saveProfile puts profile data', async () => {
    mocked.mockResolvedValue({ saved: true });
    await expect(api.saveProfile({ name: 'Тест' })).resolves.toEqual({
      saved: true,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/profile', {
      method: 'PUT',
      body: JSON.stringify({ name: 'Тест' }),
    });
  });

  it('changePassword validates input', async () => {
    mocked.mockResolvedValue({ status: 'ok' });
    await expect(
      api.changePassword('old', 'Xk7#mQ2!', 'Xk7#mQ2!')
    ).resolves.toEqual({ status: 'ok' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/change-password', {
      method: 'POST',
      body: JSON.stringify({
        old_password: 'old',
        new_password: 'Xk7#mQ2!',
      }),
    });
    await expect(
      api.changePassword('', 'Xk7#mQ2!', 'Xk7#mQ2!')
    ).rejects.toThrow('Введите старый пароль');
    await expect(api.changePassword('old', '12345', '12345')).rejects.toThrow(
      'Пароль должен содержать минимум 8 символов'
    );
    await expect(
      api.changePassword('old', 'Xk7#mQ2!', 'other')
    ).rejects.toThrow('Пароли не совпадают');
  });

  it('changeEmail sends PUT /api/v1/auth/email with new_email and password', async () => {
    mocked.mockResolvedValue({ status: 'ok', message: 'Email changed successfully' });
    await expect(
      api.changeEmail('new@example.com', 'secret')
    ).resolves.toEqual({ status: 'ok', message: 'Email changed successfully' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/auth/email', {
      method: 'PUT',
      body: JSON.stringify({ new_email: 'new@example.com', password: 'secret' }),
    });
    
    await expect(api.changeEmail('', 'secret')).rejects.toThrow('Введите новый email');
    await expect(api.changeEmail('new@example.com', '')).rejects.toThrow('Введите текущий пароль');
  });

  it('deleteAccount clears merged storage and returns true', async () => {
    localStorage.setItem('fitpulse-merged-v9', '{"screen":"home"}');
    await expect(api.deleteAccount()).resolves.toBe(true);
    expect(localStorage.getItem('fitpulse-merged-v9')).toBeNull();
  });
});

describe('biometrics and health', () => {
  it('loadBiometrics returns data', async () => {
    mocked.mockResolvedValue([{ value: 70 }]);
    await expect(api.loadBiometrics()).resolves.toEqual([{ value: 70 }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/biometrics');
  });

  it('addBiometric defaults device type to manual', async () => {
    await api.addBiometric('weight', 74.2);
    const [, init] = mocked.mock.calls[0];
    expect(JSON.parse(init.body)).toEqual({
      metric_type: 'weight',
      value: 74.2,
      timestamp: expect.any(String),
      device_type: 'manual',
    });
  });

  it('addBiometric accepts device type', async () => {
    await api.addBiometric('pulse', 72, 'watch');
    const [, init] = mocked.mock.calls[0];
    expect(JSON.parse(init.body).device_type).toBe('watch');
  });

  it('loadBodyComposition and saveBodyComposition', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.loadBodyComposition()).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/body-composition');

    mocked.mockClear();
    await api.saveBodyComposition({ fat: 18.4 });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/body-composition', {
      method: 'POST',
      body: JSON.stringify({ fat: 18.4 }),
    });
  });

  it('loadConditions, createCondition, deleteCondition', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.loadConditions()).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/conditions');

    mocked.mockClear();
    await api.createCondition({ name: 'Астма' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/conditions', {
      method: 'POST',
      body: JSON.stringify({ name: 'Астма' }),
    });

    mocked.mockClear();
    await api.deleteCondition('c1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/conditions/c1', {
      method: 'DELETE',
    });
  });

  it('menstrual cycles CRUD', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.loadMenstrualCycles()).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/menstrual-cycles');

    mocked.mockClear();
    await api.createMenstrualCycle({ start: '2026-01-01' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/menstrual-cycles', {
      method: 'POST',
      body: JSON.stringify({ start: '2026-01-01' }),
    });

    mocked.mockClear();
    await api.updateMenstrualCycle('m1', { start: '2026-02-01' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/menstrual-cycles/m1', {
      method: 'PUT',
      body: JSON.stringify({ start: '2026-02-01' }),
    });

    mocked.mockClear();
    await api.deleteMenstrualCycle('m1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/health/menstrual-cycles/m1', {
      method: 'DELETE',
    });
  });
});

describe('training', () => {
  it('loadTrainingPlans returns data', async () => {
    mocked.mockResolvedValue([{ id: 1 }]);
    await expect(api.loadTrainingPlans()).resolves.toEqual([{ id: 1 }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/plans');
  });

  it('generatePlan sends defaults without class (backend resolves it)', async () => {
    mocked.mockResolvedValue({ plan: 'p1' });
    await expect(api.generatePlan()).resolves.toEqual({ plan: 'p1' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/generate', {
      method: 'POST',
      body: JSON.stringify({
        duration_weeks: 4,
        available_days: [1, 3, 5],
        confidence: 0.8,
      }),
    });
  });

  it('generatePlan sends custom params including explicit class', async () => {
    await api.generatePlan({
      durationWeeks: 8,
      availableDays: [2, 4],
      class: 'power_hiit',
      confidence: 0.5,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/generate', {
      method: 'POST',
      body: JSON.stringify({
        duration_weeks: 8,
        available_days: [2, 4],
        class: 'power_hiit',
        confidence: 0.5,
      }),
    });
  });

  it('getPlanDetails uses plan id in path', async () => {
    mocked.mockResolvedValue({ id: 42 });
    await expect(api.getPlanDetails(42)).resolves.toEqual({ id: 42 });
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/plans/42');
  });

  it('loadProgress returns data', async () => {
    mocked.mockResolvedValue({ done: 4 });
    await expect(api.loadProgress()).resolves.toEqual({ done: 4 });
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/progress');
  });

  it('completeWorkout sends defaults', async () => {
    mocked.mockResolvedValue({ xp: 40 });
    await expect(api.completeWorkout(1, 2)).resolves.toEqual({ xp: 40 });
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/complete', {
      method: 'POST',
      body: JSON.stringify({
        plan_id: 1,
        workout_id: 2,
        rating: 5,
        feedback: '',
      }),
    });
  });

  it('completeWorkout sends rating and feedback', async () => {
    await api.completeWorkout(1, 2, 4, 'Отлично');
    expect(mocked).toHaveBeenCalledWith('/api/v1/training/complete', {
      method: 'POST',
      body: JSON.stringify({
        plan_id: 1,
        workout_id: 2,
        rating: 4,
        feedback: 'Отлично',
      }),
    });
  });

  it('loadAchievements returns data', async () => {
    mocked.mockResolvedValue([{ name: 'a' }]);
    await expect(api.loadAchievements()).resolves.toEqual([{ name: 'a' }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/achievements');
  });
});

describe('nutrition', () => {
  it('loadMeals returns data', async () => {
    mocked.mockResolvedValue([{ name: 'Овсянка' }]);
    await expect(api.loadMeals()).resolves.toEqual([{ name: 'Овсянка' }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/nutrition/meals');
  });

  it('createMeal uses provided time', async () => {
    mocked.mockResolvedValue({ id: 1 });
    await expect(api.createMeal('Овсянка', 360, '08:00')).resolves.toEqual({
      id: 1,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/nutrition/meals', {
      method: 'POST',
      body: JSON.stringify({
        name: 'Овсянка',
        calories: 360,
        time: '08:00',
        grams: 0,
        meal_slot: '',
        eaten: false,
        dish_id: null,
      }),
    });
  });

  it('createMeal accepts a full meal payload', async () => {
    await api.createMeal({
      name: 'Омлет',
      calories: 390,
      time: '08:30',
      grams: 150,
      meal_slot: 'breakfast',
      eaten: true,
      dish_id: 2,
    });
    const [, init] = mocked.mock.calls[0];
    expect(JSON.parse(init.body)).toEqual({
      name: 'Омлет',
      calories: 390,
      time: '08:30',
      grams: 150,
      meal_slot: 'breakfast',
      eaten: true,
      dish_id: 2,
    });
  });

  it('createMeal falls back to current time', async () => {
    await api.createMeal('Овсянка', 360);
    const [, init] = mocked.mock.calls[0];
    const body = JSON.parse(init.body);
    expect(body.name).toBe('Овсянка');
    expect(body.calories).toBe(360);
    expect(body.time).toMatch(/^\d{1,2}:\d{2}/);
  });

  it('removeMeal uses meal id in path', async () => {
    mocked.mockResolvedValue({ removed: true });
    await expect(api.removeMeal('m1')).resolves.toEqual({ removed: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/nutrition/meals/m1', {
      method: 'DELETE',
    });
  });
});

describe('calendar', () => {
  it('loadCalendarEvents returns data', async () => {
    mocked.mockResolvedValue([{ id: 1 }]);
    await expect(api.loadCalendarEvents()).resolves.toEqual([{ id: 1 }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/calendar/events');
  });

  it('createEvent posts event data', async () => {
    await api.createEvent({ title: 'Тренировка' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/calendar/events', {
      method: 'POST',
      body: JSON.stringify({ title: 'Тренировка' }),
    });
  });

  it('updateEvent uses event id in path', async () => {
    await api.updateEvent('e1', 'Тренировка', '24 июля', 'training', 'Ноги');
    expect(mocked).toHaveBeenCalledWith('/api/v1/calendar/events/e1', {
      method: 'PUT',
      body: JSON.stringify({
        title: 'Тренировка',
        date: '24 июля',
        type: 'training',
        description: 'Ноги',
      }),
    });
  });

  it('deleteCalendarEvent uses event id in path', async () => {
    await api.deleteCalendarEvent('e1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/calendar/events/e1', {
      method: 'DELETE',
    });
  });

  it('rejects an invalid event id before calling the backend', async () => {
    await expect(api.deleteCalendarEvent('../admin')).rejects.toThrow(
      'Invalid path parameter'
    );
    expect(mocked).not.toHaveBeenCalled();
  });
});

describe('ai, survey and integrations', () => {
  it('sendAIMessage posts message', async () => {
    mocked.mockResolvedValue({ reply: 'Привет' });
    await expect(api.sendAIMessage('Привет')).resolves.toEqual({
      reply: 'Привет',
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/chat', {
      method: 'POST',
      body: JSON.stringify({ message: 'Привет' }),
    });
  });

  it('sendAIMessage propagates errors', async () => {
    mocked.mockRejectedValue(new Error('Backend 500'));
    await expect(api.sendAIMessage('Привет')).rejects.toThrow('Backend 500');
  });

  it('quickAI is sendAIMessage', () => {
    expect(api.quickAI).toBe(api.sendAIMessage);
  });

  it('saveSurvey and loadSurvey', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.saveSurvey({ goals: [] })).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/survey', {
      method: 'POST',
      body: JSON.stringify({ goals: [] }),
    });

    mocked.mockClear();
    await expect(api.loadSurvey()).resolves.toEqual({ ok: true });
    expect(mocked).toHaveBeenCalledWith('/api/v1/survey');
  });

  it('loadIntegrationProviders returns data', async () => {
    mocked.mockResolvedValue([{ id: 'apple' }]);
    await expect(api.loadIntegrationProviders()).resolves.toEqual([
      { id: 'apple' },
    ]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/integrations/providers');
  });

  it('disconnectIntegration uses source in path', async () => {
    mocked.mockResolvedValue({ ok: true });
    await expect(api.disconnectIntegration('apple')).resolves.toEqual({
      ok: true,
    });
    expect(mocked).toHaveBeenCalledWith(
      '/api/v1/integrations/apple/disconnect',
      { method: 'POST' }
    );
  });
});

describe('social, leaderboard and reports', () => {
  it('loadFriends returns data', async () => {
    mocked.mockResolvedValue([{ id: 'f1' }]);
    await expect(api.loadFriends()).resolves.toEqual([{ id: 'f1' }]);
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends');
  });

  it('addFriend posts name, user id and status', async () => {
    await api.addFriend('Иван', 'u2', 'online');
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends', {
      method: 'POST',
      body: JSON.stringify({
        friend_name: 'Иван',
        friend_user_id: 'u2',
        status: 'online',
      }),
    });
  });

  it('addFriend defaults to offline status and empty id', async () => {
    await api.addFriend('Иван');
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends', {
      method: 'POST',
      body: JSON.stringify({
        friend_name: 'Иван',
        friend_user_id: '',
        status: 'offline',
      }),
    });
  });

  it('removeFriend deletes by id', async () => {
    await api.removeFriend('f1');
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends/f1', {
      method: 'DELETE',
    });
  });

  it('loadLeaderboard returns data', async () => {
    await api.loadLeaderboard();
    expect(mocked).toHaveBeenCalledWith('/api/v1/leaderboard');
  });

  it('syncLeaderboard puts stats', async () => {
    await api.syncLeaderboard({
      display_name: 'A',
      points: 10,
      xp: 5,
      workouts: 2,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/leaderboard/me', {
      method: 'PUT',
      body: JSON.stringify({
        display_name: 'A',
        points: 10,
        xp: 5,
        workouts: 2,
      }),
    });
  });

  it('searchUsers encodes the query', async () => {
    await api.searchUsers('иван');
    expect(mocked).toHaveBeenCalledWith(
      `/api/v1/users/search?q=${encodeURIComponent('иван')}`
    );
  });

  it('searchUsers tolerates an empty query', async () => {
    await api.searchUsers();
    expect(mocked).toHaveBeenCalledWith('/api/v1/users/search?q=');
  });

  it('sendFriendRequest posts target id', async () => {
    await api.sendFriendRequest('u2');
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends/request', {
      method: 'POST',
      body: JSON.stringify({ to_user_id: 'u2' }),
    });
  });

  it('loadFriendRequests returns data', async () => {
    await api.loadFriendRequests();
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends/requests');
  });

  it('respondFriendRequest posts action', async () => {
    await api.respondFriendRequest('r1', 'accept');
    expect(mocked).toHaveBeenCalledWith('/api/v1/friends/requests/r1/accept', {
      method: 'POST',
    });
  });

  it('reportUser sends a default reason', async () => {
    await api.reportUser('u9');
    expect(mocked).toHaveBeenCalledWith('/api/v1/report', {
      method: 'POST',
      body: JSON.stringify({
        reported_user_id: 'u9',
        reason: 'Жалоба на фото',
      }),
    });
  });

  it('reportUser keeps a custom reason', async () => {
    await api.reportUser('u9', 'Спам');
    expect(mocked).toHaveBeenCalledWith('/api/v1/report', {
      method: 'POST',
      body: JSON.stringify({ reported_user_id: 'u9', reason: 'Спам' }),
    });
  });
});

describe('dishes and meals', () => {
  it('loadDishes builds no query string without filters', async () => {
    await api.loadDishes();
    expect(mocked).toHaveBeenCalledWith('/api/v1/dishes');
  });

  it('loadDishes encodes slot and q', async () => {
    await api.loadDishes('breakfast', 'овсянка');
    expect(mocked).toHaveBeenCalledWith(
      `/api/v1/dishes?slot=${encodeURIComponent('breakfast')}&q=${encodeURIComponent('овсянка')}`
    );
  });

  it('addDish omits zero macros', async () => {
    await api.addDish({ name: 'Овсянка' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/dishes', {
      method: 'POST',
      body: JSON.stringify({
        name: 'Овсянка',
        meal_slot: 'any',
        kcal: 0,
      }),
    });
  });

  it('addDish sends per-100g macros when present', async () => {
    await api.addDish({
      name: 'Омлет',
      kcal: 350,
      protein_g: 24,
      fat_g: 22,
      carbs_g: 6,
    });
    expect(mocked).toHaveBeenCalledWith('/api/v1/dishes', {
      method: 'POST',
      body: JSON.stringify({
        name: 'Омлет',
        meal_slot: 'any',
        kcal: 350,
        protein_g: 24,
        fat_g: 22,
        carbs_g: 6,
      }),
    });
  });

  it('updateMeal puts name, calories and time', async () => {
    await api.updateMeal('m1', { name: 'Обед', calories: 500, time: '13:00' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/nutrition/meals/m1', {
      method: 'PUT',
      body: JSON.stringify({
        name: 'Обед',
        calories: 500,
        time: '13:00',
        grams: 0,
        meal_slot: '',
        eaten: false,
        dish_id: null,
      }),
    });
  });

  it('updateMeal puts portion fields and eaten flag', async () => {
    await api.updateMeal(7, {
      name: 'Курица',
      calories: 480,
      time: '13:00',
      grams: 250,

      meal_slot: 'lunch',
      eaten: true,
      dish_id: 3,
    });
    const [, init] = mocked.mock.calls[0];
    expect(mocked.mock.calls[0][0]).toBe('/api/v1/nutrition/meals/7');
    expect(JSON.parse(init.body)).toEqual({
      name: 'Курица',
      calories: 480,
      time: '13:00',
      grams: 250,

      meal_slot: 'lunch',
      eaten: true,
      dish_id: 3,
    });
  });

  it('updateMeal defaults calories and time', async () => {
    await api.updateMeal('m1', { name: 'Обед' });
    expect(mocked).toHaveBeenCalledWith('/api/v1/nutrition/meals/m1', {
      method: 'PUT',
      body: JSON.stringify({
        name: 'Обед',
        calories: 0,
        time: '',
        grams: 0,
        meal_slot: '',
        eaten: false,
        dish_id: null,
      }),
    });
  });
});
