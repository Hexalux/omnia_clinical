import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { MapPinIcon } from '../../components/UiIcons';

type DirectoryProfile = {
    id: number;
    clinic_name: string;
    public_code: string;
    display_name: string;
    specialty: string;
    subspecialty?: string | null;
    cedula: string | null;
    city: string | null;
    address: string | null;
    consultation_price: string | null;
    bio: string | null;
    photo_url?: string | null;
};

export default function DirectoryIndex({
    profiles = [],
    filters = { q: '', specialty: '', city: '' },
}: {
    profiles?: DirectoryProfile[] | null;
    filters?: { q?: string; specialty?: string; city?: string };
}) {
    const safeProfiles = profiles ?? [];
    const [q, setQ] = useState(filters.q ?? '');
    const [specialty, setSpecialty] = useState(filters.specialty ?? '');
    const [city, setCity] = useState(filters.city ?? '');

    const onSearch = (e: React.FormEvent) => {
        e.preventDefault();
        router.get('/directorio', { q, specialty, city }, { preserveState: true });
    };

    return (
        <>
            <div className="min-h-screen bg-slate-50 text-slate-900">
                <header className="border-b border-slate-200 bg-white">
                    <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4">
                        <Link href="/" className="text-base font-bold text-slate-900">
                            Omnia Clinical <span className="font-normal text-clinical-700">· Directorio Médico</span>
                        </Link>
                        <div className="flex items-center gap-3 text-xs font-semibold">
                            <Link href="/" className="text-slate-600 hover:text-slate-900">
                                Inicio
                            </Link>
                            <Link
                                href="/login"
                                className="rounded-lg bg-slate-900 px-3 py-1.5 text-white hover:bg-slate-800"
                            >
                                Acceso Médicos
                            </Link>
                        </div>
                    </div>
                </header>

                <main className="mx-auto max-w-6xl px-4 py-10">
                    <div className="rounded-2xl bg-gradient-to-r from-slate-900 to-clinical-800 p-8 text-white">
                        <h1 className="text-2xl font-bold">Encuentra a tu médico y agenda en línea</h1>
                        <p className="mt-1 text-sm text-slate-200">
                            Profesionales verificados con consentimiento expreso de publicación y confirmación automática por WhatsApp.
                        </p>
                        <form onSubmit={onSearch} className="mt-5 grid gap-3 sm:grid-cols-4">
                            <input
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Nombre del médico o clínica"
                                className="rounded-xl bg-white px-3.5 py-2.5 text-sm text-slate-900"
                            />
                            <input
                                value={specialty}
                                onChange={(e) => setSpecialty(e.target.value)}
                                placeholder="Especialidad (ej. Nutrición, Odontología)"
                                className="rounded-xl bg-white px-3.5 py-2.5 text-sm text-slate-900"
                            />
                            <input
                                value={city}
                                onChange={(e) => setCity(e.target.value)}
                                placeholder="Ciudad"
                                className="rounded-xl bg-white px-3.5 py-2.5 text-sm text-slate-900"
                            />
                            <button
                                type="submit"
                                className="rounded-xl bg-emerald-500 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-600"
                            >
                                Buscar médico
                            </button>
                        </form>
                    </div>

                    <div className="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                        {safeProfiles.length === 0 ? (
                            <div className="sm:col-span-2 lg:col-span-3 rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm text-slate-500">
                                No se encontraron médicos publicados con esos criterios.
                            </div>
                        ) : (
                            safeProfiles.map((p) => (
                                <div
                                    key={p.id}
                                    className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
                                >
                                    <div>
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="rounded-full bg-clinical-50 px-2.5 py-0.5 text-xs font-semibold text-clinical-800">
                                                {p.specialty}
                                                {p.subspecialty ? ` · ${p.subspecialty}` : ''}
                                            </span>
                                            <span className="font-mono text-xs text-slate-400">{p.public_code}</span>
                                        </div>
                                        <div className="mt-2 flex items-center gap-3">
                                            {p.photo_url ? (
                                                <img
                                                    src={p.photo_url}
                                                    alt={p.display_name}
                                                    className="h-12 w-12 shrink-0 rounded-full object-cover border border-slate-200"
                                                />
                                            ) : (
                                                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-clinical-100 text-clinical-800 text-sm font-bold">
                                                    {p.display_name
                                                        .trim()
                                                        .split(/\s+/)
                                                        .slice(0, 2)
                                                        .map((w) => w[0]?.toUpperCase() ?? '')
                                                        .join('')}
                                                </div>
                                            )}
                                            <div className="min-w-0">
                                                <h2 className="truncate text-base font-bold text-slate-900">
                                                    {p.display_name}
                                                </h2>
                                                <p className="truncate text-xs text-slate-500">
                                                    {p.clinic_name} {p.cedula ? `· Céd. ${p.cedula}` : ''}
                                                </p>
                                            </div>
                                        </div>
                                        {p.city && (
                                            <p className="mt-1 inline-flex items-center gap-1 text-xs text-slate-600">
                                                <MapPinIcon className="h-3.5 w-3.5 shrink-0 text-clinical-700" />
                                                <span>{p.city}</span>
                                            </p>
                                        )}
                                        {p.consultation_price && (
                                            <p className="mt-1 text-xs font-semibold text-emerald-700">
                                                Consulta: {p.consultation_price}
                                            </p>
                                        )}
                                        {p.bio && <p className="mt-2 line-clamp-3 text-xs text-slate-600">{p.bio}</p>}
                                    </div>
                                    <Link
                                        href={`/directorio/${p.public_code}`}
                                        className="mt-4 block rounded-xl bg-clinical-600 px-4 py-2 text-center text-xs font-semibold text-white hover:bg-clinical-700"
                                    >
                                        Agendar cita
                                    </Link>
                                </div>
                            ))
                        )}
                    </div>
                </main>
            </div>
        </>
    );
}
