package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Version is injected at build time via:
// -ldflags "-X main.Version=1.1.0"
var Version = "1.1.0"

type EdgeMutation struct {
	ClientMutationID string          `json:"client_mutation_id"`
	DeviceID         string          `json:"device_id"`
	SedeID           *int64          `json:"sede_id,omitempty"`
	EntityType       string          `json:"entity_type"`
	Action           string          `json:"action"`
	Payload          json.RawMessage `json:"payload"`
	CreatedAtClient  string          `json:"created_at_client"`
}

type OutboxStore struct {
	mu   sync.Mutex
	path string
}

type versionState struct {
	mu              sync.RWMutex
	latestVersion   string
	updateAvailable bool
	checkedAt       string
}

func (v *versionState) set(latest string, available bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.latestVersion = latest
	v.updateAvailable = available
	v.checkedAt = time.Now().UTC().Format(time.RFC3339)
}

func (v *versionState) snapshot() (latest string, available bool, checkedAt string) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.latestVersion, v.updateAvailable, v.checkedAt
}

func NewOutboxStore(path string) (*OutboxStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	return &OutboxStore{path: path}, nil
}

func (s *OutboxStore) Append(m EdgeMutation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func (s *OutboxStore) LoadAll() ([]EdgeMutation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var items []EdgeMutation
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var m EdgeMutation
		if err := json.Unmarshal(line, &m); err == nil && m.ClientMutationID != "" {
			items = append(items, m)
		}
	}
	return items, sc.Err()
}

func (s *OutboxStore) Rewrite(items []EdgeMutation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	for _, m := range items {
		raw, err := json.Marshal(m)
		if err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
			return err
		}
		if _, err := f.Write(append(raw, '\n')); err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
			return err
		}
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.path)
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
		if name := strings.TrimSpace(line); name != "" {
			list = append(list, name)
		}
	}
	return list
}

func sendTCP9100(target, text string) error {
	addr := strings.TrimSpace(target)
	if addr == "" {
		return fmt.Errorf("target de impresora requerido")
	}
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
	// Pass printer name via environment variable to avoid PowerShell injection (CWE-78).
	cmd := exec.Command("powershell", "-NoProfile", "-Command", "$text = [Console]::In.ReadToEnd(); $text | Out-Printer -Name $env:OMNIA_PRINTER_NAME")
	cmd.Env = append(os.Environ(), "OMNIA_PRINTER_NAME="+printerName)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func checkCloudVersion(client *http.Client, cloudURL string, vs *versionState) {
	if strings.TrimSpace(cloudURL) == "" {
		return
	}
	endpoint := strings.TrimRight(cloudURL, "/") + "/api/version"
	resp, err := client.Get(endpoint)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	var body struct {
		Version string `json:"version"`
		App     string `json:"app"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return
	}
	latest := strings.TrimPrefix(strings.TrimSpace(body.Version), "v")
	if latest == "" {
		latest = strings.TrimPrefix(strings.TrimSpace(body.App), "v")
	}
	current := strings.TrimPrefix(strings.TrimSpace(Version), "v")
	available := latest != "" && latest != current
	vs.set(latest, available)
	if available {
		log.Printf("version check: local=%s cloud=%s (update available)", current, latest)
	}
}

func syncOnce(client *http.Client, store *OutboxStore, cloudURL, token string) (synced, remaining int, err error) {
	items, err := store.LoadAll()
	if err != nil || len(items) == 0 {
		return 0, len(items), err
	}
	batch := items
	if len(batch) > 50 {
		batch = items[:50]
	}
	body, err := json.Marshal(map[string]any{"mutations": batch})
	if err != nil {
		return 0, len(items), err
	}
	endpoint := strings.TrimRight(cloudURL, "/") + "/api/v1/sync/push"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, len(items), err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, len(items), err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, len(items), fmt.Errorf("sync http %d", resp.StatusCode)
	}
	var out struct {
		Results []struct {
			ClientMutationID string `json:"client_mutation_id"`
			Status           string `json:"status"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, len(items), err
	}
	done := make(map[string]bool, len(out.Results))
	for _, r := range out.Results {
		if r.Status == "applied" || r.Status == "duplicate" {
			done[r.ClientMutationID] = true
		}
	}
	var keep []EdgeMutation
	for _, m := range items {
		if done[m.ClientMutationID] {
			synced++
			continue
		}
		keep = append(keep, m)
	}
	if err := store.Rewrite(keep); err != nil {
		return synced, len(items), err
	}
	return synced, len(keep), nil
}

func buildHandler(store *OutboxStore, client *http.Client, cloudURL, token, deviceID string, vs *versionState) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/edge/version", func(w http.ResponseWriter, r *http.Request) {
		latest, available, checkedAt := vs.snapshot()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"version":          Version,
			"latest_version":   latest,
			"update_available": available,
			"checked_at":       checkedAt,
		})
	})
	mux.HandleFunc("/edge/health", func(w http.ResponseWriter, r *http.Request) {
		items, _ := store.LoadAll()
		latest, available, _ := vs.snapshot()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":           "ok",
			"version":          Version,
			"latest_version":   latest,
			"update_available": available,
			"device_id":        deviceID,
			"pending":          len(items),
			"features":         []string{"offline_sync", "tcp9100_print", "windows_spooler", "version_check"},
		})
	})
	mux.HandleFunc("/edge/printers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"printers": discoverSystemPrinters()})
	})
	mux.HandleFunc("/edge/print", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1*1024*1024)
		var req struct {
			Target         string `json:"target"`
			ConnectionType string `json:"connection_type"`
			Text           string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		var perr error
		switch strings.ToLower(strings.TrimSpace(req.ConnectionType)) {
		case "windows_spooler", "spooler":
			perr = sendWindowsSpooler(req.Target, req.Text)
		default:
			perr = sendTCP9100(req.Target, req.Text)
		}
		w.Header().Set("Content-Type", "application/json")
		if perr != nil {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": perr.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})
	mux.HandleFunc("/edge/queue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		items, err := store.LoadAll()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "count": len(items)})
	})
	mux.HandleFunc("/edge/enqueue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2*1024*1024)
		var m EdgeMutation
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(m.DeviceID) == "" {
			m.DeviceID = deviceID
		}
		if strings.TrimSpace(m.CreatedAtClient) == "" {
			m.CreatedAtClient = time.Now().UTC().Format(time.RFC3339)
		}
		if err := store.Append(m); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "queued", "client_mutation_id": m.ClientMutationID})
	})
	mux.HandleFunc("/edge/sync", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		synced, remaining, err := syncOnce(client, store, cloudURL, token)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "remaining": remaining})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"synced": synced, "remaining": remaining})
	})
	return mux
}

