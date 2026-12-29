export type BayStatus = 'free' | 'occupied';

export interface ParkingBay {
    topic: string;      // e.g. "devices/2/telemetry"
    id: string;         // e.g. "A-2" or "B-2"
    zone: string;       // e.g. "A" or "B"
    bayNumber: number;  // e.g. 2
    status: BayStatus;
}

export interface ParkingStats {
    total: number;
    free: number;
    occupied: number;
    occupancyRate: number;
}