import { useState } from 'react';
import { IdleBanner } from './components/IdleBanner';
import { LogoIcon } from './components/Icons';
import { RecentTimers } from './components/RecentTimers';
import { SummaryView } from './components/SummaryView';
import { TimerPanel } from './components/TimerPanel';
import { useActiveTimer } from './hooks/useActiveTimer';
import { useElapsed } from './hooks/useElapsed';

type Tab = 'timer' | 'summary';

const TABS: ReadonlyArray<{ id: Tab; label: string }> = [
  { id: 'timer', label: 'Timer' },
  { id: 'summary', label: 'Resumo' },
];

// App only composes hooks and components; the rules live in the backend.
function App() {
  const { timer, error, busy, start, pause, resume, finish } = useActiveTimer();
  const elapsed = useElapsed(timer);
  const [tab, setTab] = useState<Tab>('timer');

  return (
    <div className="app">
      <header className="app-header">
        <div className="logo">
          <LogoIcon />
        </div>
        <div>
          <h1 className="brand">Gnomon</h1>
          <p className="brand-sub">Controle de tempo</p>
        </div>
      </header>

      <div className="tabs" role="tablist" aria-label="Seções">
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            className="tab"
            role="tab"
            id={`tab-${t.id}`}
            aria-selected={tab === t.id}
            aria-controls={`panel-${t.id}`}
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>

      <main className="content">
        <IdleBanner onResume={resume} />

        {/* In the Timer tab only the latest timers scroll; the timer card
            stays in view (styles.css, .tab-panel-timer). */}
        <div
          className={tab === 'timer' ? 'tab-panel tab-panel-timer' : 'tab-panel'}
          role="tabpanel"
          id={`panel-${tab}`}
          aria-labelledby={`tab-${tab}`}
        >
          {tab === 'timer' ? (
            <>
              <TimerPanel
                timer={timer}
                elapsed={elapsed}
                error={error}
                busy={busy}
                onStart={start}
                onPause={pause}
                onResume={resume}
                onFinish={finish}
              />
              <RecentTimers onSeeAll={() => setTab('summary')} />
            </>
          ) : (
            <SummaryView />
          )}
        </div>
      </main>
    </div>
  );
}

export default App;
