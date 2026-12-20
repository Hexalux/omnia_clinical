package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestPrintAgentAPIEndToEnd(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Agent API", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	token, err := actions.RotatePrintAgentKey(ctx, tenant.ID, 1)
	if err != nil {
		t.Fatalf("rotate key: %v", err)
	}
	job, err := actions.EnqueuePrintJob(ctx, actions.EnqueuePrintJobInput{
		TenantID:     tenant.ID,
		SucursalID:   1,
		DocumentType: "receta",
		Title:        "Receta Folio R-100",
		PayloadText:  "Paciente Demo",
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	// Missing token -> 401.
	bad := client.PostJSON("/api/print-agent/heartbeat", map[string]any{"installation_id": "x"})
	if bad.Status != 401 {
		t.Fatalf("expected 401 without token, got %d", bad.Status)
	}

	agentClient := client.WithHeader("X-Print-Agent-Token", token)

	// Heartbeat registers telemetry.
	hb := agentClient.PostJSON("/api/print-agent/heartbeat", map[string]any{
		"installation_id": "win-recep-01",
		"name":            "PC Recepción",
		"platform":        "windows",
		"version":         "1.5.0",
		"capabilities":    map[string]any{"network": true, "system": []string{"Epson TM-T88"}},
	})
	if hb.Status != 200 {
		t.Fatalf("expected 200 heartbeat, got %d body=%s", hb.Status, hb.Body)
	}
	var hbData struct {
		OK      bool  `json:"ok"`
		AgentID int64 `json:"agent_id"`
	}
	if err := json.Unmarshal([]byte(hb.Body), &hbData); err != nil || !hbData.OK || hbData.AgentID == 0 {
		t.Fatalf("unexpected heartbeat response: %s err=%v", hb.Body, err)
	}

	// Claim returns queued job.
	cl := agentClient.PostJSON("/api/print-agent/jobs/claim", map[string]any{
		"installation_id": "win-recep-01",
		"name":            "PC Recepción",
		"version":         "1.5.0",
	})
	if cl.Status != 200 {
		t.Fatalf("expected 200 claim, got %d body=%s", cl.Status, cl.Body)
	}
	var clData struct {
		Job *actions.PrintJob `json:"job"`
	}
	if err := json.Unmarshal([]byte(cl.Body), &clData); err != nil || clData.Job == nil || clData.Job.ID != job.ID {
		t.Fatalf("expected job #%d claimed, got %s err=%v", job.ID, cl.Body, err)
	}

	// Ack marks job printed.
	ack := agentClient.PostJSON(fmt.Sprintf("/api/print-agent/jobs/%d/ack", job.ID), map[string]any{
		"agent_id": hbData.AgentID,
		"ok":       true,
	})
	if ack.Status != 200 {
		t.Fatalf("expected 200 ack, got %d body=%s", ack.Status, ack.Body)
	}
}
