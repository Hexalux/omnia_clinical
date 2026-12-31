import { useMemo, useState } from 'react';
import { BookIcon, PlayCircleIcon } from '../../components/UiIcons';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type ManualItem = {
    slug: string;
    tomo: string;
    title: string;
    description: string;
    version: string;
    available: boolean;
    file_size?: string;
    download_url?: string;
};

type VideoTutorialItem = {
    id: string;
    number: string;
    title: string;
    description: string;
    duration: string;
    module: string;
    youtube_url?: string;
};

export default function KnowledgeIndex({
    manuals = [],
    videos = [],
}: {
    manuals?: ManualItem[] | null;
    videos?: VideoTutorialItem[] | null;
}) {
    const [query, setQuery] = useState('');
    const q = query.trim().toLowerCase();

    const filteredManuals = useMemo(
        () =>
            (manuals ?? []).filter(
                (m) =>
                    !q ||
                    m.title.toLowerCase().includes(q) ||
                    m.description.toLowerCase().includes(q) ||
                    m.tomo.toLowerCase().includes(q),
            ),
        [manuals, q],
    );

    const filteredVideos = useMemo(
        () =>
            (videos ?? []).filter(
                (v) =>
                    !q ||
                    v.title.toLowerCase().includes(q) ||
                    v.description.toLowerCase().includes(q) ||
                    v.module.toLowerCase().includes(q),
            ),
        [videos, q],
    );

    return (
        <ClinicalLayout title="Base de Conocimiento — Manuales y Videotutoriales">
            <div className="space-y-6">
                {/* Header & Search */}
                <section className="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-teal-200 bg-gradient-to-br from-teal-50/70 via-white to-sky-50/60 p-5 shadow-xs">
                    <div className="min-w-0">
                        <div className="inline-flex items-center gap-1.5 rounded-full bg-clinical-600 px-2.5 py-0.5 text-xs font-bold uppercase tracking-wider text-white">
                            Centro de Ayuda
                        </div>
                        <h2 className="mt-2 text-lg font-bold text-slate-900">
                            Manuales descargables y videotutoriales de Omnia Clinical
                        </h2>
                        <p className="mt-0.5 text-xs text-slate-600">
                            Disponible para todos los usuarios y clínicas. Descarga los manuales en PDF y consulta cada guía paso a paso.
                        </p>
                    </div>
                    <input
                        type="search"
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        placeholder="Buscar manual o tutorial..."
                        className="w-full max-w-xs rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-sm text-slate-900 shadow-2xs focus:border-clinical-500 focus:outline-none focus:ring-2 focus:ring-clinical-100"
                    />
                </section>

                {/* Manuales PDF */}
                <section className="space-y-3">
                    <div className="flex items-center justify-between">
                        <h3 className="inline-flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-slate-600">
                            <BookIcon className="h-4 w-4 text-clinical-700" />
                            <span>Manuales de Usuario (PDF)</span>
                        </h3>
                        <span className="text-xs text-slate-500">{filteredManuals.length} tomo(s)</span>
                    </div>
                    <div className="grid gap-4 md:grid-cols-2">
                        {filteredManuals.map((m) => (
                            <article
                                key={m.slug}
                                className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:border-clinical-300"
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="rounded-full bg-clinical-50 px-2.5 py-0.5 text-xs font-bold text-clinical-800 border border-clinical-200">
                                            {m.tomo}
                                        </span>
                                        <span
                                            className={`rounded-full px-2.5 py-0.5 text-xs font-bold ${
                                                m.available
                                                    ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                                                    : 'bg-slate-100 text-slate-500'
                                            }`}
                                        >
                                            {m.available ? m.version : 'Próximamente'}
                                        </span>
                                    </div>
                                    <h4 className="mt-3 text-base font-bold text-slate-900">{m.title}</h4>
                                    <p className="mt-1.5 text-xs leading-relaxed text-slate-600">{m.description}</p>
                                </div>

                                <div className="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 pt-3">
                                    <span className="text-xs font-medium text-slate-500">
                                        {m.file_size ?? 'En preparación'}
                                    </span>
                                    {m.available && m.download_url ? (
                                        <div className="flex items-center gap-2">
                                            <a
                                                href={m.download_url}
                                                target="_blank"
                                                rel="noreferrer"
                                                className="rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-100"
                                            >
                                                Ver PDF
                                            </a>
                                            <a
                                                href={m.download_url}
                                                download
                                                className="rounded-xl bg-clinical-600 px-3.5 py-1.5 text-xs font-bold text-white shadow-2xs transition hover:bg-clinical-700"
                                            >
                                                Descargar PDF ↓
                                            </a>
                                        </div>
                                    ) : (
                                        <span className="rounded-xl bg-slate-100 px-3 py-1.5 text-xs font-semibold text-slate-400">
                                            Próximamente
                                        </span>
                                    )}
                                </div>
                            </article>
                        ))}
                    </div>
                </section>

                {/* Videotutoriales */}
                <section className="space-y-3">
                    <div className="flex items-center justify-between">
                        <h3 className="inline-flex items-center gap-2 text-sm font-bold uppercase tracking-wide text-slate-600">
                            <PlayCircleIcon className="h-4 w-4 text-clinical-700" />
                            <span>Videotutoriales Paso a Paso</span>
                        </h3>
                        <span className="text-xs text-slate-500">{filteredVideos.length} video(s)</span>
                    </div>
                    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                        {filteredVideos.map((v) => (
                            <article
                                key={v.id}
                                className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-4 shadow-xs"
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="rounded-lg bg-slate-900 px-2 py-0.5 font-mono text-xs font-bold text-white">
                                            Video {v.number}
                                        </span>
                                        <span className="text-xs font-medium text-slate-500">{v.duration}</span>
                                    </div>
                                    <h4 className="mt-2.5 text-sm font-bold text-slate-900">{v.title}</h4>
                                    <p className="mt-1 text-xs leading-relaxed text-slate-600">{v.description}</p>
                                </div>

                                <div className="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5">
                                    <span className="rounded-full bg-sky-50 px-2 py-0.5 text-xs font-semibold text-sky-700 border border-sky-200">
                                        {v.module}
                                    </span>
                                    {v.youtube_url ? (
                                        <a
                                            href={v.youtube_url}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded-lg bg-rose-600 px-3 py-1 text-xs font-bold text-white hover:bg-rose-700"
                                        >
                                            ▶ Ver en YouTube
                                        </a>
                                    ) : (
                                        <span className="text-xs font-medium text-slate-400">
                                            Enlace YouTube próximamente
                                        </span>
                                    )}
                                </div>
                            </article>
                        ))}
                    </div>
                </section>
            </div>
        </ClinicalLayout>
    );
}
