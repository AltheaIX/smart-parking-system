import { Moon, Sun, Radio } from 'lucide-react';

interface HeaderProps {
    darkMode: boolean;
    onToggleTheme: () => void;
}

export function Header({ darkMode, onToggleTheme }: HeaderProps) {
    return (
        <header className="mb-10 flex items-center justify-between">
            <div>
                <div className="flex items-center gap-2.5">
                    <h1 className="text-xl font-semibold tracking-tight sm:text-2xl">
                        Parking Monitor
                    </h1>
                    <span className="inline-flex items-center gap-1.5 rounded-full bg-blue-50 px-2.5 py-0.5 text-xs font-medium text-blue-700 dark:bg-blue-950/60 dark:text-blue-400">
            <Radio className="h-3 w-3 animate-pulse" />
            Live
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