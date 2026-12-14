package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	&ImportDgisCatalogs{},
	&ReconcileLicenses{},
	&BackupStatus{},
	&Nom024Audit{},
	&Setup{},
	&TransferOwnership{},
	&CreateSuperAdmin{},
	&OmniaBackup{},
	&PurgeExpiredTenants{},
	&RecalculateSubscriptions{},
	&ReconcilePayment{},
	&DispatchMessages{},
	&OmniaVersion{},
	&ExpirePermissions{},
	&AutocerrarSolicitudes{},
	&CotizadorVencimientos{},
	&SchedulerHeartbeat{},
	&CleanupMessages{},
	&SendAppointmentReminders{},
	&GoogleCalendarSync{},
}
