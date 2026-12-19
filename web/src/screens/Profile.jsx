import { useEffect, useState } from 'react';
import FriendRequestRow from '../components/FriendRequestRow';
import Modal from '../components/Modal';
import PasswordInput from '../components/PasswordInput';
import { useApp } from '../contexts/AppContext';
import * as api from '../services/api';
import { validatePassword } from '../utils/passwordPolicy';

function friendCardClass(friend) {
  const statusClass = friend.online ? `online-${friend.status}` : '';
  return `friend-card ${statusClass}`.trim();
}

function getProfileSections({ state, t, openLegal, toggleTheme, toggleLanguage, resumeSurvey, exportUserData, openPasswordModal, openDevices, logout, canEdit, deleteAccount }) {
  return [
    {
      title: t('Аккаунт', 'Account'),
      items: [
        { icon: 'fas fa-moon', label: t('Тема', 'Theme'), action: toggleTheme, value: state.theme === 'dark' ? t('Тёмная', 'Dark') : t('Светлая', 'Light') },
        { icon: 'fas fa-globe', label: t('Язык', 'Language'), action: toggleLanguage, value: state.language === 'en' ? 'English' : 'Русский' },
        { icon: 'fas fa-universal-access', label: t('Контрастность', 'Contrast'), action: () => (window.location.href = '/profile?contrast=toggle'), value: state.highContrast ? t('Высокая', 'High') : t('Обычная', 'Normal') },
        { icon: 'fas fa-clipboard-list', label: t('Анкета', 'Survey'), action: resumeSurvey },
        { icon: 'fas fa-circle-info', label: t('О приложении', 'About app'), action: () => openLegal('app') },
        { icon: 'fas fa-file-export', label: t('Скачать мои данные', 'Download my data'), action: exportUserData },
      ],
    },
    {
      title: t('Конфиденциальность', 'Privacy'),
      items: [
        { icon: 'fas fa-shield-halved', label: t('Политика обработки ПДн', 'Personal data policy'), action: () => openLegal('privacy') },
        { icon: 'fas fa-scroll', label: t('Пользовательское соглашение', 'User agreement'), action: () => openLegal('terms') },
        { icon: 'fas fa-file-signature', label: t('Согласие на обработку ПДн', 'Consent to personal data processing'), action: () => openLegal('consent') },
        { icon: 'fas fa-heart-pulse', label: t('Согласие на обработку данных о здоровье (ст. 10 152-ФЗ)', 'Consent to health data processing (Art. 10 152-FZ)'), action: () => openLegal('health') },
      ],
    },
    {
      title: t('Безопасность', 'Security'),
      items: [
        { icon: 'fas fa-lock', label: t('Изменить пароль', 'Change password'), action: openPasswordModal },
        { icon: 'fas fa-mobile-screen', label: t('Мои устройства', 'My devices'), action: openDevices },
        { icon: 'fas fa-right-from-bracket', label: t('Выйти', 'Log out'), action: logout, danger: true },
        ...(canEdit ? [{ icon: 'fas fa-user-slash', label: t('Удалить аккаунт', 'Delete account'), action: deleteAccount, danger: true }] : []),
      ],
    },
  ];
}

