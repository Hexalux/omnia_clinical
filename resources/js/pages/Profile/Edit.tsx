import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type ProfileUser = {
    id: number;
    name: string;
    email: string;
    role: string;
    email_verified_at: string | null;
    specialty?: string | null;
    subspecialty?: string | null;
    cedula_profesional?: string | null;
    cedula_especialidad?: string | null;
    universidad?: string | null;
    photo_url?: string | null;
};

type DoctorDirectoryProfile = {
    id: number;
    public_code: string;
    display_name: string;
    specialty: string;
    subspecialty?: string | null;
    cedula: string | null;
    city: string | null;
    address: string | null;
    consultation_price: string | null;
    bio: string | null;
    photo_url: string | null;
    is_published: boolean;
};

export default function ProfileEdit({
    user,
    mustVerifyEmail = false,
    totpEnabled = false,
    totpPending = false,
    pendingSecret = '',
    otpauthUri = '',
    directoryEligible = false,
    directoryPlanName = '',
    directoryProfile = null,
    directoryConsentText = '',
}: {
    user: ProfileUser;
    mustVerifyEmail?: boolean;
    totpEnabled?: boolean;
    totpPending?: boolean;
    pendingSecret?: string;
    otpauthUri?: string;
    directoryEligible?: boolean;
    directoryPlanName?: string;
    directoryProfile?: DoctorDirectoryProfile | null;
    directoryConsentText?: string;
}) {
    // 1. Perfil Profesional (propio del médico, independiente del Directorio Público)
    const [photoFile, setPhotoFile] = useState<File | null>(null);
    const [photoPreview, setPhotoPreview] = useState<string | null>(
        user.photo_url ?? directoryProfile?.photo_url ?? null,
    );
    const [profSpecialty, setProfSpecialty] = useState(user.specialty ?? directoryProfile?.specialty ?? '');
    const [profSubspecialty, setProfSubspecialty] = useState(user.subspecialty ?? directoryProfile?.subspecialty ?? '');
    const [profCedula, setProfCedula] = useState(user.cedula_profesional ?? directoryProfile?.cedula ?? '');
    const [profCedulaEsp, setProfCedulaEsp] = useState(user.cedula_especialidad ?? '');
    const [profUniversidad, setProfUniversidad] = useState(user.universidad ?? '');
    const [profSubmitting, setProfSubmitting] = useState(false);

    // 2. Directorio Médico Público (solo datos comerciales/públicos; hereda foto, nombre, especialidad y cédula del perfil)
    const [dirCity, setDirCity] = useState(directoryProfile?.city ?? '');
    const [dirAddress, setDirAddress] = useState(directoryProfile?.address ?? '');
    const [dirPrice, setDirPrice] = useState(directoryProfile?.consultation_price ?? '');
    const [dirBio, setDirBio] = useState(directoryProfile?.bio ?? '');
    const [dirConsent, setDirConsent] = useState(Boolean(directoryProfile?.is_published));
    const [dirSubmitting, setDirSubmitting] = useState(false);

    const handlePhotoChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        const f = e.target.files?.[0] ?? null;
        setPhotoFile(f);
        if (f) {
            setPhotoPreview(URL.createObjectURL(f));
        }
    };

    const submitProfessional = (e: React.FormEvent) => {
        e.preventDefault();
        const fd = new FormData();
        fd.append('specialty', profSpecialty);
        fd.append('subspecialty', profSubspecialty);
        fd.append('cedula_profesional', profCedula);
        fd.append('cedula_especialidad', profCedulaEsp);
        fd.append('universidad', profUniversidad);
        if (photoFile) {
            fd.append('photo', photoFile);
        }
        setProfSubmitting(true);
        router.post('/profile/profesional', fd, {
            forceFormData: true,
            preserveScroll: true,
            onFinish: () => setProfSubmitting(false),
        });
    };

    const submitDirectory = (e: React.FormEvent) => {
        e.preventDefault();
        const fd = new FormData();
        fd.append('redirect_to', '/profile');
        fd.append('display_name', user.name);
        fd.append('specialty', profSpecialty);
        fd.append('subspecialty', profSubspecialty);
        fd.append('cedula', profCedula);
        fd.append('city', dirCity);
        fd.append('address', dirAddress);
        fd.append('consultation_price', dirPrice);
        fd.append('bio', dirBio);
        fd.append('accept_legal_consent', dirConsent ? 'true' : 'false');
        if (photoFile) {
            fd.append('photo', photoFile);
        }
        setDirSubmitting(true);
        router.post('/profile/directorio/publicar', fd, {
            forceFormData: true,
            preserveScroll: true,
            onFinish: () => setDirSubmitting(false),
        });
    };

    const initials = (user.name || 'DR')
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((w) => w[0]?.toUpperCase() ?? '')
        .join('');
    return (
        <ClinicalLayout title="Mi Perfil">
            <div className="max-w-2xl space-y-6">
                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Información de la cuenta</h2>
                    {mustVerifyEmail && (
                        <div className="mt-2 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-800">
                            <span>Tu correo electrónico aún no está verificado.</span>
                            <Form action="/email/verification-notification" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-amber-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-amber-700 disabled:opacity-50"
                                    >
                                        {processing ? 'Enviando...' : 'Enviar correo de verificación'}
                                    </button>
                                )}
                            </Form>
                        </div>
                    )}
                    <Form action="/profile" method="patch" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Nombre</label>
                                    <input
                                        name="name"
                                        defaultValue={user.name}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Correo</label>
                                    <input
                                        name="email"
                                        type="email"
                                        defaultValue={user.email}
                                        required
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    Guardar cambios
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">
                            Perfil Profesional y Credenciales Médicas
                        </h2>
                        <p className="mt-0.5 text-xs text-slate-500">
                            Guarda aquí tu fotografía, especialidad, subespecialidad y cédulas profesionales. Estos datos
                            se almacenan de forma privada en tu perfil (aunque decidas no aparecer en el Directorio
                            Médico).
                        </p>
                    </div>

                    <form onSubmit={submitProfessional} className="mt-4 space-y-4">
                        <div className="flex flex-wrap items-center gap-4 rounded-xl border border-slate-200 bg-slate-50/70 p-3.5">
                            {photoPreview ? (
                                <img
                                    src={photoPreview}
                                    alt={user.name}
                                    className="h-16 w-16 rounded-full object-cover border border-slate-200 bg-white"
                                />
                            ) : (
                                <div className="flex h-16 w-16 items-center justify-center rounded-full bg-clinical-100 text-clinical-800 text-lg font-bold border border-clinical-200">
                                    {initials}
                                </div>
                            )}
                            <div className="min-w-0 flex-1">
                                <label className="block text-xs font-semibold text-slate-700">
                                    Fotografía profesional
                                </label>
                                <input
                                    type="file"
                                    accept="image/jpeg,image/png,image/webp"
                                    onChange={handlePhotoChange}
                                    className="mt-1 block w-full text-xs text-slate-600 file:mr-3 file:rounded-lg file:border-0 file:bg-clinical-50 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-clinical-700 hover:file:bg-clinical-100"
                                />
                                <p className="mt-1 text-[11px] text-slate-500">
                                    Formatos JPG, PNG o WebP (máx. 2 MB).
                                </p>
                            </div>
                        </div>

                        <div className="grid gap-3 sm:grid-cols-2">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Especialidad principal
                                </label>
                                <input
                                    value={profSpecialty}
                                    onChange={(e) => setProfSpecialty(e.target.value)}
                                    placeholder="Ej. Medicina General, Pediatría, Nutrición"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Subespecialidad / Segunda especialidad (opcional)
                                </label>
                                <input
                                    value={profSubspecialty}
                                    onChange={(e) => setProfSubspecialty(e.target.value)}
                                    placeholder="Ej. Neonatología, Endodoncia, Medicina del Deporte"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        </div>

                        <div className="grid gap-3 sm:grid-cols-3">
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Cédula profesional
                                </label>
                                <input
                                    value={profCedula}
                                    onChange={(e) => setProfCedula(e.target.value)}
                                    placeholder="Ej. 12345678"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Cédula de especialidad (opcional)
                                </label>
                                <input
                                    value={profCedulaEsp}
                                    onChange={(e) => setProfCedulaEsp(e.target.value)}
                                    placeholder="Ej. 87654321"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 font-mono text-sm"
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Universidad / Institución
                                </label>
                                <input
                                    value={profUniversidad}
                                    onChange={(e) => setProfUniversidad(e.target.value)}
                                    placeholder="Ej. UNAM, UADY, UDG"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>
                        </div>

                        <button
                            type="submit"
                            disabled={profSubmitting}
                            className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                        >
                            {profSubmitting ? 'Guardando...' : 'Guardar datos profesionales'}
                        </button>
                    </form>
                </section>

                {directoryEligible && (
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <div className="flex flex-wrap items-start justify-between gap-2">
                            <div>
                                <h2 className="text-base font-semibold text-slate-900">
                                    Directorio Médico Público (Opcional)
                                </h2>
                                <p className="mt-0.5 text-xs text-slate-500">
                                    Incluido en tu plan <strong>{directoryPlanName || 'Consultorio'}</strong>. Si deseas
                                    aparecer en el directorio público, tu foto, nombre, especialidad, subespecialidad y
                                    cédula se toman automáticamente de tu Perfil Profesional de arriba.
                                </p>
                            </div>
                            {directoryProfile?.is_published ? (
                                <a
                                    href={`/directorio/${directoryProfile.public_code}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
                                >
                                    Publicado · {directoryProfile.public_code} ↗
                                </a>
                            ) : (
                                <span className="rounded-full bg-slate-100 px-2.5 py-0.5 text-xs font-medium text-slate-600">
                                    No publicado
                                </span>
                            )}
                        </div>

                        <div className="mt-3 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs text-slate-700">
                            <span className="font-semibold text-slate-900">Datos tomados de tu perfil:</span>{' '}
                            {user.name}
                            {profSpecialty ? ` · ${profSpecialty}` : ' · (falta capturar Especialidad arriba)'}
                            {profSubspecialty ? ` / ${profSubspecialty}` : ''}
                            {profCedula ? ` · Céd. ${profCedula}` : ''}
                        </div>

                        <form onSubmit={submitDirectory} className="mt-4 space-y-4">
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">
                                        Costo de consulta
                                    </label>
                                    <input
                                        value={dirPrice}
                                        onChange={(e) => setDirPrice(e.target.value)}
                                        placeholder="Ej. $600 MXN"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                                <div>
                                    <label className="block text-xs font-medium text-slate-700">Ciudad</label>
                                    <input
                                        value={dirCity}
                                        onChange={(e) => setDirCity(e.target.value)}
                                        placeholder="Ej. Mérida, CDMX, Guadalajara"
                                        className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                </div>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Dirección del consultorio
                                </label>
                                <input
                                    value={dirAddress}
                                    onChange={(e) => setDirAddress(e.target.value)}
                                    placeholder="Calle, número, colonia y referencias"
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-slate-700">
                                    Semblanza profesional (opcional)
                                </label>
                                <textarea
                                    value={dirBio}
                                    onChange={(e) => setDirBio(e.target.value)}
                                    rows={3}
                                    placeholder="Experiencia, servicios y horarios de atención..."
                                    className="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                            </div>

                            <label className="flex items-start gap-2 rounded-xl border border-sky-200 bg-sky-50/50 p-3 text-xs text-slate-700">
                                <input
                                    type="checkbox"
                                    checked={dirConsent}
                                    onChange={(e) => setDirConsent(e.target.checked)}
                                    required
                                    className="mt-0.5 rounded border-slate-300"
                                />
                                <span>
                                    {directoryConsentText ||
                                        'Autorizo publicar mi perfil profesional en el Directorio Médico de Omnia Clinical.'}
                                </span>
                            </label>

                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <button
                                    type="submit"
                                    disabled={dirSubmitting || !profSpecialty.trim()}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-sm font-semibold text-white hover:bg-clinical-700 disabled:opacity-60"
                                >
                                    {dirSubmitting
                                        ? 'Guardando...'
                                        : directoryProfile?.is_published
                                          ? 'Actualizar perfil en Directorio'
                                          : 'Publicar en Directorio Médico'}
                                </button>

                                {directoryProfile?.is_published && (
                                    <button
                                        type="button"
                                        onClick={() =>
                                            router.post(
                                                '/profile/directorio/revocar',
                                                { redirect_to: '/profile' },
                                                { preserveScroll: true },
                                            )
                                        }
                                        className="rounded-lg border border-rose-200 bg-white px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-50"
                                    >
                                        Retirar del Directorio
                                    </button>
                                )}
                            </div>
                        </form>
                    </section>
                )}

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-base font-semibold text-slate-900">
                                Autenticación de dos factores (2FA / TOTP)
                            </h2>
                            <p className="mt-0.5 text-xs text-slate-500">
                                Protege tu cuenta médica con Google Authenticator, Authy o Microsoft Authenticator.
                            </p>
                        </div>
                        <span
                            className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                                totpEnabled
                                    ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                                    : 'bg-amber-50 text-amber-700 border border-amber-200'
                            }`}
                        >
                            {totpEnabled ? '2FA Activo' : '2FA Inactivo'}
                        </span>
                    </div>

                    {totpEnabled ? (
                        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-4">
                            <p className="text-xs text-emerald-900">
                                Tu cuenta solicita un código de 6 dígitos en cada inicio de sesión.
                            </p>
                            <Form action="/seguridad/totp" method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg border border-rose-200 bg-white px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-50 disabled:opacity-50"
                                    >
                                        {processing ? 'Desactivando...' : 'Desactivar 2FA'}
                                    </button>
                                )}
                            </Form>
                        </div>
                    ) : totpPending ? (
                        <div className="mt-4 space-y-3 rounded-xl border border-sky-200 bg-sky-50/50 p-4">
                            <p className="text-xs text-slate-700">
                                1. Agrega esta clave secreta manualmente en tu app de autenticación (Google
                                Authenticator / Authy):
                            </p>
                            <div className="rounded-lg border border-slate-200 bg-white p-3 font-mono text-sm font-bold tracking-wider text-slate-900 select-all">
                                {pendingSecret}
                            </div>
                            {otpauthUri && (
                                <p className="text-[11px] text-slate-500 break-all">
                                    URI: <code className="font-mono">{otpauthUri}</code>
                                </p>
                            )}
                            <Form action="/seguridad/totp/confirm" method="post" className="flex flex-wrap gap-2 pt-1">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="flex-1 min-w-[180px]">
                                            <input
                                                name="code"
                                                type="text"
                                                inputMode="numeric"
                                                required
                                                minLength={6}
                                                maxLength={8}
                                                placeholder="Código de 6 dígitos"
                                                className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            />
                                            {errors.code && (
                                                <p className="mt-1 text-xs text-red-600">{errors.code}</p>
                                            )}
                                        </div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                        >
                                            {processing ? 'Verificando...' : 'Confirmar y activar 2FA'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>
                    ) : (
                        <Form action="/seguridad/totp/enable" method="post" className="mt-4">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-clinical-600 px-4 py-2 text-xs font-semibold text-white hover:bg-clinical-700 disabled:opacity-50"
                                >
                                    {processing ? 'Generando clave...' : 'Configurar 2FA en mi cuenta'}
                                </button>
                            )}
                        </Form>
                    )}
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-slate-900">Cambiar contraseña</h2>
                    <Form action="/password" method="put" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input
                                    name="current_password"
                                    type="password"
                                    required
                                    placeholder="Contraseña actual"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.current_password && (
                                    <p className="text-xs text-red-600">{errors.current_password}</p>
                                )}
                                <input
                                    name="password"
                                    type="password"
                                    required
                                    minLength={8}
                                    placeholder="Nueva contraseña"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                                <input
                                    name="password_confirmation"
                                    type="password"
                                    required
                                    minLength={8}
                                    placeholder="Confirmar nueva contraseña"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:opacity-60"
                                >
                                    Actualizar contraseña
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-red-200 bg-white p-6">
                    <h2 className="text-base font-semibold text-red-700">Eliminar cuenta</h2>
                    <p className="mt-1 text-xs text-slate-500">
                        Ingresa tu contraseña actual para confirmar la eliminación permanente.
                    </p>
                    <Form action="/profile" method="delete" className="mt-4 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input
                                    name="password"
                                    type="password"
                                    required
                                    placeholder="Contraseña actual"
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                />
                                {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-60"
                                >
                                    Eliminar mi cuenta
                                </button>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </ClinicalLayout>
    );
}
