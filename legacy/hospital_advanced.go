package legacy

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
)

var ErrBedOccupied = errors.New("la cama destino no está disponible")

type HospitalTrasladoRecord struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	AdmisionID    int64     `json:"admision_id" db:"admision_id"`
	CamaOrigenID  *int64    `json:"cama_origen_id" db:"cama_origen_id"`
	CamaDestinoID int64     `json:"cama_destino_id" db:"cama_destino_id"`
	RealizadoPor  int64     `json:"realizado_por" db:"realizado_por"`
	TrasladoEn    time.Time `json:"traslado_en" db:"traslado_en"`
	Motivo        *string   `json:"motivo" db:"motivo"`
}

type HospitalCuidadoRecord struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	AdmisionID    int64     `json:"admision_id" db:"admision_id"`
	PacienteID    int64     `json:"paciente_id" db:"paciente_id"`
	RegistradoPor int64     `json:"registrado_por" db:"registrado_por"`
	Tipo          string    `json:"tipo" db:"tipo"`
	Descripcion   string    `json:"descripcion" db:"descripcion"`
	RegistradoEn  time.Time `json:"registrado_en" db:"registrado_en"`
}

type CuentaPacienteRecord struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID   int64     `json:"paciente_id" db:"paciente_id"`
	AdmisionID   *int64    `json:"admision_id" db:"admision_id"`
	Saldo        float64   `json:"saldo" db:"saldo"`
	Estado       string    `json:"estado" db:"estado"`
	Categoria    string    `json:"categoria" db:"categoria"`
	FacturaUUID  *string   `json:"factura_uuid" db:"factura_uuid"`
	FacturaFolio *string   `json:"factura_folio" db:"factura_folio"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type CuentaMovimientoRecord struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	CuentaID     int64     `json:"cuenta_id" db:"cuenta_id"`
	RealizadoPor int64     `json:"realizado_por" db:"realizado_por"`
	Tipo         string    `json:"tipo" db:"tipo"`
	Rubro        string    `json:"rubro" db:"rubro"`
	Concepto     string    `json:"concepto" db:"concepto"`
	Importe      float64   `json:"importe" db:"importe"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type CuentaPagoRecord struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	CuentaID    int64     `json:"cuenta_id" db:"cuenta_id"`
	RecibidoPor int64     `json:"recibido_por" db:"recibido_por"`
	Importe     float64   `json:"importe" db:"importe"`
	Metodo      string    `json:"metodo" db:"metodo"`
	Referencia  *string   `json:"referencia" db:"referencia"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type InterconsultaRecord struct {
	ID             int64      `json:"id" db:"id"`
	TenantID       int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID     int64      `json:"paciente_id" db:"paciente_id"`
	SolicitanteID  int64      `json:"solicitante_id" db:"solicitante_id"`
	EspecialistaID *int64     `json:"especialista_id" db:"especialista_id"`
	Especialidad   string     `json:"especialidad" db:"especialidad"`
	Prioridad      string     `json:"prioridad" db:"prioridad"`
	Estado         string     `json:"estado" db:"estado"`
	Motivo         string     `json:"motivo" db:"motivo"`
	Respuesta      *string    `json:"respuesta" db:"respuesta"`
	AceptadaEn     *time.Time `json:"aceptada_en" db:"aceptada_en"`
	RespondidaEn   *time.Time `json:"respondida_en" db:"respondida_en"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

