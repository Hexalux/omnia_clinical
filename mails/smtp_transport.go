package mails

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/security"
)

type SMTPSettingsRow struct {
	ID                int64      `db:"id"`
	Host              string     `db:"host"`
	Port              int        `db:"port"`
	Encryption        string     `db:"encryption"`
	Username          *string    `db:"username"`
	PasswordEnc       *string    `db:"password_enc"`
	FromAddress       *string    `db:"from_address"`
	FromName          *string    `db:"from_name"`
	IsActive          bool       `db:"is_active"`
	LastVerifiedAt    *time.Time `db:"last_verified_at"`
	LastVerifyStatus  *string    `db:"last_verify_status"`
	LastVerifyMessage *string    `db:"last_verify_message"`
	UpdatedBy         *int64     `db:"updated_by"`
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at"`
}

type SMTPConfig struct {
	Host              string     `json:"host"`
	Port              int        `json:"port"`
	Encryption        string     `json:"encryption"`
	Username          string     `json:"username"`
	Password          string     `json:"-"`
	HasPassword       bool       `json:"has_password"`
	FromAddress       string     `json:"from_address"`
	FromName          string     `json:"from_name"`
	IsActive          bool       `json:"is_active"`
	Source            string     `json:"source"` // "database" | "env"
	LastVerifiedAt    *time.Time `json:"last_verified_at,omitempty"`
	LastVerifyStatus  string     `json:"last_verify_status,omitempty"`
	LastVerifyMessage string     `json:"last_verify_message,omitempty"`
}

type SaveSMTPInput struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Encryption  string `json:"encryption"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
	IsActive    bool   `json:"is_active"`
}

func LoadSMTPConfig(ctx context.Context) SMTPConfig {
	row, err := db.SelectOne[SMTPSettingsRow](ctx,
		`select id, host, port, encryption, username, password_enc, from_address, from_name,
		        is_active, last_verified_at, last_verify_status, last_verify_message, updated_by, created_at, updated_at
		 from platform_smtp_settings order by id asc limit 1`,
	)
	if err == nil && row.ID > 0 {
		pass := ""
		hasPass := false
		if row.PasswordEnc != nil && strings.TrimSpace(*row.PasswordEnc) != "" {
			hasPass = true
			if dec, derr := security.DecryptVersioned(*row.PasswordEnc); derr == nil {
				pass = dec
			}
		}
		return SMTPConfig{
			Host:              strings.TrimSpace(row.Host),
			Port:              normalizePort(row.Port),
			Encryption:        normalizeEncryption(row.Encryption),
			Username:          deref(row.Username),
			Password:          pass,
			HasPassword:       hasPass,
			FromAddress:       deref(row.FromAddress),
			FromName:          deref(row.FromName),
			IsActive:          row.IsActive,
			Source:            "database",
			LastVerifiedAt:    row.LastVerifiedAt,
			LastVerifyStatus:  deref(row.LastVerifyStatus),
			LastVerifyMessage: deref(row.LastVerifyMessage),
		}
	}

	// Fallback to .env variables
	port, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("MAIL_PORT")))
	pass := os.Getenv("MAIL_PASSWORD")
	host := strings.TrimSpace(os.Getenv("MAIL_HOST"))
	fromName := strings.TrimSpace(os.Getenv("MAIL_FROM_NAME"))
	if fromName == "" || strings.Contains(fromName, "${") {
		fromName = strings.TrimSpace(os.Getenv("APP_NAME"))
		if fromName == "" {
			fromName = "Omnia Clinical"
		}
	}
	return SMTPConfig{
		Host:        host,
		Port:        normalizePort(port),
		Encryption:  normalizeEncryption(os.Getenv("MAIL_ENCRYPTION")),
		Username:    strings.TrimSpace(os.Getenv("MAIL_USERNAME")),
		Password:    pass,
		HasPassword: pass != "",
		FromAddress: strings.TrimSpace(os.Getenv("MAIL_FROM_ADDRESS")),
		FromName:    fromName,
		IsActive:    host != "" && strings.EqualFold(strings.TrimSpace(os.Getenv("MAIL_MAILER")), "smtp"),
		Source:      "env",
	}
}

func SaveSMTPConfig(ctx context.Context, in SaveSMTPInput, updatedBy int64) (SMTPConfig, error) {
	host := strings.TrimSpace(in.Host)
	port := normalizePort(in.Port)
	enc := normalizeEncryption(in.Encryption)
	user := strings.TrimSpace(in.Username)
	fromAddr := strings.TrimSpace(in.FromAddress)
	fromName := strings.TrimSpace(in.FromName)
	now := time.Now().UTC()

	existing, err := db.SelectOne[SMTPSettingsRow](ctx,
		`select id, host, port, encryption, username, password_enc, from_address, from_name,
		        is_active, last_verified_at, last_verify_status, last_verify_message, updated_by, created_at, updated_at
		 from platform_smtp_settings order by id asc limit 1`,
	)

	var passEnc *string
	if strings.TrimSpace(in.Password) != "" {
		cipher, cerr := security.EncryptVersioned(in.Password)
		if cerr != nil {
			return SMTPConfig{}, cerr
		}
		passEnc = &cipher
	} else if err == nil && existing.ID > 0 {
		passEnc = existing.PasswordEnc
	}

	if err == nil && existing.ID > 0 {
		_, err = db.Exec(ctx,
			`update platform_smtp_settings
			 set host = ?, port = ?, encryption = ?, username = ?, password_enc = ?,
			     from_address = ?, from_name = ?, is_active = ?, updated_by = ?, updated_at = ?
			 where id = ?`,
			host, port, enc, nullable(user), passEnc, nullable(fromAddr), nullable(fromName),
			in.IsActive, updatedBy, now, existing.ID,
		)
	} else {
		_, err = db.Exec(ctx,
			`insert into platform_smtp_settings
			 (host, port, encryption, username, password_enc, from_address, from_name, is_active, updated_by, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			host, port, enc, nullable(user), passEnc, nullable(fromAddr), nullable(fromName),
			in.IsActive, updatedBy, now, now,
		)
	}
	if err != nil {
		return SMTPConfig{}, err
	}
	return LoadSMTPConfig(ctx), nil
}

