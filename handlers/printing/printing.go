package printing

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/legacy"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

type sucursalRef struct {
	ID         int64   `json:"id" db:"id"`
	Nombre     string  `json:"nombre" db:"nombre"`
	PublicCode *string `json:"public_code" db:"public_code"`
}

func canManagePrinting(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	if _, inSupport := support.FromContext(r); inSupport {
		allowed, err := security.HasPermission(r, u, "seguridad.manage")
		return err == nil && allowed
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" || role == "admin" {
		return true
	}
	allowed, err := security.HasPermission(r, u, "seguridad.manage")
	return err == nil && allowed
}

func loadTenantSucursales(r *web.Request, tenantID int64) []sucursalRef {
	rows, err := db.Select[sucursalRef](legacy.Conn(r),
		`select id, nombre, public_code from public.sucursales where tenant_id = ? order by id asc`,
		tenantID,
	)
	if err != nil || len(rows) == 0 {
		code := fmt.Sprintf("SUC-%04d", 1)
		return []sucursalRef{{ID: 1, Nombre: "Matriz", PublicCode: &code}}
	}
	for i := range rows {
		if rows[i].PublicCode == nil || *rows[i].PublicCode == "" {
			c := fmt.Sprintf("SUC-%04d", rows[i].ID)
			rows[i].PublicCode = &c
		}
	}
	return rows
}

func Index(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	latestVersion := integrations.GetPlatformSetting(r, "PRINT_AGENT_LATEST_VERSION")
	downloadURL := integrations.GetPlatformSetting(r, "PRINT_AGENT_WINDOWS_URL")
	sha256 := integrations.GetPlatformSetting(r, "PRINT_AGENT_WINDOWS_SHA256")
	releaseNotes := integrations.GetPlatformSetting(r, "PRINT_AGENT_RELEASE_NOTES")

	sucursales := loadTenantSucursales(r, tenant.ID)
	locations, _ := actions.ListClinicLocations(r, tenant.ID)
	printers, _ := actions.ListPrinters(r, tenant.ID)
	agents, _ := actions.ListPrintAgents(r, tenant.ID, latestVersion)
	keys, _ := actions.ListPrintAgentKeys(r, tenant.ID)
	statusFilter := strings.TrimSpace(r.URL.Query().Get("estado"))
	jobs, _ := actions.ListPrintJobs(r, tenant.ID, statusFilter, 80)

	return inertia.Render("Settings/Printing", inertia.Props{
		"sucursales":     sucursales,
		"location_kinds": actions.ClinicLocationKinds,
		"locations":      locations,
		"printers":       printers,
		"agents":         agents,
		"agent_keys":     keys,
		"jobs":           jobs,
		"status_filter":  statusFilter,
		"release": map[string]string{
			"version": latestVersion,
			"url":     downloadURL,
			"sha256":  sha256,
			"notes":   releaseNotes,
		},
		"agent_api_base": strings.TrimRight(r.Header.Get("X-Forwarded-Proto")+"://"+r.Host, ":/"),
	})
}

type createLocationRequest struct {
	SucursalID   security.FlexInt64 `json:"sucursal_id"`
	LocationCode string             `json:"location_code"`
	Kind         string             `json:"kind"`
	Name         string             `json:"name"`
	Floor        string             `json:"floor"`
}

func StoreLocation(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[createLocationRequest]()
	if err != nil {
		return web.Fail(err)
	}
	loc, err := actions.CreateClinicLocation(r, tenant.ID, int64(form.SucursalID), nil, form.LocationCode, form.Kind, form.Name, form.Floor)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/impresion")
	}
	_ = security.RecordAudit(r, "printing.location_created", "public.clinic_locations", loc.ID, map[string]any{
		"tenant_id":     tenant.ID,
		"location_code": loc.LocationCode,
		"kind":          loc.Kind,
	})
	inertia.Flash(r, "toast", "Área creada con ID "+loc.LocationCode+".")
	return web.Redirect("/configuracion/impresion")
}

type createPrinterRequest struct {
	SucursalID      security.FlexInt64 `json:"sucursal_id"`
	LocationID      security.FlexInt64 `json:"location_id"`
	AssignedAgentID security.FlexInt64 `json:"assigned_agent_id"`
	PrinterCode     string             `json:"printer_code"`
	Name            string             `json:"name"`
	ConnectionType  string             `json:"connection_type"`
	TargetAddress   string             `json:"target_address"`
	PaperFormat     string             `json:"paper_format"`
	Role            string             `json:"role"`
}