type QuirofanoCasoRecord struct {
	ID                 int64      `json:"id" db:"id"`
	TenantID           int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID         int64      `json:"paciente_id" db:"paciente_id"`
	SolicitadoPor      int64      `json:"solicitado_por" db:"solicitado_por"`
	Sala               *string    `json:"sala" db:"sala"`
	Procedimiento      string     `json:"procedimiento" db:"procedimiento"`
	Estado             string     `json:"estado" db:"estado"`
	ProgramadoEn       *time.Time `json:"programado_en" db:"programado_en"`
	NotaPostoperatoria *string    `json:"nota_postoperatoria" db:"nota_postoperatoria"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
}

func TransferHospitalPatient(ctx context.Context, tenantID, userID, admisionID, camaDestinoID int64, motivo string) (HospitalTrasladoRecord, error) {
	var out HospitalTrasladoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		adm, err := db.SelectOne[HospitalAdmission](txCtx,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones where tenant_id = ? and id = ? for update`,
			tenantID, admisionID,
		)
		if err != nil {
			return err
		}
		destBed, err := db.SelectOne[HospitalBed](txCtx,
			`select id, tenant_id, area, codigo, estado from public.hospital_camas
			 where tenant_id = ? and id = ? for update`,
			tenantID, camaDestinoID,
		)
		if err != nil {
			return err
		}
		if destBed.Estado != "disponible" {
			return ErrBedOccupied
		}
		if adm.CamaID != nil && *adm.CamaID > 0 {
			_, _ = db.Exec(txCtx, `update public.hospital_camas set estado = 'disponible', updated_at = now() where tenant_id = ? and id = ?`, tenantID, *adm.CamaID)
		}
		if _, err := db.Exec(txCtx, `update public.hospital_camas set estado = 'ocupada', updated_at = now() where tenant_id = ? and id = ?`, tenantID, camaDestinoID); err != nil {
			return err
		}
		if _, err := db.Exec(txCtx, `update public.hospital_admisiones set cama_id = ?, updated_at = now() where tenant_id = ? and id = ?`, camaDestinoID, tenantID, admisionID); err != nil {
			return err
		}
		out, err = db.SelectOne[HospitalTrasladoRecord](txCtx,
			`insert into public.hospital_traslados
			 (tenant_id, admision_id, cama_origen_id, cama_destino_id, realizado_por, traslado_en, motivo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, now(), ?, now(), now())
			 returning id, tenant_id, admision_id, cama_origen_id, cama_destino_id, realizado_por, traslado_en, motivo`,
			tenantID, admisionID, adm.CamaID, camaDestinoID, userID, nullableStr(motivo),
		)
		return err
	})
	return out, err
}

func ListHospitalCuidados(ctx context.Context, tenantID, admisionID int64) ([]HospitalCuidadoRecord, error) {
	return SelectInTenant[HospitalCuidadoRecord](ctx, tenantID,
		`select id, tenant_id, admision_id, paciente_id, registrado_por, tipo, descripcion, registrado_en
		 from salud.hospital_cuidados where tenant_id = ? and admision_id = ? order by registrado_en desc`,
		tenantID, admisionID,
	)
}

func CreateHospitalCuidado(ctx context.Context, tenantID, userID, admisionID int64, tipo, descripcion string) (HospitalCuidadoRecord, error) {
	if strings.TrimSpace(tipo) == "" {
		tipo = "enfermeria"
	}
	var out HospitalCuidadoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		adm, err := db.SelectOne[HospitalAdmission](txCtx,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones where tenant_id = ? and id = ?`,
			tenantID, admisionID,
		)
		if err != nil {
			return err
		}
		out, err = db.SelectOne[HospitalCuidadoRecord](txCtx,
			`insert into salud.hospital_cuidados
			 (tenant_id, admision_id, paciente_id, registrado_por, tipo, descripcion, registrado_en, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, now(), now(), now())
			 returning id, tenant_id, admision_id, paciente_id, registrado_por, tipo, descripcion, registrado_en`,
			tenantID, admisionID, adm.PacienteID, userID, strings.TrimSpace(tipo), strings.TrimSpace(descripcion),
		)
		return err
	})
	return out, err
}

func GetHospitalAdmission(ctx context.Context, tenantID, admisionID int64) (HospitalAdmission, error) {
	var out HospitalAdmission
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[HospitalAdmission](txCtx,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones where tenant_id = ? and id = ?`,
			tenantID, admisionID,
		)
		return qerr
	})
	return out, err
}

