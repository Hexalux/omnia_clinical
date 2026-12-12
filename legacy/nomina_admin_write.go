package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

var ErrCorridaAlreadyApproved = errors.New("la corrida de nómina ya fue aprobada o cerrada")

type CreateNominaPeriodoInput struct {
	Inicio    string `json:"inicio"`
	Fin       string `json:"fin"`
	FechaPago string `json:"fecha_pago"`
}

type CreateNominaCorridaInput struct {
	PeriodoID int64 `json:"periodo_id"`
}

type CreateAdminPlanInput struct {
	Nombre               string  `json:"nombre"`
	Slug                 string  `json:"slug"`
	Descripcion          string  `json:"descripcion,omitempty"`
	Precio               float64 `json:"precio"`
	LimiteUsuarios       int     `json:"limite_usuarios"`
	LimiteMedicos        *int    `json:"limite_medicos,omitempty"`
	LimiteConsultorios   *int    `json:"limite_consultorios,omitempty"`
	LimiteCamas          *int    `json:"limite_camas,omitempty"`
	LimiteCamasUrgencias *int    `json:"limite_camas_urgencias,omitempty"`
	LimiteQuirofanos     *int    `json:"limite_quirofanos,omitempty"`
	DeploymentMode       string  `json:"deployment_mode,omitempty"`
	ModuloIDs            []int64 `json:"modulo_ids,omitempty"`
}

type CreateAdminSuscripcionInput struct {
	TenantID             int64   `json:"tenant_id"`
	PlanID               int64   `json:"plan_id"`
	Ciclo                string  `json:"ciclo"` // mensual, anual
	FechaInicio          string  `json:"fecha_inicio"`
	FechaFin             string  `json:"fecha_fin"`
	PrecioPactado        float64 `json:"precio_pactado"`
	Moneda               string  `json:"moneda,omitempty"`
	RenovacionAutomatica bool    `json:"renovacion_automatica"`
}

type CreateAdminLicenciaInput struct {
	TenantID       int64  `json:"tenant_id"`
	ModuloID       int64  `json:"modulo_id"`
	FechaInicio    string `json:"fecha_inicio"`
	FechaFin       string `json:"fecha_fin"`
	LimiteUsuarios *int   `json:"limite_usuarios,omitempty"`
}

func CreateNominaPeriodo(ctx context.Context, tenantID int64, in CreateNominaPeriodoInput) (NominaPeriodo, error) {
	var out NominaPeriodo
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[NominaPeriodo](txCtx,
			`insert into public.nomina_periodos (tenant_id, inicio, fin, fecha_pago, estado, created_at, updated_at)
			 values (?, ?::date, ?::date, ?::date, 'abierto', now(), now())
			 returning id, tenant_id, inicio::text as inicio, fin::text as fin, fecha_pago::text as fecha_pago, estado`,
			tenantID, in.Inicio, in.Fin, in.FechaPago,
		)
		return qerr
	})
	return out, err
}

func CreateNominaCorrida(ctx context.Context, tenantID int64, in CreateNominaCorridaInput) (NominaCorrida, error) {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s", tenantID, in.PeriodoID, time.Now().UTC().Format(time.RFC3339Nano))))
	h := hex.EncodeToString(sum[:])

	var out NominaCorrida
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[NominaCorrida](txCtx,
			`insert into public.nomina_corridas (tenant_id, periodo_id, estado, entrada_hash, created_at, updated_at)
			 values (?, ?, 'borrador', ?, now(), now())
			 returning id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, created_at`,
			tenantID, in.PeriodoID, h,
		)
		return qerr
	})
	return out, err
}

func ApproveNominaCorrida(ctx context.Context, tenantID, corridaID, userID int64) (NominaCorrida, error) {
	var out NominaCorrida
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[NominaCorrida](txCtx,
			`select id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, created_at
			 from public.nomina_corridas where tenant_id = ? and id = ? for update`,
			tenantID, corridaID,
		)
		if err != nil {
			return err
		}
		if cur.Estado == "aprobada" || cur.Estado == "cerrada" {
			return ErrCorridaAlreadyApproved
		}
		out, err = db.SelectOne[NominaCorrida](txCtx,
			`update public.nomina_corridas
			 set estado = 'aprobada', aprobada_por = ?, aprobada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, periodo_id, estado, entrada_hash, aprobada_en, cerrada_en, created_at`,
			userID, tenantID, corridaID,
		)
		return err
	})
	return out, err
}

