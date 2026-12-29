import { useState, useMemo, useEffect } from 'react';
import type { ParkingStats } from './types/parking';
import { useParkingSSE } from './hooks/use_parking_sse';
import { Header } from './components/header';
import { MonitoringDashboard } from './components/monitoring_dashboard';
import { ParkingBayMatrix } from './components/parking_bay_matrix';

const SSE_URL = import.meta.env.VITE_SSE_URL ?? 'http://localhost:8080/events';

export default function App() {
  const [darkMode, setDarkMode] = useState(false);
  const { bays, status } = useParkingSSE(SSE_URL);

  useEffect(() => {
    document.documentElement.classList.toggle('dark', darkMode);
  }, [darkMode]);

  const stats: ParkingStats = useMemo(() => {
    const total = bays.length;
    const free = bays.filter((b) => b.status === 'free').length;
    const occupied = total - free;
    const occupancyRate = total > 0 ? Math.round((occupied / total) * 100) : 0;
    return { total, free, occupied, occupancyRate };
  }, [bays]);

  return (
      <div className="min-h-screen bg-white text-slate-900 dark:bg-slate-950 dark:text-slate-100">
        <div className="mx-auto max-w-5xl px-4 py-8 sm:px-6 sm:py-12">
          <Header
              darkMode={darkMode}
              connectionStatus={status}
              onToggleTheme={() => setDarkMode((prev) => !prev)}
          />
          <MonitoringDashboard stats={stats} />
          <ParkingBayMatrix bays={bays} />
        </div>
      </div>
  );
}