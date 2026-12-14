package commands

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/handlers/activations"
	"app/legacy"
	"app/legal"
	"app/mails"
	"app/models"
	"app/security"
)

type Setup struct {
	nonInteractive bool
	forceSMTP      bool
	skipSMTP       bool
	skipTenant     bool

	smtpHost        string
	smtpPort        int
	smtpEncryption  string
	smtpUser        string
	smtpPassword    string
	smtpPasswordEnv string
	smtpFrom        string
	smtpFromName    string

	adminName      string
	adminEmail     string
	activationMode string
	adminPassword  string
	adminPassEnv   string

	clinicName    string
	clinicRFC     string
	clinicEmail   string
	planRef       string
	limitUsers    int
	limitConsult  int
	limitCamas    int
	limitCamasUrg int
	limitQuirof   int
}

func (*Setup) Name() string { return "omnia:setup" }
func (*Setup) Description() string {
	return "Asistente de primer arranque On-Premise: SMTP, Super-Admin, plan y clínica inicial (mono-tenant)"
}

func (cmd *Setup) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.nonInteractive, "non-interactive", false, "Ejecutar sin prompts interactivos usando únicamente flags")
	flags.BoolVar(&cmd.forceSMTP, "force-smtp", false, "Reconfigurar únicamente el servidor SMTP en una instancia ya inicializada")
	flags.BoolVar(&cmd.skipSMTP, "skip-smtp", false, "Omitir la configuración SMTP durante el primer arranque")
	flags.BoolVar(&cmd.skipTenant, "skip-tenant", false, "Crear solo el Super-Admin sin crear la clínica inicial")

	flags.StringVar(&cmd.smtpHost, "smtp-host", "", "Servidor SMTP (ej. smtp.clinica.mx)")
	flags.IntVar(&cmd.smtpPort, "smtp-port", 587, "Puerto SMTP (587, 465, 25)")
	flags.StringVar(&cmd.smtpEncryption, "smtp-encryption", "tls", "Cifrado SMTP: tls | ssl | none")
	flags.StringVar(&cmd.smtpUser, "smtp-user", "", "Usuario SMTP")
	flags.StringVar(&cmd.smtpPassword, "smtp-password", "", "Contraseña SMTP (en scripts prefiere --smtp-password-env)")
	flags.StringVar(&cmd.smtpPasswordEnv, "smtp-password-env", "", "Nombre de variable de entorno con la contraseña SMTP")
	flags.StringVar(&cmd.smtpFrom, "smtp-from", "", "Correo remitente (From)")
	flags.StringVar(&cmd.smtpFromName, "smtp-from-name", "Omnia Clinical", "Nombre remitente (From Name)")

	flags.StringVar(&cmd.adminName, "name", "", "Nombre completo del Super-Admin / Titular")
	flags.StringVar(&cmd.adminEmail, "email", "", "Correo electrónico del Super-Admin / Titular")
	flags.StringVar(&cmd.activationMode, "activation-mode", "link", "Modo de activación: link (recomendado) | password")
	flags.StringVar(&cmd.adminPassword, "password", "", "Contraseña temporal (solo con --activation-mode=password)")
	flags.StringVar(&cmd.adminPassEnv, "password-env", "", "Nombre de variable de entorno con la contraseña temporal")

	flags.StringVar(&cmd.clinicName, "clinic-name", "", "Nombre de la clínica u hospital On-Premise")
	flags.StringVar(&cmd.clinicRFC, "clinic-rfc", "", "RFC de la clínica (opcional)")
	flags.StringVar(&cmd.clinicEmail, "clinic-email", "", "Correo institucional de la clínica (default: correo del Super-Admin)")
	flags.StringVar(&cmd.planRef, "plan", "", "Plan base por slug o ID (define módulos y permisos)")
	flags.IntVar(&cmd.limitUsers, "limit-users", -1, "Límite de usuarios contratados (0 = sin límite, -1 = usar default del plan)")
	flags.IntVar(&cmd.limitConsult, "limit-consultorios", -1, "Límite de consultorios (0 = sin límite, -1 = usar default del plan)")
	flags.IntVar(&cmd.limitCamas, "limit-camas", -1, "Límite de camas de hospitalización (0 = sin límite, -1 = usar default del plan)")
	flags.IntVar(&cmd.limitCamasUrg, "limit-camas-urgencias", -1, "Límite de camas de urgencias (0 = sin límite, -1 = usar default del plan)")
	flags.IntVar(&cmd.limitQuirof, "limit-quirofanos", -1, "Límite de quirófanos (0 = sin límite, -1 = usar default del plan)")
}

