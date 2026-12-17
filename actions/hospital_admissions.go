package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

type HospitalRoom struct {
	ID                  int64     `json:"id" db:"id"`
	TenantID            int64     `json:"tenant_id" db:"tenant_id"`
	Codigo              string    `json:"codigo" db:"codigo"`
	Nombre              string    `json:"nombre" db:"nombre"`
	PisoArea            string    `json:"piso_area" db:"piso_area"`
	Tipo                string    `json:"tipo" db:"tipo"`
	CapacidadCamas      int       `json:"capacidad_camas" db:"capacidad_camas"`
	PrecioHabitacionDia float64   `json:"precio_habitacion_dia" db:"precio_habitacion_dia"`
	PrecioCamaDia       float64   `json:"precio_cama_dia" db:"precio_cama_dia"`
	Activo              bool      `json:"activo" db:"activo"`
	CamasAsignadas      int       `json:"camas_asignadas" db:"camas_asignadas"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
}

type CreateHospitalRoomInput struct {
	TenantID            int64
	Codigo              string
	Nombre              string
	PisoArea            string
	Tipo                string
	CapacidadCamas      int
	PrecioHabitacionDia float64
	PrecioCamaDia       float64
}

type HospitalEquipment struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	Codigo     string    `json:"codigo" db:"codigo"`
	Nombre     string    `json:"nombre" db:"nombre"`
	Categoria  string    `json:"categoria" db:"categoria"`
	PrecioHora float64   `json:"precio_hora" db:"precio_hora"`
	PrecioDia  float64   `json:"precio_dia" db:"precio_dia"`
	Estado     string    `json:"estado" db:"estado"`
	Activo     bool      `json:"activo" db:"activo"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type CreateHospitalEquipmentInput struct {
	TenantID   int64
	Codigo     string
	Nombre     string
	Categoria  string
	PrecioHora float64
	PrecioDia  float64
}

type AdmissionScheduleItem struct {
	ID                 int64     `json:"id" db:"id"`
	TenantID           int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID         int64     `json:"paciente_id" db:"paciente_id"`
	MedicoUserID       *int64    `json:"medico_user_id" db:"medico_user_id"`
	RoomID             *int64    `json:"room_id" db:"room_id"`
	CamaID             *int64    `json:"cama_id" db:"cama_id"`
	AdmisionID         *int64    `json:"admision_id" db:"admision_id"`
	TipoIngreso        string    `json:"tipo_ingreso" db:"tipo_ingreso"`
	FechaProgramada    time.Time `json:"fecha_programada" db:"fecha_programada"`
	DiagnosticoIngreso string    `json:"diagnostico_ingreso" db:"diagnostico_ingreso"`
	NotasEnfermeria    *string   `json:"notas_enfermeria" db:"notas_enfermeria"`
	Estado             string    `json:"estado" db:"estado"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

type CreateAdmissionScheduleInput struct {
	TenantID           int64
	PacienteID         int64
	MedicoUserID       *int64
	CreatedByUserID    *int64
	RoomID             *int64
	CamaID             *int64
	TipoIngreso        string
	FechaProgramada    time.Time
	DiagnosticoIngreso string
	NotasEnfermeria    string
}

type EquipmentUsageItem struct {
	ID              int64      `json:"id" db:"id"`
	TenantID        int64      `json:"tenant_id" db:"tenant_id"`
	AdmisionID      int64      `json:"admision_id" db:"admision_id"`
	PacienteID      int64      `json:"paciente_id" db:"paciente_id"`
	EquipmentID     int64      `json:"equipment_id" db:"equipment_id"`
	EquipmentNombre string     `json:"equipment_nombre" db:"equipment_nombre"`
	UnidadCobro     string     `json:"unidad_cobro" db:"unidad_cobro"`
	Cantidad        float64    `json:"cantidad" db:"cantidad"`
	TarifaUnitaria  float64    `json:"tarifa_unitaria" db:"tarifa_unitaria"`
	ImporteTotal    float64    `json:"importe_total" db:"importe_total"`
	IniciadoEn      time.Time  `json:"iniciado_en" db:"iniciado_en"`
	FinalizadoEn    *time.Time `json:"finalizado_en" db:"finalizado_en"`
	Notas           *string    `json:"notas" db:"notas"`
	CargadoEnCuenta bool       `json:"cargado_en_cuenta" db:"cargado_en_cuenta"`
}

var allowedRoomTypes = map[string]bool{
	"individual":            true,
	"suite":                 true,
	"compartida":            true,
	"uci":                   true,
	"urgencias_observacion": true,
}

func CreateHospitalRoom(ctx context.Context, in CreateHospitalRoomInput) (HospitalRoom, error) {
	if in.TenantID <= 0 {
		return HospitalRoom{}, errors.New("tenant_id obligatorio")
	}
	codigo := strings.ToUpper(strings.TrimSpace(in.Codigo))
	nombre := strings.TrimSpace(in.Nombre)
	if codigo == "" || nombre == "" {
		return HospitalRoom{}, errors.New("código y nombre de habitación son obligatorios")
	}
	tipo := strings.ToLower(strings.TrimSpace(in.Tipo))
	if !allowedRoomTypes[tipo] {
		tipo = "individual"
	}
	capCamas := in.CapacidadCamas
	if capCamas <= 0 {
		if tipo == "compartida" {
			capCamas = 2
		} else {
			capCamas = 1
		}
	}
	if tipo == "individual" || tipo == "suite" {
		capCamas = 1
	}
	if !validRate(in.PrecioHabitacionDia) || !validRate(in.PrecioCamaDia) {
		return HospitalRoom{}, errors.New("los precios por día deben ser números válidos y no negativos")
	}
	piso := strings.TrimSpace(in.PisoArea)
	if piso == "" {
		piso = "Hospitalización"
	}
	now := time.Now().UTC()
	rec, err := db.SelectOne[HospitalRoom](ctx,
		`insert into public.hospital_rooms
		 (tenant_id, codigo, nombre, piso_area, tipo, capacidad_camas, precio_habitacion_dia, precio_cama_dia, activo, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, true, ?, ?)
		 returning id, tenant_id, codigo, nombre, piso_area, tipo, capacidad_camas,
		           precio_habitacion_dia::float8 as precio_habitacion_dia,
		           precio_cama_dia::float8 as precio_cama_dia,
		           activo, 0::int as camas_asignadas, created_at`,
		in.TenantID, codigo, nombre, piso, tipo, capCamas, in.PrecioHabitacionDia, in.PrecioCamaDia, now, now,
	)
	if err != nil {
		return HospitalRoom{}, err
	}
	_ = security.RecordAudit(ctx, "hospital.room_created", "public.hospital_rooms", rec.ID, map[string]any{
		"codigo":          rec.Codigo,
		"tipo":            rec.Tipo,
		"capacidad_camas": rec.CapacidadCamas,
	})
	return rec, nil
}

func ListHospitalRooms(ctx context.Context, tenantID int64) ([]HospitalRoom, error) {
	// hospital_camas tiene RLS forzado: el conteo de camas corre dentro de la transacción del tenant.
	return legacy.SelectInTenant[HospitalRoom](ctx, tenantID,
		`select r.id, r.tenant_id, r.codigo, r.nombre, r.piso_area, r.tipo, r.capacidad_camas,
		        r.precio_habitacion_dia::float8 as precio_habitacion_dia,
		        r.precio_cama_dia::float8 as precio_cama_dia,
		        r.activo,
		        coalesce((select count(*)::int from public.hospital_camas c where c.tenant_id = r.tenant_id and c.room_id = r.id), 0) as camas_asignadas,
		        r.created_at
		 from public.hospital_rooms r
		 where r.tenant_id = ?
		 order by r.piso_area asc, r.codigo asc`,
		tenantID,
	)
}

func LinkBedToRoom(ctx context.Context, tenantID, bedID, roomID int64, precioDia float64) error {
	if roomID <= 0 {
		return nil
	}
	return legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		return linkBedToRoomTx(txCtx, tenantID, bedID, roomID, precioDia)
	})
}

func linkBedToRoomTx(ctx context.Context, tenantID, bedID, roomID int64, precioDia float64) error {
	room, err := db.SelectOne[HospitalRoom](ctx,
		`select r.id, r.tenant_id, r.codigo, r.nombre, r.piso_area, r.tipo, r.capacidad_camas,
		        r.precio_habitacion_dia::float8 as precio_habitacion_dia,
		        r.precio_cama_dia::float8 as precio_cama_dia,
		        r.activo,
		        coalesce((select count(*)::int from public.hospital_camas c where c.tenant_id = r.tenant_id and c.room_id = r.id), 0) as camas_asignadas,
		        r.created_at
		 from public.hospital_rooms r
		 where r.tenant_id = ? and r.id = ? limit 1
		 for update of r`,
		tenantID, roomID,
	)
	if err != nil {
		return errors.New("habitación no encontrada")
	}
	// Count again now that the room row is locked; the count above used the statement snapshot.
	type countRow struct {
		C int `db:"c"`
	}
	if cnt, cerr := db.SelectOne[countRow](ctx,
		`select count(*)::int as c from public.hospital_camas where tenant_id = ? and room_id = ? and id <> ?`,
		tenantID, roomID, bedID,
	); cerr == nil {
		room.CamasAsignadas = cnt.C
	} else {
		return cerr
	}
	if room.CamasAsignadas >= room.CapacidadCamas {
		return fmt.Errorf("la habitación %s alcanzó su capacidad máxima (%d cama(s))", room.Codigo, room.CapacidadCamas)
	}
	if precioDia <= 0 {
		precioDia = room.PrecioCamaDia
	}
	_, err = db.Exec(ctx,
		`update public.hospital_camas set room_id = ?, precio_dia = ? where tenant_id = ? and id = ?`,
		roomID, precioDia, tenantID, bedID,
	)
	return err
}

// CreateHospitalBedInput describes a new bed with its type, optional room and daily rate.
type CreateHospitalBedInput struct {
	Area      string
	Codigo    string
	TipoCama  string
	RoomID    int64
	PrecioDia float64
}

// CreateHospitalBed creates a bed, sets its type and links it to its room (or stores its daily rate)
// in one tenant transaction, so a full room or a bad rate leaves no half-configured bed behind.
func CreateHospitalBed(ctx context.Context, tenantID int64, in CreateHospitalBedInput) (legacy.HospitalBed, error) {
	if in.PrecioDia < 0 || math.IsNaN(in.PrecioDia) || math.IsInf(in.PrecioDia, 0) {
		return legacy.HospitalBed{}, errors.New("la tarifa diaria de la cama no es válida")
	}
	precio := math.Round(in.PrecioDia*100) / 100
	var bed legacy.HospitalBed
	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		bed, err = legacy.InsertHospitalBed(txCtx, tenantID, legacy.CreateHospitalBedInput{Area: in.Area, Codigo: in.Codigo})
		if err != nil {
			return err
		}
		if err := legacy.SetBedTipoCamaTx(txCtx, tenantID, bed.ID, in.TipoCama); err != nil {
			return err
		}
		if in.RoomID > 0 {
			return linkBedToRoomTx(txCtx, tenantID, bed.ID, in.RoomID, precio)
		}
		if precio > 0 {
			_, err = db.Exec(txCtx,
				`update public.hospital_camas set precio_dia = ?, updated_at = now() where tenant_id = ? and id = ?`,
				precio, tenantID, bed.ID,
			)
		}
		return err
	})
	return bed, err
}

// SetBedDailyPrice guarda la tarifa diaria de una cama que no está ligada a una habitación.
func SetBedDailyPrice(ctx context.Context, tenantID, bedID int64, precioDia float64) error {
	if precioDia < 0 || math.IsNaN(precioDia) || math.IsInf(precioDia, 0) {
		return errors.New("la tarifa diaria de la cama no es válida")
	}
	return legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.hospital_camas set precio_dia = ?, updated_at = now() where tenant_id = ? and id = ?`,
			math.Round(precioDia*100)/100, tenantID, bedID,
		)
		return err
	})
}

