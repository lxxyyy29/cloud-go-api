// cloud-go-api: ops-pilot cloud test type 5.
// Go standard-library HTTP service, Docker-containerised, source in a
// public Git repo. Fault mode panics in the orders path; the recover
// middleware logs the full multi-line goroutine stack (runtime/debug.Stack)
// so ops-pilot can be tested on stack parsing and source line lookup.
//
// Endpoints:
//
//	GET /health /metrics /api/orders     (open)
//	GET /fault/on /fault/off /logs       (X-Test-Token required)
//
// Fault on: /health 503, /api/orders 500, metrics fault_enabled=1.
package main

import (
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"cloud-go-api/internal/fault"
	"cloud-go-api/internal/httpx"
	"cloud-go-api/internal/orders"
)

const serviceName = "cloud-go-api"

var (
	state   = &fault.State{}
	logs    = &httpx.LogBuffer{}
	svc     = orders.NewService()
	started = time.Now()
)

func uptime() int64 { return int64(time.Since(started).Seconds()) }

// recoverMiddleware turns a panic into a 500 and logs the panic value
// plus the full multi-line goroutine stack trace.
func recoverMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				state.IncErr()
				stack := string(debug.Stack())
				logs.Add("error", fmt.Sprintf("panic recovered: %v", rec))
				logs.AddRaw("goroutine stack trace:\n" + stack)
				httpx.SendJSON(w, http.StatusInternalServerError, map[string]any{
					"error":   fmt.Sprintf("%v", rec),
					"service": serviceName,
				})
			}
		}()
		next(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if state.Fault() {
		state.IncErr()
		logs.Add("error", "health DOWN: orders connection pool exhausted (simulated)")
		httpx.SendJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":         "DOWN",
			"service":        serviceName,
			"fault":          true,
			"uptime_seconds": uptime(),
			"components": map[string]any{
				"orders": map[string]any{"status": "DOWN", "detail": "connection pool exhausted (simulated)"},
			},
		})
		return
	}
	httpx.SendJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"service":        serviceName,
		"fault":          false,
		"uptime_seconds": uptime(),
	})
}

func handleMetrics(w http.ResponseWriter, r *http.Request) {
	faultVal := 0
	up := 1
	if state.Fault() {
		faultVal = 1
		up = 0
	}
	body := fmt.Sprintf(`# HELP http_requests_total Total HTTP requests
# TYPE http_requests_total counter
http_requests_total %d
# HELP http_errors_total Total HTTP errors
# TYPE http_errors_total counter
http_errors_total %d
# HELP fault_enabled Simulated fault flag
# TYPE fault_enabled gauge
fault_enabled %d
# HELP orders_total Orders served
# TYPE orders_total counter
orders_total %d
uptime_seconds %d
up{service=%q,job=%q} %d
`, state.ReqTotal(), state.ErrTotal(), faultVal, state.OrdersTotal(),
		uptime(), serviceName, serviceName, up)
	httpx.SendText(w, http.StatusOK, body)
}

func handleOrders(w http.ResponseWriter, r *http.Request) {
	// Panics in fault mode; recoverMiddleware logs the stack and 500s.
	list := svc.List(state.Fault())
	state.IncOrders()
	httpx.SendJSON(w, http.StatusOK, map[string]any{
		"orders":  list,
		"service": serviceName,
	})
}

func handleFault(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state.SetFault(on)
		if on {
			logs.Add("error", "fault injected: orders connection pool exhausted (simulated)")
		} else {
			logs.Add("info", "fault recovered")
		}
		httpx.SendJSON(w, http.StatusOK, map[string]any{
			"fault":   on,
			"service": serviceName,
		})
	}
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	lines := logs.Tail(200)
	body := strings.Join(lines, "\n")
	if body != "" {
		body += "\n"
	}
	httpx.SendText(w, http.StatusOK, body)
}

// requireToken guards /fault/* and /logs with X-Test-Token.
func requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !httpx.Authed(r) {
			state.IncErr()
			logs.Add("warn", "unauthorized "+r.URL.Path)
			httpx.SendJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	wrap := func(h http.HandlerFunc) http.HandlerFunc {
		return recoverMiddleware(func(w http.ResponseWriter, r *http.Request) {
			state.IncReq()
			h(w, r)
		})
	}
	mux.HandleFunc("/health", wrap(handleHealth))
	mux.HandleFunc("/metrics", wrap(handleMetrics))
	mux.HandleFunc("/api/orders", wrap(handleOrders))
	mux.HandleFunc("/fault/on", wrap(requireToken(handleFault(true))))
	mux.HandleFunc("/fault/off", wrap(requireToken(handleFault(false))))
	mux.HandleFunc("/logs", wrap(requireToken(handleLogs)))
	mux.HandleFunc("/", wrap(func(w http.ResponseWriter, r *http.Request) {
		state.IncErr()
		logs.Add("warn", "404 "+r.Method+" "+r.URL.Path)
		httpx.SendJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
	}))

	logs.Add("info", serviceName+" listening on :"+port)
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		logs.Add("error", "server exited: "+err.Error())
		os.Exit(1)
	}
}
