package legacy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

type LabEstudioRecord struct {
	ID          int64   `json:"id" db:"id"`
	TenantID    int64   `json:"tenant_id" db:"tenant_id"`
	Codigo      string  `json:"codigo" db:"codigo"`
	Nombre      string  `json:"nombre" db:"nombre"`
	Area        string  `json:"area" db:"area"`
	MuestraTipo string  `json:"muestra_tipo" db:"muestra_tipo"`
	Modalidad   string  `json:"modalidad" db:"modalidad"`
	SLAHoras    int     `json:"sla_horas" db:"sla_horas"`
	PrecioBase  float64 `json:"precio_base" db:"precio_base"`
	Version     int     `json:"version" db:"version"`
	Vigente     bool    `json:"vigente" db:"vigente"`
}

type LabProveedorRecord struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        int64   `json:"tenant_id" db:"tenant_id"`
	Nombre          string  `json:"nombre" db:"nombre"`
	RFC             *string `json:"rfc" db:"rfc"`
	SLAEntregaHoras int     `json:"sla_entrega_horas" db:"sla_entrega_horas"`
	Activo          bool    `json:"activo" db:"activo"`
}

type LabConvenioRecord struct {
	ID            int64   `json:"id" db:"id"`
	TenantID      int64   `json:"tenant_id" db:"tenant_id"`
	ProveedorID   int64   `json:"proveedor_id" db:"proveedor_id"`
	EstudioID     int64   `json:"estudio_id" db:"estudio_id"`
	CodigoExterno *string `json:"codigo_externo" db:"codigo_externo"`
	CostoPactado  float64 `json:"costo_pactado" db:"costo_pactado"`
	SLAHoras      int     `json:"sla_horas" db:"sla_horas"`
	Activo        bool    `json:"activo" db:"activo"`
}

type LabOrdenPartidaRecord struct {
	ID                     int64      `json:"id" db:"id"`
	TenantID               int64      `json:"tenant_id" db:"tenant_id"`
	OrdenID                int64      `json:"orden_id" db:"orden_id"`
	EstudioID              int64      `json:"estudio_id" db:"estudio_id"`
	EstudioCodigo          string     `json:"estudio_codigo" db:"estudio_codigo"`
	EstudioNombre          string     `json:"estudio_nombre" db:"estudio_nombre"`
	Origen                 string     `json:"origen" db:"origen"`
	PrecioPaciente         float64    `json:"precio_paciente" db:"precio_paciente"`
	CostoMaquila           float64    `json:"costo_maquila" db:"costo_maquila"`
	Estado                 string     `json:"estado" db:"estado"`
	ConciliadoEn           *time.Time `json:"conciliado_en" db:"conciliado_en"`
	ConciliacionReferencia *string    `json:"conciliacion_referencia" db:"conciliacion_referencia"`
}

type LabMuestraRecord struct {
	ID             int64      `json:"id" db:"id"`
	TenantID       int64      `json:"tenant_id" db:"tenant_id"`
	OrdenID        int64      `json:"orden_id" db:"orden_id"`
	PartidaID      int64      `json:"partida_id" db:"partida_id"`
	CodigoEtiqueta string     `json:"codigo_etiqueta" db:"codigo_etiqueta"`
	MuestraTipo    string     `json:"muestra_tipo" db:"muestra_tipo"`
	Estado         string     `json:"estado" db:"estado"`
	TomadaEn       *time.Time `json:"tomada_en" db:"tomada_en"`
	EnviadaEn      *time.Time `json:"enviada_en" db:"enviada_en"`
	RecibidaEn     *time.Time `json:"recibida_en" db:"recibida_en"`
	MotivoRechazo  *string    `json:"motivo_rechazo" db:"motivo_rechazo"`
}

func ListLabEstudios(ctx context.Context, tenantID int64, limit int) ([]LabEstudioRecord, error) {
	limit = clampLimit(limit, 50, 100)
	return SelectInTenant[LabEstudioRecord](ctx, tenantID,
		`select id, tenant_id, codigo, nombre, area, muestra_tipo, modalidad, sla_horas, precio_base::float8 as precio_base, version, vigente
		 from salud.lab_estudios where tenant_id = ? order by codigo asc limit ?`,
		tenantID, limit,
	)
}

