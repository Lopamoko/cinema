import { useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from '../../components/icons/Icon';
import { Logo } from '../../components/Logo';
import { usePlatform } from '../../hooks/usePlatform';
import { FamilyAlbum } from './components/FamilyAlbum';
import { FilmTimeline } from './components/FilmTimeline';
import { ProfileCard } from './components/ProfileCard';
import { RadioLamp } from './components/RadioLamp';
import {
  Devices,
  MikaNote,
  Notifications,
  ParentalMode,
  PlaybackSettings,
  Privacy,
  SubscriptionTicket,
} from './components/SmallPieces';
import { Stats } from './components/Stats';
import { Stickers } from './components/Stickers';
import { MobileProfile } from './MobileProfile';
import {
  DEVICES,
  FAMILY,
  NOTIFICATIONS,
  PARENTAL,
  PLAYBACK,
  PRIVACY,
  STICKERS,
  SUBSCRIPTION,
  SUMMARY,
  TIMELINE_2025,
} from './profileData';
import s from './Profile.module.css';

export function Profile() {
  const nav = useNavigate();
  const platform = usePlatform();
  const isMobile = platform === 'phone';

  useEffect(() => {
    window.scrollTo({ top: 0 });
  }, []);

  if (isMobile) {
    return <MobileProfile />;
  }

  return (
    <div className={s.room}>
      {/* Top nav */}
      <div className={s.topbar}>
        <button
          type="button"
          className={s.backBtn}
          onClick={() => (window.history.length > 1 ? nav(-1) : nav('/'))}
        >
          <Icon name="arrowL" size={14} />
          Назад
        </button>
        <Logo />
        <div className={s.topRight}>
          <button
            type="button"
            className={s.backBtn}
            onClick={() => nav('/')}
            title="На главную"
          >
            <Icon name="home" size={14} />
            Главная
          </button>
        </div>
      </div>

      {/* Page title */}
      <header className={s.title}>
        <h1>
          Твоя комната<span style={{ color: 'var(--c-accent-300)' }}>.</span>
        </h1>
        <div className={s.sub}>
          Добрый вечер, {SUMMARY.name.replace('.', '')}{' '}
          <span className={s.wave}>👋</span> — <b>{SUMMARY.helloBadge}</b>{' '}
          уютного смотра на этой неделе, <b>{SUMMARY.nick.includes('2022') ? '2 новых стикера' : SUMMARY.helloSub}</b>{' '}
          от Мики и кино, которое ждёт на полке «продолжить».
        </div>
      </header>

      {/* Grid */}
      <div className={s.grid}>
        <ProfileCard data={SUMMARY} />
        <FamilyAlbum members={FAMILY} />
        <RadioLamp />
        <Stats />
        <Stickers stickers={STICKERS} />
        <FilmTimeline frames={TIMELINE_2025} />
        <SubscriptionTicket info={SUBSCRIPTION.active} />
        <Devices devices={DEVICES} />
        <PlaybackSettings rows={PLAYBACK} />
        <ParentalMode settings={PARENTAL} />
        <MikaNote />
        <Privacy rows={PRIVACY} />
        <Notifications rows={NOTIFICATIONS} />
      </div>

      <footer className={s.foot}>
        <span>
          Mika Watch ·{' '}
          <b style={{ color: 'var(--c-fg-secondary)', fontWeight: 500 }}>v3.4.1</b> · тёплый релиз
        </span>
        <span>с нами с {SUMMARY.sinceYear} · 3 года 2 месяца 11 дней</span>
        <button type="button" className={s.danger} onClick={() => nav('/login')}>
          выйти из аккаунта
        </button>
      </footer>
    </div>
  );
}

export default Profile;