func ListCuentasPaciente(ctx context.Context, tenantID int64, limit int) ([]CuentaPacienteRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[CuentaPacienteRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at
		 from public.cuentas_paciente where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func GetCuentaDetail(ctx context.Context, tenantID, cuentaID int64) (CuentaPacienteRecord, []CuentaMovimientoRecord, []CuentaPagoRecord, error) {
	var cuenta CuentaPacienteRecord
	var movs []CuentaMovimientoRecord
	var pagos []CuentaPagoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		cuenta, err = db.SelectOne[CuentaPacienteRecord](txCtx,
			`select id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at
			 from public.cuentas_paciente where tenant_id = ? and id = ?`,
			tenantID, cuentaID,
		)
		if err != nil {
			return err
		}
		movs, _ = db.Select[CuentaMovimientoRecord](txCtx,
			`select id, tenant_id, cuenta_id, realizado_por, tipo, rubro, concepto, importe::float8 as importe, coalesce(created_at, now()) as created_at
			 from public.cuenta_movimientos where tenant_id = ? and cuenta_id = ? order by id desc`,
			tenantID, cuentaID,
		)
		pagos, _ = db.Select[CuentaPagoRecord](txCtx,
			`select id, tenant_id, cuenta_id, recibido_por, importe::float8 as importe, metodo, referencia, coalesce(created_at, now()) as created_at
			 from public.cuenta_pagos where tenant_id = ? and cuenta_id = ? order by id desc`,
			tenantID, cuentaID,
		)
		return nil
	})
	return cuenta, movs, pagos, err
}

func StoreCuentaCargo(ctx context.Context, tenantID, userID, pacienteID int64, admisionID *int64, rubro, concepto string, importe float64) (CuentaPacienteRecord, CuentaMovimientoRecord, error) {
	var cuenta CuentaPacienteRecord
	var mov CuentaMovimientoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		cuenta, mov, err = StoreCuentaCargoTx(txCtx, tenantID, userID, pacienteID, admisionID, rubro, concepto, importe)
		return err
	})
	return cuenta, mov, err
}

// StoreCuentaCargoTx posts a charge to the patient's open account inside the tenant transaction
// carried by txCtx, so callers can write the charge together with the record it comes from.
func StoreCuentaCargoTx(txCtx context.Context, tenantID, userID, pacienteID int64, admisionID *int64, rubro, concepto string, importe float64) (CuentaPacienteRecord, CuentaMovimientoRecord, error) {
	if strings.TrimSpace(rubro) == "" {
		rubro = "hospitalizacion"
	}
	importe = roundCents(importe)
	var cuenta CuentaPacienteRecord
	var mov CuentaMovimientoRecord
	// Serialize charges for one patient so two concurrent charges cannot each open an account.
	lockKey := "cuentas_paciente:" + strconv.FormatInt(tenantID, 10) + ":" + strconv.FormatInt(pacienteID, 10)
	if _, err := db.Exec(txCtx, `select pg_advisory_xact_lock(hashtextextended(?, 0))`, lockKey); err != nil {
		return cuenta, mov, err
	}
	existing, err := db.Select[CuentaPacienteRecord](txCtx,
		`select id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at
		 from public.cuentas_paciente where tenant_id = ? and paciente_id = ? and estado = 'abierta' order by id desc limit 1`,
		tenantID, pacienteID,
	)
	if err != nil {
		return cuenta, mov, err
	}
	if len(existing) == 0 {
		cuenta, err = db.SelectOne[CuentaPacienteRecord](txCtx,
			`insert into public.cuentas_paciente (tenant_id, paciente_id, admision_id, saldo, estado, categoria, created_at, updated_at)
			 values (?, ?, ?, 0, 'abierta', 'hospitalizacion', now(), now())
			 returning id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at`,
			tenantID, pacienteID, admisionID,
		)
		if err != nil {
			return cuenta, mov, err
		}
	} else {
		cuenta = existing[0]
	}
	mov, err = db.SelectOne[CuentaMovimientoRecord](txCtx,
		`insert into public.cuenta_movimientos (tenant_id, cuenta_id, realizado_por, tipo, rubro, concepto, importe, created_at, updated_at)
		 values (?, ?, ?, 'cargo', ?, ?, ?, now(), now())
		 returning id, tenant_id, cuenta_id, realizado_por, tipo, rubro, concepto, importe::float8 as importe, coalesce(created_at, now()) as created_at`,
		tenantID, cuenta.ID, userID, strings.TrimSpace(rubro), strings.TrimSpace(concepto), importe,
	)
	if err != nil {
		return cuenta, mov, err
	}
	cuenta, err = db.SelectOne[CuentaPacienteRecord](txCtx,
		`update public.cuentas_paciente set saldo = coalesce(saldo,0) + ?, updated_at = now()
		 where tenant_id = ? and id = ?
		 returning id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at`,
		importe, tenantID, cuenta.ID,
	)
	return cuenta, mov, err
}