func CreateHospitalEquipment(ctx context.Context, in CreateHospitalEquipmentInput) (HospitalEquipment, error) {
	if in.TenantID <= 0 {
		return HospitalEquipment{}, errors.New("tenant_id obligatorio")
	}
	codigo := strings.ToUpper(strings.TrimSpace(in.Codigo))
	nombre := strings.TrimSpace(in.Nombre)
	if codigo == "" || nombre == "" {
		return HospitalEquipment{}, errors.New("código y nombre del equipo médico son obligatorios")
	}
	if !validRate(in.PrecioHora) || !validRate(in.PrecioDia) {
		return HospitalEquipment{}, errors.New("las tarifas del equipo deben ser números válidos y no negativos")
	}
	cat := strings.ToLower(strings.TrimSpace(in.Categoria))
	if cat == "" {
		cat = "monitoreo"
	}
	now := time.Now().UTC()
	rec, err := db.SelectOne[HospitalEquipment](ctx,
		`insert into public.hospital_equipment
		 (tenant_id, codigo, nombre, categoria, precio_hora, precio_dia, estado, activo, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, 'disponible', true, ?, ?)
		 returning id, tenant_id, codigo, nombre, categoria,
		           precio_hora::float8 as precio_hora, precio_dia::float8 as precio_dia,
		           estado, activo, created_at`,
		in.TenantID, codigo, nombre, cat, in.PrecioHora, in.PrecioDia, now, now,
	)
	if err != nil {
		return HospitalEquipment{}, err
	}
	_ = security.RecordAudit(ctx, "hospital.equipment_created", "public.hospital_equipment", rec.ID, map[string]any{
		"codigo": rec.Codigo,
		"nombre": rec.Nombre,
	})
	return rec, nil
}

