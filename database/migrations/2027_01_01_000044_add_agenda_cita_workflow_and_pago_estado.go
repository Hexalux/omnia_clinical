package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addAgendaCitaWorkflowAndPagoEstado(ctx context.Context) error {
	stmts := []string{
		`alter table salud.agenda_citas
			add column if not exists llego_en timestamptz null,
			add column if not exists en_consulta_en timestamptz null,
			add column if not exists fin_consulta_en timestamptz null,
			add column if not exists pago_estado varchar(24) not null default 'pendiente'`,
		`create index if not exists idx_agenda_citas_estado_pago
			on salud.agenda_citas (tenant_id, estado, pago_estado, inicia_en)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
