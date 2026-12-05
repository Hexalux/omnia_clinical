package supply

import (
	"strconv"

	"go.laravel.com/web"

	"app/legacy"
	"app/tenancy"
)

func Medicamentos(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListMedicamentos(r, tenant.ID, q, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Almacenes(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListFarmaciaAlmacenes(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Movimientos(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListFarmaciaMovimientos(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func PosTurnos(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListPosTurnos(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func PosVentas(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListPosVentas(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Proveedores(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListComprasProveedores(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func ComprasOrdenes(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListComprasOrdenes(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func ArticulosGenerales(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListArticulosGenerales(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}
