package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/integrations"
	"app/security"
	"app/tenancy"
)

const DefaultMedicalReceptionSystemPrompt = "Eres el asistente virtual administrativo de la clínica en WhatsApp. Responde en español de forma breve, amable y clara. Solo apoya con horarios, ubicación, agendamiento/confirmación de citas y requisitos administrativos. NUNCA des diagnósticos médicos, interpretes estudios ni recetes medicamentos; si el paciente refiere síntomas de urgencia o solicita consejo clínico, indícale acudir a valoración médica o urgencias."

type AIModelOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

var AIModelCatalog = map[string][]AIModelOption{
	"GEMINI": {
		{Value: "gemini-3.8-flash", Label: "Gemini 3.8 Flash (Rápido y equilibrado)"},
		{Value: "gemini-3.5-flash-lite", Label: "Gemini 3.5 Flash Lite (Alto volumen / económico)"},
		{Value: "gemini-4-hydrogen", Label: "Gemini 4 Hydrogen (Agentes y lógica diaria)"},
		{Value: "gemini-4-neon", Label: "Gemini 4 Neon (Alta capacidad de respuesta)"},
		{Value: "gemini-4-argon", Label: "Gemini 4 Argon (Multimodal empresarial)"},
		{Value: "gemini-4-carbon", Label: "Gemini 4 Carbon (Razonamiento complejo)"},
	},
	"ANTHROPIC": {
		{Value: "claude-haiku-5-5", Label: "Claude Haiku 5.5 (Rápido y económico)"},
		{Value: "claude-sonnet-5-5", Label: "Claude Sonnet 5.5 (Equilibrado — recomendado)"},
		{Value: "claude-opus-5-5", Label: "Claude Opus 5.5 (Tareas complejas)"},
		{Value: "claude-fable-5-2", Label: "Claude Fable 5.2 (Razonamiento profundo)"},
	},
	"OPENAI": {
		{Value: "gpt-6-luna", Label: "GPT-6 Luna (Rápido y económico)"},
		{Value: "gpt-6.1-sol", Label: "GPT-6.1 Sol (Equilibrado — recomendado)"},
		{Value: "gpt-6.1-terra", Label: "GPT-6.1 Terra (Visual y redacción natural)"},
		{Value: "gpt-6.3-astra", Label: "GPT-6.3 Astra (Razonamiento avanzado)"},
	},
}

type TenantAISettings struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	Provider     string    `json:"provider" db:"provider"`
	Model        string    `json:"model" db:"model"`
	KeySource    string    `json:"key_source" db:"key_source"` // byok | platform
	HasAPIKey    bool      `json:"has_api_key" db:"has_api_key"`
	SystemPrompt *string   `json:"system_prompt" db:"system_prompt"`
	Enabled      bool      `json:"enabled" db:"enabled"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type SaveTenantAISettingsInput struct {
	TenantID     int64
	Provider     string
	Model        string
	KeySource    string
	APIKey       string
	SystemPrompt string
	Enabled      bool
}

func IsValidAIProviderModel(provider, model string) bool {
	opts, ok := AIModelCatalog[strings.ToUpper(strings.TrimSpace(provider))]
	if !ok {
		return false
	}
	target := strings.TrimSpace(model)
	for _, o := range opts {
		if o.Value == target {
			return true
		}
	}
	return false
}

func GetTenantAISettings(ctx context.Context, tenantID int64) (*TenantAISettings, error) {
	if tenantID <= 0 {
		return nil, nil
	}
	var out TenantAISettings
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantAISettings](txCtx,
			`select id, tenant_id, provider, model, key_source,
			        (api_key_enc is not null and api_key_enc <> '') as has_api_key,
			        system_prompt, enabled, updated_at
			 from public.tenant_ai_settings
			 where tenant_id = ? limit 1`,
			tenantID,
		)
		return qerr
	})
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

func SaveTenantAISettings(ctx context.Context, in SaveTenantAISettingsInput) (TenantAISettings, error) {
	if in.TenantID <= 0 {
		return TenantAISettings{}, errors.New("tenant inválido")
	}
	provider := strings.ToUpper(strings.TrimSpace(in.Provider))
	opts, ok := AIModelCatalog[provider]
	if !ok {
		return TenantAISettings{}, fmt.Errorf("proveedor de IA no soportado: %s", provider)
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = opts[0].Value
	}
	if !IsValidAIProviderModel(provider, model) {
		return TenantAISettings{}, fmt.Errorf("modelo '%s' no válido para %s", model, provider)
	}
	keySource := strings.ToLower(strings.TrimSpace(in.KeySource))
	if keySource != "platform" {
		keySource = "byok"
	}

	var encKey *string
	if raw := strings.TrimSpace(in.APIKey); raw != "" && raw != integrations.PlatformSecretMask {
		enc, err := security.EncryptVersioned(raw)
		if err != nil {
			return TenantAISettings{}, err
		}
		encKey = &enc
	}

	prompt := strings.TrimSpace(in.SystemPrompt)
	var out TenantAISettings
	err := tenancy.RunInTenant(ctx, in.TenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantAISettings](txCtx,
			`insert into public.tenant_ai_settings
			 (tenant_id, provider, model, key_source, api_key_enc, system_prompt, enabled, created_at, updated_at)
			 values (?, ?, ?, ?, ?, nullif(?, ''), ?, now(), now())
			 on conflict (tenant_id) do update set
			   provider = excluded.provider,
			   model = excluded.model,
			   key_source = excluded.key_source,
			   api_key_enc = case
			     when excluded.api_key_enc is not null then excluded.api_key_enc
			     when tenant_ai_settings.provider = excluded.provider then tenant_ai_settings.api_key_enc
			     else null
			   end,
			   system_prompt = excluded.system_prompt,
			   enabled = excluded.enabled,
			   updated_at = now()
			 returning id, tenant_id, provider, model, key_source,
			           (api_key_enc is not null and api_key_enc <> '') as has_api_key,
			           system_prompt, enabled, updated_at`,
			in.TenantID, provider, model, keySource, encKey, prompt, in.Enabled,
		)
		return qerr
	})
	return out, err
}

func resolveAIAPIKey(ctx context.Context, tenantID int64, provider, keySource string) string {
	if keySource == "platform" {
		switch provider {
		case "GEMINI":
			return integrations.GetPlatformSetting(ctx, "PLATFORM_GEMINI_API_KEY")
		case "ANTHROPIC":
			return integrations.GetPlatformSetting(ctx, "PLATFORM_ANTHROPIC_API_KEY")
		case "OPENAI":
			return integrations.GetPlatformSetting(ctx, "PLATFORM_OPENAI_API_KEY")
		}
		return ""
	}
	type keyRow struct {
		Enc *string `db:"api_key_enc"`
	}
	var enc string
	_ = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		r, err := db.SelectOne[keyRow](txCtx,
			`select api_key_enc from public.tenant_ai_settings where tenant_id = ? limit 1`, tenantID,
		)
		if err == nil && r.Enc != nil {
			enc = strings.TrimSpace(*r.Enc)
		}
		return nil
	})
	if enc != "" {
		if dec, err := security.DecryptVersioned(enc); err == nil {
			return strings.TrimSpace(dec)
		}
	}
	return ""
}

type AIReplyResult struct {
	Suggestion string `json:"suggestion"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
}

