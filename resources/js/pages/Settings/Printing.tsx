import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { SectionCard, StatusPill } from '../../components/UiPrimitives';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Sucursal = { id: number; nombre: string; public_code: string | null };
type LocationKind = { key: string; label: string };
type LocationRow = {
    id: number;
    sucursal_id: number;
    location_code: string;
    kind: string;
    name: string;
    floor: string | null;
    is_active: boolean;
};
type PrinterRow = {
    id: number;
    sucursal_id: number;
    location_id: number | null;
    printer_code: string;
    name: string;
    connection_type: string;
    target_address: string;
    paper_format: string;
    role: string;
    location_name?: string | null;
    location_code?: string | null;
};
type AgentRow = {
    id: number;
    sucursal_id: number;
    installation_id: string;
    name: string;
    platform: string;
    version: string;
    last_seen_at: string | null;
    telemetry_status: string;
};
type KeyRef = { sucursal_id: number; last_rotated_at: string };
type PrintJobRow = {
    id: number;
    sucursal_id: number;
    document_type: string;
    title: string;
    status: string;
    attempts: number;
    max_attempts: number;
    last_error: string | null;
    printer_name?: string | null;
    location_name?: string | null;
    created_at: string;
};

type Props = {
    sucursales: Sucursal[];
    location_kinds: LocationKind[];
    locations: LocationRow[];
    printers: PrinterRow[];
    agents: AgentRow[];
    agent_keys: KeyRef[];
    jobs: PrintJobRow[];
    release: { version: string; url: string; sha256: string; notes: string };
};

function readXsrfToken(): string | null {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : null;
}

function statusPillVariant(st: string): 'emerald' | 'amber' | 'rose' | 'sky' | 'slate' {
    switch (st) {
        case 'online_current':
        case 'printed':
            return 'emerald';
        case 'online_outdated':
        case 'claimed':
            return 'amber';
        case 'failed':
        case 'revoked':
            return 'rose';
        case 'queued':
            return 'sky';
        default:
            return 'slate';
    }
}

function statusLabel(st: string): string {
    switch (st) {
        case 'online_current':
            return 'En línea · Al día';
        case 'online_outdated':
            return 'En línea · Desactualizado';
        case 'offline':
            return 'Offline';
        case 'revoked':
            return 'Revocado';
        case 'queued':
            return 'En cola';
        case 'claimed':
            return 'Imprimiendo';
        case 'printed':
            return 'Impreso';
        case 'failed':
            return 'Fallido';
        case 'cancelled':
            return 'Cancelado';
        default:
            return st;
    }
}

