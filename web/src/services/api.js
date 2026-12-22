import { backendRequest } from '../utils/backendRequest';
import { validatePassword } from '../utils/passwordPolicy';
import { pathSegment } from '../utils/pathSegment';

export async function login(email, password) {
  return backendRequest('/api/v1/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

export async function logout() {
  try {
    await backendRequest('/api/v1/logout', { method: 'POST' });
  } catch {}
}

export async function register(email, password, fullName, role = 'client') {
  if (!email || !password || !fullName) {
    throw new Error('Заполните все поля');
  }
  const passwordError = validatePassword(password);
  if (passwordError) {
    throw new Error(passwordError);
  }
  return backendRequest('/api/v1/register', {
    method: 'POST',
    body: JSON.stringify({
      email,
      password,
      full_name: fullName,
      role,
    }),
  });
}

const RESET_CODE_RE = /^\d{6}$/;

export function validateEmailFormat(email) {
  const v = String(email || '').trim();
  const at = v.indexOf('@');
  if (at <= 0 || at >= v.length - 3) return false;
  if (/\s/.test(v)) return false;
  const domain = v.slice(at + 1);
  const dot = domain.lastIndexOf('.');
  return dot > 0 && dot < domain.length - 1;
}

export async function forgotPassword(email) {
  return submitResetEmail(email);
}

export async function submitResetEmail(email) {
  const normalized = String(email || '')
    .trim()
    .toLowerCase();
  if (!validateEmailFormat(normalized)) {
    const err = new Error('Введите корректный email');
    err.field = 'email';
    throw err;
  }
  return backendRequest('/api/v1/auth/forgot-password', {
    method: 'POST',
    body: JSON.stringify({ email: normalized }),
  });
}

export function submitResetCode(code) {
  const normalized = String(code || '').trim();
  if (!RESET_CODE_RE.test(normalized)) {
    const err = new Error('Код должен состоять из 6 цифр');
    err.field = 'code';
    throw err;
  }
  return { code: normalized };
}

export async function submitNewPassword(email, code, newPassword) {
  const normalizedEmail = String(email || '')
    .trim()
    .toLowerCase();
  const normalizedCode = String(code || '').trim();
  if (!validateEmailFormat(normalizedEmail)) {
    const err = new Error('Введите корректный email');
    err.field = 'email';
    throw err;
  }
  if (!RESET_CODE_RE.test(normalizedCode)) {
    const err = new Error('Код должен состоять из 6 цифр');
    err.field = 'code';
    throw err;
  }
  const passwordError = validatePassword(newPassword);
  if (passwordError) {
    const err = new Error(passwordError);
    err.field = 'password';
    throw err;
  }
  return backendRequest('/api/v1/auth/reset', {
    method: 'POST',
    body: JSON.stringify({
      email: normalizedEmail,
      code: normalizedCode,
      new_password: newPassword,
    }),
  });
}

export function continueAsGuest() {
  return { guest: true };
}

export function socialLogin(provider) {
  if (provider === 'yandex') {
    return { redirect: '/api/v1/auth/yandex' };
  }
  throw new Error(`Интеграция ${provider} не поддерживается`);
}

export async function createCriticalSession() {
  const data = await backendRequest('/api/v1/auth/critical-session', {
    method: 'POST',
  });
  return data?.critical_session_token || '';
}

function criticalHeaders(token) {
  return token ? { 'X-Critical-Session-Token': token } : {};
}

export async function setup2FA(criticalToken) {
  const data = await backendRequest('/api/v1/auth/2fa/setup', {
    method: 'POST',
    headers: criticalHeaders(criticalToken),
  });
  return data;
}

export async function confirm2FA(
  passcode,
  tempSecret,
  backupCodes,
  criticalToken
) {
  const data = await backendRequest('/api/v1/auth/2fa/confirm', {
    method: 'POST',
    headers: criticalHeaders(criticalToken),
    body: JSON.stringify({
      passcode,
      temp_secret: tempSecret,
      backup_codes: backupCodes,
    }),
  });
  return data;
}

export async function verify2FA(tempToken, passcode, isBackupCode = false) {
  const data = await backendRequest('/api/v1/auth/2fa/verify', {
    method: 'POST',
    body: JSON.stringify({
      temp_token: tempToken,
      passcode,
      is_backup_code: isBackupCode,
    }),
  });
  return data;
}

export async function disable2FA(passcode, criticalToken) {
  const data = await backendRequest('/api/v1/auth/2fa/disable', {
    method: 'POST',
    headers: criticalHeaders(criticalToken),
    body: JSON.stringify({ passcode }),
  });
  return data;
}

export async function load2FAStatus() {
  const data = await backendRequest('/api/v1/auth/2fa/status');
  return data;
}

export async function loadProfile() {
  const data = await backendRequest('/api/v1/profile');
  return data;
}

export async function saveProfile(profileData) {
  const data = await backendRequest('/api/v1/profile', {
    method: 'PUT',
    body: JSON.stringify(profileData),
  });
  return data;
}

export async function loadBiometrics() {
  const data = await backendRequest('/api/v1/biometrics');
  return data;
}

export async function addBiometric(metricType, value, deviceType = 'manual') {
  const data = await backendRequest('/api/v1/biometrics', {
    method: 'POST',
    body: JSON.stringify({
      metric_type: metricType,
      value,
      timestamp: new Date().toISOString(),
      device_type: deviceType,
    }),
  });
  return data;
}

export async function loadBodyComposition() {
  const data = await backendRequest('/api/v1/health/body-composition');
  return data;
}

export async function saveBodyComposition(record) {
  const data = await backendRequest('/api/v1/health/body-composition', {
    method: 'POST',
    body: JSON.stringify(record),
  });
  return data;
}

export async function loadTrainingPlans() {
  const data = await backendRequest('/api/v1/training/plans');
  return data;
}

export async function generatePlan(params = {}) {
  const body = {
    duration_weeks: params.durationWeeks || 4,
    available_days: params.availableDays || [1, 3, 5],
  };
  if (params.class) {
    body.class = params.class;
  }
  body.confidence = params.confidence || 0.8;
  const data = await backendRequest('/api/v1/training/generate', {
    method: 'POST',
    body: JSON.stringify(body),
  });
  return data;
}

export async function getPlanDetails(planId) {
  const data = await backendRequest(
    `/api/v1/training/plans/${pathSegment(planId)}`
  );
  return data;
}

export async function loadPlanStatus() {
  const data = await backendRequest('/api/v1/plan/status');
  return data;
}

export async function requestPlanUpdate() {
  const data = await backendRequest('/api/v1/plan/update', {
    method: 'POST',
  });
  return data;
}

export async function loadProgress() {
  const data = await backendRequest('/api/v1/training/progress');
  return data;
}

export async function completeWorkout(
  planId,
  workoutId,
  rating = 5,
  feedback = ''
) {
  const data = await backendRequest('/api/v1/training/complete', {
    method: 'POST',
    body: JSON.stringify({
      plan_id: planId,
      workout_id: workoutId,
      rating,
      feedback,
    }),
  });
  return data;
}

export async function loadAchievements() {
  const data = await backendRequest('/api/v1/achievements');
  return data;
}

export async function loadFriends() {
  const data = await backendRequest('/api/v1/friends');
  return data;
}

export async function loadDishes(slot = '', q = '') {
  const params = [];
  if (slot) params.push(`slot=${encodeURIComponent(slot)}`);
  if (q) params.push(`q=${encodeURIComponent(q)}`);
  const qs = params.length ? `?${params.join('&')}` : '';
  const data = await backendRequest(`/api/v1/dishes${qs}`);
  return data;
}

export async function addDish(dish) {
  const payload = {
    name: dish.name,
    meal_slot: dish.meal_slot || 'any',
    kcal: dish.kcal || 0,
  };
  if (dish.protein_g > 0) payload.protein_g = dish.protein_g;
  if (dish.fat_g > 0) payload.fat_g = dish.fat_g;
  if (dish.carbs_g > 0) payload.carbs_g = dish.carbs_g;
  return backendRequest('/api/v1/dishes', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export async function addFriend(
  friendName,
  friendUserId = '',
  status = 'offline'
) {
  return backendRequest('/api/v1/friends', {
    method: 'POST',
    body: JSON.stringify({
      friend_name: friendName,
      friend_user_id: friendUserId,
      status,
    }),
  });
}

export async function removeFriend(id) {
  return backendRequest(`/api/v1/friends/${id}`, { method: 'DELETE' });
}

export async function loadLeaderboard() {
  return backendRequest('/api/v1/leaderboard');
}

export async function syncLeaderboard({ display_name, points, xp, workouts }) {
  return backendRequest('/api/v1/leaderboard/me', {
    method: 'PUT',
    body: JSON.stringify({ display_name, points, xp, workouts }),
  });
}

export async function searchUsers(q) {
  return backendRequest(
    `/api/v1/users/search?q=${encodeURIComponent(q || '')}`
  );
}

export async function sendFriendRequest(toUserId) {
  return backendRequest('/api/v1/friends/request', {
    method: 'POST',
    body: JSON.stringify({ to_user_id: toUserId }),
  });
}

export async function loadFriendRequests() {
  return backendRequest('/api/v1/friends/requests');
}

export async function respondFriendRequest(id, action) {
  return backendRequest(`/api/v1/friends/requests/${id}/${action}`, {
    method: 'POST',
  });
}

export async function reportUser(reportedUserId, reason) {
  return backendRequest('/api/v1/report', {
    method: 'POST',
    body: JSON.stringify({
      reported_user_id: reportedUserId,
      reason: reason || 'Жалоба на фото',
    }),
  });
}

export async function loadMeals() {
  const data = await backendRequest('/api/v1/nutrition/meals');
  return data;
}

function mealBody(meal) {
  return {
    name: meal.name || '',
    calories: meal.calories || 0,
    time: meal.time || '',
    grams: meal.grams || 0,
    meal_slot: meal.meal_slot || '',
    eaten: Boolean(meal.eaten),
    dish_id: meal.dish_id ?? null,
  };
}

export async function createMeal(mealOrName, calories, time = '') {
  const raw =
    typeof mealOrName === 'object' && mealOrName !== null
      ? mealOrName
      : { name: mealOrName, calories, time };
  const body = mealBody(raw);
  if (!body.time) {
    body.time = new Date().toLocaleTimeString([], {
      hour: '2-digit',
      minute: '2-digit',
    });
  }
  const data = await backendRequest('/api/v1/nutrition/meals', {
    method: 'POST',
    body: JSON.stringify(body),
  });
  return data;
}

export async function removeMeal(mealId) {
  const data = await backendRequest(
    `/api/v1/nutrition/meals/${pathSegment(mealId)}`,
    {
      method: 'DELETE',
    }
  );
  return data;
}

export async function updateMeal(mealId, meal) {
  const data = await backendRequest(
    `/api/v1/nutrition/meals/${pathSegment(mealId)}`,
    {
      method: 'PUT',
      body: JSON.stringify(mealBody(meal)),
    }
  );
  return data;
}

export async function loadMealSlots() {
  const data = await backendRequest('/api/v1/nutrition/slots');
  return data;
}

export async function createMealSlot({ slotName, slotTime, isActive } = {}) {
  const data = await backendRequest('/api/v1/nutrition/slots', {
    method: 'POST',
    body: JSON.stringify({
      slot_name: slotName,
      slot_time: slotTime || '',
      is_active: isActive !== false,
    }),
  });
  return data;
}

export async function updateMealSlot(slotId, payload) {
  const data = await backendRequest(
    `/api/v1/nutrition/slots/${pathSegment(slotId)}`,
    {
      method: 'PUT',
      body: JSON.stringify(payload),
    }
  );
  return data;
}

export async function deleteMealSlot(slotId) {
  const data = await backendRequest(
    `/api/v1/nutrition/slots/${pathSegment(slotId)}`,
    { method: 'DELETE' }
  );
  return data;
}

export async function addDishToSlot(
  slotId,
  { dishId, portionGrams, date, eatenAt } = {}
) {
  const data = await backendRequest(
    `/api/v1/nutrition/slots/${pathSegment(slotId)}/dishes`,
    {
      method: 'POST',
      body: JSON.stringify({
        dish_id: dishId,
        portion_grams: portionGrams,
        date,
        eaten_at: eatenAt || '',
      }),
    }
  );
  return data;
}

export async function removeDishFromSlot(slotId, dishId) {
  const data = await backendRequest(
    `/api/v1/nutrition/slots/${pathSegment(slotId)}/dishes/${pathSegment(dishId)}`,
    { method: 'DELETE' }
  );
  return data;
}

export async function getWaterIntake(date) {
  const qs = date ? `?date=${encodeURIComponent(date)}` : '';
  const data = await backendRequest(`/api/v1/nutrition/water${qs}`);
  return data;
}

export async function setWaterIntake(date, glasses) {
  const data = await backendRequest(
    `/api/v1/nutrition/water?date=${encodeURIComponent(date || '')}`,
    {
      method: 'POST',
      body: JSON.stringify({ glasses }),
    }
  );
  return data;
}

export async function loadCalendarEvents() {
  const data = await backendRequest('/api/v1/calendar/events');
  return data;
}

export async function createEvent(eventData) {
  const data = await backendRequest('/api/v1/calendar/events', {
    method: 'POST',
    body: JSON.stringify(eventData),
  });
  return data;
}

export async function updateEvent(eventId, title, date, type, description) {
  const data = await backendRequest(
    `/api/v1/calendar/events/${pathSegment(eventId)}`,
    {
      method: 'PUT',
      body: JSON.stringify({ title, date, type, description }),
    }
  );
  return data;
}

export async function deleteCalendarEvent(eventId) {
  const data = await backendRequest(
    `/api/v1/calendar/events/${pathSegment(eventId)}`,
    {
      method: 'DELETE',
    }
  );
  return data;
}

export async function sendAIMessage(text) {
  const data = await backendRequest('/api/v1/chat', {
    method: 'POST',
    body: JSON.stringify({ message: text }),
  });
  return data;
}

export const quickAI = sendAIMessage;

export async function loadConditions() {
  const data = await backendRequest('/api/v1/health/conditions');
  return data;
}

export async function createCondition(conditionData) {
  const data = await backendRequest('/api/v1/health/conditions', {
    method: 'POST',
    body: JSON.stringify(conditionData),
  });
  return data;
}

export async function deleteCondition(conditionId) {
  const data = await backendRequest(
    `/api/v1/health/conditions/${pathSegment(conditionId)}`,
    {
      method: 'DELETE',
    }
  );
  return data;
}

export async function loadMenstrualCycles() {
  const data = await backendRequest('/api/v1/health/menstrual-cycles');
  return data;
}

export async function createMenstrualCycle(cycleData) {
  const data = await backendRequest('/api/v1/health/menstrual-cycles', {
    method: 'POST',
    body: JSON.stringify(cycleData),
  });
  return data;
}

export async function updateMenstrualCycle(cycleId, cycleData) {
  const data = await backendRequest(
    `/api/v1/health/menstrual-cycles/${pathSegment(cycleId)}`,
    {
      method: 'PUT',
      body: JSON.stringify(cycleData),
    }
  );
  return data;
}

export async function deleteMenstrualCycle(cycleId) {
  const data = await backendRequest(
    `/api/v1/health/menstrual-cycles/${pathSegment(cycleId)}`,
    {
      method: 'DELETE',
    }
  );
  return data;
}

export async function changePassword(oldPass, newPass, confirmPass) {
  if (!oldPass) {
    throw new Error('Введите старый пароль');
  }
  const passwordError = validatePassword(newPass);
  if (passwordError) {
    throw new Error(passwordError);
  }
  if (newPass !== confirmPass) {
    throw new Error('Пароли не совпадают');
  }
  return backendRequest('/api/v1/auth/change-password', {
    method: 'POST',
    body: JSON.stringify({ old_password: oldPass, new_password: newPass }),
  });
}

export async function changeEmail(newEmail, password) {
  if (!newEmail) {
    throw new Error('Введите новый email');
  }
  if (!password) {
    throw new Error('Введите текущий пароль');
  }
  return backendRequest('/api/v1/auth/email', {
    method: 'PUT',
    body: JSON.stringify({ new_email: newEmail, password }),
  });
}

export async function deleteAccount() {
  try {
    await backendRequest('/api/v1/account', { method: 'DELETE' });
  } catch {}
  try {
    localStorage.removeItem('fitpulse-merged-v1');
    localStorage.removeItem('fitpulse-merged-v9');
  } catch {}
  return true;
}

export async function saveSurvey(surveyData) {
  const data = await backendRequest('/api/v1/survey', {
    method: 'POST',
    body: JSON.stringify(surveyData),
  });
  return data;
}

export async function loadSurvey() {
  const data = await backendRequest('/api/v1/survey');
  return data;
}

export async function confirmEmail(token) {
  const data = await backendRequest('/api/v1/auth/confirm', {
    method: 'POST',
    body: JSON.stringify({ token }),
  });
  return data;
}

export async function loadIntegrationProviders() {
  const data = await backendRequest('/api/v1/integrations/providers');
  return data;
}

export async function disconnectIntegration(source) {
  const data = await backendRequest(
    `/api/v1/integrations/${pathSegment(source)}/disconnect`,
    { method: 'POST' }
  );
  return data;
}
