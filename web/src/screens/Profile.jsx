import { useEffect, useState } from 'react';
import FriendRequestRow from '../components/FriendRequestRow';
import Modal from '../components/Modal';
import PasswordInput from '../components/PasswordInput';
import { useApp } from '../contexts/AppContext';
import * as api from '../services/api';

function friendCardClass(friend) {
  const statusClass = friend.online ? `online-${friend.status}` : '';
  return `friend-card ${statusClass}`.trim();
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

  const openEditProfile = () => {
    setEditForm({
      name: state.profile?.name || '',
      gender: state.profile?.gender || '',
      age: state.profile?.age ? String(state.profile.age) : '',
      height: state.profile?.height_cm ? String(state.profile.height_cm) : '',
      weight: state.profile?.weight_kg ? String(state.profile.weight_kg) : '',
    });
    setEditOpen(true);
  };

  const handleSaveProfile = async () => {
    setLoading(true);
    const ok = await saveProfile({
      full_name: editForm.name,
      gender: editForm.gender,
      age: Number(editForm.age) || 0,
      height_cm: Number(editForm.height) || 0,
      weight_kg: Number(editForm.weight) || 0,
    });
    setLoading(false);
    if (ok) setEditOpen(false);
  };

  const handleSaveEmail = async () => {
    setLoading(true);
    const ok = await changeEmail(emailForm.email, emailForm.password);
    setLoading(false);
    if (ok) setEmailForm({ email: '', password: '' });
  };

  useEffect(() => {
    loadProfile();
    loadFriends();
    load2FAStatus();
    void loadAchievements();
    void loadFriendRequests();
  }, []);

  const name = state.profile?.name || state.profile?.email?.split('@')[0] || '';
  const friends = state.friends || [];
  const achievements =
    state.achievementsBackend && state.achievementsBackend.length > 0
      ? state.achievementsBackend
      : state.achievements || [];
  const eventCount =
    state.events?.length ||
    Object.values(state.calendarEvents || {}).reduce(
      (count, events) => count + (Array.isArray(events) ? events.length : 0),
      0
    );
  const completedAchievements = achievements.filter((item) => item.done).length;
  const level = state.level || 1;
  const points = state.points || 0;
  const streak = state.streak || 0;
  const maxStreak = state.maxStreak || 0;
  const pct = Math.min(100, (points % 1000) / 10);
  const friendStatus = (status) => {
    const labels = {
      gym: t('В зале', 'At gym'),
      pool: t('В бассейне', 'At pool'),
      dnd: t('Не беспокоить', 'Do not disturb'),
      offline: t('Не в сети', 'Offline'),
    };
    return labels[status] || t('В сети', 'Online');
  };

  const handleDisable2FA = async () => {
    setLoading(true);
    await disable2FA(code);
    setCode('');
    setLoading(false);
  };

  const handleDeleteAccount = () => {
    if (
      !confirm(
        t(
          'Вы уверены, что хотите удалить аккаунт? Это действие необратимо.',
          'Are you sure you want to delete your account? This action is irreversible.'
        )
      )
    ) {
      return;
    }
    api
      .deleteAccount()
      .then(() => {
        notify(
          t(
            'Аккаунт удалён. Локальные данные очищены.',
            'Account deleted. Local data has been cleared.'
          )
        );
        go('login');
      })
      .catch(() => {
        notify('Ошибка удаления аккаунта');
      });
  };

  const handleSavePassword = async () => {
    setLoading(true);
    const ok = await changePassword();
    setLoading(false);
    if (ok) {
      setPasswordOpen(false);
    }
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
          onClick={() => setPasswordOpen(true)}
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
          onClose={() => setPasswordOpen(false)}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <h2>{t('Смена пароля', 'Change password')}</h2>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={() => setPasswordOpen(false)}
              >
                ×
              </button>
            </div>
            <div className='form-label'>
              <label htmlFor='oldPass'>
                {t('Текущий пароль', 'Current password')}
              </label>
              <PasswordInput id='oldPass' t={t} />
            </div>
            <div className='form-label'>
              <label htmlFor='newPass'>
                {t('Новый пароль', 'New password')}
              </label>
              <PasswordInput id='newPass' t={t} />
            </div>
            <div className='form-label'>
              <label htmlFor='newPass2'>
                {t('Подтвердите новый пароль', 'Confirm new password')}
              </label>
              <PasswordInput id='newPass2' t={t} />
            </div>
            <button
              type='button'
              className='primary full'
              onClick={handleSavePassword}
            >
              {t('Сохранить', 'Save')}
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