func (cmd *Setup) Run(ctx context.Context, c *console.Console) error {
	c.Step("Omnia Clinical — Asistente de primer arranque On-Premise")

	existingSuper, err := hasExistingSuperAdmin(ctx)
	if err != nil {
		return fmt.Errorf("no se pudo consultar la tabla users (¿ejecutaste las migraciones?): %w", err)
	}

	if cmd.forceSMTP {
		ok, err := cmd.configureSMTP(ctx, c, 0)
		if err != nil {
			return err
		}
		if ok {
			c.Success("Configuración SMTP actualizada y verificada.")
		}
		return nil
	}

	if existingSuper {
		return errors.New("la instancia ya cuenta con un Super-Admin inicializado; usa --force-smtp para reconfigurar correo o omnia:create-super-admin para recuperación")
	}

	if !legal.IsOnPremise() {
		c.Warn("DEPLOYMENT_MODE no está en 'on_premise'. Agrega DEPLOYMENT_MODE=on_premise en .env para deshabilitar multi-tenant en el panel.")
	}

	smtpVerified := false
	if !cmd.skipSMTP {
		ok, err := cmd.configureSMTP(ctx, c, 0)
		if err != nil {
			return err
		}
		smtpVerified = ok
	} else {
		c.Info("Configuración SMTP omitida (--skip-smtp). Podrás configurarla después en /admin.")
	}

	adminName, adminEmail, mode, tempPass, err := cmd.collectSuperAdminInput(ctx, c)
	if err != nil {
		return err
	}

	var tenant *legacy.AdminTenant
	var onPremPlan *legacy.AdminPlan
	if !cmd.skipTenant {
		t, p, err := cmd.provisionOnPremiseTenant(ctx, c, adminEmail)
		if err != nil {
			return err
		}
		tenant = t
		onPremPlan = p
	}

	user, err := createInitialSuperAdmin(ctx, adminName, adminEmail, tempPass, tenant)
	if err != nil {
		return err
	}

	if tenant != nil && onPremPlan != nil {
		_, _ = db.Exec(legacy.Conn(ctx), `update public.tenants set owner_user_id = ?, updated_at = now() where id = ?`, user.ID, tenant.ID)
		_, _ = legacy.CreateAdminSuscripcion(ctx, user.ID, legacy.CreateAdminSuscripcionInput{
			TenantID:             tenant.ID,
			PlanID:               onPremPlan.ID,
			Ciclo:                "anual",
			FechaInicio:          time.Now().UTC().Format("2006-01-02"),
			FechaFin:             time.Now().UTC().AddDate(1, 0, 0).Format("2006-01-02"),
			PrecioPactado:        onPremPlan.Precio,
			Moneda:               "MXN",
			RenovacionAutomatica: false,
		})
	}

	if smtpVerified {
		_, _ = db.Exec(ctx, `update platform_smtp_settings set updated_by = ?, updated_at = now() where updated_by = 0 or updated_by is null`, user.ID)
	}

	var activationLink string
	mailDelivered := false
	if mode == "link" {
		sendMode := "none"
		if smtpVerified {
			sendMode = "sync"
		}
		clinicTitle := "Omnia Clinical"
		if tenant != nil {
			clinicTitle = tenant.Name
		}
		link, _, err := activations.IssueTokenWithLink(ctx, &user, activations.IssueOptions{
			ClinicName: clinicTitle,
			SendMode:   sendMode,
		})
		activationLink = link
		if err != nil {
			c.Warnf("No se pudo enviar el correo de activación (%v). Usa el enlace manual de respaldo.", err)
		} else if smtpVerified {
			mailDelivered = true
		}
	}

	auditMeta := map[string]any{
		"deployment_mode": "on_premise",
		"multi_tenant":    false,
		"smtp_verified":   smtpVerified,
		"activation_mode": mode,
		"mail_delivered":  mailDelivered,
	}
	if tenant != nil {
		auditMeta["tenant_id"] = tenant.ID
		auditMeta["tenant_name"] = tenant.Name
	}
	if onPremPlan != nil {
		auditMeta["plan_id"] = onPremPlan.ID
		auditMeta["plan_slug"] = onPremPlan.Slug
		auditMeta["medicos_limit"] = "unlimited"
	}
	_ = security.RecordAudit(ctx, "platform.setup_completed", "public.users", user.ID, auditMeta)

	cmd.printSummary(ctx, c, &user, tenant, onPremPlan, smtpVerified, mailDelivered, activationLink)
	return nil
}

