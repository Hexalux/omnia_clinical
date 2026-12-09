import { Form, Link } from '@inertiajs/react';
import ClinicalLayout from '../../layouts/ClinicalLayout';

type Departamento = { id: number; nombre: string; es_medico: boolean };
type Puesto = { id: number; nombre: string; nivel_jerarquico: number };
type Empleado = { id: number; departamento_id: number | null; puesto_id: number | null; estado: string };
type Contrato = { id: number; empleado_id: number; tipo: string; salario_base: number; estado: string };
type CuentaSafe = { id: number; empleado_id: number; banco: string; titular: string; has_clabe: boolean };
type Permiso = { id: number; empleado_id: number; tipo: string; dias: number; estado: string };
type Incapacidad = { id: number; empleado_id: number; tipo: string; dias: number; estado: string };

export default function FinanceRRHH({
    departamentos = [],
    puestos = [],
    empleados = [],
    contratos = [],
    cuentas = [],
    permisos = [],
    incapacidades = [],
}: {
    departamentos?: Departamento[] | null;
    puestos?: Puesto[] | null;
    empleados?: Empleado[] | null;
    contratos?: Contrato[] | null;
    cuentas?: CuentaSafe[] | null;
    permisos?: Permiso[] | null;
    incapacidades?: Incapacidad[] | null;
}) {
    const safeDeptos = departamentos ?? [];
    const safePuestos = puestos ?? [];
    const safeEmps = empleados ?? [];
    const safeContratos = contratos ?? [];
    const safeCuentas = cuentas ?? [];
    const safePermisos = permisos ?? [];
    const safeIncap = incapacidades ?? [];

    return (
        <ClinicalLayout title="RRHH, Contratos, Cuentas Bancarias e Incidencias">
            <div className="space-y-6">
                <div className="flex justify-end">
                    <Link href="/finanzas" className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white">
                        Volver a Finanzas y Nómina
                    </Link>
                </div>
                <div className="grid gap-6 lg:grid-cols-3">
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">Departamentos ({safeDeptos.length})</h2>
                        <Form action="/rrhh/departamentos" method="post" className="mt-3 space-y-2">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Nombre departamento"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white"
                                    >
                                        Crear departamento
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">Puestos ({safePuestos.length})</h2>
                        <Form action="/rrhh/puestos" method="post" className="mt-3 space-y-2">
                            {({ processing }) => (
                                <>
                                    <input
                                        name="nombre"
                                        required
                                        placeholder="Nombre puesto"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-clinical-600 px-3 py-1.5 text-xs font-semibold text-white"
                                    >
                                        Crear puesto
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                    <section className="rounded-2xl border border-slate-200 bg-white p-6">
                        <h2 className="text-sm font-semibold text-slate-900">
                            Resumen RRHH ({safeEmps.length} empleados)
                        </h2>
                        <div className="mt-3 space-y-1 text-xs text-slate-600">
                            <p>Contratos vigentes: {safeContratos.length}</p>
                            <p>Cuentas bancarias cifradas: {safeCuentas.length}</p>
                            <p>Permisos / Vacaciones: {safePermisos.length}</p>
                            <p>Incapacidades: {safeIncap.length}</p>
                        </div>
                    </section>
                </div>
            </div>
        </ClinicalLayout>
    );
}