func CreateLabEstudio(ctx context.Context, tenantID int64, codigo, nombre, area, muestraTipo, modalidad string, slaHoras int, precioBase float64) (LabEstudioRecord, error) {
	if strings.TrimSpace(area) == "" {
		area = "Química Clínica"
	}
	if strings.TrimSpace(muestraTipo) == "" {
		muestraTipo = "sangre_venosa"
	}
	if strings.TrimSpace(modalidad) == "" {
		modalidad = "propio"
	}
	if slaHoras <= 0 {
		slaHoras = 24
	}
	var out LabEstudioRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabEstudioRecord](txCtx,
			`insert into salud.lab_estudios
			 (tenant_id, codigo, nombre, area, muestra_tipo, modalidad, sla_horas, precio_base, version, vigente, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, 1, true, now(), now())
			 returning id, tenant_id, codigo, nombre, area, muestra_tipo, modalidad, sla_horas, precio_base::float8 as precio_base, version, vigente`,
			tenantID, strings.ToUpper(strings.TrimSpace(codigo)), strings.TrimSpace(nombre), strings.TrimSpace(area),
			strings.TrimSpace(muestraTipo), strings.TrimSpace(modalidad), slaHoras, roundCents(precioBase),
		)
		return qerr
	})
	return out, err
}

func ListLabProveedores(ctx context.Context, tenantID int64) ([]LabProveedorRecord, error) {
	return SelectInTenant[LabProveedorRecord](ctx, tenantID,
		`select id, tenant_id, nombre, rfc, sla_entrega_horas, activo
		 from salud.lab_proveedores where tenant_id = ? order by nombre asc`,
		tenantID,
	)
}

func CreateLabProveedor(ctx context.Context, tenantID int64, nombre, rfc string, slaHoras int) (LabProveedorRecord, error) {
	if slaHoras <= 0 {
		slaHoras = 24
	}
	var out LabProveedorRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabProveedorRecord](txCtx,
			`insert into salud.lab_proveedores (tenant_id, nombre, rfc, sla_entrega_horas, activo, created_at, updated_at)
			 values (?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, nombre, rfc, sla_entrega_horas, activo`,
			tenantID, strings.TrimSpace(nombre), nullableStr(strings.ToUpper(strings.TrimSpace(rfc))), slaHoras,
		)
		return qerr
	})
	return out, err
}

func ListLabConvenios(ctx context.Context, tenantID int64) ([]LabConvenioRecord, error) {
	return SelectInTenant[LabConvenioRecord](ctx, tenantID,
		`select id, tenant_id, proveedor_id, estudio_id, codigo_externo, costo_pactado::float8 as costo_pactado, sla_horas, activo
		 from salud.lab_convenios where tenant_id = ? order by id desc`,
		tenantID,
	)
}

func CreateLabConvenio(ctx context.Context, tenantID, proveedorID, estudioID int64, codigoExterno string, costoPactado float64, slaHoras int) (LabConvenioRecord, error) {
	if slaHoras <= 0 {
		slaHoras = 24
	}
	var out LabConvenioRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabConvenioRecord](txCtx,
			`insert into salud.lab_convenios
			 (tenant_id, proveedor_id, estudio_id, codigo_externo, costo_pactado, sla_horas, activo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, proveedor_id, estudio_id, codigo_externo, costo_pactado::float8 as costo_pactado, sla_horas, activo`,
			tenantID, proveedorID, estudioID, nullableStr(codigoExterno), roundCents(costoPactado), slaHoras,
		)
		return qerr
	})
	return out, err
}