func (cmd *Setup) configureSMTP(ctx context.Context, c *console.Console, updatedBy int64) (bool, error) {
	if cmd.nonInteractive {
		if strings.TrimSpace(cmd.smtpHost) == "" {
			return false, nil
		}
		pass := cmd.smtpPassword
		if pass == "" && strings.TrimSpace(cmd.smtpPasswordEnv) != "" {
			pass = os.Getenv(strings.TrimSpace(cmd.smtpPasswordEnv))
		}
		cfg, err := mails.SaveSMTPConfig(ctx, mails.SaveSMTPInput{
			Host:        cmd.smtpHost,
			Port:        cmd.smtpPort,
			Encryption:  cmd.smtpEncryption,
			Username:    cmd.smtpUser,
			Password:    pass,
			FromAddress: cmd.smtpFrom,
			FromName:    cmd.smtpFromName,
			IsActive:    true,
		}, updatedBy)
		if err != nil {
			return false, fmt.Errorf("error guardando configuración SMTP: %w", err)
		}
		dur, err := mails.TestSMTPConnection(ctx, cfg)
		if err != nil {
			mails.RecordSMTPVerifyResult(ctx, false, err.Error())
			c.Warnf("Prueba SMTP fallida (%v). Se continuará sin envío automático de correo.", err)
			return false, nil
		}
		mails.RecordSMTPVerifyResult(ctx, true, fmt.Sprintf("Conexión SMTP verificada en %dms", dur.Milliseconds()))
		c.Successf("SMTP verificado (%dms).", dur.Milliseconds())
		return true, nil
	}

	wantSMTP, err := c.Confirm(ctx, "¿Deseas configurar el servidor SMTP ahora?", true)
	if err != nil {
		return false, err
	}
	if !wantSMTP {
		return false, nil
	}

	for {
		host, err := c.Ask(ctx, "Servidor SMTP (host)", console.Default(cmd.smtpHost), console.Required())
		if err != nil {
			return false, err
		}
		portStr, err := c.Ask(ctx, "Puerto SMTP", console.Default(strconv.Itoa(cmd.smtpPort)))
		if err != nil {
			return false, err
		}
		port, err := strconv.Atoi(strings.TrimSpace(portStr))
		if err != nil || port <= 0 || port > 65535 {
			port = 587
		}
		enc, err := c.Choice(ctx, "Cifrado SMTP", []string{"tls", "ssl", "none"}, console.Default(cmd.smtpEncryption))
		if err != nil {
			return false, err
		}
		user, err := c.Ask(ctx, "Usuario SMTP (opcional si el relay no autentica)", console.Default(cmd.smtpUser))
		if err != nil {
			return false, err
		}
		var pass string
		if strings.TrimSpace(user) != "" {
			pass, err = c.Secret(ctx, "Contraseña SMTP")
			if err != nil {
				return false, err
			}
		}
		fromAddr, err := c.Ask(ctx, "Correo remitente (From)", console.Default(cmd.smtpFrom), console.Required())
		if err != nil {
			return false, err
		}
		fromName, err := c.Ask(ctx, "Nombre remitente (From Name)", console.Default(cmd.smtpFromName))
		if err != nil {
			return false, err
		}

		cfg, err := mails.SaveSMTPConfig(ctx, mails.SaveSMTPInput{
			Host:        host,
			Port:        port,
			Encryption:  enc,
			Username:    user,
			Password:    pass,
			FromAddress: fromAddr,
			FromName:    fromName,
			IsActive:    true,
		}, updatedBy)
		if err != nil {
			return false, fmt.Errorf("error guardando configuración SMTP: %w", err)
		}

		c.Info("Probando conexión SMTP...")
		dur, testErr := mails.TestSMTPConnection(ctx, cfg)
		if testErr == nil {
			mails.RecordSMTPVerifyResult(ctx, true, fmt.Sprintf("Conexión SMTP verificada en %dms", dur.Milliseconds()))
			c.Successf("Conexión SMTP verificada (%dms).", dur.Milliseconds())
			return true, nil
		}

		mails.RecordSMTPVerifyResult(ctx, false, testErr.Error())
		c.Errorf("Fallo de conexión SMTP: %v", testErr)

		nextAction, err := c.Choice(ctx, "¿Cómo deseas continuar?", []string{
			"Reintentar configuración SMTP",
			"Continuar sin SMTP (enlace manual o contraseña temporal)",
			"Abortar instalación",
		})
		if err != nil {
			return false, err
		}
		switch nextAction {
		case "Reintentar configuración SMTP":
			cmd.smtpHost = host
			cmd.smtpPort = port
			cmd.smtpEncryption = enc
			cmd.smtpUser = user
			cmd.smtpFrom = fromAddr
			cmd.smtpFromName = fromName
			continue
		case "Continuar sin SMTP (enlace manual o contraseña temporal)":
			return false, nil
		default:
			return false, errors.New("instalación abortada por el operador tras fallo SMTP")
		}
	}
}

