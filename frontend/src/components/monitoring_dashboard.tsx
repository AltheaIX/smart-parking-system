import type { ParkingStats } from '../types/parking';

interface MonitoringDashboardProps {
    stats: ParkingStats;
}

export function MonitoringDashboard({ stats }: MonitoringDashboardProps) {
    return (
        <section
            aria-label="Occupancy Summary"
            className="mb-10 border-y border-slate-200 py-6 dark:border-slate-800"
        >
            <div className="flex flex-wrap items-baseline justify-between gap-x-8 gap-y-4">
                <div className="flex flex-wrap items-baseline gap-x-10 gap-y-4">
                    {/* Free */}
                    <div className="flex items-baseline gap-2.5">
                        <span className="h-2.5 w-2.5 rounded-full bg-blue-600 dark:bg-blue-500" />
                        <span className="text-sm font-medium text-slate-500 dark:text-slate-400">
              Free
            </span>
                        <span className="text-3xl font-semibold tabular-nums tracking-tight text-blue-600 dark:text-blue-400">
              {stats.free}
            </span>
                    </div>

                    {/* Occupied */}
                    <div className="flex items-baseline gap-2.5">
                        <span className="h-2.5 w-2.5 rounded-full bg-slate-300 dark:bg-slate-600" />
                        <span className="text-sm font-medium text-slate-500 dark:text-slate-400">
              Occupied
            </span>
                        <span className="text-3xl font-semibold tabular-nums tracking-tight text-slate-900 dark:text-slate-100">
              {stats.occupied}
            </span>
                    </div>

                    {/* Total */}
                    <div className="flex items-baseline gap-2.5 border-l border-slate-200 pl-8 dark:border-slate-800">
            <span className="text-sm font-medium text-slate-500 dark:text-slate-400">
              Total
            </span>
                        <span className="text-3xl font-semibold tabular-nums tracking-tight text-slate-900 dark:text-slate-100">
              {stats.total}
            </span>
                    </div>
                </div>

                {/* Subtle Occupancy Bar */}
                <div className="flex w-full items-center gap-3 sm:w-48">
                    <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800">
                        <div
                            className="h-full rounded-full bg-blue-600 transition-all duration-500 dark:bg-blue-500"
                            style={{ width: `${stats.occupancyRate}%` }}
                        />
                    </div>
                    <span className="text-xs font-medium tabular-nums text-slate-500 dark:text-slate-400">
            {stats.occupancyRate}% full
          </span>
                </div>
            </div>
        </section>
    );
}