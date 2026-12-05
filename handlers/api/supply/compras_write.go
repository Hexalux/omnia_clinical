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

func StoreProveedor(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateProveedorInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.RazonSocial) == "" {
		return web.JSON(map[string]string{"error": "razon_social es obligatorio"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateComprasProveedor(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreCompraOrden(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateCompraOrdenInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.ProveedorID <= 0 || in.AlmacenID <= 0 || in.Total <= 0 {
		return web.JSON(map[string]string{"error": "proveedor_id, almacen_id y total > 0 son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateCompraOrden(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func ReceiveCompraOrden(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	out, err := legacy.ReceiveCompraOrden(r, tenant.ID, ordenID, user.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrCompraAlreadyReceived) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}
