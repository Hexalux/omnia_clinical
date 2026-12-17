package webops

import (
	"log/slog"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/cache"
	cert "app/certification"
	"app/legacy"
	"app/models"
	"app/tenancy"
)

func CertificationIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	legCtx := legacy.Conn(r)

	report := cert.EvaluateNom024(legCtx, tenant.ID)
	guides := cert.OfficialGuides
	batches, _ := cert.ListBatches(legCtx, tenant.ID, 15)

	selectedCatalog := strings.TrimSpace(r.URL.Query().Get("catalog"))
	if selectedCatalog == "" {
		selectedCatalog = "entidades"
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	if source == "" {
		source = "dgis"
	}

	var catalogItems []cert.CatalogEntry
	cacheStatus := "MISS"
	cacheKey := source + ":" + selectedCatalog + ":" + q + ":25"
	if cached, ok := cache.CatalogCache.Get(cacheKey); ok {
		catalogItems = cached.([]cert.CatalogEntry)
		cacheStatus = "HIT"
	} else {
		var err error
		if source == "sat" {
			catalogItems, err = cert.SearchSatCatalog(selectedCatalog, q)
		} else {
			catalogItems, err = cert.SearchDgisCatalog(legCtx, selectedCatalog, q, 25)
		}
		if err == nil {
			cache.CatalogCache.Set(cacheKey, catalogItems)
		}
	}

	return inertia.Render("Certification/Index", inertia.Props{
		"report":          report,
		"guides":          guides,
		"batches":         batches,
		"catalogSource":   source,
		"selectedCatalog": selectedCatalog,
		"query":           q,
		"cacheStatus":     cacheStatus,
		"catalogItems":    catalogItems,
	})
}

func HospitalIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	beds, _ := legacy.ListHospitalBeds(r, tenant.ID)
	admissions, _ := legacy.ListHospitalAdmissions(r, tenant.ID, "", 50)
	// Las estancias activas se cargan aparte para que no queden fuera del historial limitado.
	activeAdmissions, _ := legacy.ListHospitalAdmissions(r, tenant.ID, "activa", 200)
	urgencias, _ := legacy.ListUrgencias(r, tenant.ID, 30)
	labOrders, _ := legacy.ListLabOrders(r, tenant.ID, "", 30)
	patients, _ := legacy.ListPatients(r, tenant.ID, "", 100)
	capacity := legacy.GetTenantCapacity(r, tenant.ID)
	rooms, _ := actions.ListHospitalRooms(r, tenant.ID)
	equipment, _ := actions.ListHospitalEquipment(r, tenant.ID)
	schedules, _ := actions.ListAdmissionSchedules(r, tenant.ID, 50)
	equipmentUsages, _ := actions.ListTenantEquipmentUsages(r, tenant.ID, 40)

	return inertia.Render("Hospital/Index", inertia.Props{
		"beds":                beds,
		"admissions":          admissions,
		"active_admissions":   activeAdmissions,
		"urgencias":           urgencias,
		"labOrders":           labOrders,
		"patients":            patients,
		"capacity":            capacity,
		"rooms":               rooms,
		"equipment":           equipment,
		"admission_schedules": schedules,
		"equipment_usages":    equipmentUsages,
	})
}

