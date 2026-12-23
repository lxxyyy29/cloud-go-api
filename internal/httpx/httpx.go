// Package httpx provides JSON responses, token auth and an in-memory
// log ring buffer served by /logs. Log lines also go to stdout so
// `docker logs cloud-go-api` shows the same multi-line stack traces.
package httpx

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

const serviceName = "cloud-go-api"

type LogBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (b *LogBuffer) Add(level, msg string) {
	line := fmt.Sprintf(`{"level":%q,"msg":%q,"service":%q,"ts":%d}`,
		level, msg, serviceName, time.Now().Unix())
	b.mu.Lock()
	b.lines = append(b.lines, line)
	if len(b.lines) > 500 {
		b.lines = b.lines[len(b.lines)-500:]
	}
	b.mu.Unlock()
	fmt.Println(line)
}

// AddRaw appends pre-formatted multi-line text (stack traces) verbatim.
func (b *LogBuffer) AddRaw(text string) {
	b.mu.Lock()
	b.lines = append(b.lines, text)
	if len(b.lines) > 500 {
		b.lines = b.lines[len(b.lines)-500:]
	}
	b.mu.Unlock()
	fmt.Println(text)
}

func (b *LogBuffer) Tail(n int) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.lines) <= n {
		out := make([]string, len(b.lines))
		copy(out, b.lines)
		return out
	}
	out := make([]string, n)
	copy(out, b.lines[len(b.lines)-n:])
	return out
}

func SendJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func SendText(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

// Authed checks X-Test-Token against TEST_TOKEN from the environment.
// The token is injected via docker --env-file and never lives in source.
func Authed(r *http.Request) bool {
	token := os.Getenv("TEST_TOKEN")
	if token == "" {
		return false
	}
	given := r.Header.Get("X-Test-Token")
	return subtle.ConstantTimeCompare([]byte(token), []byte(given)) == 1
}