func ListHospitalEquipment(ctx context.Context, tenantID int64) ([]HospitalEquipment, error) {
	return db.Select[HospitalEquipment](ctx,
		`select id, tenant_id, codigo, nombre, categoria,
		        precio_hora::float8 as precio_hora, precio_dia::float8 as precio_dia,
		        estado, activo, created_at
		 from public.hospital_equipment
		 where tenant_id = ?
		 order by activo desc, nombre asc`,
		tenantID,
	)
}

func CreateAdmissionSchedule(ctx context.Context, in CreateAdmissionScheduleInput) (AdmissionScheduleItem, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 {
		return AdmissionScheduleItem{}, errors.New("selecciona un paciente válido")
	}
	diag := strings.TrimSpace(in.DiagnosticoIngreso)
	if diag == "" {
		return AdmissionScheduleItem{}, errors.New("el diagnóstico o motivo de ingreso es obligatorio")
	}
	tipo := strings.ToLower(strings.TrimSpace(in.TipoIngreso))
	if tipo != "programado" && tipo != "imprevisto" && tipo != "urgencias" {
		tipo = "programado"
	}
	if _, err := legacy.GetPatientDetail(ctx, in.TenantID, in.PacienteID); err != nil {
		if db.IsNotFound(err) {
			return AdmissionScheduleItem{}, errors.New("el paciente no pertenece a esta clínica")
		}
		return AdmissionScheduleItem{}, err
	}
	fecha := in.FechaProgramada
	if fecha.IsZero() {
		fecha = time.Now().UTC()
	}
	now := time.Now().UTC()
	rec, err := db.SelectOne[AdmissionScheduleItem](ctx,
		`insert into public.hospital_admission_schedules
		 (tenant_id, paciente_id, medico_user_id, created_by_user_id, room_id, cama_id, tipo_ingreso,
		  fecha_programada, diagnostico_ingreso, notas_enfermeria, estado, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'programada', ?, ?)
		 returning id, tenant_id, paciente_id, medico_user_id, room_id, cama_id, admision_id,
		           tipo_ingreso, fecha_programada, diagnostico_ingreso, notas_enfermeria, estado, created_at`,
		in.TenantID, in.PacienteID, in.MedicoUserID, in.CreatedByUserID, in.RoomID, in.CamaID, tipo,
		fecha.UTC(), diag, nullIfEmpty(in.NotasEnfermeria), now, now,
	)
	if err != nil {
		return AdmissionScheduleItem{}, err
	}
	_ = security.RecordAudit(ctx, "hospital.admission_scheduled", "public.hospital_admission_schedules", rec.ID, map[string]any{
		"paciente_id":  rec.PacienteID,
		"tipo_ingreso": rec.TipoIngreso,
	})
	return rec, nil
}

