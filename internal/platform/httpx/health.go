package httpx

import (
	"context"
	"net/http"
	"time"
)

// Pinger is satisfied by *sql.DB and test stubs used by /healthz.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Healthz returns a handler that reports database reachability.
// 200 {"status":"ok"} when ping succeeds; 503 {"status":"unavailable"} otherwise.
func Healthz(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
