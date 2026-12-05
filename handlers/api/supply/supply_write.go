package supply

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func StoreMedicamento(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateMedicamentoInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.NombreComercial) == "" || in.PrecioVenta < 0 {
		return web.JSON(map[string]string{"error": "nombre_comercial es obligatorio y precio_venta >= 0"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateMedicamento(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func OpenPosTurno(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.OpenPosShiftInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.SucursalID <= 0 || in.AlmacenID <= 0 || in.FondoInicial < 0 {
		return web.JSON(map[string]string{"error": "sucursal_id, almacen_id son obligatorios y fondo_inicial >= 0"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.OpenPosShift(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func ClosePosTurno(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	turnoID, err := r.PathInt("turno")
	if err != nil || turnoID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	var in legacy.ClosePosShiftInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.ClosePosShift(r, tenant.ID, turnoID, user.ID, in)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrShiftAlreadyClosed) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}

func StorePosVenta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreatePosVentaInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.TurnoID <= 0 || in.AlmacenID <= 0 || in.Total <= 0 {
		return web.JSON(map[string]string{"error": "turno_id, almacen_id y total > 0 son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreatePosVenta(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}
