import type { BayStatus, ParkingBay } from '../types/parking';

export function parseBayFromTopic(topic: string, status: BayStatus): ParkingBay {
    const parts = topic.split('/');
    const id = parts[1] ?? topic;
    const zone = id.charAt(0).toUpperCase() || 'Z';

    // Extract trailing/embedded number for ascending sort (e.g. "A-10" -> 10)
    const numMatch = id.match(/\d+/);
    const bayNumber = numMatch ? Number.parseInt(numMatch[0], 10) : Number.MAX_SAFE_INTEGER;

    return {
        topic,
        id,
        zone,
        bayNumber,
        status,
    };
}

export function sortBaysByZone(bays: ParkingBay[]): ParkingBay[] {
    return [...bays].sort((a, b) => {
        const zoneCmp = a.zone.localeCompare(b.zone);
        if (zoneCmp !== 0) return zoneCmp;
        if (a.bayNumber !== b.bayNumber) return a.bayNumber - b.bayNumber;
        return a.id.localeCompare(b.id);
    });
}