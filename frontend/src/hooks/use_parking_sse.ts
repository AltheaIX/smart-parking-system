import { useEffect, useState } from 'react';
import type { BayStatus, ParkingBay } from '../types/parking';
import { parseBayFromTopic, sortBaysByZone } from '../utils/parking_topic';

export type ConnectionStatus = 'connecting' | 'connected' | 'reconnecting';

interface UseParkingSSEResult {
    bays: ParkingBay[];
    status: ConnectionStatus;
}

type SseEventType = 'message' | 'add';

interface DeltaPayload {
    event_type?: SseEventType;
    bay_id: string;
    status: BayStatus;
}

type SnapshotPayload = Record<string, BayStatus>;

const MAX_RECONNECT_DELAY = 15000;

function isBayStatus(value: unknown): value is BayStatus {
    return value === 'free' || value === 'occupied';
}

export function useParkingSSE(url: string): UseParkingSSEResult {
    const [bays, setBays] = useState<ParkingBay[]>([]);
    const [status, setStatus] = useState<ConnectionStatus>('connecting');

    useEffect(() => {
        let eventSource: EventSource | null = null;
        let activeCleanup: (() => void) | null = null;
        let reconnectTimer: number | null = null;
        let retryCount = 0;
        let isUnmounted = false;

        const bayMap = new Map<string, ParkingBay>();

        const flushSortedBays = () => {
            setBays(sortBaysByZone(Array.from(bayMap.values())));
        };

        const applyDelta = (rawData: string, expectedType?: SseEventType) => {
            if (isUnmounted) return;
            try {
                const delta = JSON.parse(rawData) as DeltaPayload;
                if (!delta.bay_id || !isBayStatus(delta.status)) return;
                if (expectedType && delta.event_type && delta.event_type !== expectedType) {
                    return;
                }

                const existing = bayMap.get(delta.bay_id);
                if (existing) {
                    bayMap.set(delta.bay_id, { ...existing, status: delta.status });
                } else {
                    bayMap.set(delta.bay_id, parseBayFromTopic(delta.bay_id, delta.status));
                }

                flushSortedBays();
            } catch (err) {
                console.error('Failed to parse SSE delta:', err);
            }
        };

        const connect = () => {
            if (isUnmounted) return;

            activeCleanup?.();
            activeCleanup = null;

            setStatus(retryCount === 0 ? 'connecting' : 'reconnecting');
            const source = new EventSource(url);
            eventSource = source;

            source.onopen = () => {
                if (isUnmounted) return;
                retryCount = 0;
                setStatus('connected');
            };

            const handleSnapshot = (event: MessageEvent<string>) => {
                if (isUnmounted) return;
                try {
                    const payload = JSON.parse(event.data) as SnapshotPayload;
                    bayMap.clear();

                    for (const [topic, rawStatus] of Object.entries(payload)) {
                        if (!isBayStatus(rawStatus)) continue;
                        bayMap.set(topic, parseBayFromTopic(topic, rawStatus));
                    }

                    flushSortedBays();
                } catch (err) {
                    console.error('Failed to parse SSE snapshot:', err);
                }
            };

            const handleMessage = (event: MessageEvent<string>) => {
                applyDelta(event.data, 'message');
            };

            const handleAdd = (event: MessageEvent<string>) => {
                applyDelta(event.data, 'add');
            };

            source.addEventListener('snapshot', handleSnapshot as EventListener);
            source.addEventListener('message', handleMessage as EventListener);
            source.addEventListener('add', handleAdd as EventListener);

            const teardown = () => {
                source.removeEventListener('snapshot', handleSnapshot as EventListener);
                source.removeEventListener('message', handleMessage as EventListener);
                source.removeEventListener('add', handleAdd as EventListener);
                source.close();
            };

            activeCleanup = teardown;

            source.onerror = () => {
                if (isUnmounted) return;

                teardown();
                activeCleanup = null;
                eventSource = null;
                setStatus('reconnecting');

                const delay = Math.min(1000 * 2 ** retryCount, MAX_RECONNECT_DELAY);
                retryCount += 1;

                reconnectTimer = window.setTimeout(connect, delay);
            };
        };

        connect();

        return () => {
            isUnmounted = true;
            if (reconnectTimer !== null) {
                clearTimeout(reconnectTimer);
            }
            activeCleanup?.();
            activeCleanup = null;
            eventSource?.close();
            eventSource = null;
        };
    }, [url]);

    return { bays, status };
}