func (cmd *Setup) collectSuperAdminInput(ctx context.Context, c *console.Console) (name, email, mode, password string, err error) {
	c.Step("Cuenta del Super-Admin / Titular de la instancia")

	name = strings.TrimSpace(cmd.adminName)
	email = strings.ToLower(strings.TrimSpace(cmd.adminEmail))
	mode = strings.ToLower(strings.TrimSpace(cmd.activationMode))
	if mode != "password" {
		mode = "link"
	}

	if !cmd.nonInteractive {
		if name == "" {
			name, err = c.Ask(ctx, "Nombre completo del Super-Admin", console.Default("Administrador Omnia"), console.Required())
			if err != nil {
				return "", "", "", "", err
			}
		}
		if email == "" {
			email, err = c.Ask(ctx, "Correo electrónico del Super-Admin", console.Required())
			if err != nil {
				return "", "", "", "", err
			}
		}
		choice, cerr := c.Choice(ctx, "Modo de activación de contraseña", []string{
			"Enlace de activación de un solo uso (recomendado — el titular define su contraseña)",
			"Contraseña temporal directa (para redes aisladas sin correo)",
		})
		if cerr != nil {
			return "", "", "", "", cerr
		}
		if strings.HasPrefix(choice, "Contraseña") {
			mode = "password"
		} else {
			mode = "link"
		}
	}

	if name == "" {
		name = "Administrador Omnia"
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if _, perr := mail.ParseAddress(email); perr != nil || !strings.Contains(email, "@") {
		return "", "", "", "", fmt.Errorf("correo de Super-Admin inválido: %q", email)
	}

	if mode == "password" {
		password = cmd.adminPassword
		if password == "" && strings.TrimSpace(cmd.adminPassEnv) != "" {
			password = os.Getenv(strings.TrimSpace(cmd.adminPassEnv))
		}
		if password == "" && !cmd.nonInteractive {
			password, err = c.Secret(ctx, "Contraseña temporal (mínimo 10 caracteres)")
			if err != nil {
				return "", "", "", "", err
			}
		}
		if len(password) < 10 {
			return "", "", "", "", errors.New("la contraseña temporal debe tener al menos 10 caracteres")
		}
	}

	return name, email, mode, password, nil
}

func (cmd *Setup) provisionOnPremiseTenant(ctx context.Context, c *console.Console, defaultEmail string) (*legacy.AdminTenant, *legacy.AdminPlan, error) {
	c.Step("Clínica inicial On-Premise (modo mono-tenant — multi-tenant deshabilitado)")

	if ov, err := legacy.GetPlatformOverview(ctx); err == nil && ov.TenantsTotal > 0 {
		return nil, nil, errors.New("ya existe una clínica registrada en esta instancia On-Premise; la creación multi-tenant está deshabilitada")
	}

	clinicName := strings.TrimSpace(cmd.clinicName)
	clinicRFC := strings.ToUpper(strings.TrimSpace(cmd.clinicRFC))
	clinicEmail := strings.ToLower(strings.TrimSpace(cmd.clinicEmail))
	if clinicEmail == "" {
		clinicEmail = defaultEmail
	}

	if !cmd.nonInteractive {
		var err error
		if clinicName == "" {
			clinicName, err = c.Ask(ctx, "Nombre de la clínica u hospital", console.Required())
			if err != nil {
				return nil, nil, err
			}
		}
		if clinicRFC == "" {
			clinicRFC, err = c.Ask(ctx, "RFC de la clínica (opcional)")
			if err != nil {
				return nil, nil, err
			}
			clinicRFC = strings.ToUpper(strings.TrimSpace(clinicRFC))
		}
		clinicEmail, err = c.Ask(ctx, "Correo institucional de la clínica", console.Default(clinicEmail), console.Required())
		if err != nil {
			return nil, nil, err
		}
		clinicEmail = strings.ToLower(strings.TrimSpace(clinicEmail))
	}
	if clinicName == "" {
		return nil, nil, errors.New("indica --clinic-name para crear la clínica inicial On-Premise")
	}

	planes, err := legacy.ListAdminPlanes(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("error listando planes disponibles: %w", err)
	}
	if len(planes) == 0 {
		return nil, nil, errors.New("no existen planes en public.planes; ejecuta las migraciones antes de omnia:setup")
	}

	selectedPlan, err := cmd.selectBasePlan(ctx, c, planes)
	if err != nil {
		return nil, nil, err
	}

	limits, err := cmd.collectCapacityLimits(ctx, c, selectedPlan)
	if err != nil {
		return nil, nil, err
	}

	onPremPlan, err := materializeOnPremisePlan(ctx, selectedPlan, limits)
	if err != nil {
		return nil, nil, fmt.Errorf("error configurando plan On-Premise: %w", err)
	}

	tenant, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{
		Name:  clinicName,
		RFC:   clinicRFC,
		Email: clinicEmail,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("error creando clínica inicial: %w", err)
	}

	if _, err := db.Exec(legacy.Conn(ctx), `update public.tenants set plan_id = ?, updated_at = now() where id = ?`, onPremPlan.ID, tenant.ID); err != nil {
		return nil, nil, fmt.Errorf("error asignando plan a la clínica: %w", err)
	}
	tenant.PlanID = &onPremPlan.ID

	if err := legacy.SyncPlanModulesToTenant(ctx, tenant.ID, onPremPlan.ID, nil); err != nil {
		return nil, nil, fmt.Errorf("error sincronizando módulos del plan: %w", err)
	}

	return &tenant, &onPremPlan, nil
}

func (cmd *Setup) selectBasePlan(ctx context.Context, c *console.Console, planes []legacy.AdminPlan) (legacy.AdminPlan, error) {
	if ref := strings.TrimSpace(cmd.planRef); ref != "" {
		refLower := strings.ToLower(ref)
		for _, p := range planes {
			if strings.EqualFold(p.Slug, refLower) || strings.EqualFold(p.Nombre, ref) || strconv.FormatInt(p.ID, 10) == ref {
				return p, nil
			}
		}
		return legacy.AdminPlan{}, fmt.Errorf("no se encontró el plan %q", ref)
	}

	if cmd.nonInteractive {
		for _, p := range planes {
			if p.Slug == "corporativo-on-premise" {
				return p, nil
			}
		}
		return planes[0], nil
	}

	rows := make([][]string, 0, len(planes))
	choices := make([]string, 0, len(planes))
	choiceMap := map[string]legacy.AdminPlan{}
	for _, p := range planes {
		mods := fmt.Sprintf("%d módulos", len(p.Modulos))
		if len(p.Modulos) > 0 {
			mods = strings.Join(p.Modulos, ", ")
		}
		rows = append(rows, []string{strconv.FormatInt(p.ID, 10), p.Nombre, p.Slug, mods})
		label := fmt.Sprintf("%s (%s) — %d módulos", p.Nombre, p.Slug, len(p.Modulos))
		choices = append(choices, label)
		choiceMap[label] = p
	}
	c.Table([]string{"ID", "Plan", "Slug", "Módulos incluidos"}, rows)

	picked, err := c.Choice(ctx, "Selecciona el plan base (define los módulos y permisos habilitados)", choices)
	if err != nil {
		return legacy.AdminPlan{}, err
	}
	return choiceMap[picked], nil
}

type onPremiseCapacities struct {
	LimiteUsuarios       int
	LimiteConsultorios   *int
	LimiteCamas          *int
	LimiteCamasUrgencias *int
	LimiteQuirofanos     *int
}

func (cmd *Setup) collectCapacityLimits(ctx context.Context, c *console.Console, base legacy.AdminPlan) (onPremiseCapacities, error) {
	c.Info("Configuración de capacidades On-Premise (médicos: SIN LÍMITE; ingresa 0 para ilimitado en otros recursos).")

	askLimit := func(flagVal int, label string, baseVal int) (int, error) {
		if flagVal >= 0 {
			return flagVal, nil
		}
		if cmd.nonInteractive {
			return baseVal, nil
		}
		raw, err := c.Ask(ctx, label, console.Default(strconv.Itoa(baseVal)))
		if err != nil {
			return 0, err
		}
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || n < 0 {
			return baseVal, nil
		}
		return n, nil
	}

	users, err := askLimit(cmd.limitUsers, "Límite de usuarios contratados (0 = sin límite)", base.LimiteUsuarios)
	if err != nil {
		return onPremiseCapacities{}, err
	}
	consult, err := askLimit(cmd.limitConsult, "Límite de consultorios (0 = sin límite)", derefInt(base.LimiteConsultorios, 0))
	if err != nil {
		return onPremiseCapacities{}, err
	}
	camas, err := askLimit(cmd.limitCamas, "Límite de camas de hospitalización (0 = sin límite)", derefInt(base.LimiteCamas, 0))
	if err != nil {
		return onPremiseCapacities{}, err
	}
	camasUrg, err := askLimit(cmd.limitCamasUrg, "Límite de camas de urgencias (0 = sin límite)", derefInt(base.LimiteCamasUrgencias, 0))
	if err != nil {
		return onPremiseCapacities{}, err
	}
	quirof, err := askLimit(cmd.limitQuirof, "Límite de quirófanos (0 = sin límite)", derefInt(base.LimiteQuirofanos, 0))
	if err != nil {
		return onPremiseCapacities{}, err
	}

	return onPremiseCapacities{
		LimiteUsuarios:       users,
		LimiteConsultorios:   positiveOrNil(consult),
		LimiteCamas:          positiveOrNil(camas),
		LimiteCamasUrgencias: positiveOrNil(camasUrg),
		LimiteQuirofanos:     positiveOrNil(quirof),
	}, nil
}

// materializeOnPremisePlan creates or updates an on_premise plan inheriting the base plan's
// modules, enforcing unlimited doctors (limite_medicos = NULL) and the configured capacities.
func materializeOnPremisePlan(ctx context.Context, base legacy.AdminPlan, capCfg onPremiseCapacities) (legacy.AdminPlan, error) {
	conn := legacy.Conn(ctx)
	targetSlug := base.Slug
	targetName := base.Nombre
	if !strings.HasSuffix(targetSlug, "-on-premise") {
		targetSlug = base.Slug + "-on-premise"
		targetName = base.Nombre + " (On-Premise)"
	}

	existing, err := db.SelectOne[legacy.AdminPlan](conn,
		`select id, nombre, slug, descripcion, coalesce(precio,0)::float8 as precio, coalesce(limite_usuarios,0) as limite_usuarios,
		        limite_medicos, limite_consultorios, limite_camas, limite_camas_urgencias, limite_quirofanos,
		        coalesce(deployment_mode,'saas') as deployment_mode, coalesce(is_active,false) as is_active
		 from public.planes where slug = ? limit 1`,
		targetSlug,
	)

	var plan legacy.AdminPlan
	if err == nil && existing.ID > 0 {
		plan, err = db.SelectOne[legacy.AdminPlan](conn,
			`update public.planes
			 set nombre = ?, limite_usuarios = ?, limite_medicos = null,
			     limite_consultorios = ?, limite_camas = ?, limite_camas_urgencias = ?, limite_quirofanos = ?,
			     deployment_mode = 'on_premise', is_active = true, updated_at = now()
			 where id = ?
			 returning id, nombre, slug, descripcion, coalesce(precio,0)::float8 as precio, coalesce(limite_usuarios,0) as limite_usuarios,
			           limite_medicos, limite_consultorios, limite_camas, limite_camas_urgencias, limite_quirofanos,
			           coalesce(deployment_mode,'saas') as deployment_mode, coalesce(is_active,false) as is_active`,
			targetName, capCfg.LimiteUsuarios,
			capCfg.LimiteConsultorios, capCfg.LimiteCamas, capCfg.LimiteCamasUrgencias, capCfg.LimiteQuirofanos,
			existing.ID,
		)
		if err != nil {
			return legacy.AdminPlan{}, err
		}
	} else {
		type modRow struct {
			ModuloID int64 `db:"modulo_id"`
		}
		modRows, merr := db.Select[modRow](conn, `select modulo_id from public.modulo_plan where plan_id = ?`, base.ID)
		if merr != nil {
			return legacy.AdminPlan{}, merr
		}
		modIDs := make([]int64, 0, len(modRows))
		for _, r := range modRows {
			modIDs = append(modIDs, r.ModuloID)
		}
		desc := "Plan On-Premise derivado de " + base.Nombre + " (médicos sin límite, multi-tenant deshabilitado)."
		plan, err = legacy.CreateAdminPlan(ctx, legacy.CreateAdminPlanInput{
			Nombre:               targetName,
			Slug:                 targetSlug,
			Descripcion:          desc,
			Precio:               base.Precio,
			LimiteUsuarios:       capCfg.LimiteUsuarios,
			LimiteMedicos:        nil,
			LimiteConsultorios:   capCfg.LimiteConsultorios,
			LimiteCamas:          capCfg.LimiteCamas,
			LimiteCamasUrgencias: capCfg.LimiteCamasUrgencias,
			LimiteQuirofanos:     capCfg.LimiteQuirofanos,
			DeploymentMode:       "on_premise",
			ModuloIDs:            modIDs,
		})
		if err != nil {
			return legacy.AdminPlan{}, err
		}
	}

	plan.Modulos = base.Modulos
	return plan, nil
}

func createInitialSuperAdmin(ctx context.Context, name, email, tempPassword string, tenant *legacy.AdminTenant) (models.User, error) {
	rawPass := tempPassword
	if rawPass == "" {
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			return models.User{}, err
		}
		rawPass = hex.EncodeToString(buf)
	}
	hashed, err := hash.Make(ctx, rawPass)
	if err != nil {
		return models.User{}, err
	}

	u := models.User{
		Name:                   name,
		Email:                  email,
		Role:                   "superadmin",
		Password:               hashed,
		PasswordChangeRequired: true,
	}
	if tenant != nil {
		tid := tenant.ID
		u.TenantID = &tid
	}
	if err := model.Create(ctx, &u); err != nil {
		return models.User{}, fmt.Errorf("error creando Super-Admin: %w", err)
	}
	return u, nil
}

