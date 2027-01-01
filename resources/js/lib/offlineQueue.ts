export type OfflineEntityType = 'nota_clinica' | 'signos_vitales' | 'venta_pos' | 'cita_estado';

export type OfflineMutation = {
    client_mutation_id: string;
    device_id: string;
    entity_type: OfflineEntityType;
    action: 'create' | 'update';
    payload: Record<string, unknown>;
    created_at_client: string;
    status: 'pending' | 'syncing' | 'rejected';
    error?: string;
};

const QUEUE_KEY = 'omnia_edge_outbox_v1';
const DEVICE_KEY = 'omnia_edge_device_id';
const TOKEN_KEY = 'omnia_edge_api_token';

function generateId(): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
        return crypto.randomUUID();
    }
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
        const r = (Math.random() * 16) | 0;
        const v = c === 'x' ? r : (r & 0x3) | 0x8;
        return v.toString(16);
    });
}

export function getDeviceId(): string {
    if (typeof window === 'undefined') return 'server';
    try {
        let id = window.localStorage.getItem(DEVICE_KEY);
        if (!id) {
            id = `web-${generateId().slice(0, 12)}`;
            window.localStorage.setItem(DEVICE_KEY, id);
        }
        return id;
    } catch {
        return 'web-ephemeral';
    }
}

export function loadOfflineQueue(): OfflineMutation[] {
    if (typeof window === 'undefined') return [];
    try {
        const raw = window.localStorage.getItem(QUEUE_KEY);
        if (!raw) return [];
        const parsed = JSON.parse(raw);
        return Array.isArray(parsed) ? (parsed as OfflineMutation[]) : [];
    } catch {
        return [];
    }
}

function saveOfflineQueue(items: OfflineMutation[]): void {
    if (typeof window === 'undefined') return;
    try {
        window.localStorage.setItem(QUEUE_KEY, JSON.stringify(items));
        window.dispatchEvent(new CustomEvent('omnia-offline-queue-changed', { detail: { count: items.length } }));
    } catch {
        // Ignore quota or private-mode errors safely.
    }
}

export function enqueueOfflineMutation(
    entity_type: OfflineEntityType,
    action: 'create' | 'update',
    payload: Record<string, unknown>,
): OfflineMutation {
    const item: OfflineMutation = {
        client_mutation_id: generateId(),
        device_id: getDeviceId(),
        entity_type,
        action,
        payload,
        created_at_client: new Date().toISOString(),
        status: 'pending',
    };
    const next = [...loadOfflineQueue(), item];
    saveOfflineQueue(next);
    return item;
}

export function clearRejectedOfflineMutations(): void {
    saveOfflineQueue(loadOfflineQueue().filter((m) => m.status !== 'rejected'));
}

export async function flushOfflineQueue(): Promise<{ synced: number; rejected: number; remaining: number }> {
    const all = loadOfflineQueue();
    const pending = all.filter((m) => m.status === 'pending').slice(0, 50);
    if (pending.length === 0) {
        return { synced: 0, rejected: 0, remaining: all.length };
    }
    if (typeof window === 'undefined' || !navigator.onLine) {
        return { synced: 0, rejected: 0, remaining: all.length };
    }

    const token = (() => {
        try {
            return window.localStorage.getItem(TOKEN_KEY) ?? '';
        } catch {
            return '';
        }
    })();

    const headers: Record<string, string> = { 'Content-Type': 'application/json' };
    if (token) headers.Authorization = `Bearer ${token}`;

    try {
        const resp = await fetch('/api/v1/sync/push', {
            method: 'POST',
            headers,
            credentials: 'same-origin',
            body: JSON.stringify({
                mutations: pending.map((m) => ({
                    client_mutation_id: m.client_mutation_id,
                    device_id: m.device_id,
                    entity_type: m.entity_type,
                    action: m.action,
                    payload: m.payload,
                    created_at_client: m.created_at_client,
                })),
            }),
        });
        if (!resp.ok) {
            return { synced: 0, rejected: 0, remaining: all.length };
        }
        const data = (await resp.json()) as {
            results?: { client_mutation_id: string; status: string; error?: string }[];
        };
        const byId = new Map((data.results ?? []).map((r) => [r.client_mutation_id, r]));
        let synced = 0;
        let rejected = 0;
        const next: OfflineMutation[] = [];
        for (const item of all) {
            const res = byId.get(item.client_mutation_id);
            if (!res) {
                next.push(item);
                continue;
            }
            if (res.status === 'applied' || res.status === 'duplicate') {
                synced += 1;
                continue;
            }
            rejected += 1;
            next.push({ ...item, status: 'rejected', error: res.error ?? 'Rechazado por validación' });
        }
        saveOfflineQueue(next);
        return { synced, rejected, remaining: next.length };
    } catch {
        return { synced: 0, rejected: 0, remaining: all.length };
    }
}