func RecordSMTPVerifyResult(ctx context.Context, ok bool, message string) {
	status := "error"
	if ok {
		status = "ok"
	}
	if len(message) > 500 {
		message = message[:500]
	}
	now := time.Now().UTC()
	_, _ = db.Exec(ctx,
		`update platform_smtp_settings
		 set last_verified_at = ?, last_verify_status = ?, last_verify_message = ?, updated_at = ?`,
		now, status, message, now,
	)
}

// TestSMTPConnection performs a real TCP + TLS/STARTTLS + AUTH + NOOP + QUIT handshake.
func TestSMTPConnection(ctx context.Context, cfg SMTPConfig) (time.Duration, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return 0, errors.New("el servidor SMTP (host) es obligatorio")
	}
	testCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	start := time.Now()
	client, err := dialAndAuthSMTP(testCtx, cfg)
	if err != nil {
		return time.Since(start), err
	}
	defer client.Close()

	if err := client.Noop(); err != nil {
		return time.Since(start), fmt.Errorf("error en NOOP SMTP: %w", err)
	}
	_ = client.Quit()
	return time.Since(start), nil
}

// DynamicSMTPTransport implements go.laravel.com/mail.Transport using the
// live SMTP configuration from PostgreSQL (platform_smtp_settings) or .env.
type DynamicSMTPTransport struct{}

