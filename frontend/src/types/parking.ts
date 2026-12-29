export type BayStatus = 'free' | 'occupied';

export interface ParkingBay {
    id: string;
    zone: string;
    status: BayStatus;
}

export interface ParkingStats {
    total: number;
    free: number;
    occupied: number;
    occupancyRate: number;
}