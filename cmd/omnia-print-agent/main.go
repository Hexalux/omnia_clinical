package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Version is injected at build time via:
// GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=1.5.0" -o omnia-print-agent-windows-amd64.exe ./cmd/omnia-print-agent
var Version = "1.5.0"

type JobPayload struct {
	ID             int64   `json:"id"`
	Title          string  `json:"title"`
	PayloadText    string  `json:"payload_text"`
	PrinterTarget  *string `json:"printer_target"`
	ConnectionType *string `json:"connection_type"`
}

func discoverSystemPrinters() []string {
	if runtime.GOOS != "windows" {
		return []string{}
	}
	cmd := exec.Command("powershell", "-NoProfile", "-Command", "Get-Printer | Select-Object -ExpandProperty Name")
	out, err := cmd.Output()
	if err != nil {
		return []string{}
	}
	var list []string
	for _, line := range strings.Split(string(out), "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			list = append(list, name)
		}
	}
	return list
}

func sendTCP9100(target, text string) error {
	addr := strings.TrimSpace(target)
	if !strings.Contains(addr, ":") {
		addr += ":9100"
	}
	conn, err := net.DialTimeout("tcp", addr, 8*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte(text + "\n\n\n"))
	return err
}

func sendWindowsSpooler(printerName, text string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("spooler de Windows solo disponible en Windows")
	}
	// Pass printer name via environment variable to avoid PowerShell string interpolation/injection.
	cmd := exec.Command("powershell", "-NoProfile", "-Command", "$text = [Console]::In.ReadToEnd(); $text | Out-Printer -Name $env:OMNIA_PRINTER_NAME")
	cmd.Env = append(os.Environ(), "OMNIA_PRINTER_NAME="+printerName)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func postJSON(client *http.Client, url, token string, body any, out any) (int, error) {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Print-Agent-Token", token)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode, nil
}

func main() {
	server := flag.String("server", os.Getenv("OMNIA_SERVER_URL"), "URL base de Omnia Clinical (ej. https://omniaclinical.hexalux.mx)")
	token := flag.String("token", os.Getenv("OMNIA_PRINT_AGENT_TOKEN"), "Token de sucursal generado en Integraciones -> Agente de Impresión")
	hostName, _ := os.Hostname()
	name := flag.String("name", hostName, "Nombre visible de este equipo")
	interval := flag.Duration("interval", 5*time.Second, "Intervalo de sondeo de cola")
	flag.Parse()

	base := strings.TrimRight(strings.TrimSpace(*server), "/")
	if base == "" || strings.TrimSpace(*token) == "" {
		log.Fatalf("uso: omnia-print-agent --server https://tu-dominio --token opa_...")
	}

	installID := fmt.Sprintf("%s-%s", runtime.GOOS, strings.ToLower(strings.ReplaceAll(*name, " ", "-")))
	client := &http.Client{Timeout: 15 * time.Second}
	log.Printf("Omnia Print Agent v%s iniciado en %s (server=%s)", Version, *name, base)

	var agentID int64
	lastHB := time.Time{}

	for {
		if time.Since(lastHB) >= 20*time.Second || agentID == 0 {
			var hbResp struct {
				AgentID         int64  `json:"agent_id"`
				LatestVersion   string `json:"latest_version"`
				UpdateAvailable bool   `json:"update_available"`
				DownloadURL     string `json:"download_url"`
				Revoked         bool   `json:"revoked"`
			}
			code, err := postJSON(client, base+"/api/print-agent/heartbeat", *token, map[string]any{
				"installation_id": installID,
				"name":            *name,
				"platform":        runtime.GOOS,
				"version":         Version,
				"install_type":    "windows-exe",
				"capabilities": map[string]any{
					"network": true,
					"system":  discoverSystemPrinters(),
				},
			}, &hbResp)
			if err != nil || code >= 300 {
				log.Printf("heartbeat falló (HTTP %d): %v", code, err)
			} else {
				agentID = hbResp.AgentID
				lastHB = time.Now()
				if hbResp.Revoked {
					log.Fatalf("este equipo fue revocado desde el panel de Omnia Clinical")
				}
				if hbResp.UpdateAvailable {
					log.Printf("ACTUALIZACIÓN DISPONIBLE: local=%s oficial=%s descarga=%s", Version, hbResp.LatestVersion, hbResp.DownloadURL)
				}
			}
		}

		var claimResp struct {
			Job *JobPayload `json:"job"`
		}
		code, err := postJSON(client, base+"/api/print-agent/jobs/claim", *token, map[string]any{
			"installation_id": installID,
			"name":            *name,
			"version":         Version,
		}, &claimResp)
		if err == nil && code == 200 && claimResp.Job != nil {
			job := claimResp.Job
			var printErr error
			connType := "network"
			if job.ConnectionType != nil && *job.ConnectionType != "" {
				connType = strings.ToLower(*job.ConnectionType)
			}
			target := ""
			if job.PrinterTarget != nil {
				target = strings.TrimSpace(*job.PrinterTarget)
			}
			log.Printf("imprimiendo trabajo #%d (%s) via %s -> %s", job.ID, job.Title, connType, target)
			switch {
			case target == "":
				printErr = fmt.Errorf("el trabajo no tiene impresora destino configurada")
			case connType == "system":
				printErr = sendWindowsSpooler(target, job.PayloadText)
			default:
				printErr = sendTCP9100(target, job.PayloadText)
			}
			errMsg := ""
			ok := true
			if printErr != nil {
				ok = false
				errMsg = printErr.Error()
				log.Printf("error imprimiendo #%d: %v", job.ID, printErr)
			}
			_, _ = postJSON(client, fmt.Sprintf("%s/api/print-agent/jobs/%d/ack", base, job.ID), *token, map[string]any{
				"agent_id": agentID,
				"ok":       ok,
				"error":    errMsg,
			}, nil)
		}

		time.Sleep(*interval)
	}
}
