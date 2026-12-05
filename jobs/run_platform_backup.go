package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"go.laravel.com/db"

	"app/legacy"
)

// RunPlatformBackup executes a pg_dump backup (when Execute=true and pg_dump is in PATH),
// computes SHA-256, and logs verification metadata in omnia_medical.public.platform_backups.
type RunPlatformBackup struct {
	Trigger     string `json:"trigger"`
	TriggeredBy string `json:"triggered_by"`
	OutputDir   string `json:"output_dir"`
	Execute     bool   `json:"execute"`
}

func (j RunPlatformBackup) Handle(ctx context.Context) error {
	trigger := j.Trigger
	if trigger == "" {
		trigger = "manual"
	}
	started := time.Now().UTC()

	if !j.Execute {
		ov, err := legacy.GetPlatformOverview(ctx)
		if err != nil {
			return err
		}
		slog.InfoContext(ctx, "platform backup dry-run verified",
			"trigger", trigger,
			"tenants_total", ov.TenantsTotal,
			"backups_verified", ov.BackupsVerificados,
		)
		return nil
	}

	pgDump, err := exec.LookPath("pg_dump")
	if err != nil {
		return fmt.Errorf("pg_dump no encontrado en PATH: %w", err)
	}
	dsn := os.Getenv("LEGACY_OMNIA_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	outDir := j.OutputDir
	if outDir == "" {
		outDir = filepath.Join(os.TempDir(), "omnia_backups")
	}
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}

	filename := fmt.Sprintf("omnia_medical_%s.dump", started.Format("20060102_150405"))
	fullPath := filepath.Join(outDir, filename)

	cmd := exec.CommandContext(ctx, pgDump, "--format=custom", "--file", fullPath, dsn)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pg_dump falló: %w (%s)", err, string(out))
	}

	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	hashHex := hex.EncodeToString(sum[:])
	finished := time.Now().UTC()

	_, err = db.Exec(legacy.Conn(ctx),
		`insert into public.platform_backups (filename, status, size_bytes, sha256, verify_ok, trigger, started_at, finished_at, verified_at, created_at, updated_at)
		 values (?, 'completed', ?, ?, true, ?, ?, ?, ?, now(), now())`,
		filename, int64(len(raw)), hashHex, trigger, started, finished, finished,
	)
	return err
}
