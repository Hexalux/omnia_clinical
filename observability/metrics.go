package observability

import (
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/cache"
)

var (
	StartedAt     = time.Now().UTC()
	requestsTotal atomic.Uint64
	errorsTotal   atomic.Uint64
	latencySumMs  atomic.Uint64
)

// Middleware attaches X-Request-Id and records lightweight HTTP request counters and latency.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	reqID := r.Header.Get("X-Request-Id")
	if reqID == "" {
		reqID = uuid.NewString()
	}
	start := time.Now()
	resp := next(r)
	elapsedMs := uint64(time.Since(start).Milliseconds())

	requestsTotal.Add(1)
	latencySumMs.Add(elapsedMs)
	if resp != nil {
		if resp.Status >= 500 {
			errorsTotal.Add(1)
		}
		resp = resp.WithHeader("X-Request-Id", reqID)
	}
	return resp
}

func RenderPrometheus() string {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	hits, misses, cacheSize := cache.CatalogCache.Stats()
	reqs := requestsTotal.Load()
	errs := errorsTotal.Load()
	latSum := latencySumMs.Load()
	uptime := int64(time.Since(StartedAt).Seconds())

	var b strings.Builder
	fmt.Fprintf(&b, "# HELP omnia_uptime_seconds Process uptime in seconds\n# TYPE omnia_uptime_seconds gauge\nomnia_uptime_seconds %d\n", uptime)
	fmt.Fprintf(&b, "# HELP omnia_http_requests_total Total HTTP requests observed\n# TYPE omnia_http_requests_total counter\nomnia_http_requests_total %d\n", reqs)
	fmt.Fprintf(&b, "# HELP omnia_http_errors_5xx_total Total 5xx HTTP responses\n# TYPE omnia_http_errors_5xx_total counter\nomnia_http_errors_5xx_total %d\n", errs)
	fmt.Fprintf(&b, "# HELP omnia_http_latency_ms_sum Cumulative HTTP latency in milliseconds\n# TYPE omnia_http_latency_ms_sum counter\nomnia_http_latency_ms_sum %d\n", latSum)
	fmt.Fprintf(&b, "# HELP omnia_catalog_cache_hits_total Catalog LRU cache hits\n# TYPE omnia_catalog_cache_hits_total counter\nomnia_catalog_cache_hits_total %d\n", hits)
	fmt.Fprintf(&b, "# HELP omnia_catalog_cache_misses_total Catalog LRU cache misses\n# TYPE omnia_catalog_cache_misses_total counter\nomnia_catalog_cache_misses_total %d\n", misses)
	fmt.Fprintf(&b, "# HELP omnia_catalog_cache_entries Current entries in catalog LRU cache\n# TYPE omnia_catalog_cache_entries gauge\nomnia_catalog_cache_entries %d\n", cacheSize)
	fmt.Fprintf(&b, "# HELP omnia_go_goroutines Current number of goroutines\n# TYPE omnia_go_goroutines gauge\nomnia_go_goroutines %d\n", runtime.NumGoroutine())
	fmt.Fprintf(&b, "# HELP omnia_go_heap_alloc_bytes Current heap allocation in bytes\n# TYPE omnia_go_heap_alloc_bytes gauge\nomnia_go_heap_alloc_bytes %d\n", mem.HeapAlloc)
	return b.String()
}