func StorePrinter(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[createPrinterRequest]()
	if err != nil {
		return web.Fail(err)
	}
	var locID, agentID *int64
	if v := int64(form.LocationID); v > 0 {
		locID = &v
	}
	if v := int64(form.AssignedAgentID); v > 0 {
		agentID = &v
	}
	printer, err := actions.CreatePrinter(r, actions.CreatePrinterInput{
		TenantID:        tenant.ID,
		SucursalID:      int64(form.SucursalID),
		LocationID:      locID,
		AssignedAgentID: agentID,
		PrinterCode:     form.PrinterCode,
		Name:            form.Name,
		ConnectionType:  form.ConnectionType,
		TargetAddress:   form.TargetAddress,
		PaperFormat:     form.PaperFormat,
		Role:            form.Role,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/impresion")
	}
	_ = security.RecordAudit(r, "printing.printer_created", "public.printers", printer.ID, map[string]any{
		"tenant_id":    tenant.ID,
		"printer_code": printer.PrinterCode,
		"role":         printer.Role,
	})
	inertia.Flash(r, "toast", "Impresora registrada con ID "+printer.PrinterCode+".")
	return web.Redirect("/configuracion/impresion")
}

func RotateKey(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	sucursalID, err := r.PathInt("sucursal")
	if err != nil || sucursalID < 0 {
		return web.Abort(http.StatusNotFound)
	}
	token, err := actions.RotatePrintAgentKey(r, tenant.ID, sucursalID)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	_ = security.RecordAudit(r, "printing.agent_key_rotated", "public.print_agent_keys", sucursalID, map[string]any{
		"tenant_id":   tenant.ID,
		"sucursal_id": sucursalID,
	})
	return web.JSON(map[string]any{"ok": true, "token": token, "sucursal_id": sucursalID})
}

func RevokeAgent(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	_ = actions.RevokePrintAgent(r, tenant.ID, id)
	_ = security.RecordAudit(r, "printing.agent_revoked", "public.print_station_agents", id, map[string]any{"tenant_id": tenant.ID})
	inertia.Flash(r, "toast", "Agente revocado.")
	return web.Redirect("/configuracion/impresion")
}

type testJobRequest struct {
	SucursalID security.FlexInt64 `json:"sucursal_id"`
	LocationID security.FlexInt64 `json:"location_id"`
	PrinterID  security.FlexInt64 `json:"printer_id"`
	Title      string             `json:"title"`
}

func EnqueueTestJob(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[testJobRequest]()
	if err != nil {
		return web.Fail(err)
	}
	var locID, printerID *int64
	if v := int64(form.LocationID); v > 0 {
		locID = &v
	}
	if v := int64(form.PrinterID); v > 0 {
		printerID = &v
	}
	var actorID int64
	if u := models.CurrentUser(r); u != nil {
		actorID = u.ID
	}
	title := strings.TrimSpace(form.Title)
	if title == "" {
		title = "Página de prueba — Omnia Clinical"
	}
	job, err := actions.EnqueuePrintJob(r, actions.EnqueuePrintJobInput{
		TenantID:        tenant.ID,
		SucursalID:      int64(form.SucursalID),
		LocationID:      locID,
		PrinterID:       printerID,
		DocumentType:    "test",
		Title:           title,
		PayloadText:     fmt.Sprintf("OMNIA CLINICAL\nPRUEBA DE IMPRESION\nTenant #%d | Sucursal #%d\n", tenant.ID, int64(form.SucursalID)),
		CreatedByUserID: actorID,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/impresion")
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Trabajo #%d enviado a la cola de impresión.", job.ID))
	return web.Redirect("/configuracion/impresion")
}

func CancelJob(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := actions.CancelPrintJob(r, tenant.ID, id); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/impresion")
	}
	_ = security.RecordAudit(r, "printing.job_cancelled", "public.print_queue_jobs", id, map[string]any{"tenant_id": tenant.ID})
	inertia.Flash(r, "toast", fmt.Sprintf("Trabajo #%d cancelado.", id))
	return web.Redirect("/configuracion/impresion")
}

func RetryJob(r *web.Request) *web.Response {
	if !canManagePrinting(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := actions.RetryPrintJob(r, tenant.ID, id); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/impresion")
	}
	_ = security.RecordAudit(r, "printing.job_retried", "public.print_queue_jobs", id, map[string]any{"tenant_id": tenant.ID})
	inertia.Flash(r, "toast", fmt.Sprintf("Trabajo #%d reenviado a la cola.", id))
	return web.Redirect("/configuracion/impresion")
}
