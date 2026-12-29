import { Moon, Sun, Radio } from 'lucide-react';
import type { ConnectionStatus } from '../hooks/use_parking_sse';

interface HeaderProps {
    darkMode: boolean;
    connectionStatus: ConnectionStatus;
    onToggleTheme: () => void;
}

const STATUS_CONFIG: Record<ConnectionStatus, { label: string; className: string }> = {
    connected: {
        label: 'Live',
        className: 'bg-blue-50 text-blue-700 dark:bg-blue-950/60 dark:text-blue-400',
    },
    connecting: {
        label: 'Connecting',
        className: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400',
    },
    reconnecting: {
        label: 'Reconnecting',
        className: 'bg-amber-50 text-amber-700 dark:bg-amber-950/60 dark:text-amber-400',
    },
};

export function Header({ darkMode, connectionStatus, onToggleTheme }: HeaderProps) {
    const badge = STATUS_CONFIG[connectionStatus];

    return (
        <header className="mb-10 flex items-center justify-between">
            <div>
                <div className="flex items-center gap-2.5">
                    <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">
                        Parking Monitor
                    </h1>
                    <span
                        className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium ${badge.className}`}
                    >
            <Radio
                className={`h-3 w-3 ${connectionStatus !== 'connected' ? 'animate-pulse' : ''}`}
            />
                        {badge.label}
          </span>
                </div>
                <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                    Real-time bay occupancy matrix
                </p>
            </div>

            <button
                type="button"
                onClick={onToggleTheme}
                aria-label="Toggle color theme"
                className="flex h-9 w-9 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-600 transition-colors hover:border-blue-300 hover:text-blue-600 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-400 dark:hover:border-blue-800 dark:hover:text-blue-400"
            >
                {darkMode ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </button>
        </header>
    );
}