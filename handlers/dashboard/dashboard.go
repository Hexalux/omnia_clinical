package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/tenancy"
)

type ModuleStatus struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Phase       string `json:"phase"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

func Show(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	modules := []ModuleStatus{
		{Key: "auth_rls", Name: "Autenticación y RLS Multi-Tenant", Phase: "Fase 1", Status: "active", Description: "Sesiones seguras, contexto de clínica y aislamiento PostgreSQL SET LOCAL."},
		{Key: "edge_apis", Name: "Reloj Checador, Webhooks e Impresión", Phase: "Fase 2", Status: "planned", Description: "Endpoints de alta concurrencia (U.are.U, WhatsApp, MercadoPago, PrintAgent)."},
		{Key: "agenda", Name: "Agenda, Catálogos y Administración", Phase: "Fase 3", Status: "planned", Description: "Citas médicas, perfiles, licencias y auditoría clínica."},
		{Key: "expediente", Name: "Expediente Clínico y Hospital", Phase: "Fase 4", Status: "planned", Description: "Notas clínicas inmutables, versionado, laboratorio e impresión PDF."},
		{Key: "farmacia", Name: "Farmacia, Inventario, POS y RRHH", Phase: "Fase 5", Status: "planned", Description: "Libro inmutable de farmacia, almacén, punto de venta y nómina."},
		{Key: "facturacion", Name: "Facturación SAT CFDI 4.0", Phase: "Fase 6", Status: "planned", Description: "Timbrado CFDI 4.0, CSD, carta porte y retenciones."},
	}

	return inertia.Render("Dashboard", inertia.Props{
		"rlsActive": tenant.ID > 0,
		"modules":   modules,
	})
}
