// Typed API contract synchronized with Omnia Clinical Go backend (/api/v1/*).

export interface ApiListResponse<T> {
    count: number;
    items: T[];
}

export interface PageMeta {
    page: number;
    per_page: number;
    total: number;
    last_page: number;
}

export interface PatientSummary {
    id: number;
    tenant_id: number;
    nombres: string;
    apellidos: string | null;
    sexo: string | null;
    telefono: string | null;
    entidad_residencia_clave: string | null;
    derechohabiencia_clave: string | null;
    codigo_postal: string | null;
}

export interface ClinicalNoteRecord {
    id: number;
    tenant_id: number;
    paciente_id: number;
    autor_id: number;
    tipo_nota: string;
    contenido: string;
    version: number;
    estado: 'borrador' | 'firmada' | string;
    firmada_en: string | null;
    firma_hash: string | null;
    created_at: string;
}

export interface PosTurno {
    id: number;
    tenant_id: number;
    caja: string;
    estado: 'abierto' | 'cerrado' | string;
    fondo_inicial: number;
    efectivo_esperado: number | null;
    efectivo_contado: number | null;
    abierto_en: string;
    cerrado_en: string | null;
}

export interface PosVenta {
    id: number;
    tenant_id: number;
    folio: string | null;
    turno_id: number | null;
    subtotal: number;
    iva: number;
    total: number;
    metodo: string | null;
    estado: string;
    created_at: string;
}

export interface HonorarioCalculo {
    monto_bruto: number;
    comision_base: number;
    iva_comision: number;
    comision_total: number;
    neto_clinica: number;
    porcentaje_honorario: number;
    monto_honorario: number;
    remanente_clinica: number;
}

export interface StampResult {
    mode: 'simulation' | 'hexafact';
    provider: string;
    uuid_sat: string;
    no_certificado_sat: string;
    fecha_timbrado: string;
    sello_sat: string;
    xml_timbrado: string;
    remote_draft_id?: string;
    tipo_complemento?: string;
}

export interface DataAccessLogRecord {
    id: number;
    tenant_id: number;
    user_id: number;
    accion: string;
    recurso: string;
    recurso_id: number | null;
    paciente_id: number | null;
    motivo: string | null;
    ip: string | null;
    created_at: string;
}

export interface BreakGlassRecord {
    id: number;
    tenant_id: number;
    user_id: number;
    paciente_id: number;
    motivo: string;
    expires_at: string;
    created_at: string;
}

export interface PlatformOverview {
    tenants_total: number;
    tenants_activos: number;
    planes_activos: number;
    suscripciones_activas: number;
    licencias_activas: number;
    licencias_vencidas: number;
    backups_verificados: number;
}
