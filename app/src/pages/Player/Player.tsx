import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useParams } from 'react-router-dom';
import { BottomBar } from './components/BottomBar';
import { CenterNest } from './components/CenterNest';
import { ExplainCard, NextUpCard, SkipIntroCard } from './components/MikaCards';
import { PauseOverlay } from './components/PauseOverlay';
import { Scene } from './components/Scene';
import { SubsPanel, type SubSize } from './components/SubsPanel';
import { TopBar } from './components/TopBar';
import { currentChapterId, getPlayerSession } from './playerData';
import s from './Player.module.css';

type PlayerState =
  | 'idle'
  | 'immersed'
  | 'paused'
  | 'scrub'
  | 'skip-intro'
  | 'next-up'
  | 'subs'
  | 'mika';

const AUTO_HIDE_MS = 3000;
const NEXT_UP_COUNTDOWN = 12; // seconds

export function Player() {
  const { id = 'radio' } = useParams();
  const session = useMemo(() => getPlayerSession(id), [id]);

  // Playback
  const [playing, setPlaying] = useState(true);
  const [progress, setProgress] = useState(session.initialProgress);
  const [volume, setVolume] = useState(0.64);
  const [subsOn, setSubsOn] = useState(true);

  // Subs / audio selections
  const [currentAudio, setCurrentAudio] = useState(session.defaultAudio);
  const [currentSub, setCurrentSub] = useState(session.defaultSub);
  const [subSize, setSubSize] = useState<SubSize>('m');
  const [currentMode, setCurrentMode] = useState(session.defaultMode);

  // Chrome/state
  const [state, setState] = useState<PlayerState>('idle');
  const autoHideRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const nextUpTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [nextUpLeft, setNextUpLeft] = useState(NEXT_UP_COUNTDOWN);

  // Reset sub-track default in sync with subsOn
  useEffect(() => {
    if (currentSub === 'off') setSubsOn(false);
    else setSubsOn(true);
  }, [currentSub]);

  // Auto-hide chrome after inactivity while playing
  const kickAutoHide = useCallback(() => {
    if (autoHideRef.current) clearTimeout(autoHideRef.current);
    if (state === 'immersed') setState('idle');
    if (!playing) return;
    // Don't auto-hide if any overlay is visible
    if (
      state === 'paused' ||
      state === 'scrub' ||
      state === 'subs' ||
      state === 'mika' ||
      state === 'skip-intro' ||
      state === 'next-up'
    ) {
      return;
    }
    autoHideRef.current = setTimeout(() => {
      setState((prev) => (prev === 'idle' ? 'immersed' : prev));
    }, AUTO_HIDE_MS);
  }, [playing, state]);

  useEffect(() => {
    kickAutoHide();
    return () => {
      if (autoHideRef.current) clearTimeout(autoHideRef.current);
    };
  }, [kickAutoHide]);

  // Progress tick — advance when playing (demo only, using wall clock)
  useEffect(() => {
    if (!playing) return;
    const TICK = 1000; // 1s
    const id = setInterval(() => {
      setProgress((p) => {
        const step = TICK / 1000 / session.durationSec;
        const next = Math.min(1, p + step);
        return next;
      });
    }, TICK);
    return () => clearInterval(id);
  }, [playing, session.durationSec]);

  // Auto-show "skip intro" when inside intro window
  useEffect(() => {
    const curSec = progress * session.durationSec;
    const inIntro = curSec >= session.introStartSec && curSec < session.introEndSec;
    if (inIntro && playing && (state === 'idle' || state === 'immersed')) {
      setState('skip-intro');
    } else if (!inIntro && state === 'skip-intro') {
      setState('idle');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [progress, playing]);

  // Auto-show "next up" near the end of credits
  useEffect(() => {
    if (progress >= 0.97 && state !== 'next-up' && state !== 'subs' && state !== 'mika') {
      setState('next-up');
      setNextUpLeft(NEXT_UP_COUNTDOWN);
    }
  }, [progress, state]);

  // Next-up countdown
  useEffect(() => {
    if (state !== 'next-up') return;
    if (nextUpTimerRef.current) clearInterval(nextUpTimerRef.current);
    nextUpTimerRef.current = setInterval(() => {
      setNextUpLeft((left) => {
        if (left <= 1) {
          // auto-play next
          setState('idle');
          setProgress(0);
          setPlaying(true);
          return NEXT_UP_COUNTDOWN;
        }
        return left - 1;
      });
    }, 1000);
    return () => {
      if (nextUpTimerRef.current) clearInterval(nextUpTimerRef.current);
    };
  }, [state]);

  // ===== Handlers =====
  const togglePlay = useCallback(() => {
    setPlaying((p) => {
      const next = !p;
      setState(next ? 'idle' : 'paused');
      return next;
    });
  }, []);

  const resumeFromPause = useCallback(() => {
    setPlaying(true);
    setState('idle');
  }, []);

  const seek = useCallback((p: number) => {
    setProgress(p);
  }, []);

  const onSkip = useCallback((delta: number) => {
    setProgress((p) => {
      const nextSec = Math.max(0, Math.min(session.durationSec, p * session.durationSec + delta));
      return nextSec / session.durationSec;
    });
  }, [session.durationSec]);

  const openSubs = useCallback(() => setState('subs'), []);
  const closeOverlays = useCallback(() => setState(playing ? 'idle' : 'paused'), [playing]);
  const openMika = useCallback(() => setState('mika'), []);

  const handleSkipIntro = () => {
    setProgress(session.introEndSec / session.durationSec);
    setState('idle');
  };
  const handleAlways = () => {
    // pretend we saved preference
    handleSkipIntro();
  };

  const playNextEpisode = () => {
    setProgress(0);
    setState('idle');
    setPlaying(true);
  };
  const stayForCredits = () => {
    // just dismiss card, let progress continue
    setState('idle');
  };

  // Keyboard shortcuts
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement | null;
      if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA')) return;
      if (e.key === ' ') {
        e.preventDefault();
        togglePlay();
      } else if (e.key === 'Escape') {
        if (state === 'subs' || state === 'mika' || state === 'skip-intro' || state === 'next-up') {
          e.preventDefault();
          closeOverlays();
        }
      } else if (e.key.toLowerCase() === 'm') {
        openMika();
      } else if (e.key.toLowerCase() === 'c') {
        setSubsOn((v) => !v);
        // persist choice into currentSub
        setCurrentSub((cur) => (cur === 'off' ? session.defaultSub : 'off'));
      } else if (e.key === 'ArrowLeft' && state !== 'subs') {
        onSkip(-10);
      } else if (e.key === 'ArrowRight' && state !== 'subs') {
        onSkip(10);
      }
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [togglePlay, openMika, closeOverlays, state, onSkip, session.defaultSub]);

  // Mouse movement resets auto-hide
  const onPointerMove = useCallback(() => {
    if (state === 'immersed') setState('idle');
    kickAutoHide();
  }, [state, kickAutoHide]);

  // Scrubbing state hooks
  const onScrubStart = useCallback(() => {
    setState((s) => (s === 'subs' || s === 'mika' ? s : 'scrub'));
  }, []);
  const onScrubEnd = useCallback(() => {
    setState(playing ? 'idle' : 'paused');
  }, [playing]);

  const curChapter = currentChapterId(progress, session.chapters);
  const curChapterName = session.chapters.find((c) => c.id === curChapter)?.label ?? '';

  const subSizeClass =
    subSize === 's' ? s.sublSm :
    subSize === 'l' ? s.sublLg :
    subSize === 'xl' ? s.sublXl :
    '';

  const audioTrackLabel =
    session.audioTracks.find((t) => t.id === currentAudio)?.label.split(' · ')[1]?.slice(0, 2).toUpperCase() ??
    currentAudio.slice(0, 2).toUpperCase();

  const subsTrackLabel =
    currentSub === 'off' ? 'OFF'
      : currentSub.startsWith('en') ? 'EN'
      : currentSub.startsWith('jp') ? 'JP'
      : 'RU';

  return (
    <div
      className={s.player}
      data-state={state}
      data-subs={subsOn && currentSub !== 'off' ? 'on' : 'off'}
      onPointerMove={onPointerMove}
      onPointerDown={onPointerMove}
    >
      <Scene />

      {/* Live subtitle */}
      <div className={[s.subLive, subSizeClass].filter(Boolean).join(' ')} aria-live="polite">
        {session.liveSubtitle}
      </div>

      <TopBar
        kicker={session.kicker}
        title={session.title}
        subtitle={session.subtitle}
        chips={session.chips}
      />

      <CenterNest />

      <PauseOverlay
        kicker={session.pauseKicker}
        headline={session.pauseHeadline.split('\n').map((ln, i, arr) => (
          <span key={i}>
            {ln}
            {i < arr.length - 1 && <br />}
          </span>
        ))}
        body={session.pauseBody}
        onResume={resumeFromPause}
      />

      <SkipIntroCard
        secondsLeft={Math.max(
          0,
          Math.round(session.introEndSec - progress * session.durationSec)
        )}
        onSkip={handleSkipIntro}
        onAlways={handleAlways}
      />

      <NextUpCard
        secondsLeft={nextUpLeft}
        nextMeta={session.nextMeta}
        nextTitle={session.nextTitle}
        thumbFrom={session.nextThumbFrom}
        onPlayNext={playNextEpisode}
        onCredits={stayForCredits}
      />

      <ExplainCard
        title={session.explainTitle}
        body={session.explainBody}
        quote={session.explainQuote}
        onBookmark={closeOverlays}
        onMoreFact={closeOverlays}
        onClose={closeOverlays}
      />

      <SubsPanel
        audioTracks={session.audioTracks}
        currentAudio={currentAudio}
        subsTracks={session.subsTracks}
        currentSub={currentSub}
        subSize={subSize}
        displayModes={session.displayModes}
        currentMode={currentMode}
        onChangeAudio={setCurrentAudio}
        onChangeSub={setCurrentSub}
        onChangeSize={setSubSize}
        onChangeMode={setCurrentMode}
        onClose={closeOverlays}
      />

      <BottomBar
        progress={progress}
        durationSec={session.durationSec}
        durationLabel={session.durationLabel}
        endTimeLabel={session.endTimeLabel}
        chapters={session.chapters}
        frames={session.frames}
        currentChapterId={curChapter}
        playing={playing}
        volume={volume}
        subsOn={subsOn && currentSub !== 'off'}
        subsTrackLabel={subsTrackLabel}
        audioTrackLabel={audioTrackLabel}
        onSeek={seek}
        onScrubStart={onScrubStart}
        onScrubEnd={onScrubEnd}
        onTogglePlay={togglePlay}
        onSkip={onSkip}
        onVolumeChange={setVolume}
        onOpenSubs={openSubs}
        previewTitle={curChapterName.replace(/^\d+\s·\s/, '')}
      />
    </div>
  );
}

export default Player;