export default function Profile() {
  const {
    state,
    t,
    go,
    canEdit,
    notify,
    openLegal,
    toggleLanguage,
    toggleTheme,
    toggleHighContrast,
    load2FAStatus,
    setup2FA,
    disable2FA,
    loadProfile,
    loadFriends,
    loadAchievements,
    changePassword,
    uploadPhoto,
    removePhoto,
    saveProfile,
    changeEmail,
    searchUsers,
    sendFriendRequest,
    loadFriendRequests,
    respondFriendRequest,
    openFriendProfile,
    showAchievement,
    logout,
  } = useApp();
  const [code, setCode] = useState('');
  const [loading, setLoading] = useState(false);
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [friendModalOpen, setFriendModalOpen] = useState(false);
  const [friendSearch, setFriendSearch] = useState('');
  const [editOpen, setEditOpen] = useState(false);
  const [editForm, setEditForm] = useState({
    name: '',
    gender: '',
    age: '',
    height: '',
    weight: '',
  });
  const [emailForm, setEmailForm] = useState({ email: '', password: '' });
  const [passwordForm, setPasswordForm] = useState({ oldPassword: '', newPassword: '', confirmPassword: '' });
  const [passwordErrors, setPasswordErrors] = useState({});

  const openEditProfile = () => {
    setEditForm({
      name: state.profile?.name || '',
      gender: state.profile?.gender || '',
      age: state.profile?.age ?? '',
      height: state.profile?.height_cm ?? '',
      weight: state.profile?.weight_kg ?? '',
    });
    setEditOpen(true);
  };

  const handleSaveProfile = async () => {
    const trimmedName = editForm.name.trim();
    if (!trimmedName) {
      notify(t('Введите имя', 'Enter name'));
      return;
    }
    setLoading(true);
    const ok = await saveProfile({
      full_name: trimmedName,
      gender: editForm.gender,
      age: editForm.age === '' ? null : Number(editForm.age),
      height_cm: editForm.height === '' ? null : Number(editForm.height),
      weight_kg: editForm.weight === '' ? null : Number(editForm.weight),
    });
    setLoading(false);
    if (ok) {
      setEditOpen(false);
      await loadProfile();
    }
  };

  useEffect(() => {
    loadProfile();
    load2FAStatus();
    loadFriends();
    loadFriendRequests();
    loadAchievements();
  }, [loadProfile, load2FAStatus, loadFriends, loadFriendRequests, loadAchievements]);

  const exportUserData = () => {
    window.open(api.exportUserDataUrl(), '_blank', 'noopener,noreferrer');
  };
  const deleteAccount = async () => {
    if (!window.confirm(t('Удалить аккаунт? Это действие нельзя отменить.', 'Delete account? This cannot be undone.'))) return;
    try {
      await api.deleteAccount();
      notify(t('Аккаунт удалён', 'Account deleted'));
      logout();
    } catch (e) {
      notify(e?.message || t('Ошибка удаления аккаунта', 'Account deletion error'));
    }
  };
  const handleDisable2FA = async () => {
    if (!code.trim()) {
      notify(t('Введите код из приложения', 'Enter code from app'));
      return;
    }
    setLoading(true);
    try {
      const res = await disable2FA(code.trim());
      if (res?.status === 'ok') {
        notify(t('2FA отключена', '2FA disabled'));
        setCode('');
      } else {
        notify(res?.message || t('Неверный код', 'Invalid code'));
      }
    } catch (e) {
      notify(e?.message || t('Ошибка отключения 2FA', '2FA disable error'));
    }
    setLoading(false);
  };
  const handleEnable2FA = async () => {
    setLoading(true);
    await setup2FA();
    setLoading(false);
  };
  const handleSearchFriends = async () => {
    if (!friendSearch.trim()) return;
    setLoading(true);
    await searchUsers(friendSearch.trim());
    setLoading(false);
  };
  const handleSendRequest = async (userId) => {
    setLoading(true);
    await sendFriendRequest(userId);
    await loadFriendRequests();
    setLoading(false);
  };
  const handleRespondRequest = async (requestId, action) => {
    setLoading(true);
    await respondFriendRequest(requestId, action);
    await loadFriendRequests();
    if (action === 'accept') await loadFriends();
    setLoading(false);
  };
  const handleSaveEmail = async () => {
    if (!emailForm.email.trim() || !emailForm.password.trim()) {
      notify(t('Заполните email и пароль', 'Fill in email and password'));
      return;
    }
    setLoading(true);
    try {
      const data = await changeEmail(emailForm.email.trim(), emailForm.password);
      if (data?.status === 'ok') {
        notify(t('Email изменён', 'Email changed'));
        setEmailForm({ email: '', password: '' });
        await loadProfile();
      } else {
        notify(data?.message || t('Ошибка смены email', 'Email change error'));
      }
    } catch (e) {
      notify(e?.message || t('Ошибка смены email', 'Email change error'));
    }
    setLoading(false);
  };
  const openPasswordModal = () => {
    setPasswordErrors({});
    setPasswordForm({ oldPassword: '', newPassword: '', confirmPassword: '' });
    setPasswordOpen(true);
  };
  const closePasswordModal = () => {
    setPasswordOpen(false);
    setPasswordErrors({});
  };
  const openDevices = () => go('integrations');

  const sections = getProfileSections({
    state,
    t,
    openLegal,
    toggleTheme,
    toggleLanguage,
    resumeSurvey: () => go('survey'),
    exportUserData,
    openPasswordModal,
    openDevices,
    logout,
    canEdit,
    deleteAccount,
  });

  const handleSavePassword = async () => {
    const next = {};
    if (!passwordForm.oldPassword.trim()) next.oldPassword = t('Укажите текущий пароль', 'Enter current password');
    const passwordError = validatePassword(passwordForm.newPassword);
    if (!passwordForm.newPassword) next.newPassword = t('Укажите новый пароль', 'Enter new password');
    else if (passwordError) next.newPassword = passwordError;
    if (!passwordForm.confirmPassword) next.confirmPassword = t('Подтвердите новый пароль', 'Confirm new password');
    else if (passwordForm.newPassword !== passwordForm.confirmPassword) next.confirmPassword = t('Пароли не совпадают', 'Passwords do not match');
    setPasswordErrors(next);
    if (Object.keys(next).length > 0) return;
    setLoading(true);
    const res = await changePassword(passwordForm);
    setLoading(false);
    if (res === null || res === true) {
      closePasswordModal();
      setPasswordForm({ oldPassword: '', newPassword: '', confirmPassword: '' });
      return;
    }
    if (res?.field) setPasswordErrors({ [res.field]: res.message });
    else setPasswordErrors({ form: res?.message || t('Не удалось сменить пароль', 'Failed to change password') });
  };

  return (
    <section className='profile'>
      <div className='page-title'>
        <div className='eyebrow'>FITPULSE IDENTITY</div>
        <h2>{t('Профиль', 'Profile')}</h2>
        <p>
          {t(
            'Фото, цели, достижения и настройки приложения.',
            'Photo, goals, achievements and app settings.'
          )}
        </p>
      </div>

      <div className='profile-card'>
        <div className='profile-header'>
          <div className='profile-photo-large'>
            {state.profileImage ? (
              <img
                src={state.profileImage}
                alt={t('Фото профиля', 'Profile photo')}
              />
            ) : (
              name[0]
            )}
          </div>
          <div className='profile-info'>
            <h2>{name}</h2>
            <div className='status-text'>
              {state.profile?.status || t('Активен', 'Active')} ·{' '}
              {state.activeDays || 0} {t('активных дней', 'active days')}
            </div>
            <div className='profile-photo-actions'>
              <label className='upload-btn'>
                <i className='fas fa-camera' />{' '}
                {state.profileImage
                  ? t('Изменить фото', 'Change photo')
                  : t('Добавить фото', 'Add photo')}
                <input type='file' accept='image/*' onChange={uploadPhoto} />
              </label>
              {state.profileImage && (
                <button
                  type='button'
                  className='upload-btn danger'
                  onClick={removePhoto}
                >
                  <i className='fas fa-trash' />{' '}
                  {t('Удалить фото', 'Remove photo')}
                </button>
              )}
            </div>
          </div>
        </div>
        <div className='profile-stats'>
          <button
            type='button'
            className='stat'
            onClick={() => go('achievements')}
          >
            <b>{streak}</b>
            <small>{t('Серия', 'Streak')}</small>
          </button>
          <button type='button' className='stat' onClick={() => go('calendar')}>
            <b>{eventCount}</b>
            <small>{t('Событий', 'Events')}</small>
          </button>
          <button
            type='button'
            className='stat'
            onClick={() => go('achievements')}
          >
            <b>
              {completedAchievements}/{achievements.length}
            </b>
            <small>{t('Достижений', 'Achievements')}</small>
          </button>
          <button
            type='button'
            className='stat'
            onClick={() => setFriendModalOpen(true)}
          >
            <b>
              {state.profile?.friends ||
                friends.filter((friend) => friend.added).length}
            </b>
            <small>{t('Друзей', 'Friends')}</small>
          </button>
        </div>
      </div>

      <div className='fp-level-card'>
        <div className='fp-level-title'>
          <strong>
            ⭐ {t('Уровень', 'Level')} {level}
          </strong>
          <span>
            {points} / {level * 1000} XP
          </span>
        </div>
        <p style={{ marginTop: 7, color: 'var(--muted)', fontSize: 10 }}>
          {t(
            'Продолжай серию, чтобы открыть новый уровень.',
            'Keep your streak to unlock the next level.'
          )}
        </p>
        <div className='fp-xp'>
          <i style={{ width: `${pct}%` }} />
        </div>
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            marginTop: 6,
            fontSize: 8,
            color: 'var(--muted)',
          }}
        >
          <span>
            🔥 {t('Серия', 'Streak')}: {streak} {t('дней', 'days')}
          </span>
          <span>
            🏆 {t('Макс. серия', 'Max streak')}: {maxStreak}
          </span>
        </div>
      </div>
      <div className='fp-trophy-grid'>
        <div className='fp-trophy'>
          <i className='fas fa-trophy' />
          <strong>{level}</strong>
          <small>{t('уровень', 'level')}</small>
        </div>
        <div className='fp-trophy'>
          <i className='fas fa-medal' />
          <strong>{completedAchievements}</strong>
          <small>{t('наград', 'awards')}</small>
        </div>
        <div className='fp-trophy'>
          <i className='fas fa-star' />
          <strong>{streak}</strong>
          <small>{t('серия', 'streak')}</small>
        </div>
      </div>

      <div className='section' id='achievements'>
        <h3>
          {t('Достижения', 'Achievements')}{' '}
          <span style={{ color: 'var(--gold)', fontSize: 12 }}>
            ⭐ {t('Золото', 'Gold')}
          </span>
        </h3>
      </div>
      <div className='grid-2'>
        {achievements.map((achievement) => (
          <button
            type='button'
            key={achievement.name}
            className={`fp-achievement ${achievement.done ? 'done' : ''}`}
            onClick={() => showAchievement(achievement.name)}
          >
            <i className={`fas ${achievement.icon}`} />
            <strong>{achievement.name}</strong>
            <small>
              {achievement.done
                ? t('Выполнено ✓', 'Done ✓')
                : t('В процессе', 'In progress')}
            </small>
          </button>
        ))}
      </div>

      <div className='section'>
        <div className='between'>
          <h3>{t('Друзья', 'Friends')}</h3>
          {canEdit && (
            <button
              type='button'
              className='secondary'
              onClick={() => setFriendModalOpen(true)}
            >
              <i className='fas fa-user-plus' /> {t('Добавить', 'Add')}
            </button>
          )}
        </div>
        <p className='muted fs-10' style={{ marginTop: 4 }}>
          {t('Онлайн:', 'Online:')} {state.onlineUsers || 0}
        </p>
      </div>
      <div className='friends-grid'>
        {friends.map((friend) => (
          <button
            type='button'
            key={friend.id || friend.name}
            className={friendCardClass(friend)}
            onClick={() => openFriendProfile(friend)}
          >
            <span className='avatar'>
              {friend.image ? (
                <img src={friend.image} alt='' />
              ) : (
                friend.name?.[0]
              )}
            </span>
            <span className='name'>{friend.name}</span>
            <span className='status-text'>
              <span
                className={`status-dot ${friend.online ? friend.status : 'offline'}`}
              />
              {friend.online
                ? friendStatus(friend.status)
                : t('Не в сети', 'Offline')}
            </span>
          </button>
        ))}
      </div>

      {state.surveyDeferred && !state.surveyCompleted && (
        <div className='guest-banner'>
          <strong>{t('Опрос отложен', 'Survey postponed')}</strong>
          <span className='muted'>
            {t(
              'Заполните его позже, чтобы FitPulse учитывал цели, ограничения и предпочтения.',
              'Complete it later so FitPulse can use your goals, restrictions and preferences.'
            )}
          </span>
          <button
            type='button'
            className='primary full'
            style={{ marginTop: 8 }}
            onClick={() => go('survey')}
          >
            {t('Продолжить опрос', 'Continue survey')}
          </button>
        </div>
      )}

      <div className='section'>
        <h3>{t('Настройки', 'Settings')}</h3>
      </div>
      <div className='settings'>
        <button type='button' className='setting' onClick={toggleTheme}>
          <i className='fas fa-circle-half-stroke' />
          <span>
            {t('Тема', 'Theme')}
            <small>
              {state.theme === 'dark'
                ? t('Тёмная', 'Dark')
                : t('Светлая', 'Light')}
            </small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <button type='button' className='setting' onClick={toggleLanguage}>
          <i className='fas fa-globe' />
          <span>
            {t('Язык', 'Language')}
            <small>{state.language === 'ru' ? 'Русский' : 'English'}</small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <button type='button' className='setting' onClick={toggleHighContrast}>
          <i className='fas fa-eye' />
          <span>
            {t('Режим высокой контрастности', 'High contrast mode')}
            <small>
              {state.highContrast ? t('Вкл', 'On') : t('Выкл', 'Off')}
            </small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <button
          type='button'
          className='setting'
          onClick={() => go('nutrition')}
        >
          <i className='fas fa-utensils' />
          <span>
            {t('Питание', 'Nutrition')}
            <small>
              {t(
                'Аллергии, ограничения, цели',
                'Allergies, restrictions, goals'
              )}
            </small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <button type='button' className='setting' onClick={openEditProfile}>
          <i className='fas fa-user-edit' />
          <span>
            {t('Редактировать профиль', 'Edit profile')}
            <small>{t('Имя, пол, возраст', 'Name, gender, age')}</small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <div className='setting'>
          <i className='fas fa-shield-alt' />
          <span>
            {t('Двухфакторная аутентификация', 'Two-factor authentication')}
            <small>
              {state.profile?.twoFactor ? t('Вкл', 'On') : t('Выкл', 'Off')}
            </small>
          </span>
          {state.profile?.twoFactor ? (
            <button
              type='button'
              className='danger'
              onClick={handleDisable2FA}
              disabled={loading}
            >
              {loading
                ? t('Отключение...', 'Disabling...')
                : t('Отключить', 'Disable')}
            </button>
          ) : (
            <button
              type='button'
              className='primary'
              onClick={async () => {
                await setup2FA();
                go('twofa-setup');
              }}
            >
              {t('Включить', 'Enable')}
            </button>
          )}
        </div>
        {state.profile?.twoFactor && (
          <label className='field'>
            <span>{t('Код для отключения', 'Code to disable')}</span>
            <input
              value={code}
              onChange={(event) => setCode(event.target.value)}
              maxLength={6}
            />
          </label>
        )}
        <button type='button' className='setting' onClick={() => go('integrations')}>
          <i className='fas fa-plug' />
          <span>
            {t('Подключенные устройства', 'Connected devices')}
            <small>{(state.profile?.devices || []).join(', ')}</small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
        <button type='button' className='setting' onClick={() => go('survey')}>
          <i className='fas fa-ban' />
          <span>
            {t('Ограничения', 'Restrictions')}
            <small>{t('Аллергии и здоровье', 'Allergies & health')}</small>
          </span>
          <i className='fas fa-chevron-right' />
        </button>
      </div>

      <div className='danger-zone'>
        <strong style={{ color: 'var(--red)' }}>
          {t('Опасная зона', 'Danger zone')}
        </strong>
        <p className='muted' style={{ fontSize: 9, margin: '5px 0 9px' }}>
          {t(
            'Удаление аккаунта очищает локальные данные демо-версии. Серверное удаление требует backend.',
            'Account deletion clears local demo data. Server-side deletion requires a backend.'
          )}
        </p>
        <button
          type='button'
          className='secondary full'
          onClick={openPasswordModal}
        >
          <i className='fas fa-key' /> {t('Изменить пароль', 'Change password')}
        </button>
        <button
          type='button'
          className='secondary full'
          style={{
            marginTop: 7,
            borderColor: 'var(--red)',
            color: 'var(--red)',
          }}
          onClick={handleDeleteAccount}
        >
          <i className='fas fa-trash' />{' '}
          {t('Удалить аккаунт', 'Delete account')}
        </button>
      </div>

      <button
        type='button'
        className='secondary full'
        style={{
          marginTop: 10,
          borderColor: 'var(--red)',
          color: 'var(--red)',
        }}
        onClick={logout}
      >
        <i className='fas fa-sign-out-alt' /> {t('Выйти из аккаунта', 'Logout')}
      </button>

      <div className='section'>
        <h3>{t('Документы и данные', 'Documents & data')}</h3>
      </div>
      <div className='form-row'>
        <button
          type='button'
          className='secondary'
          onClick={() => openLegal('privacy')}
        >
          {t('Конфиденциальность', 'Privacy')}
        </button>
        <button
          type='button'
          className='secondary'
          onClick={() => openLegal('terms')}
        >
          {t('Соглашение', 'Terms')}
        </button>
        <button
          type='button'
          className='secondary'
          onClick={() => openLegal('consent')}
        >
          {t('Персональные данные', 'Personal Data')}
        </button>
      </div>

      {passwordOpen && (
        <Modal
          className='fp-profile-modal'
          label={t('Смена пароля', 'Change password')}
          onClose={closePasswordModal}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <h2>{t('Смена пароля', 'Change password')}</h2>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={closePasswordModal}
              >
                ×
              </button>
            </div>
            <div className='form-label'>
              <label htmlFor='oldPass'>{t('Текущий пароль', 'Current password')}</label>
              <PasswordInput
                id='oldPass'
                t={t}
                value={passwordForm.oldPassword}
                onChange={(e) => {
                  setPasswordForm((p) => ({ ...p, oldPassword: e.target.value }));
                  setPasswordErrors((p) => ({ ...p, oldPassword: '', form: '' }));
                }}
              />
              {passwordErrors.oldPassword ? <p className='muted' style={fieldErrorStyle}>{passwordErrors.oldPassword}</p> : null}
            </div>
            <div className='form-label'>
              <label htmlFor='newPass'>{t('Новый пароль', 'New password')}</label>
              <PasswordInput
                id='newPass'
                t={t}
                value={passwordForm.newPassword}
                onChange={(e) => {
                  const value = e.target.value;
                  setPasswordForm((p) => ({ ...p, newPassword: value }));
                  setPasswordErrors((p) => ({
                    ...p,
                    newPassword: '',
                    confirmPassword: p.confirmPassword && value && p.confirmPassword !== value ? t('Пароли не совпадают', 'Passwords do not match') : '',
                    form: '',
                  }));
                }}
              />
              {passwordErrors.newPassword ? <p className='muted' style={fieldErrorStyle}>{passwordErrors.newPassword}</p> : null}
            </div>
            <div className='form-label'>
              <label htmlFor='newPass2'>{t('Подтвердите новый пароль', 'Confirm new password')}</label>
              <PasswordInput
                id='newPass2'
                t={t}
                value={passwordForm.confirmPassword}
                onChange={(e) => {
                  const value = e.target.value;
                  setPasswordForm((p) => ({ ...p, confirmPassword: value }));
                  setPasswordErrors((p) => ({
                    ...p,
                    confirmPassword: value && passwordForm.newPassword && value !== passwordForm.newPassword ? t('Пароли не совпадают', 'Passwords do not match') : '',
                    form: '',
                  }));
                }}
              />
              {(passwordErrors.confirmPassword || (passwordForm.confirmPassword && passwordForm.newPassword && passwordForm.confirmPassword !== passwordForm.newPassword)) ? (
                <p className='muted' style={fieldErrorStyle}>{passwordErrors.confirmPassword || t('Пароли не совпадают', 'Passwords do not match')}</p>
              ) : null}
            </div>
            {passwordErrors.form ? <p className='muted' style={fieldErrorStyle}>{passwordErrors.form}</p> : null}
            <button type='button' className='primary full' onClick={handleSavePassword} disabled={loading}>
              {loading ? t('Сохранение...', 'Saving...') : t('Сохранить', 'Save')}
            </button>
          </section>
        </Modal>
      )}

      {editOpen && (
        <Modal
          className='fp-profile-modal'
          label={t('Редактировать профиль', 'Edit profile')}
          onClose={() => setEditOpen(false)}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <h2>{t('Редактировать профиль', 'Edit profile')}</h2>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={() => setEditOpen(false)}
              >
                ×
              </button>
            </div>
            <label className='form-label'>
              {t('Имя', 'Name')}
              <input
                value={editForm.name}
                onChange={(e) =>
                  setEditForm({ ...editForm, name: e.target.value })
                }
              />
            </label>
            <label className='form-label'>
              {t('Пол', 'Gender')}
              <select
                value={editForm.gender}
                onChange={(e) =>
                  setEditForm({ ...editForm, gender: e.target.value })
                }
              >
                <option value=''>{t('Не указан', 'Not specified')}</option>
                <option value='male'>{t('Мужской', 'Male')}</option>
                <option value='female'>{t('Женский', 'Female')}</option>
                <option value='other'>{t('Другой', 'Other')}</option>
              </select>
            </label>
            <label className='form-label'>
              {t('Возраст', 'Age')}
              <input
                type='number'
                min={0}
                max={150}
                value={editForm.age}
                onChange={(e) =>
                  setEditForm({ ...editForm, age: e.target.value })
                }
              />
            </label>
            <label className='form-label'>
              {t('Рост (см)', 'Height (cm)')}
              <input
                type='number'
                min={100}
                max={250}
                value={editForm.height}
                onChange={(e) =>
                  setEditForm({ ...editForm, height: e.target.value })
                }
              />
            </label>
            <label className='form-label'>
              {t('Вес (кг)', 'Weight (kg)')}
              <input
                type='number'
                min={30}
                max={350}
                step={0.1}
                value={editForm.weight}
                onChange={(e) =>
                  setEditForm({ ...editForm, weight: e.target.value })
                }
              />
            </label>
            <p className='muted fs-10'>
              {t(
                'Email используется для входа и меняется через поддержку.',
                'Email is used to sign in and is changed via support.'
              )}
            </p>
            <div className='section'>
              <h3>{t('Смена email', 'Change email')}</h3>
            </div>
            <label className='form-label'>
              {t('Новый email', 'New email')}
              <input
                type='email'
                value={emailForm.email}
                onChange={(e) =>
                  setEmailForm({ ...emailForm, email: e.target.value })
                }
              />
            </label>
            <div className='form-label'>
              <label htmlFor='emailCurrentPassword'>
                {t('Текущий пароль', 'Current password')}
              </label>
              <PasswordInput
                id='emailCurrentPassword'
                t={t}
                value={emailForm.password}
                onChange={(e) =>
                  setEmailForm({ ...emailForm, password: e.target.value })
                }
              />
            </div>
            <p className='muted fs-10'>
              {t(
                'Потребуется текущий пароль. После смены все сессии будут отозваны.',
                'Your current password is required. All sessions are revoked after the change.'
              )}
            </p>
            <button
              type='button'
              className='secondary full'
              onClick={handleSaveEmail}
            >
              {t('Сменить email', 'Change email')}
            </button>
            <button
              type='button'
              className='primary full'
              onClick={handleSaveProfile}
            >
              {t('Сохранить', 'Save')}
            </button>
          </section>
        </Modal>
      )}

      {friendModalOpen && (
        <Modal
          className='fp-profile-modal'
          label={t('Друзья', 'Friends')}
          onClose={() => setFriendModalOpen(false)}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <div>
                <div className='eyebrow'>{t('ДРУЗЬЯ', 'FRIENDS')}</div>
                <h3>{t('Найти друга', 'Find a friend')}</h3>
              </div>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={() => setFriendModalOpen(false)}
              >
                ×
              </button>
            </div>
            <label htmlFor='friendSearch'>
              {t('Поиск по имени', 'Search by name')}
            </label>
            <input
              id='friendSearch'
              type='text'
              value={friendSearch}
              placeholder={t('Например, Анна', 'e.g. Anna')}
              onChange={(e) => {
                setFriendSearch(e.target.value);
                void searchUsers(e.target.value);
              }}
            />

            {(state.friendRequests || []).length > 0 && (
              <>
                <div className='section'>
                  <h3>{t('Заявки в друзья', 'Friend requests')}</h3>
                </div>
                {state.friendRequests.map((req) => (
                  <FriendRequestRow
                    key={req.id}
                    req={req}
                    t={t}
                    onRespond={respondFriendRequest}
                  />
                ))}
              </>
            )}

            <div className='section'>
              <h3>{t('Результаты поиска', 'Search results')}</h3>
            </div>
            {(state.userSearchResults || []).length === 0 ? (
              <p className='muted' style={{ fontSize: 11 }}>
                {friendSearch.trim().length >= 2
                  ? t('Никого не найдено', 'No one found')
                  : t(
                      'Введите минимум 2 символа',
                      'Type at least 2 characters'
                    )}
              </p>
            ) : (
              state.userSearchResults.map((u) => (
                <div className='body-row' key={u.user_id}>
                  <span>
                    <b>{u.display_name || t('Участник', 'Member')}</b> ·{' '}
                    {u.points} {t('очков', 'pts')}
                  </span>
                  <button
                    type='button'
                    className='secondary'
                    onClick={() => sendFriendRequest(u.user_id)}
                  >
                    {t('Добавить', 'Add')}
                  </button>
                </div>
              ))
            )}
          </section>
        </Modal>
      )}
    </section>
  );
}