func (DynamicSMTPTransport) Send(ctx context.Context, email *mail.Email) error {
	cfg := LoadSMTPConfig(ctx)
	if strings.TrimSpace(cfg.Host) == "" {
		return errors.New("servidor SMTP no configurado: configúralo en Super-Admin > Respaldos y Correo o en .env")
	}

	if cfg.FromAddress != "" {
		email.From.Email = cfg.FromAddress
		if cfg.FromName != "" {
			email.From.Name = cfg.FromName
		}
	}
	if strings.TrimSpace(email.From.Email) == "" {
		return errors.New("correo remitente (From) no configurado")
	}

	rawMIME, err := email.MIME(ctx)
	if err != nil {
		return fmt.Errorf("error generando MIME del correo: %w", err)
	}

	recipients := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	for _, a := range email.To {
		if strings.TrimSpace(a.Email) != "" {
			recipients = append(recipients, strings.TrimSpace(a.Email))
		}
	}
	for _, a := range email.CC {
		if strings.TrimSpace(a.Email) != "" {
			recipients = append(recipients, strings.TrimSpace(a.Email))
		}
	}
	for _, a := range email.BCC {
		if strings.TrimSpace(a.Email) != "" {
			recipients = append(recipients, strings.TrimSpace(a.Email))
		}
	}
	if len(recipients) == 0 {
		return errors.New("el correo no tiene destinatarios")
	}

	client, err := dialAndAuthSMTP(ctx, cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.Mail(strings.TrimSpace(email.From.Email)); err != nil {
		return fmt.Errorf("SMTP MAIL FROM rechazado: %w", err)
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("SMTP RCPT TO (%s) rechazado: %w", rcpt, err)
		}
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA rechazado: %w", err)
	}
	if _, err := wc.Write(rawMIME); err != nil {
		_ = wc.Close()
		return fmt.Errorf("error escribiendo mensaje SMTP: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("error cerrando DATA SMTP: %w", err)
	}
	_ = client.Quit()
	return nil
}

func dialAndAuthSMTP(ctx context.Context, cfg SMTPConfig) (*smtp.Client, error) {
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(normalizePort(cfg.Port)))
	deadline := time.Now().Add(12 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	dialer := &net.Dialer{Timeout: 8 * time.Second, Deadline: deadline}
	tlsCfg := &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	var err error
	if normalizeEncryption(cfg.Encryption) == "ssl" {
		rawConn, derr := dialer.DialContext(ctx, "tcp", addr)
		if derr != nil {
			return nil, fmt.Errorf("no se pudo conectar a %s: %w", addr, derr)
		}
		_ = rawConn.SetDeadline(deadline)
		tlsConn := tls.Client(rawConn, tlsCfg)
		if herr := tlsConn.HandshakeContext(ctx); herr != nil {
			_ = rawConn.Close()
			return nil, fmt.Errorf("error TLS implícito con %s: %w", addr, herr)
		}
		conn = tlsConn
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("no se pudo conectar a %s: %w", addr, err)
		}
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("error iniciando sesión SMTP en %s: %w", addr, err)
	}

	if normalizeEncryption(cfg.Encryption) == "tls" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsCfg); err != nil {
				_ = client.Close()
				return nil, fmt.Errorf("error STARTTLS con %s: %w", addr, err)
			}
		}
	}

	if strings.TrimSpace(cfg.Username) != "" {
		_, authParam := client.Extension("AUTH")
		upperAuth := strings.ToUpper(authParam)
		var authErr error
		if strings.Contains(upperAuth, "PLAIN") || upperAuth == "" {
			authErr = client.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host))
		} else if strings.Contains(upperAuth, "LOGIN") {
			authErr = client.Auth(loginAuth{username: cfg.Username, password: cfg.Password})
		} else {
			authErr = client.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host))
		}
		if authErr != nil {
			_ = client.Close()
			return nil, fmt.Errorf("autenticación SMTP fallida: %w", authErr)
		}
	}

	return client, nil
}

// loginAuth implements SMTP AUTH LOGIN used by Microsoft 365, cPanel, and several MX providers.
type loginAuth struct {
	username, password string
}

func (a loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte(a.username), nil
}

func (a loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	if strings.Contains(prompt, "username") {
		return []byte(a.username), nil
	}
	if strings.Contains(prompt, "password") {
		return []byte(a.password), nil
	}
	return nil, nil
}

func normalizePort(p int) int {
	if p <= 0 || p > 65535 {
		return 587
	}
	return p
}

func normalizeEncryption(e string) string {
	switch strings.ToLower(strings.TrimSpace(e)) {
	case "ssl", "smtps":
		return "ssl"
	case "none", "plain", "off":
		return "none"
	default:
		return "tls"
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func nullable(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}
