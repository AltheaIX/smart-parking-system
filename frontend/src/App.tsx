import { useState, useMemo, useEffect } from 'react';
import type { ParkingBay, ParkingStats } from './types/parking';
import { Header } from './components/header';
import { MonitoringDashboard } from './components/monitoring_dashboard';
import { ParkingBayMatrix } from './components/parking_bay_matrix';

// Placeholder static data until SSE stream is wired up
const INITIAL_BAYS: ParkingBay[] = [
  { id: 'A-01', zone: 'A', status: 'occupied' },
  { id: 'A-02', zone: 'A', status: 'free' },
  { id: 'A-03', zone: 'A', status: 'free' },
  { id: 'A-04', zone: 'A', status: 'occupied' },
  { id: 'A-05', zone: 'A', status: 'occupied' },
  { id: 'A-06', zone: 'A', status: 'free' },
  { id: 'A-07', zone: 'A', status: 'free' },
  { id: 'A-08', zone: 'A', status: 'occupied' },
  { id: 'B-01', zone: 'B', status: 'free' },
  { id: 'B-02', zone: 'B', status: 'occupied' },
  { id: 'B-03', zone: 'B', status: 'occupied' },
  { id: 'B-04', zone: 'B', status: 'occupied' },
  { id: 'B-05', zone: 'B', status: 'free' },
  { id: 'B-06', zone: 'B', status: 'free' },
  { id: 'B-07', zone: 'B', status: 'occupied' },
  { id: 'B-08', zone: 'B', status: 'free' },
  { id: 'C-01', zone: 'C', status: 'occupied' },
  { id: 'C-02', zone: 'C', status: 'occupied' },
  { id: 'C-03', zone: 'C', status: 'free' },
  { id: 'C-04', zone: 'C', status: 'free' },
  { id: 'C-05', zone: 'C', status: 'occupied' },
  { id: 'C-06', zone: 'C', status: 'free' },
  { id: 'C-07', zone: 'C', status: 'occupied' },
  { id: 'C-08', zone: 'C', status: 'free' },
];

export default function App() {
  const [darkMode, setDarkMode] = useState(false);
  const [bays] = useState<ParkingBay[]>(INITIAL_BAYS);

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
              onToggleTheme={() => setDarkMode((prev) => !prev)}
          />
          <MonitoringDashboard stats={stats} />
          <ParkingBayMatrix bays={bays} />
        </div>
      </div>
  );
}