func CreateAdminPlan(ctx context.Context, in CreateAdminPlanInput) (AdminPlan, error) {
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	mode := strings.ToLower(strings.TrimSpace(in.DeploymentMode))
	if mode != "on_premise" {
		mode = "saas"
	}
	plan, err := db.SelectOne[AdminPlan](Conn(ctx),
		`insert into public.planes
		 (nombre, slug, descripcion, precio, limite_usuarios, limite_medicos, limite_consultorios,
		  limite_camas, limite_camas_urgencias, limite_quirofanos, deployment_mode, is_active, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, true, now(), now())
		 returning id, nombre, slug, descripcion, coalesce(precio,0)::float8 as precio, coalesce(limite_usuarios,0) as limite_usuarios,
		           limite_medicos, limite_consultorios, limite_camas, limite_camas_urgencias, limite_quirofanos,
		           coalesce(deployment_mode,'saas') as deployment_mode, coalesce(is_active,false) as is_active`,
		strings.TrimSpace(in.Nombre), slug, nullableStr(in.Descripcion), roundCents(in.Precio),
		in.LimiteUsuarios, in.LimiteMedicos, in.LimiteConsultorios,
		in.LimiteCamas, in.LimiteCamasUrgencias, in.LimiteQuirofanos, mode,
	)
	if err != nil {
		return plan, err
	}
	for _, mid := range in.ModuloIDs {
		if mid <= 0 {
			continue
		}
		_, _ = db.Exec(Conn(ctx),
			`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
			 select ?, ?, now(), now()
			 where not exists (select 1 from public.modulo_plan where plan_id = ? and modulo_id = ?)`,
			plan.ID, mid, plan.ID, mid,
		)
	}
	return plan, nil
}

func CreateAdminSuscripcion(ctx context.Context, userID int64, in CreateAdminSuscripcionInput) (AdminSuscripcion, error) {
	ciclo := strings.TrimSpace(in.Ciclo)
	if ciclo == "" {
		ciclo = "mensual"
	}
	moneda := strings.TrimSpace(in.Moneda)
	if moneda == "" {
		moneda = "MXN"
	}
	return db.SelectOne[AdminSuscripcion](Conn(ctx),
		`insert into public.suscripciones
		 (tenant_id, plan_id, estado, ciclo, fecha_inicio, fecha_fin, renovacion_automatica,
		  precio_lista, descuento, precio_pactado, moneda, estado_pago, creada_por, created_at, updated_at)
		 values (?, ?, 'activa', ?, ?::date, ?::date, ?, ?, 0, ?, ?, 'pagado', ?, now(), now())
		 returning id, tenant_id, plan_id, estado, ciclo, fecha_inicio::text as fecha_inicio, fecha_fin::text as fecha_fin,
		           coalesce(precio_pactado,0)::float8 as precio_pactado, coalesce(moneda,'MXN') as moneda,
		           estado_pago, coalesce(renovacion_automatica,false) as renovacion_automatica`,
		in.TenantID, in.PlanID, ciclo, in.FechaInicio, in.FechaFin, in.RenovacionAutomatica,
		roundCents(in.PrecioPactado), roundCents(in.PrecioPactado), moneda, userID,
	)
}

func CreateAdminLicencia(ctx context.Context, in CreateAdminLicenciaInput) (AdminLicencia, error) {
	code := uuid.NewString()
	lim := 10
	if in.LimiteUsuarios != nil && *in.LimiteUsuarios > 0 {
		lim = *in.LimiteUsuarios
	}
	return db.SelectOne[AdminLicencia](Conn(ctx),
		`insert into public.licencias (codigo_licencia, tenant_id, modulo_id, fecha_inicio, fecha_fin, limite_usuarios, is_active, created_at, updated_at)
		 values (?::uuid, ?, ?, ?::date, ?::date, ?, true, now(), now())
		 returning id, codigo_licencia::text as codigo_licencia, tenant_id, modulo_id, fecha_inicio::text as fecha_inicio,
		           fecha_fin::text as fecha_fin, limite_usuarios, coalesce(is_active,false) as is_active`,
		code, in.TenantID, in.ModuloID, in.FechaInicio, in.FechaFin, lim,
	)
}