func HospitalStoreBed(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	area := strings.TrimSpace(r.FormValue("area"))
	codigo := strings.TrimSpace(r.FormValue("codigo"))
	tipoCama := strings.ToLower(strings.TrimSpace(r.FormValue("tipo_cama")))
	if tipoCama == "" {
		tipoCama = "hospitalizacion"
	}
	if area == "" || codigo == "" {
		return web.Redirect("/hospital")
	}

	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if strings.HasPrefix(tipoCama, "urgencias") {
		if capInfo.CamasUrgLimit >= 0 && capInfo.CamasUrgUsed >= capInfo.CamasUrgLimit {
			inertia.Flash(r, "toast", "Límite de camas de urgencias alcanzado ("+strconv.Itoa(capInfo.CamasUrgUsed)+"/"+strconv.Itoa(capInfo.CamasUrgLimit)+"). Agrega un paquete add-on de camas de urgencias (3, 6 o 10).")
			return web.Redirect("/hospital")
		}
	} else {
		if capInfo.CamasHospLimit >= 0 && capInfo.CamasHospUsed >= capInfo.CamasHospLimit {
			inertia.Flash(r, "toast", "Límite de camas de hospitalización alcanzado ("+strconv.Itoa(capInfo.CamasHospUsed)+"/"+strconv.Itoa(capInfo.CamasHospLimit)+"). Agrega un paquete add-on de camas (3, 6 o 10).")
			return web.Redirect("/hospital")
		}
	}

	bed, err := legacy.CreateHospitalBed(r, tenant.ID, legacy.CreateHospitalBedInput{Area: area, Codigo: codigo})
	if err != nil {
		return web.Fail(err)
	}
	_ = legacy.UpdateBedTipoCama(r, tenant.ID, bed.ID, tipoCama)
	precioDia := 0.0
	if raw := strings.TrimSpace(r.FormValue("precio_dia")); raw != "" {
		p, perr := strconv.ParseFloat(raw, 64)
		if perr != nil || p < 0 {
			inertia.Flash(r, "toast", "Cama creada, pero la tarifa diaria no es un número válido; corrígela antes de admitir pacientes.")
			return web.Redirect("/hospital")
		}
		precioDia = p
	}
	if roomID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("room_id")), 10, 64); err == nil && roomID > 0 {
		// Con habitación, una tarifa vacía toma la tarifa por cama de la habitación.
		if lerr := actions.LinkBedToRoom(r, tenant.ID, bed.ID, roomID, precioDia); lerr != nil {
			inertia.Flash(r, "toast", "Cama creada, aviso habitación: "+lerr.Error())
			return web.Redirect("/hospital")
		}
	} else if precioDia > 0 {
		if perr := actions.SetBedDailyPrice(r, tenant.ID, bed.ID, precioDia); perr != nil {
			inertia.Flash(r, "toast", "Cama creada, pero no se pudo guardar su tarifa diaria: "+perr.Error())
			return web.Redirect("/hospital")
		}
	}
	inertia.Flash(r, "toast", "Cama registrada correctamente ("+tipoCama+").")
	return web.Redirect("/hospital")
}

func HospitalStoreAdmission(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	patientID, _ := strconv.ParseInt(r.FormValue("paciente_id"), 10, 64)
	camaID, _ := strconv.ParseInt(r.FormValue("cama_id"), 10, 64)
	if patientID <= 0 || camaID <= 0 {
		return web.Redirect("/hospital")
	}
	adm, err := legacy.AdmitHospitalPatient(r, tenant.ID, legacy.CreateHospitalAdmissionInput{
		PacienteID: patientID,
		CamaID:     camaID,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	uid := int64(0)
	if user != nil {
		uid = user.ID
	}
	if cerr := actions.ChargeRoomAndBedDayToAccount(r, tenant.ID, uid, adm.ID, patientID, camaID); cerr != nil {
		slog.ErrorContext(r, "no se pudo cargar el día 1 de estancia", "admision_id", adm.ID, "error", cerr)
		inertia.Flash(r, "toast", "Admisión creada y cama asignada, pero no se pudo cargar el primer día de estancia; agrégalo a la cuenta a mano.")
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Admisión hospitalaria creada y cama asignada.")
	return web.Redirect("/hospital")
}

func HospitalDischarge(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Redirect("/hospital")
	}
	resumen := strings.TrimSpace(r.FormValue("resumen_alta"))
	if resumen == "" {
		resumen = "Egreso hospitalario registrado."
	}
	if _, err := legacy.DischargeHospitalPatient(r, tenant.ID, admID, resumen); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Alta hospitalaria completada y cama liberada.")
	return web.Redirect("/hospital")
}
