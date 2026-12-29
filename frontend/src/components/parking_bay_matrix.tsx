import { useMemo } from 'react';
import type { ParkingBay } from '../types/parking';
import { ParkingBayCell } from './parking_bay_cell';

interface ParkingBayMatrixProps {
    bays: ParkingBay[];
}

export function ParkingBayMatrix({ bays }: ParkingBayMatrixProps) {
    const zones = useMemo(() => {
        const grouped: Record<string, ParkingBay[]> = {};
        for (const bay of bays) {
            if (!grouped[bay.zone]) grouped[bay.zone] = [];
            grouped[bay.zone].push(bay);
        }
        return Object.entries(grouped);
    }, [bays]);

    return (
        <section aria-label="Parking Bay Spatial Matrix">
            <div className="mb-4 flex items-center justify-between">
                <h2 className="text-xs font-semibold uppercase tracking-widest text-slate-400 dark:text-slate-500">
                    Bay Layout
                </h2>
                <div className="flex items-center gap-4 text-xs text-slate-500 dark:text-slate-400">
          <span className="flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-sm border border-blue-500/40 bg-blue-50 dark:bg-blue-950/60" />
            Free
          </span>
                    <span className="flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-sm bg-slate-200 dark:bg-slate-800" />
            Occupied
          </span>
                </div>
            </div>

            <div className="space-y-8 rounded-2xl border border-slate-200 bg-slate-50/50 p-4 sm:p-8 dark:border-slate-800 dark:bg-slate-900/30">
                {zones.map(([zoneName, zoneBays], zoneIndex) => (
                    <div key={zoneName}>
                        {zoneIndex > 0 && (
                            <div className="mb-8 flex items-center gap-4">
                                <div className="h-px flex-1 border-t border-dashed border-slate-300 dark:border-slate-700" />
                                <span className="text-[10px] font-medium uppercase tracking-widest text-slate-400 dark:text-slate-500">
                  Lane {zoneIndex}
                </span>
                                <div className="h-px flex-1 border-t border-dashed border-slate-300 dark:border-slate-700" />
                            </div>
                        )}

                        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-5">
                            <div className="flex w-10 shrink-0 items-center justify-start sm:justify-center">
                <span className="text-xs font-bold tracking-widest text-slate-400 dark:text-slate-500">
                  {zoneName}
                </span>
                            </div>

                            <div className="grid flex-1 grid-cols-2 gap-px overflow-hidden rounded-xl border border-slate-200 bg-slate-200 sm:grid-cols-4 md:grid-cols-8 dark:border-slate-800 dark:bg-slate-800">
                                {zoneBays.map((bay) => (
                                    <ParkingBayCell key={bay.id} bay={bay} />
                                ))}
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        </section>
    );
}