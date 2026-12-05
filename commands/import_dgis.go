package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/certification"
)

// ImportDgisCatalogs streams official DGIS/INEGI Excel catalogs into PostgreSQL.
type ImportDgisCatalogs struct {
	path  string
	only  string
	chunk int
	limit int
}

func (*ImportDgisCatalogs) Name() string { return "dgis:importar-catalogos" }
func (*ImportDgisCatalogs) Description() string {
	return "Importa en streaming los catálogos oficiales DGIS/INEGI/CIE-10 hacia PostgreSQL (omnia_medical)"
}

func (cmd *ImportDgisCatalogs) Flags(flags *flag.FlagSet) {
	defaultPath := os.Getenv("DGIS_CATALOGS_PATH")
	flags.StringVar(&cmd.path, "path", defaultPath, "Ruta base a la carpeta de catálogos DGIS")
	flags.StringVar(&cmd.only, "only", "", "Importar solo un catálogo (entidades,municipios,localidades,clues,nacionalidades,religiones,lenguas,formacion,cif,cie9mc,cie10)")
	flags.IntVar(&cmd.chunk, "chunk", 500, "Tamaño de lote por UPSERT")
	flags.IntVar(&cmd.limit, "limit", 0, "Límite de filas por catálogo (0 = todas)")
}

func (cmd *ImportDgisCatalogs) Run(ctx context.Context, c *console.Console) error {
	if cmd.path == "" {
		return fmt.Errorf("indica --path o define DGIS_CATALOGS_PATH en .env")
	}

	targetCtx := ctx
	if _, ok := config.From(ctx).Database.Connections["legacy_omnia"]; ok {
		targetCtx = db.Connection(ctx, "legacy_omnia")
	}

	start := time.Now()
	c.Infof("Importando catálogos DGIS desde %s ...", cmd.path)

	summaries, err := certification.ImportDgisCatalogs(targetCtx, cmd.path, certification.ImportOptions{
		Only:      cmd.only,
		ChunkSize: cmd.chunk,
		Limit:     cmd.limit,
	})
	if err != nil {
		return err
	}

	totalRows := 0
	for _, s := range summaries {
		totalRows += s.Rows
		c.Line(fmt.Sprintf("  %-16s | %-30s | %d filas", s.Catalog, s.Status, s.Rows))
	}

	c.Successf("Importación DGIS finalizada: %d filas procesadas en %s.", totalRows, time.Since(start).Round(time.Millisecond))
	return nil
}