func ListAdmissionSchedules(ctx context.Context, tenantID int64, limit int) ([]AdmissionScheduleItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return db.Select[AdmissionScheduleItem](ctx,
		`select id, tenant_id, paciente_id, medico_user_id, room_id, cama_id, admision_id,
		        tipo_ingreso, fecha_programada, diagnostico_ingreso, notas_enfermeria, estado, created_at
		 from public.hospital_admission_schedules
		 where tenant_id = ?
		 order by case when estado = 'programada' then 0 else 1 end, fecha_programada asc
		 limit ?`,
		tenantID, limit,
	)
}

// ConfirmScheduledAdmission lets nursing confirm arrival (using the reserved bed or assigning any available bed on arrival),
// opens the active hospital admission, and automatically charges Day 1 of room/bed tariff to the patient's hospital account.
func ConfirmScheduledAdmission(ctx context.Context, tenantID, userID, scheduleID, overrideCamaID int64) (legacy.HospitalAdmission, error) {
	sched, err := db.SelectOne[AdmissionScheduleItem](ctx,
		`select id, tenant_id, paciente_id, medico_user_id, room_id, cama_id, admision_id,
		        tipo_ingreso, fecha_programada, diagnostico_ingreso, notas_enfermeria, estado, created_at
		 from public.hospital_admission_schedules
		 where tenant_id = ? and id = ? limit 1`,
		tenantID, scheduleID,
	)
	if err != nil {
		return legacy.HospitalAdmission{}, errors.New("ingreso programado no encontrado")
	}
	if sched.Estado != "programada" {
		return legacy.HospitalAdmission{}, errors.New("este ingreso ya fue procesado o cancelado")
	}

	camaID := overrideCamaID
	if camaID <= 0 && sched.CamaID != nil {
		camaID = *sched.CamaID
	}
	if camaID <= 0 {
		return legacy.HospitalAdmission{}, errors.New("asigna una cama disponible para confirmar el ingreso del paciente")
	}

	// Reclama el ingreso programado de forma atómica para que dos confirmaciones (o una
	// confirmación y una cancelación) simultáneas no abran dos admisiones.
	claimed, err := db.Exec(ctx,
		`update public.hospital_admission_schedules
		 set estado = 'ingresada', cama_id = ?, updated_at = now()
		 where tenant_id = ? and id = ? and estado = 'programada'`,
		camaID, tenantID, scheduleID,
	)
	if err != nil {
		return legacy.HospitalAdmission{}, err
	}
	if n, _ := claimed.RowsAffected(); n == 0 {
		return legacy.HospitalAdmission{}, errors.New("este ingreso ya fue procesado o cancelado")
	}

	adm, err := legacy.AdmitHospitalPatient(ctx, tenantID, legacy.CreateHospitalAdmissionInput{
		PacienteID: sched.PacienteID,
		CamaID:     camaID,
	})
	if err != nil {
		// Devuelve el ingreso a programado para que pueda intentarse de nuevo.
		_, _ = db.Exec(ctx,
			`update public.hospital_admission_schedules
			 set estado = 'programada', cama_id = ?, updated_at = now()
			 where tenant_id = ? and id = ? and estado = 'ingresada' and admision_id is null`,
			sched.CamaID, tenantID, scheduleID,
		)
		return legacy.HospitalAdmission{}, err
	}

	if _, err := db.Exec(ctx,
		`update public.hospital_admission_schedules
		 set admision_id = ?, updated_at = now()
		 where tenant_id = ? and id = ?`,
		adm.ID, tenantID, scheduleID,
	); err != nil {
		slog.ErrorContext(ctx, "no se pudo enlazar la admisión al ingreso programado", "schedule_id", scheduleID, "admision_id", adm.ID, "error", err)
	}

	// Automatically charge Day 1 room + bed tariff when configured
	audit := map[string]any{
		"admision_id": adm.ID,
		"cama_id":     camaID,
	}
	if chargeErr := ChargeRoomAndBedDayToAccount(ctx, tenantID, userID, adm.ID, sched.PacienteID, camaID); chargeErr != nil {
		slog.ErrorContext(ctx, "no se pudo cargar el día 1 de estancia", "admision_id", adm.ID, "error", chargeErr)
		audit["cargo_dia_1_error"] = chargeErr.Error()
		_ = security.RecordAudit(ctx, "hospital.scheduled_admission_confirmed", "public.hospital_admission_schedules", scheduleID, audit)
		return adm, fmt.Errorf("%w: %v", ErrDayOneChargeFailed, chargeErr)
	}

	_ = security.RecordAudit(ctx, "hospital.scheduled_admission_confirmed", "public.hospital_admission_schedules", scheduleID, audit)
	return adm, nil
}

