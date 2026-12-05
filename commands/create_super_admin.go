package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type CreateSuperAdmin struct {
	email    string
	name     string
	password string
}

func (*CreateSuperAdmin) Name() string { return "omnia:create-super-admin" }
func (*CreateSuperAdmin) Description() string {
	return "Crea o promueve un usuario Super-Admin en la base de datos de aplicación"
}

func (cmd *CreateSuperAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.email, "email", "", "Correo electrónico del Super-Admin")
	flags.StringVar(&cmd.name, "name", "Super Admin Omnia", "Nombre completo")
	flags.StringVar(&cmd.password, "password", "", "Contraseña (mínimo 10 caracteres)")
}

func (cmd *CreateSuperAdmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(cmd.email))
	if email == "" || len(cmd.password) < 10 {
		return fmt.Errorf("indica --email y --password (mínimo 10 caracteres)")
	}
	hashed, err := hash.Make(ctx, cmd.password)
	if err != nil {
		return err
	}

	existing, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
	if err == nil {
		existing.Role = "superadmin"
		existing.Name = cmd.name
		existing.Password = hashed
		if err := model.Save(ctx, &existing); err != nil {
			return err
		}
		c.Infof("Usuario promovido a superadmin: %s (id=%d)", existing.Email, existing.ID)
		return nil
	}

	u := models.User{
		Name:     cmd.name,
		Email:    email,
		Role:     "superadmin",
		Password: hashed,
	}
	if err := model.Create(ctx, &u); err != nil {
		return err
	}
	c.Infof("Super-Admin creado: %s (id=%d)", u.Email, u.ID)
	return nil
}
