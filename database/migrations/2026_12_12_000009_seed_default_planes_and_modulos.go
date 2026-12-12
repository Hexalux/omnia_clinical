package migrations

import (
	"context"

	"go.laravel.com/db"
)

func seedDefaultPlanesAndModulos(ctx context.Context) error {
	// Only run when PostgreSQL legacy schema tables exist (skips cleanly in minimal test schemas).
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.modulo_plan')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	modulos := []struct {
		slug string
		name string
	}{
		{"salud", "Expediente Clínico"},
		{"agenda", "Agenda Médica"},
		{"farmacia", "Farmacia"},
		{"facturacion", "Facturación"},
		{"rrhh", "Recursos Humanos"},
		{"nomina", "Nómina"},
		{"urgencias", "Urgencias"},
		{"hospitalizacion", "Hospitalización"},
		{"quirofanos", "Quirófanos"},
		{"diagnostico", "Laboratorio e Imagenología"},
		{"cuentas", "Caja y Cuentas"},
		{"gobierno", "Gobierno y Cumplimiento"},
		{"integracion", "Interoperabilidad"},
		{"respaldo", "Bóveda y Respaldo Anual"},
	}

	for _, m := range modulos {
		if _, err := db.Exec(ctx,
			`insert into public.modulos (slug, nombre, is_active, created_at, updated_at)
			 select ?, ?, true, now(), now()
			 where not exists (select 1 from public.modulos where slug = ?)`,
			m.slug, m.name, m.slug,
		); err != nil {
			return err
		}
	}

	intPtr := func(v int) *int { return &v }
	base := []string{"salud", "agenda", "cuentas"}
	integral := append(append([]string{}, base...), "farmacia", "facturacion", "integracion")
	clinica := append(append([]string{}, integral...), "diagnostico", "rrhh", "nomina", "respaldo")
	allSlugs := make([]string, 0, len(modulos))
	for _, m := range modulos {
		allSlugs = append(allSlugs, m.slug)
	}

	packages := []struct {
		slug        string
		nombre      string
		medicos     *int
		consultorio int
		usuarios    int
		descripcion string
		modulos     []string
	}{
		{
			slug:        "consultorio-esencial",
			nombre:      "Consultorio Esencial",
			medicos:     intPtr(1),
			consultorio: 1,
			usuarios:    1,
			descripcion: "Un médico, un consultorio, expediente clínico, agenda y caja.",
			modulos:     base,
		},
		{
			slug:        "consultorio-integral",
			nombre:      "Consultorio Integral",
			medicos:     intPtr(1),
			consultorio: 1,
			usuarios:    1,
			descripcion: "Un consultorio con expediente, agenda, caja, farmacia, facturación e interoperabilidad.",
			modulos:     integral,
		},
		{
			slug:        "clinica",
			nombre:      "Clínica",
			medicos:     nil,
			consultorio: 10,
			usuarios:    20,
			descripcion: "Diez consultorios con expediente, agenda, caja, farmacia, facturación, interoperabilidad, laboratorio e imagenología, RRHH, nómina y respaldo.",
			modulos:     clinica,
		},
		{
			slug:        "hospital-completo",
			nombre:      "Hospital Completo",
			medicos:     nil,
			consultorio: 20,
			usuarios:    50,
			descripcion: "Todos los módulos: expediente, agenda, farmacia, facturación, caja, RRHH, nómina, urgencias, hospitalización, quirófanos, diagnóstico, gobierno, interoperabilidad y respaldo.",
			modulos:     allSlugs,
		},
	}

	for _, pkg := range packages {
		if _, err := db.Exec(ctx,
			`insert into public.planes (slug, nombre, descripcion, precio, limite_medicos, limite_consultorios, limite_usuarios, is_active, created_at, updated_at)
			 select ?, ?, ?, null, ?, ?, ?, true, now(), now()
			 where not exists (select 1 from public.planes where slug = ?)`,
			pkg.slug, pkg.nombre, pkg.descripcion, pkg.medicos, pkg.consultorio, pkg.usuarios, pkg.slug,
		); err != nil {
			return err
		}
		if _, err := db.Exec(ctx,
			`update public.planes set descripcion = ?, updated_at = now() where slug = ? and (descripcion is null or descripcion = '')`,
			pkg.descripcion, pkg.slug,
		); err != nil {
			return err
		}

		for _, modSlug := range pkg.modulos {
			if _, err := db.Exec(ctx,
				`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
				 select p.id, m.id, now(), now()
				 from public.planes p
				 join public.modulos m on m.slug = ?
				 where p.slug = ?
				   and not exists (
				     select 1 from public.modulo_plan mp where mp.plan_id = p.id and mp.modulo_id = m.id
				   )`,
				modSlug, pkg.slug,
			); err != nil {
				return err
			}
		}
	}

	return nil
}
