package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	rfc := "OCL261204ABC"
	email := "contacto@omnia.clinical"
	tenant := models.Tenant{
		Name:     "Clínica Omnia Demo",
		RFC:      &rfc,
		Email:    &email,
		IsActive: true,
		Estado:   "activo",
	}
	if err := model.Create(ctx, &tenant); err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, "Omnia2026!")
	if err != nil {
		return err
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Elena Morales",
		Email:    "admin@omnia.clinical",
		Role:     "admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	for _, mod := range []string{"seguridad", "integracion", "agenda", "expediente", "farmacia", "facturacion"} {
		tm := models.TenantModule{
			TenantID:  tenant.ID,
			ModuleKey: mod,
			Enabled:   true,
		}
		if err := model.Create(ctx, &tm); err != nil {
			return err
		}
	}

	for _, perm := range []string{
		"seguridad.manage",
		"agenda.read", "agenda.write",
		"expediente.read", "expediente.write", "expediente.sign",
		"hospital.write", "hospital.discharge",
		"farmacia.read", "farmacia.write", "compras.receive",
		"facturacion.read", "facturacion.create", "facturacion.stamp", "facturacion.cancel",
		"finanzas.read", "finanzas.write", "nomina.approve",
		"asistencia.write", "integracion.send",
	} {
		up := models.UserPermission{
			UserID:     user.ID,
			Permission: perm,
		}
		if err := model.Create(ctx, &up); err != nil {
			return err
		}
	}

	return nil
}