export default function PrintingSettings({
    sucursales = [],
    location_kinds = [],
    locations = [],
    printers = [],
    agents = [],
    agent_keys = [],
    jobs = [],
    release,
}: Props) {
    const [revealedToken, setRevealedToken] = useState<{ sucursalId: number; token: string } | null>(null);
    const [rotating, setRotating] = useState<number | null>(null);

    const keyBySucursal = new Map(agent_keys.map((k) => [k.sucursal_id, k]));

    const rotateToken = async (sucursalId: number) => {
        setRotating(sucursalId);
        const headers: Record<string, string> = { Accept: 'application/json' };
        const xsrf = readXsrfToken();
        if (xsrf) headers['X-XSRF-TOKEN'] = xsrf;
        try {
            const resp = await fetch(`/configuracion/impresion/sucursales/${sucursalId}/token`, {
                method: 'POST',
                credentials: 'same-origin',
                headers,
            });
            if (resp.ok) {
                const data = (await resp.json()) as { token?: string };
                if (data.token) {
                    setRevealedToken({ sucursalId, token: data.token });
                }
            }
        } finally {
            setRotating(null);
        }
    };

    return (
        <ClinicalLayout title="Agente de Impresión y Cola">
            <div className="space-y-6">
                {/* Download card */}
                <SectionCard
                    title="Agente de Impresión para Windows"
                    subtitle="Ejecutable ligero versionado con telemetría automática de versión e impresoras locales."
                >
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div className="space-y-1 text-xs text-slate-600">
                            <div>
                                <strong>Versión oficial:</strong>{' '}
                                <span className="font-mono font-semibold text-teal-800">
                                    {release?.version || 'Pendiente de configurar por Super-Admin'}
                                </span>
                            </div>
                            {release?.sha256 && (
                                <div className="font-mono text-[11px] text-slate-500">
                                    SHA-256: {release.sha256}
                                </div>
                            )}
                            {release?.notes && <p className="text-xs text-slate-600">{release.notes}</p>}
                        </div>
                        {release?.url ? (
                            <a
                                href={release.url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="rounded-xl bg-teal-700 px-4 py-2 text-xs font-bold text-white shadow-xs hover:bg-teal-800"
                            >
                                Descargar Windows (.exe) {release.version ? `v${release.version.replace(/^v/, '')}` : ''}
                            </a>
                        ) : (
                            <span className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-xs font-medium text-amber-800">
                                Configura la URL del ejecutable en Super-Admin
                            </span>
                        )}
                    </div>
                </SectionCard>

                {/* Branches & Tokens */}
                <SectionCard
                    title="Sucursales y Token de Agente"
                    subtitle="Cada sucursal tiene un ID único (SUC-XXXX) y su propio token rotable para aislar la impresión."
                >
                    {revealedToken && (
                        <div className="mb-4 rounded-xl border border-emerald-300 bg-emerald-50 p-3 text-xs text-emerald-950">
                            <div className="font-bold">
                                Nuevo token generado para sucursal #{revealedToken.sucursalId} (cópialo ahora, no se vuelve a mostrar):
                            </div>
                            <div className="mt-1 select-all rounded-lg bg-white px-3 py-1.5 font-mono text-[11px] ring-1 ring-emerald-200">
                                {revealedToken.token}
                            </div>
                        </div>
                    )}
                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {sucursales.map((s) => {
                            const keyRef = keyBySucursal.get(s.id);
                            return (
                                <div key={s.id} className="rounded-xl border border-slate-200 bg-white p-3.5 text-xs">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="font-bold text-slate-900">{s.nombre}</span>
                                        <span className="rounded bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-semibold text-slate-700">
                                            {s.public_code ?? `SUC-${String(s.id).padStart(4, '0')}`}
                                        </span>
                                    </div>
                                    <div className="mt-1.5 text-[11px] text-slate-500">
                                        {keyRef ? `Token rotado: ${keyRef.last_rotated_at.slice(0, 10)}` : 'Sin token generado'}
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => void rotateToken(s.id)}
                                        disabled={rotating === s.id}
                                        className="mt-3 w-full rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                                    >
                                        {rotating === s.id ? 'Generando...' : keyRef ? 'Rotar token' : 'Generar token'}
                                    </button>
                                </div>
                            );
                        })}
                    </div>
                </SectionCard>

                {/* Locations / Areas */}
                <SectionCard
                    title="Lugares y Áreas de la Clínica"
                    subtitle="Identifica consultorios, urgencias, hospitalización, jefatura de enfermeras, quirófanos, farmacia y caja con ID único."
                >
                    <Form action="/configuracion/impresion/ubicaciones" method="post" className="mb-4 grid gap-2 sm:grid-cols-5">
                        <select name="sucursal_id" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            {sucursales.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.public_code} · {s.nombre}
                                </option>
                            ))}
                        </select>
                        <select name="kind" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            {location_kinds.map((k) => (
                                <option key={k.key} value={k.key}>
                                    {k.label}
                                </option>
                            ))}
                        </select>
                        <input
                            name="name"
                            required
                            placeholder="Nombre (Ej. Jefatura Enfermeras Piso 2)"
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs sm:col-span-2"
                        />
                        <button
                            type="submit"
                            className="rounded-lg bg-[#172554] px-3 py-1.5 text-xs font-bold text-white hover:bg-blue-900"
                        >
                            + Agregar área
                        </button>
                    </Form>
                    <div className="flex flex-wrap gap-2">
                        {locations.length === 0 ? (
                            <p className="text-xs text-slate-500">Sin áreas registradas todavía.</p>
                        ) : (
                            locations.map((l) => (
                                <div key={l.id} className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs">
                                    <span className="font-mono font-bold text-slate-800">{l.location_code}</span>{' '}
                                    <span className="text-slate-700">{l.name}</span>{' '}
                                    <span className="text-[10px] uppercase text-slate-500">({l.kind})</span>
                                </div>
                            ))
                        )}
                    </div>
                </SectionCard>

                {/* Printers */}
                <SectionCard
                    title="Impresoras Registradas"
                    subtitle="Asocia cada impresora física (red IP:9100, Windows USB o Bluetooth) a su área exacta."
                >
                    <Form action="/configuracion/impresion/impresoras" method="post" className="mb-4 grid gap-2 sm:grid-cols-6">
                        <select name="sucursal_id" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            {sucursales.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.public_code}
                                </option>
                            ))}
                        </select>
                        <select name="location_id" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            <option value="0">Sin área específica</option>
                            {locations.map((l) => (
                                <option key={l.id} value={l.id}>
                                    {l.location_code} · {l.name}
                                </option>
                            ))}
                        </select>
                        <input
                            name="name"
                            required
                            placeholder="Nombre impresora"
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <select name="connection_type" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            <option value="network">Red (IP:9100)</option>
                            <option value="system">Windows Spooler / USB</option>
                            <option value="bluetooth">Bluetooth</option>
                        </select>
                        <input
                            name="target_address"
                            required
                            placeholder="192.168.1.50:9100 o nombre"
                            className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
                        />
                        <button
                            type="submit"
                            className="rounded-lg bg-teal-700 px-3 py-1.5 text-xs font-bold text-white hover:bg-teal-800"
                        >
                            + Guardar
                        </button>
                    </Form>
                    <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                        {printers.map((p) => (
                            <div key={p.id} className="rounded-xl border border-slate-200 bg-white p-3 text-xs">
                                <div className="flex items-center justify-between gap-2">
                                    <span className="font-bold text-slate-900">{p.name}</span>
                                    <span className="font-mono text-[10px] text-slate-500">{p.printer_code}</span>
                                </div>
                                <div className="mt-1 font-mono text-[11px] text-slate-600">
                                    {p.connection_type}: {p.target_address} · {p.paper_format}
                                </div>
                                <div className="mt-1 text-[11px] text-teal-700">
                                    {p.location_code ? `${p.location_code} · ${p.location_name}` : 'Sin área'}
                                </div>
                            </div>
                        ))}
                    </div>
                </SectionCard>

                {/* Agents telemetry */}
                <SectionCard
                    title="Agentes Instalados (Telemetría)"
                    subtitle="Monitorea si cada PC tiene la versión oficial actualizada y cuándo envió su último latido."
                >
                    {agents.length === 0 ? (
                        <p className="text-xs text-slate-500">Ningún agente conectado todavía en esta clínica.</p>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="bg-slate-50 text-slate-600">
                                    <tr>
                                        <th className="px-3 py-2">Equipo</th>
                                        <th className="px-3 py-2">Sucursal</th>
                                        <th className="px-3 py-2">Versión</th>
                                        <th className="px-3 py-2">Estado</th>
                                        <th className="px-3 py-2">Último latido</th>
                                        <th className="px-3 py-2" />
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {agents.map((a) => (
                                        <tr key={a.id}>
                                            <td className="px-3 py-2 font-medium">{a.name}</td>
                                            <td className="px-3 py-2 font-mono">SUC-{String(a.sucursal_id).padStart(4, '0')}</td>
                                            <td className="px-3 py-2 font-mono">{a.version}</td>
                                            <td className="px-3 py-2">
                                                <StatusPill label={statusLabel(a.telemetry_status)} variant={statusPillVariant(a.telemetry_status)} />
                                            </td>
                                            <td className="px-3 py-2 text-slate-500">{a.last_seen_at ? a.last_seen_at.slice(0, 19).replace('T', ' ') : '—'}</td>
                                            <td className="px-3 py-2 text-right">
                                                <Form action={`/configuracion/impresion/agentes/${a.id}/revocar`} method="post">
                                                    <button type="submit" className="text-xs font-semibold text-rose-600 hover:underline">
                                                        Revocar
                                                    </button>
                                                </Form>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </SectionCard>

                {/* Durable Print Queue */}
                <SectionCard
                    title="Cola de Trabajos de Impresión"
                    subtitle="Cancela documentos atorados o reintenta trabajos fallidos sin volver a capturar la receta o ticket."
                >
                    <Form action="/configuracion/impresion/cola/prueba" method="post" className="mb-4 flex flex-wrap gap-2">
                        <select name="printer_id" className="rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs">
                            <option value="0">Cualquier impresora de la sucursal</option>
                            {printers.map((p) => (
                                <option key={p.id} value={p.id}>
                                    {p.printer_code} · {p.name}
                                </option>
                            ))}
                        </select>
                        <input name="sucursal_id" type="hidden" value={sucursales[0]?.id ?? 1} />
                        <button
                            type="submit"
                            className="rounded-lg bg-sky-700 px-3 py-1.5 text-xs font-bold text-white hover:bg-sky-800"
                        >
                            Imprimir página de prueba
                        </button>
                    </Form>
                    {jobs.length === 0 ? (
                        <p className="text-xs text-slate-500">La cola está vacía.</p>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-xs">
                                <thead className="bg-slate-50 text-slate-600">
                                    <tr>
                                        <th className="px-3 py-2">#</th>
                                        <th className="px-3 py-2">Documento</th>
                                        <th className="px-3 py-2">Impresora / Área</th>
                                        <th className="px-3 py-2">Estado</th>
                                        <th className="px-3 py-2">Intentos</th>
                                        <th className="px-3 py-2">Error</th>
                                        <th className="px-3 py-2 text-right">Acciones</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {jobs.map((j) => (
                                        <tr key={j.id}>
                                            <td className="px-3 py-2 font-mono">{j.id}</td>
                                            <td className="px-3 py-2 font-medium">{j.title}</td>
                                            <td className="px-3 py-2 text-slate-600">
                                                {j.printer_name ?? 'Automática'} {j.location_name ? `· ${j.location_name}` : ''}
                                            </td>
                                            <td className="px-3 py-2">
                                                <StatusPill label={statusLabel(j.status)} variant={statusPillVariant(j.status)} />
                                            </td>
                                            <td className="px-3 py-2 font-mono">
                                                {j.attempts}/{j.max_attempts}
                                            </td>
                                            <td className="px-3 py-2 text-rose-600">{j.last_error ?? '—'}</td>
                                            <td className="px-3 py-2">
                                                <div className="flex justify-end gap-2">
                                                    {j.status !== 'printed' && j.status !== 'queued' && (
                                                        <Form action={`/configuracion/impresion/cola/${j.id}/reintentar`} method="post">
                                                            <button type="submit" className="font-semibold text-teal-700 hover:underline">
                                                                Reintentar
                                                            </button>
                                                        </Form>
                                                    )}
                                                    {(j.status === 'queued' || j.status === 'claimed' || j.status === 'failed') && (
                                                        <Form action={`/configuracion/impresion/cola/${j.id}/cancelar`} method="post">
                                                            <button type="submit" className="font-semibold text-rose-600 hover:underline">
                                                                Cancelar
                                                            </button>
                                                        </Form>
                                                    )}
                                                </div>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </SectionCard>
            </div>
        </ClinicalLayout>
    );
}