// ErrDayOneChargeFailed means the admission was opened but the first day of stay could not be charged.
var ErrDayOneChargeFailed = errors.New("el ingreso quedó confirmado, pero no se pudo cargar el primer día de estancia a la cuenta")

func CancelAdmissionSchedule(ctx context.Context, tenantID, scheduleID int64) error {
	res, err := db.Exec(ctx,
		`update public.hospital_admission_schedules
		 set estado = 'cancelada', updated_at = now()
		 where tenant_id = ? and id = ? and estado = 'programada'`,
		tenantID, scheduleID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("no se pudo cancelar el ingreso programado")
	}
	return nil
}

func ChargeRoomAndBedDayToAccount(ctx context.Context, tenantID, userID, admisionID, pacienteID, camaID int64) error {
	type bedTariff struct {
		Codigo         string   `db:"codigo"`
		PrecioDia      float64  `db:"precio_dia"`
		RoomCodigo     *string  `db:"room_codigo"`
		RoomTipo       *string  `db:"room_tipo"`
		PrecioHabDia   *float64 `db:"precio_habitacion_dia"`
		PrecioCamaRoom *float64 `db:"precio_cama_dia"`
	}
	var bt bedTariff
	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		bt, qerr = db.SelectOne[bedTariff](txCtx,
			`select c.codigo, coalesce(c.precio_dia, 0)::float8 as precio_dia,
		        r.codigo as room_codigo, r.tipo as room_tipo,
		        r.precio_habitacion_dia::float8 as precio_habitacion_dia,
		        r.precio_cama_dia::float8 as precio_cama_dia
		 from public.hospital_camas c
		 left join public.hospital_rooms r on r.id = c.room_id and r.tenant_id = c.tenant_id
		 where c.tenant_id = ? and c.id = ? limit 1`,
			tenantID, camaID,
		)
		return qerr
	})
	if err != nil {
		return err
	}
	total := bt.PrecioDia
	if total <= 0 && bt.PrecioCamaRoom != nil && *bt.PrecioCamaRoom > 0 {
		total = *bt.PrecioCamaRoom
	}
	if bt.PrecioHabDia != nil && *bt.PrecioHabDia > 0 {
		total += *bt.PrecioHabDia
	}
	if total <= 0 {
		return nil
	}
	concepto := fmt.Sprintf("Estancia día 1 — Cama %s", bt.Codigo)
	if bt.RoomCodigo != nil && *bt.RoomCodigo != "" {
		concepto = fmt.Sprintf("Estancia día 1 — Hab. %s (%s) / Cama %s", *bt.RoomCodigo, derefStr(bt.RoomTipo), bt.Codigo)
	}
	admID := admisionID
	_, _, err = legacy.StoreCuentaCargo(ctx, tenantID, userID, pacienteID, &admID, "hospitalizacion", concepto, math.Round(total*100)/100)
	return err
}

