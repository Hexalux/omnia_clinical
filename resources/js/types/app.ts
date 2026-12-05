export type AuthUser = {
    id: number;
    tenant_id: number | null;
    name: string;
    email: string;
    role: string;
    totp_confirmed_at: string | null;
};

export type TenantSummary = {
    id: number;
    name: string;
    rfc: string | null;
    email: string | null;
    phone: string | null;
    is_active: boolean;
    estado: string;
};

export type ModuleStatus = {
    key: string;
    name: string;
    phase: string;
    status: 'active' | 'planned';
    description: string;
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: {
        user: AuthUser | null;
    };
    tenant: TenantSummary | null;
    licenses: string[];
    permissions: string[];
};