func StoreCuentaPago(ctx context.Context, tenantID, userID, cuentaID int64, importe float64, metodo, referencia string) (CuentaPacienteRecord, CuentaPagoRecord, error) {
	if strings.TrimSpace(metodo) == "" {
		metodo = "efectivo"
	}
	importe = roundCents(importe)
	var cuenta CuentaPacienteRecord
	var pago CuentaPagoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[CuentaPacienteRecord](txCtx,
			`select id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at
			 from public.cuentas_paciente where tenant_id = ? and id = ? for update`,
			tenantID, cuentaID,
		)
		if err != nil {
			return err
		}
		pago, err = db.SelectOne[CuentaPagoRecord](txCtx,
			`insert into public.cuenta_pagos (tenant_id, cuenta_id, recibido_por, importe, metodo, referencia, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, cuenta_id, recibido_por, importe::float8 as importe, metodo, referencia, coalesce(created_at, now()) as created_at`,
			tenantID, cuentaID, userID, importe, strings.TrimSpace(metodo), nullableStr(referencia),
		)
		if err != nil {
			return err
		}
		_, _ = db.Exec(txCtx,
			`insert into public.cuenta_movimientos (tenant_id, cuenta_id, realizado_por, tipo, rubro, concepto, importe, created_at, updated_at)
			 values (?, ?, ?, 'abono', 'pago', ?, ?, now(), now())`,
			tenantID, cuentaID, userID, "Pago recibido ("+metodo+")", importe,
		)
		newSaldo := roundCents(cur.Saldo - importe)
		if newSaldo < 0 {
			newSaldo = 0
		}
		estado := cur.Estado
		if newSaldo == 0 {
			estado = "liquidada"
		}
		cuenta, err = db.SelectOne[CuentaPacienteRecord](txCtx,
			`update public.cuentas_paciente set saldo = ?, estado = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria, factura_uuid, factura_folio, coalesce(created_at, now()) as created_at`,
			newSaldo, estado, tenantID, cuentaID,
		)
		return err
	})
	return cuenta, pago, err
}

func ListInterconsultas(ctx context.Context, tenantID int64, limit int) ([]InterconsultaRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[InterconsultaRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, solicitante_id, especialista_id, especialidad, prioridad, estado, motivo, respuesta, aceptada_en, respondida_en, coalesce(created_at, now()) as created_at
		 from salud.interconsultas where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateInterconsulta(ctx context.Context, tenantID, userID, pacienteID int64, especialidad, prioridad, motivo string) (InterconsultaRecord, error) {
	if strings.TrimSpace(prioridad) == "" {
		prioridad = "normal"
	}
	var out InterconsultaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[InterconsultaRecord](txCtx,
			`insert into salud.interconsultas
			 (tenant_id, paciente_id, solicitante_id, especialidad, prioridad, estado, motivo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'solicitada', ?, now(), now())
			 returning id, tenant_id, paciente_id, solicitante_id, especialista_id, especialidad, prioridad, estado, motivo, respuesta, aceptada_en, respondida_en, coalesce(created_at, now()) as created_at`,
			tenantID, pacienteID, userID, strings.TrimSpace(especialidad), strings.TrimSpace(prioridad), strings.TrimSpace(motivo),
		)
		return qerr
	})
	return out, err
}

