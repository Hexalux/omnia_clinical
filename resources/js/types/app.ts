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

export type ActiveSupportSession = {
    session_id: number;
    grant_id: number;
    tenant_id: number;
    tenant_name: string;
    support_user_id: number;
    mode: 'support_read' | 'support_write' | string;
    reason: string;
    expires_at: string;
    remaining_min: number;
};

export type OnboardingState = {
    tour_key: string;
    current_step: number;
    completed_at: string | null;
    dismissed_at: string | null;
    should_auto_start: boolean;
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
    support_session?: ActiveSupportSession | null;
    onboarding?: OnboardingState | null;
};
