export type PermissionMeta = {
    key: string;
    label: string;
    group: string;
};

export const PERMISSION_CATALOG: PermissionMeta[] = [
    { key: 'agenda.read', label: 'Ver agenda y citas', group: 'Agenda' },
    { key: 'agenda.write', label: 'Agendar y modificar citas', group: 'Agenda' },
    { key: 'expediente.read', label: 'Consultar expedientes', group: 'Expediente Clínico' },
    { key: 'expediente.write', label: 'Registrar notas y consultas', group: 'Expediente Clínico' },
    { key: 'expediente.sign', label: 'Firmar notas médicas', group: 'Expediente Clínico' },
    { key: 'hospital.write', label: 'Gestionar camas, urgencias y quirófanos', group: 'Hospital y Urgencias' },
    { key: 'hospital.discharge', label: 'Autorizar altas hospitalarias', group: 'Hospital y Urgencias' },
    { key: 'farmacia.read', label: 'Ver inventario y farmacia', group: 'Farmacia y Compras' },
    { key: 'farmacia.write', label: 'Vender (POS) y mover inventario', group: 'Farmacia y Compras' },
    { key: 'compras.receive', label: 'Recibir compras y mercancía', group: 'Farmacia y Compras' },
    { key: 'facturacion.read', label: 'Ver facturas CFDI', group: 'Facturación y Finanzas' },
    { key: 'facturacion.create', label: 'Emitir y timbrar facturas', group: 'Facturación y Finanzas' },
    { key: 'facturacion.cancel', label: 'Cancelar facturas ante SAT', group: 'Facturación y Finanzas' },
    { key: 'finanzas.read', label: 'Ver finanzas y reportes', group: 'Facturación y Finanzas' },
    { key: 'finanzas.write', label: 'Registrar pagos y movimientos', group: 'Facturación y Finanzas' },
    { key: 'nomina.approve', label: 'Aprobar nómina', group: 'Facturación y Finanzas' },
    { key: 'seguridad.manage', label: 'Administrar seguridad y soporte', group: 'Seguridad' },
];

export const PERMISSION_LABEL_MAP: Record<string, string> = Object.fromEntries(
    PERMISSION_CATALOG.map((p) => [p.key, p.label]),
);

export function permissionLabel(key: string): string {
    return PERMISSION_LABEL_MAP[key] ?? key;
}

export const ROLE_PERMISSION_PRESETS: Record<string, string[]> = {
    medico: ['agenda.read', 'agenda.write', 'expediente.read', 'expediente.write', 'expediente.sign'],
    enfermeria: ['agenda.read', 'expediente.read', 'expediente.write', 'hospital.write'],
    recepcion: ['agenda.read', 'agenda.write', 'expediente.read', 'facturacion.read', 'facturacion.create'],
    farmacia: ['farmacia.read', 'farmacia.write', 'compras.receive'],
    admin: PERMISSION_CATALOG.map((p) => p.key),
    tenant_admin: PERMISSION_CATALOG.map((p) => p.key),
};