func hasExistingSuperAdmin(ctx context.Context) (bool, error) {
	type countRow struct {
		C int `db:"c"`
	}
	row, err := db.SelectOne[countRow](ctx, `select count(*)::int as c from users where lower(role) in ('superadmin', 'super_admin')`)
	if err != nil {
		return false, err
	}
	return row.C > 0, nil
}

func (cmd *Setup) printSummary(
	ctx context.Context,
	c *console.Console,
	user *models.User,
	tenant *legacy.AdminTenant,
	plan *legacy.AdminPlan,
	smtpVerified, mailDelivered bool,
	activationLink string,
) {
	c.NewLine()
	c.Success("Omnia Clinical On-Premise inicializado correctamente.")

	appURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	if appURL == "" {
		appURL = "http://localhost"
	}
	smtpStatus := "Pendiente (configurar en /admin)"
	if smtpVerified {
		smtpStatus = "Verificado y activo"
	}

	rows := [][]string{
		{"URL del panel", appURL + "/login"},
		{"Modo de despliegue", "on_premise (multi-tenant deshabilitado)"},
		{"Super-Admin", fmt.Sprintf("%s <%s> (id=%d)", user.Name, user.Email, user.ID)},
		{"SMTP", smtpStatus},
	}
	if tenant != nil {
		rows = append(rows, []string{"Clínica inicial", fmt.Sprintf("%s (id=%d)", tenant.Name, tenant.ID)})
	}
	if plan != nil {
		rows = append(rows,
			[]string{"Plan asignado", fmt.Sprintf("%s (%s)", plan.Nombre, plan.Slug)},
			[]string{"Médicos", "Sin límite"},
			[]string{"Usuarios", formatLimitInt(plan.LimiteUsuarios)},
			[]string{"Consultorios", formatLimitPtr(plan.LimiteConsultorios)},
			[]string{"Camas hospitalización", formatLimitPtr(plan.LimiteCamas)},
			[]string{"Camas urgencias", formatLimitPtr(plan.LimiteCamasUrgencias)},
			[]string{"Quirófanos", formatLimitPtr(plan.LimiteQuirofanos)},
		)
	}
	c.Table([]string{"Parámetro", "Valor"}, rows)

	if activationLink != "" {
		msg := "Enlace de activación (vigencia 24h, un solo uso):\n" + activationLink
		if mailDelivered {
			msg = "Se envió el correo de activación a " + user.Email + ".\nEnlace de respaldo (vigencia 24h):\n" + activationLink
		}
		c.Note("Activación del Titular", msg)
	}
}

func derefInt(p *int, fallback int) int {
	if p == nil {
		return fallback
	}
	return *p
}

func positiveOrNil(v int) *int {
	if v <= 0 {
		return nil
	}
	n := v
	return &n
}

func formatLimitInt(v int) string {
	if v <= 0 {
		return "Sin límite"
	}
	return strconv.Itoa(v)
}

func formatLimitPtr(p *int) string {
	if p == nil || *p <= 0 {
		return "Sin límite"
	}
	return strconv.Itoa(*p)
}