func CreateLabOrdenPartida(ctx context.Context, tenantID, ordenID, estudioID int64) (LabOrdenPartidaRecord, error) {
	var out LabOrdenPartidaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		est, err := db.SelectOne[LabEstudioRecord](txCtx,
			`select id, tenant_id, codigo, nombre, area, muestra_tipo, modalidad, sla_horas, precio_base::float8 as precio_base, version, vigente
			 from salud.lab_estudios where tenant_id = ? and id = ?`,
			tenantID, estudioID,
		)
		if err != nil {
			return err
		}
		out, err = db.SelectOne[LabOrdenPartidaRecord](txCtx,
			`insert into salud.lab_orden_partidas
			 (tenant_id, orden_id, estudio_id, estudio_codigo, estudio_nombre, estudio_version, origen, precio_paciente, costo_maquila, estado, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, 'propio', ?, 0, 'pendiente', now(), now())
			 returning id, tenant_id, orden_id, estudio_id, estudio_codigo, estudio_nombre, origen,
			           precio_paciente::float8 as precio_paciente, costo_maquila::float8 as costo_maquila, estado, conciliado_en, conciliacion_referencia`,
			tenantID, ordenID, est.ID, est.Codigo, est.Nombre, est.Version, est.PrecioBase,
		)
		return err
	})
	return out, err
}

func ListLabMuestras(ctx context.Context, tenantID int64, limit int) ([]LabMuestraRecord, error) {
	limit = clampLimit(limit, 50, 100)
	return SelectInTenant[LabMuestraRecord](ctx, tenantID,
		`select id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo
		 from salud.lab_muestras where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateLabMuestra(ctx context.Context, tenantID, userID, ordenID, partidaID int64, muestraTipo string) (LabMuestraRecord, error) {
	if strings.TrimSpace(muestraTipo) == "" {
		muestraTipo = "sangre_venosa"
	}
	etiqueta := fmt.Sprintf("MUE-%d-%d", ordenID, time.Now().UnixNano()%1000000)
	var out LabMuestraRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabMuestraRecord](txCtx,
			`insert into salud.lab_muestras
			 (tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_por, tomada_en, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'tomada', ?, now(), now(), now())
			 returning id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo`,
			tenantID, ordenID, partidaID, etiqueta, strings.TrimSpace(muestraTipo), userID,
		)
		return qerr
	})
	return out, err
}

func TransitionLabMuestra(ctx context.Context, tenantID, userID, muestraID int64, action, motivo string) (LabMuestraRecord, error) {
	var out LabMuestraRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		switch action {
		case "enviar":
			out, qerr = db.SelectOne[LabMuestraRecord](txCtx,
				`update salud.lab_muestras set estado = 'enviada', enviada_por = ?, enviada_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo`,
				userID, tenantID, muestraID,
			)
		case "recibir":
			out, qerr = db.SelectOne[LabMuestraRecord](txCtx,
				`update salud.lab_muestras set estado = 'recibida', recibida_por = ?, recibida_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo`,
				userID, tenantID, muestraID,
			)
		case "procesar":
			out, qerr = db.SelectOne[LabMuestraRecord](txCtx,
				`update salud.lab_muestras set estado = 'procesada', updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo`,
				tenantID, muestraID,
			)
		case "rechazar":
			out, qerr = db.SelectOne[LabMuestraRecord](txCtx,
				`update salud.lab_muestras set estado = 'rechazada', motivo_rechazo = ?, updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, orden_id, partida_id, codigo_etiqueta, muestra_tipo, estado, tomada_en, enviada_en, recibida_en, motivo_rechazo`,
				nullableStr(motivo), tenantID, muestraID,
			)
		default:
			return ErrInvalidTransition
		}
		return qerr
	})
	return out, err
}

func ConciliarLabPartida(ctx context.Context, tenantID, userID, partidaID int64, referencia string) (LabOrdenPartidaRecord, error) {
	var out LabOrdenPartidaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabOrdenPartidaRecord](txCtx,
			`update salud.lab_orden_partidas
			 set estado = 'conciliada', conciliado_en = now(), conciliacion_referencia = ?, conciliado_por = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, orden_id, estudio_id, estudio_codigo, estudio_nombre, origen,
			           precio_paciente::float8 as precio_paciente, costo_maquila::float8 as costo_maquila, estado, conciliado_en, conciliacion_referencia`,
			nullableStr(referencia), userID, tenantID, partidaID,
		)
		return qerr
	})
	return out, err
}
