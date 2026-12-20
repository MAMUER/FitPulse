import { useEffect, useState } from 'react';
import { Navigate, Route, Routes, useLocation } from 'react-router-dom';
import Modal from './components/Modal';
import Toast from './components/Toast';
import CookieConsent from './components/CookieConsent';
import { useApp } from './contexts/AppContext';
import Achievements from './screens/Achievements';
import Ai from './screens/AI';
import Body from './screens/Body';
import Calendar from './screens/Calendar';
import Confirm from './screens/Confirm';
import Home from './screens/Home';
import Integrations from './screens/Integrations';
import Leaderboard from './screens/Leaderboard';
import Legal from './screens/Legal';
import Login from './screens/Login';
import Menstrual from './screens/Menstrual';
import Nutrition from './screens/Nutrition';
import Profile from './screens/Profile';
import Register from './screens/Register';
import Reset from './screens/Reset';
import Survey from './screens/Survey';
import Training from './screens/Training';
import TwoFASetup from './screens/TwoFASetup';
import TwoFAVerify from './screens/TwoFAVerify';

function TabBar() {
  const { t, go } = useApp();
  const { pathname } = useLocation();
  const activeKey = pathname.replace(/^\//, '').split('/')[0] || 'home';
  const [moreOpen, setMoreOpen] = useState(false);
  const navItem = (key, ru, en, icon) => ({ key, label: t(ru, en), icon });
  const tabs = [
    navItem('home', 'Главная', 'Home', 'fas fa-house'),
    navItem('nutrition', 'Питание', 'Nutrition', 'fas fa-utensils'),
    navItem('training', 'Тренировки', 'Training', 'fas fa-dumbbell'),
    navItem('ai', 'AI', 'AI', 'fas fa-robot'),
    navItem('calendar', 'Календарь', 'Calendar', 'fas fa-calendar-alt'),
  ];
  const moreItems = [
    navItem('leaderboard', 'Лидеры', 'Leaders', 'fas fa-trophy'),
    navItem('body', 'Тело', 'Body', 'fas fa-heart-pulse'),
    navItem('menstrual', 'Цикл', 'Cycle', 'fas fa-droplet'),
    navItem('integrations', 'Устройства', 'Devices', 'fas fa-mobile-screen'),
    navItem('profile', 'Профиль', 'Profile', 'fas fa-user'),
  ];
  const isMoreActive = moreItems.some((item) => activeKey === item.key);

  const goTo = (key) => {
    setMoreOpen(false);
    go(key);
  };

  return (
    <nav className='bottom-nav'>
      {tabs.map((tab) => (
        <button
          type='button'
          key={tab.key}
          className={`nav${activeKey === tab.key ? ' active' : ''}`}
          onClick={() => goTo(tab.key)}
        >
          <i className={tab.icon}></i>
          <span>{tab.label}</span>
        </button>
      ))}
      <button
        type='button'
        className={`nav${isMoreActive ? ' active' : ''}`}
        aria-expanded={moreOpen}
        onClick={() => setMoreOpen((open) => !open)}
      >
        <i className='fas fa-ellipsis-h'></i>
        <span>{t('Ещё', 'More')}</span>
      </button>
      {moreOpen && (
        <>
          <button
            type='button'
            className='fp-nav-backdrop'
            onClick={() => setMoreOpen(false)}
          />
          <div className='fp-nav-more-menu'>
            {moreItems.map((item) => (
              <button
                type='button'
                key={item.key}
                className={activeKey === item.key ? 'active' : ''}
                onClick={() => goTo(item.key)}
              >
                <i className={item.icon}></i>
                <span>{item.label}</span>
              </button>
            ))}
          </div>
        </>
      )}
    </nav>
  );
}

export default function App() {
  const { state, t, closeMetric, closeAchievement, update } = useApp();
  const { pathname } = useLocation();
  useEffect(() => {
    const screen = pathname.replace(/^\//, '').split('/')[0] || 'home';
    if (state.screen !== screen) {
      update?.({ screen });
    }
  }, [pathname, state.screen, update]);

  const authScreens = new Set(['login', 'register', 'reset']);
  const chromeScreens = new Set([
    '/home',
    '/nutrition',
    '/calendar',
    '/training',
    '/integrations',
    '/leaderboard',
    '/ai',
    '/body',
    '/menstrual',
    '/profile',
    '/achievements',
  ]);
  const authPending = Boolean(state.registered) && !state.profileLoaded && !state.guest;
  const showAppChrome =
    chromeScreens.has(pathname) &&
    (state.authenticated !== false || authPending);
  const protectedRoute = (element) =>
    state.authenticated === false && !authPending ? (
      <Navigate to='/login' replace />
    ) : (
      element
    );

  return (
    <>
      <Routes>
        <Route
          path='/'
          element={
            authPending ? null : state.authenticated ? (
              <Navigate to='/home' replace />
            ) : (
              <Navigate to='/login' replace />
            )
          }
        />
        <Route
          path='/login'
          element={
            state.authenticated ? <Navigate to='/home' replace /> : <Login />
          }
        />
        <Route
          path='/register'
          element={
            state.authenticated ? <Navigate to='/home' replace /> : <Register />
          }
        />
        <Route
          path='/reset'
          element={
            state.authenticated ? <Navigate to='/home' replace /> : <Reset />
          }
        />
        <Route path='/survey' element={protectedRoute(<Survey />)} />
        <Route path='/home' element={protectedRoute(<Home />)} />
        <Route path='/nutrition' element={protectedRoute(<Nutrition />)} />
        <Route path='/calendar' element={protectedRoute(<Calendar />)} />
        <Route path='/training' element={protectedRoute(<Training />)} />
        <Route
          path='/integrations'
          element={protectedRoute(<Integrations />)}
        />
        <Route path='/leaderboard' element={protectedRoute(<Leaderboard />)} />
        <Route path='/ai' element={protectedRoute(<Ai />)} />
        <Route path='/body' element={protectedRoute(<Body />)} />
        <Route path='/menstrual' element={protectedRoute(<Menstrual />)} />
        <Route path='/profile' element={protectedRoute(<Profile />)} />
        <Route
          path='/achievements'
          element={protectedRoute(<Achievements />)}
        />
        <Route path='/legal' element={<Legal />} />
        <Route path='/privacy' element={<Legal />} />
        <Route path='/terms' element={<Legal />} />
        <Route path='/consent' element={<Legal />} />
        <Route path='/twofa-setup' element={<TwoFASetup />} />
        <Route path='/twofa-verify' element={<TwoFAVerify />} />
        <Route path='/confirm' element={<Confirm />} />
        <Route
          path='*'
          element={
            <Navigate
              to={authScreens.has(state.screen) ? '/login' : '/'}
              replace
            />
          }
        />
      </Routes>
      {showAppChrome && <TabBar />}
      {state.selectedMetric && state.metricInfo?.[state.selectedMetric] && (
        <Modal
          className='fp-profile-modal'
          label={t('Показатели', 'Metrics')}
          onClose={closeMetric}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <h2>{state.metricInfo[state.selectedMetric][0]}</h2>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={closeMetric}
              >
                ×
              </button>
            </div>
            <strong>{state.metricInfo[state.selectedMetric][1]}</strong>
            <p className='muted'>{state.metricInfo[state.selectedMetric][2]}</p>
            <span>{state.metricInfo[state.selectedMetric][3]}</span>
          </section>
        </Modal>
      )}
      {state.selectedAchievement && (
        <Modal
          className='fp-profile-modal'
          label={t('Достижение', 'Achievement')}
          onClose={closeAchievement}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <h2>{state.selectedAchievement.name}</h2>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={closeAchievement}
              >
                ×
              </button>
            </div>
            <p className='muted'>{state.selectedAchievement.desc}</p>
          </section>
        </Modal>
      )}
      <Toast />
      <CookieConsent />
    </>
  );
}
