package hospitalops

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/formnum"
	"app/models"
	"app/tenancy"
)

func StoreRoom(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	capCamas, okCap := formnum.Count(r.FormValue("capacidad_camas"), 0)
	precioHab, okHab := formnum.Amount(r.FormValue("precio_habitacion_dia"))
	precioCama, okCama := formnum.Amount(r.FormValue("precio_cama_dia"))
	if !okCap || !okHab || !okCama {
		inertia.Flash(r, "toast", "No se registró la habitación: revisa la capacidad y las tarifas (números de 0 en adelante).")
		return web.Redirect("/hospital")
	}

	rec, err := actions.CreateHospitalRoom(r, actions.CreateHospitalRoomInput{
		TenantID:            tenant.ID,
		Codigo:              r.FormValue("codigo"),
		Nombre:              r.FormValue("nombre"),
		PisoArea:            r.FormValue("piso_area"),
		Tipo:                r.FormValue("tipo"),
		CapacidadCamas:      capCamas,
		PrecioHabitacionDia: precioHab,
		PrecioCamaDia:       precioCama,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Habitación "+rec.Codigo+" registrada ("+rec.Tipo+").")
	return web.Redirect("/hospital")
}

func StoreEquipment(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	precioHora, okHora := formnum.Amount(r.FormValue("precio_hora"))
	precioDia, okDia := formnum.Amount(r.FormValue("precio_dia"))
	if !okHora || !okDia {
		inertia.Flash(r, "toast", "No se registró el equipo: revisa las tarifas (números de 0 en adelante).")
		return web.Redirect("/hospital")
	}

	rec, err := actions.CreateHospitalEquipment(r, actions.CreateHospitalEquipmentInput{
		TenantID:   tenant.ID,
		Codigo:     r.FormValue("codigo"),
		Nombre:     r.FormValue("nombre"),
		Categoria:  r.FormValue("categoria"),
		PrecioHora: precioHora,
		PrecioDia:  precioDia,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Equipo médico "+rec.Nombre+" ("+rec.Codigo+") registrado.")
	return web.Redirect("/hospital")
}

func StoreAdmissionSchedule(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	pacienteID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64)
	var roomID, camaID, createdBy *int64
	if rid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("room_id")), 10, 64); err == nil && rid > 0 {
		roomID = &rid
	}
	if cid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("cama_id")), 10, 64); err == nil && cid > 0 {
		camaID = &cid
	}
	if user != nil {
		id := user.ID
		createdBy = &id
	}

	loc, locErr := time.LoadLocation("America/Mexico_City")
	if locErr != nil {
		loc = time.FixedZone("CST", -6*3600)
	}
	var fecha time.Time
	rawFecha := strings.TrimSpace(r.FormValue("fecha_programada"))
	if t, err := time.Parse(time.RFC3339, rawFecha); err == nil {
		fecha = t.UTC()
	} else {
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04"} {
			if t, err := time.ParseInLocation(layout, rawFecha, loc); err == nil {
				fecha = t.UTC()
				break
			}
		}
	}

	if _, err := actions.CreateAdmissionSchedule(r, actions.CreateAdmissionScheduleInput{
		TenantID:           tenant.ID,
		PacienteID:         pacienteID,
		CreatedByUserID:    createdBy,
		RoomID:             roomID,
		CamaID:             camaID,
		TipoIngreso:        r.FormValue("tipo_ingreso"),
		FechaProgramada:    fecha,
		DiagnosticoIngreso: r.FormValue("diagnostico_ingreso"),
		NotasEnfermeria:    r.FormValue("notas_enfermeria"),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}

	inertia.Flash(r, "toast", "Ingreso hospitalario agendado en Agenda de Admisión.")
	return web.Redirect("/hospital")
}

func ConfirmAdmissionSchedule(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	scheduleID, err := r.PathInt("schedule")
	if err != nil || scheduleID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	camaID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("cama_id")), 10, 64)

	uid := int64(0)
	if user != nil {
		uid = user.ID
	}
	adm, err := actions.ConfirmScheduledAdmission(r, tenant.ID, uid, scheduleID, camaID)
	if err != nil && errors.Is(err, actions.ErrDayOneChargeFailed) {
		inertia.Flash(r, "toast", "Ingreso confirmado (Admisión #"+strconv.FormatInt(adm.ID, 10)+"), pero no se pudo cargar el primer día de estancia; agrégalo a la cuenta a mano.")
		return web.Redirect("/hospital")
	}
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Ingreso confirmado (Admisión #"+strconv.FormatInt(adm.ID, 10)+"), cama ocupada y tarifa inicial aplicada a cuenta.")
	return web.Redirect("/hospital")
}

func CancelAdmissionSchedule(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	scheduleID, err := r.PathInt("schedule")
	if err != nil || scheduleID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.CancelAdmissionSchedule(r, tenant.ID, scheduleID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	inertia.Flash(r, "toast", "Ingreso programado cancelado.")
	return web.Redirect("/hospital")
}

func StoreEquipmentUsage(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	pacienteID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64)
	equipmentID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("equipment_id")), 10, 64)
	cantidad, _ := strconv.ParseFloat(strings.TrimSpace(r.FormValue("cantidad")), 64)

	uid := int64(0)
	if user != nil {
		uid = user.ID
	}
	usage, err := actions.RecordAdmissionEquipmentUsage(
		r, tenant.ID, uid, admID, pacienteID, equipmentID,
		r.FormValue("unidad_cobro"), cantidad, r.FormValue("notas"),
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/hospital")
	}
	msg := "Uso de equipo " + usage.EquipmentNombre + " registrado."
	if usage.CargadoEnCuenta {
		msg += " Cargo automático aplicado a la cuenta hospitalaria."
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect("/hospital")
}
