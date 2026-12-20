package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestPrintingLocationsKeysAgentsAndQueueLifecycle(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Impresión Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	// 1. Create clinic location (Jefatura de Enfermeras).
	loc, err := actions.CreateClinicLocation(ctx, tenant.ID, 1, nil, "", "jefatura_enfermeria", "Jefatura de Enfermeras Piso 2", "Piso 2")
	if err != nil || loc.LocationCode == "" {
		t.Fatalf("create location: %+v err=%v", loc, err)
	}

	// 2. Rotate per-branch agent token and verify resolution.
	token, err := actions.RotatePrintAgentKey(ctx, tenant.ID, 1)
	if err != nil || token == "" {
		t.Fatalf("rotate key: %v", err)
	}
	resTenant, resSuc, ok := actions.ResolvePrintAgentKey(ctx, token)
	if !ok || resTenant != tenant.ID || resSuc != 1 {
		t.Fatalf("resolve key failed: ok=%v t=%d s=%d", ok, resTenant, resSuc)
	}

	// 3. Register agent heartbeat and check telemetry status (current vs outdated).
	agent, err := actions.RecordAgentHeartbeat(ctx, tenant.ID, 1, "inst-pc-01", "PC Enfermería", "windows", "1.5.0", "windows-exe", map[string]any{
		"network": true,
		"system":  []string{"HP LaserJet Pro"},
	})
	if err != nil || agent.ID == 0 {
		t.Fatalf("heartbeat: %+v err=%v", agent, err)
	}
	if st := actions.ComputeAgentTelemetryStatus(agent, "1.5.0", time.Now().UTC()); st != "online_current" {
		t.Fatalf("expected online_current, got %s", st)
	}
	if st := actions.ComputeAgentTelemetryStatus(agent, "1.6.0", time.Now().UTC()); st != "online_outdated" {
		t.Fatalf("expected online_outdated, got %s", st)
	}

	// 4. Create printer tied to the location.
	printer, err := actions.CreatePrinter(ctx, actions.CreatePrinterInput{
		TenantID:       tenant.ID,
		SucursalID:     1,
		LocationID:     &loc.ID,
		Name:           "Térmica Enfermería",
		ConnectionType: "network",
		TargetAddress:  "192.168.1.55:9100",
		PaperFormat:    "80mm",
		Role:           "brazalete_hosp",
	})
	if err != nil || printer.ID == 0 {
		t.Fatalf("create printer: %+v err=%v", printer, err)
	}

	// 5. Enqueue -> Claim -> Fail -> Retry -> Cancel -> Retry -> Claim -> Ack Printed.
	job, err := actions.EnqueuePrintJob(ctx, actions.EnqueuePrintJobInput{
		TenantID:     tenant.ID,
		SucursalID:   1,
		LocationID:   &loc.ID,
		PrinterID:    &printer.ID,
		DocumentType: "test",
		Title:        "Prueba térmica enfermería",
		PayloadText:  "OMNIA TEST",
	})
	if err != nil || job.Status != "queued" {
		t.Fatalf("enqueue job: %+v err=%v", job, err)
	}

	claimed, err := actions.ClaimNextPrintJob(ctx, tenant.ID, 1, agent.ID)
	if err != nil || claimed == nil || claimed.ID != job.ID {
		t.Fatalf("claim job: %+v err=%v", claimed, err)
	}

	if err := actions.AckPrintJob(ctx, tenant.ID, job.ID, agent.ID, false, "paper jam"); err != nil {
		t.Fatalf("ack fail: %v", err)
	}
	retried, err := actions.RetryPrintJob(ctx, tenant.ID, job.ID)
	if err != nil || retried.Status != "queued" {
		t.Fatalf("retry job: %+v err=%v", retried, err)
	}
	cancelled, err := actions.CancelPrintJob(ctx, tenant.ID, job.ID)
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("cancel job: %+v err=%v", cancelled, err)
	}
	if _, err := actions.RetryPrintJob(ctx, tenant.ID, job.ID); err != nil {
		t.Fatalf("retry cancelled job: %v", err)
	}
	if _, err := actions.ClaimNextPrintJob(ctx, tenant.ID, 1, agent.ID); err != nil {
		t.Fatalf("reclaim job: %v", err)
	}
	if err := actions.AckPrintJob(ctx, tenant.ID, job.ID, agent.ID, true, ""); err != nil {
		t.Fatalf("ack printed: %v", err)
	}
}
