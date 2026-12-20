package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// publicSSRPaths are the public pages that search engines and AI assistants
// read without running JavaScript.
var publicSSRPaths = []string{
	"/",
	"/especialidades",
	"/planes",
	"/seguridad-nom024",
	"/directorio",
	"/terminos",
	"/privacidad",
}

const ssrMarker = "ssr-rendered-by-node"

// fakeSSRServer answers like `node bootstrap/ssr/app.js`: it receives the
// Inertia page as JSON on POST /render and returns its head and body HTML.
func fakeSSRServer(t *testing.T) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/render" {
			http.NotFound(w, r)
			return
		}
		var page struct {
			Component string `json:"component"`
		}
		if err := json.NewDecoder(r.Body).Decode(&page); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"head": []string{},
			"body": `<div id="app" data-server-rendered="true"><h1 class="` + ssrMarker + `">` + page.Component + `</h1></div>`,
		})
	}))
	t.Cleanup(srv.Close)

	return srv
}

func ssrClient(t *testing.T, ssrURL string) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"INERTIA_SSR":     "true",
		"INERTIA_SSR_URL": ssrURL,
	}))
}

func TestPublicPagesUseServerSideRenderedHTML(t *testing.T) {
	client := ssrClient(t, fakeSSRServer(t).URL)

	for _, path := range publicSSRPaths {
		client.Get(path).
			AssertOK().
			AssertSee(ssrMarker).
			// The page JSON for the browser only goes in the body when SSR is off.
			AssertDontSee(`<script data-page="app" type="application/json">`)
	}
}

func TestPublicPagesSendTheirOwnTitleFromTheServer(t *testing.T) {
	client := tests.New(t)

	for path, title := range map[string]string{
		"/":                 "Omnia Clinical | ERP Médico, ECE NOM-024 y CFDI 4.0 en México",
		"/especialidades":   "13 Plantillas Clínicas por Especialidad NOM | Omnia Clinical",
		"/planes":           "Planes SaaS y On-Premise | Omnia Clinical",
		"/seguridad-nom024": "Seguridad, RLS PostgreSQL 17 y Cumplimiento NOM-024 | Omnia Clinical",
		"/directorio":       "Directorio Médico | Omnia Clinical",
		"/terminos":         "Términos y Condiciones — Omnia Clinical",
		"/privacidad":       "Aviso de Privacidad Integral — Omnia Clinical",
	} {
		client.Get(path).
			AssertOK().
			AssertSee(`<title data-inertia="title">` + title + `</title>`)
	}
}

func TestPrivatePagesAreNotServerSideRendered(t *testing.T) {
	client := ssrClient(t, fakeSSRServer(t).URL)

	for _, path := range []string{"/login", "/register"} {
		client.Get(path).
			AssertOK().
			AssertDontSee(ssrMarker).
			AssertSee(`<script data-page="app" type="application/json">`)
	}
}

func TestPublicPagesFallBackToBrowserRenderingWhenSSRServerIsDown(t *testing.T) {
	// A server that has stopped: every request to it is refused.
	down := httptest.NewServer(http.NotFoundHandler())
	downURL := down.URL
	down.Close()

	client := ssrClient(t, downURL)

	for _, path := range publicSSRPaths {
		client.Get(path).
			AssertOK().
			AssertDontSee(ssrMarker).
			AssertSee(`<script data-page="app" type="application/json">`).
			AssertSee(`<div id="app"></div>`)
	}
}

func TestPublicPagesFallBackToBrowserRenderingWhenSSRServerFails(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "render failed", http.StatusInternalServerError)
	}))
	t.Cleanup(failing.Close)

	client := ssrClient(t, failing.URL)

	for _, path := range publicSSRPaths {
		client.Get(path).
			AssertOK().
			AssertSee(`<script data-page="app" type="application/json">`).
			AssertSee(`<div id="app"></div>`)
	}
}

func TestPlansAndLLMsTxtExposeReadablePricingForAIAgents(t *testing.T) {
	client := tests.New(t)

	client.Get("/planes").
		AssertOK().
		AssertSee(`application/ld+json`).
		AssertSee(`OfferCatalog`).
		AssertSee(`Consultorio Esencial`).
		AssertSee(`$790 MXN/mes`).
		AssertSee(`$7,584 MXN/año`).
		AssertSee(`$1,690 MXN/mes`).
		AssertSee(`$4,990 MXN/mes`).
		AssertSee(`$14,900 MXN/mes`).
		AssertSee(`$28,000 MXN/mes`).
		AssertSee(`Paquetes Add-On flexibles`)

	client.Get("/llms.txt").
		AssertOK().
		AssertSee(`## Planes y precios (MXN + IVA)`).
		AssertSee(`Consultorio Esencial`).
		AssertSee(`$790 MXN/mes`).
		AssertSee(`$16,224 MXN/año`).
		AssertSee(`$47,904 MXN/año`).
		AssertSee(`$143,040 MXN/año`).
		AssertSee(`$268,800 MXN/año`).
		AssertSee(`Almacenamiento Clínico (GB)`)
}