// ErrEquipmentChargeFailed means the equipment use was not saved because its charge could not be
// posted to the patient's account.
var ErrEquipmentChargeFailed = errors.New("no se registró el uso de equipo porque no se pudo cargar a la cuenta del paciente; intenta de nuevo")

func RecordAdmissionEquipmentUsage(ctx context.Context, tenantID, userID, admisionID, pacienteID, equipmentID int64, unidad string, cantidad float64, notas string) (EquipmentUsageItem, error) {
	if tenantID <= 0 || admisionID <= 0 || equipmentID <= 0 {
		return EquipmentUsageItem{}, errors.New("admisión y equipo médico son obligatorios")
	}
	if cantidad <= 0 {
		cantidad = 1
	}
	// El paciente al que se cobra sale siempre de la admisión, nunca del formulario.
	adm, err := legacy.GetHospitalAdmission(ctx, tenantID, admisionID)
	if err != nil {
		if db.IsNotFound(err) {
			return EquipmentUsageItem{}, errors.New("admisión no encontrada")
		}
		return EquipmentUsageItem{}, err
	}
	if adm.Estado == "alta" || adm.AltaEn != nil {
		return EquipmentUsageItem{}, errors.New("la admisión ya fue dada de alta")
	}
	if pacienteID > 0 && pacienteID != adm.PacienteID {
		return EquipmentUsageItem{}, errors.New("el paciente no corresponde a la admisión")
	}
	pacienteID = adm.PacienteID
	unidad = strings.ToLower(strings.TrimSpace(unidad))
	if unidad != "hora" && unidad != "dia" {
		unidad = "dia"
	}

	eq, err := db.SelectOne[HospitalEquipment](ctx,
		`select id, tenant_id, codigo, nombre, categoria,
		        precio_hora::float8 as precio_hora, precio_dia::float8 as precio_dia,
		        estado, activo, created_at
		 from public.hospital_equipment
		 where tenant_id = ? and id = ? limit 1`,
		tenantID, equipmentID,
	)
	if err != nil {
		return EquipmentUsageItem{}, errors.New("equipo médico no encontrado")
	}
	tarifa := eq.PrecioDia
	if unidad == "hora" {
		tarifa = eq.PrecioHora
	}
	total := math.Round(tarifa*cantidad*100) / 100
	now := time.Now().UTC()

	var regBy *int64
	if userID > 0 {
		u := userID
		regBy = &u
	}

	// El uso, su cargo en la cuenta y la marca de cargado se guardan en una sola transacción:
	// si el cargo falla no queda ni el uso ni el cargo, y el personal puede volver a registrarlo.
	var rec EquipmentUsageItem
	err = legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		rec, err = db.SelectOne[EquipmentUsageItem](txCtx,
			`insert into public.hospital_admission_equipment_usages
			 (tenant_id, admision_id, paciente_id, equipment_id, registrado_por, unidad_cobro, cantidad,
			  tarifa_unitaria, importe_total, iniciado_en, notas, cargado_en_cuenta, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			 returning id, tenant_id, admision_id, paciente_id, equipment_id, ?::text as equipment_nombre,
			           unidad_cobro, cantidad::float8 as cantidad, tarifa_unitaria::float8 as tarifa_unitaria,
			           importe_total::float8 as importe_total, iniciado_en, finalizado_en, notas, cargado_en_cuenta`,
			tenantID, admisionID, pacienteID, equipmentID, regBy, unidad, cantidad,
			tarifa, total, now, nullIfEmpty(notas), total > 0, now, now, eq.Nombre,
		)
		if err != nil {
			return err
		}
		if total <= 0 {
			return nil
		}
		admID := admisionID
		concepto := fmt.Sprintf("Uso de equipo %s (%s) · %.1f %s(s)", eq.Nombre, eq.Codigo, cantidad, unidad)
		if _, _, err := legacy.StoreCuentaCargoTx(txCtx, tenantID, userID, pacienteID, &admID, "equipos_medicos", concepto, total); err != nil {
			slog.ErrorContext(ctx, "no se pudo cargar el uso de equipo a la cuenta", "admision_id", admisionID, "error", err)
			return ErrEquipmentChargeFailed
		}
		return nil
	})
	if err != nil {
		return EquipmentUsageItem{}, err
	}
	_ = security.RecordAudit(ctx, "hospital.equipment_usage_recorded", "public.hospital_admission_equipment_usages", rec.ID, map[string]any{
		"admision_id": admisionID,
		"equipment":   eq.Codigo,
		"importe":     total,
	})
	return rec, nil
}

func ListTenantEquipmentUsages(ctx context.Context, tenantID int64, limit int) ([]EquipmentUsageItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	return db.Select[EquipmentUsageItem](ctx,
		`select u.id, u.tenant_id, u.admision_id, u.paciente_id, u.equipment_id,
		        coalesce(e.nombre, 'Equipo #' || u.equipment_id::text) as equipment_nombre,
		        u.unidad_cobro, u.cantidad::float8 as cantidad, u.tarifa_unitaria::float8 as tarifa_unitaria,
		        u.importe_total::float8 as importe_total, u.iniciado_en, u.finalizado_en, u.notas, u.cargado_en_cuenta
		 from public.hospital_admission_equipment_usages u
		 left join public.hospital_equipment e on e.id = u.equipment_id
		 where u.tenant_id = ?
		 order by u.iniciado_en desc
		 limit ?`,
		tenantID, limit,
	)
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