func main() {
	cloudURL := flag.String("cloud-url", os.Getenv("OMNIA_CLOUD_URL"), "Omnia Clinical Cloud base URL")
	token := flag.String("token", os.Getenv("OMNIA_EDGE_TOKEN"), "Bearer token for /api/v1/sync/push")
	deviceID := flag.String("device-id", os.Getenv("OMNIA_EDGE_DEVICE_ID"), "Unique device identifier")
	storePath := flag.String("store", "./data/omnia-edge-outbox.jsonl", "Local append-safe outbox file path")
	listen := flag.String("listen", "127.0.0.1:8787", "Local HTTP listen address for Android/POS/web client")
	interval := flag.Duration("interval", 30*time.Second, "Background sync interval")
	flag.Parse()

	if strings.TrimSpace(*deviceID) == "" {
		host, _ := os.Hostname()
		if host == "" {
			host = "edge-node"
		}
		*deviceID = host
	}
	store, err := NewOutboxStore(*storePath)
	if err != nil {
		log.Fatalf("failed to initialize edge store: %v", err)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	vs := &versionState{}

	if strings.TrimSpace(*cloudURL) != "" {
		go checkCloudVersion(client, *cloudURL, vs)
		go func() {
			ticker := time.NewTicker(*interval)
			defer ticker.Stop()
			for range ticker.C {
				synced, rem, serr := syncOnce(client, store, *cloudURL, *token)
				if serr != nil {
					log.Printf("edge sync deferred (%d pending): %v", rem, serr)
				} else if synced > 0 {
					log.Printf("edge sync applied %d mutation(s), %d remaining", synced, rem)
				}
			}
		}()
	}

	log.Printf("omnia-edge (unified sync + print + version) v%s listening on http://%s (device=%s)", Version, *listen, *deviceID)
	srv := &http.Server{
		Addr:              *listen,
		Handler:           buildHandler(store, client, *cloudURL, *token, *deviceID, vs),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
