package migrations

import (
	"context"

	"go.laravel.com/db"
)

func updateCommercialPlansPricingAndUnlimitedDoctors(ctx context.Context) error {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.planes')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	updates := []string{
		`update public.planes
		 set precio = 790.00,
		     limite_medicos = null,
		     limite_usuarios = 3,
		     limite_consultorios = 1,
		     limite_camas = 0,
		     limite_camas_urgencias = 0,
		     limite_quirofanos = 0,
		     descripcion = 'Hasta 3 usuarios activos, médicos ilimitados, 1 consultorio. Incluye ECE NOM-004/024, agenda con Google Calendar, caja, avisos/confirmaciones por WhatsApp e integración con Mercado Pago. 20% de descuento en pago anual de contado.',
		     updated_at = now()
		 where slug = 'consultorio-esencial'`,
		`update public.planes
		 set precio = 1690.00,
		     limite_medicos = null,
		     limite_usuarios = 5,
		     limite_consultorios = 1,
		     limite_camas = 0,
		     limite_camas_urgencias = 0,
		     limite_quirofanos = 0,
		     descripcion = 'Hasta 5 usuarios activos, médicos ilimitados, 1 consultorio. Incluye ECE, agenda con Google Calendar, caja, farmacia FEFO, facturación CFDI 4.0 incluida, avisos por WhatsApp, Mercado Pago e interoperabilidad. 20% menos en pago anual de contado.',
		     updated_at = now()
		 where slug = 'consultorio-integral'`,
		`update public.planes
		 set precio = 4990.00,
		     limite_medicos = null,
		     limite_usuarios = 20,
		     limite_consultorios = 10,
		     limite_camas = 0,
		     limite_camas_urgencias = 0,
		     limite_quirofanos = 0,
		     descripcion = 'Hasta 20 usuarios activos, médicos ilimitados, 10 consultorios. Incluye facturación CFDI 4.0, WhatsApp, Mercado Pago, laboratorio e imagenología, RRHH, nómina y respaldo. Compatible con add-ons de camas y quirófanos. 20% menos en pago anual de contado.',
		     updated_at = now()
		 where slug = 'clinica'`,
		`update public.planes
		 set precio = 14900.00,
		     limite_medicos = null,
		     limite_usuarios = 50,
		     limite_consultorios = 20,
		     limite_camas = 30,
		     limite_camas_urgencias = 10,
		     limite_quirofanos = 4,
		     descripcion = 'Todos los 14 módulos: 50 usuarios activos, médicos ilimitados, 20 consultorios, 30 camas de hospitalización, 10 camas de urgencias (adultos y pediatría), 4 quirófanos, CFDI 4.0, WhatsApp y Mercado Pago incluidos. 20% menos en pago anual de contado.',
		     updated_at = now()
		 where slug = 'hospital-completo'`,
		`update public.planes
		 set precio = 28000.00,
		     limite_medicos = null,
		     descripcion = 'Despliegue dedicado en servidores propios del hospital o nube privada. Médicos ilimitados; usuarios, consultorios, camas, urgencias y quirófanos por contrato. Incluye CFDI 4.0, WhatsApp, Mercado Pago y los 14 módulos. 20% menos en pago anual de contado.',
		     updated_at = now()
		 where slug = 'corporativo-on-premise'`,
		// Ensure WhatsApp + Mercado Pago integration module ('integracion') is included in ALL plans (including consultorio-esencial).
		`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
		 select p.id, m.id, now(), now()
		 from public.planes p
		 join public.modulos m on m.slug = 'integracion'
		 where not exists (
		     select 1 from public.modulo_plan mp where mp.plan_id = p.id and mp.modulo_id = m.id
		 )`,
	}

	for _, q := range updates {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