func AcceptInterconsulta(ctx context.Context, tenantID, userID, id int64) (InterconsultaRecord, error) {
	var out InterconsultaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[InterconsultaRecord](txCtx,
			`update salud.interconsultas set especialista_id = ?, estado = 'aceptada', aceptada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, solicitante_id, especialista_id, especialidad, prioridad, estado, motivo, respuesta, aceptada_en, respondida_en, coalesce(created_at, now()) as created_at`,
			userID, tenantID, id,
		)
		return qerr
	})
	return out, err
}

func RespondInterconsulta(ctx context.Context, tenantID, userID, id int64, respuesta string) (InterconsultaRecord, error) {
	var out InterconsultaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[InterconsultaRecord](txCtx,
			`update salud.interconsultas set especialista_id = coalesce(especialista_id, ?), estado = 'respondida', respuesta = ?, respondida_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, solicitante_id, especialista_id, especialidad, prioridad, estado, motivo, respuesta, aceptada_en, respondida_en, coalesce(created_at, now()) as created_at`,
			userID, strings.TrimSpace(respuesta), tenantID, id,
		)
		return qerr
	})
	return out, err
}

func StoreUrgenciasObservacion(ctx context.Context, tenantID, userID, episodioID int64) (UrgenciasEpisode, error) {
	var out UrgenciasEpisode
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[UrgenciasEpisode](txCtx,
			`update public.urgencias_episodios set estado = 'observacion', atendido_por = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, prioridad, estado, motivo, disposicion, coalesce(created_at, now()) as created_at`,
			userID, tenantID, episodioID,
		)
		return qerr
	})
	return out, err
}

func ResolveUrgenciasEpisodio(ctx context.Context, tenantID, userID, episodioID int64, disposicion string) (UrgenciasEpisode, error) {
	var out UrgenciasEpisode
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[UrgenciasEpisode](txCtx,
			`update public.urgencias_episodios set estado = 'resuelto', atendido_por = ?, disposicion = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, prioridad, estado, motivo, disposicion, coalesce(created_at, now()) as created_at`,
			userID, strings.TrimSpace(disposicion), tenantID, episodioID,
		)
		return qerr
	})
	return out, err
}

func ListQuirofanoCasos(ctx context.Context, tenantID int64, limit int) ([]QuirofanoCasoRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[QuirofanoCasoRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, solicitado_por, sala, procedimiento, estado, programado_en, nota_postoperatoria, coalesce(created_at, now()) as created_at
		 from public.quirofano_casos where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateQuirofanoCaso(ctx context.Context, tenantID, userID, pacienteID int64, sala, procedimiento string) (QuirofanoCasoRecord, error) {
	var out QuirofanoCasoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[QuirofanoCasoRecord](txCtx,
			`insert into public.quirofano_casos
			 (tenant_id, paciente_id, solicitado_por, sala, procedimiento, estado, programado_en, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'programado', now(), now(), now())
			 returning id, tenant_id, paciente_id, solicitado_por, sala, procedimiento, estado, programado_en, nota_postoperatoria, coalesce(created_at, now()) as created_at`,
			tenantID, pacienteID, userID, nullableStr(sala), strings.TrimSpace(procedimiento),
		)
		return qerr
	})
	return out, err
}

func UpdateQuirofanoCaso(ctx context.Context, tenantID, casoID int64, estado, notaPostop string) (QuirofanoCasoRecord, error) {
	if strings.TrimSpace(estado) == "" {
		estado = "finalizado"
	}
	var out QuirofanoCasoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[QuirofanoCasoRecord](txCtx,
			`update public.quirofano_casos set estado = ?, nota_postoperatoria = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, solicitado_por, sala, procedimiento, estado, programado_en, nota_postoperatoria, coalesce(created_at, now()) as created_at`,
			strings.TrimSpace(estado), nullableStr(notaPostop), tenantID, casoID,
		)
		return qerr
	})
	return out, err
}
