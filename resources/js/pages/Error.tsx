import { Head } from "@inertiajs/react";

interface Props {
  error: {
    status: number;
    message: string;
  };
}

const messages: Record<number, { title: string; detail: string }> = {
  401: {
    title: "Tu sesión terminó",
    detail: "Vuelve a iniciar sesión para continuar.",
  },
  403: {
    title: "No tienes acceso a esta página",
    detail:
      "Tu cuenta o tu clínica no tienen permiso para abrirla. Si crees que es un error, avisa al administrador de tu clínica.",
  },
  404: {
    title: "No encontramos esta página",
    detail:
      "Puede que el enlace esté mal escrito o que la página ya no exista.",
  },
  419: {
    title: "La página caducó",
    detail:
      "Estuvo abierta mientras tu sesión cambió. Recárgala e intenta de nuevo.",
  },
  429: {
    title: "Demasiados intentos",
    detail: "Espera un minuto e intenta de nuevo.",
  },
  503: {
    title: "Estamos en mantenimiento",
    detail: "Vuelve a intentar en unos minutos.",
  },
};

export default function Error({ error }: Props) {
  const known = messages[error.status];
  const title =
    known?.title ??
    (error.status >= 500 ? "Algo salió mal" : "No se pudo abrir la página");
  const detail =
    known?.detail ??
    (error.status >= 500
      ? "Tuvimos un problema al procesar la solicitud. Intenta de nuevo en un momento."
      : error.message);

  return (
    <>
      <Head title={title} />
      <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
        <main className="max-w-md text-center">
          <p className="text-sm font-medium text-[#706f6c]">
            Error {error.status}
          </p>
          <h1 className="mt-2 text-xl font-semibold">{title}</h1>
          <p className="mt-2 text-sm text-[#706f6c]">{detail}</p>
          <div className="mt-6 flex flex-wrap justify-center gap-3">
            <a
              href="/dashboard"
              className="rounded-lg bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white"
            >
              Ir al inicio
            </a>
            <a
              href="/login"
              className="rounded-lg border border-[#1b1b18]/15 px-4 py-2 text-sm font-medium"
            >
              Iniciar sesión
            </a>
          </div>
        </main>
      </div>
    </>
  );
}