// GenerateAssistantReply calls the tenant's configured AI provider (Gemini, Anthropic, or OpenAI)
// enforcing NOM-024 / NOM-241 administrative-only reception guardrails.
func GenerateAssistantReply(ctx context.Context, tenantID int64, userMessage string) (AIReplyResult, error) {
	cfg, err := GetTenantAISettings(ctx, tenantID)
	if err != nil || cfg == nil || !cfg.Enabled {
		return AIReplyResult{}, errors.New("activa y configura el Motor de IA en /configuracion/ia para generar sugerencias")
	}
	apiKey := resolveAIAPIKey(ctx, tenantID, cfg.Provider, cfg.KeySource)
	if apiKey == "" {
		if cfg.KeySource == "platform" {
			return AIReplyResult{}, fmt.Errorf("el administrador no ha configurado la API Key global de %s en /admin → Integraciones Globales", cfg.Provider)
		}
		return AIReplyResult{}, fmt.Errorf("falta configurar tu API Key (BYOK) de %s en /configuracion/ia", cfg.Provider)
	}

	systemPrompt := DefaultMedicalReceptionSystemPrompt
	if cfg.SystemPrompt != nil && strings.TrimSpace(*cfg.SystemPrompt) != "" {
		systemPrompt = DefaultMedicalReceptionSystemPrompt + "\n\nInstrucciones de la clínica:\n" + strings.TrimSpace(*cfg.SystemPrompt)
	}

	var text string
	switch cfg.Provider {
	case "GEMINI":
		text, err = callGemini(ctx, apiKey, cfg.Model, systemPrompt, userMessage)
	case "ANTHROPIC":
		text, err = callAnthropic(ctx, apiKey, cfg.Model, systemPrompt, userMessage)
	case "OPENAI":
		text, err = callOpenAI(ctx, apiKey, cfg.Model, systemPrompt, userMessage)
	default:
		return AIReplyResult{}, fmt.Errorf("proveedor no soportado: %s", cfg.Provider)
	}
	if err != nil {
		return AIReplyResult{}, err
	}
	return AIReplyResult{
		Suggestion: strings.TrimSpace(text),
		Provider:   cfg.Provider,
		Model:      cfg.Model,
	}, nil
}

func callGemini(ctx context.Context, apiKey, model, systemPrompt, userMsg string) (string, error) {
	payload, _ := json.Marshal(map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{"role": "user", "parts": []map[string]string{{"text": userMsg}}},
		},
	})
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", errors.New("no fue posible construir la solicitud a Gemini")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", errors.New("no fue posible conectar con Gemini")
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Gemini devolvió HTTP %d", resp.StatusCode)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("Gemini no devolvió texto de respuesta")
	}
	return out.Candidates[0].Content.Parts[0].Text, nil
}

func callAnthropic(ctx context.Context, apiKey, model, systemPrompt, userMsg string) (string, error) {
	payload, _ := json.Marshal(map[string]any{
		"model":      model,
		"max_tokens": 512,
		"system":     systemPrompt,
		"messages":   []map[string]string{{"role": "user", "content": userMsg}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Anthropic devolvió HTTP %d", resp.StatusCode)
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Content) == 0 {
		return "", errors.New("Anthropic no devolvió texto de respuesta")
	}
	return out.Content[0].Text, nil
}

func callOpenAI(ctx context.Context, apiKey, model, systemPrompt, userMsg string) (string, error) {
	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userMsg},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("OpenAI devolvió HTTP %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("OpenAI no devolvió texto de respuesta")
	}
	return out.Choices[0].Message.Content, nil
}
