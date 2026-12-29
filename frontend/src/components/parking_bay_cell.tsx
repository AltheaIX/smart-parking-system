import type { ParkingBay } from '../types/parking';

interface ParkingBayCellProps {
    bay: ParkingBay;
}

export function ParkingBayCell({ bay }: ParkingBayCellProps) {
    const isFree = bay.status === 'free';

    return (
        <div
            className={`flex h-24 flex-col items-center justify-center px-2 py-3 transition-colors duration-300 select-none ${
                isFree
                    ? 'bg-white text-blue-700 dark:bg-slate-950 dark:text-blue-400'
                    : 'bg-slate-100/90 text-slate-500 dark:bg-slate-900 dark:text-slate-500'
            }`}
        >
      <span className="text-xs font-semibold tabular-nums tracking-wide text-slate-800 dark:text-slate-200">
        {bay.id}
      </span>
            <span
                className={`mt-1.5 text-[11px] font-medium ${
                    isFree
                        ? 'text-blue-600 dark:text-blue-400'
                        : 'text-slate-400 dark:text-slate-500'
                }`}
            >
        {isFree ? 'Free' : 'Occupied'}
      </span>
        </div>
    );
}