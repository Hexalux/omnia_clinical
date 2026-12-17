package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_000001_create_tenants_and_user_tenant_columns", Run: createTenantsAndUserTenantColumns},
	{Name: "2026_12_04_000002_create_security_totp_licenses_permissions", Run: createSecurityTotpLicensesPermissions},
	{Name: "2026_12_04_000003_create_phase2_api_edge_tables", Run: createPhase2ApiEdgeTables},
	{Name: "2026_12_04_000004_create_phase3_operations_agenda_tables", Run: createPhase3OperationsAgendaTables},
	{Name: "2026_12_04_000005_create_phase4_clinical_hospital_tables", Run: createPhase4ClinicalHospitalTables},
	{Name: "2026_12_04_000006_create_phase5_pharmacy_pos_rrhh_tables", Run: createPhase5PharmacyPosRrhhTables},
	{Name: "2026_12_04_000007_create_phase6_cfdi_billing_tables", Run: createPhase6CfdiBillingTables},
	{Name: "2026_12_08_000008_create_phase3_auth_columns_and_activations", Run: createPhase3AuthColumnsAndActivations},
	{Name: "2026_12_12_000009_seed_default_planes_and_modulos", Run: seedDefaultPlanesAndModulos},
	{Name: "2026_12_12_000010_add_capacity_limits_addons_and_user_active", Run: addCapacityLimitsAddonsAndUserActive},
	{Name: "2026_12_12_000011_create_google_calendar_sync_tables", Run: createGoogleCalendarSyncTables},
	{Name: "2026_12_12_000012_create_legal_acceptances_and_mfa_policy", Run: createLegalAcceptancesAndMfaPolicy},
	{Name: "2026_12_12_000013_create_platform_smtp_settings_table", Run: createPlatformSmtpSettingsTable},
	{Name: "2026_12_13_000014_align_audit_logs_columns", Run: alignAuditLogsColumns},
	{Name: "2026_12_13_000015_create_support_access_tables", Run: createSupportAccessTables},
	{Name: "2026_12_14_000016_add_tenant_ownership", Run: addTenantOwnership},
	{Name: "2026_12_14_000017_create_whatsapp_optin_and_reminders", Run: createWhatsAppOptInAndReminders},
	{Name: "2026_12_14_000018_create_clinical_attachments_meds_and_signatures", Run: createClinicalAttachmentsMedsAndSignatures},
	{Name: "2026_12_14_000019_create_electronic_prescriptions", Run: createElectronicPrescriptions},
	{Name: "2026_12_14_000020_create_specialty_records", Run: createSpecialtyRecords},
	{Name: "2026_12_14_000021_create_medical_directory_profiles", Run: createMedicalDirectoryProfiles},
	{Name: "2026_12_14_000022_add_plan_storage_limits", Run: addPlanStorageLimits},
	{Name: "2026_12_16_000023_create_nom004_informed_consents", Run: createNOM004InformedConsents},
	{Name: "2026_12_16_000024_create_hospital_rooms_equipment_and_schedule", Run: createHospitalRoomsEquipmentAndSchedule},
	{Name: "2026_12_16_000025_create_hospital_discharge_notes_nom004", Run: createHospitalDischargeNotesNOM004},
}
