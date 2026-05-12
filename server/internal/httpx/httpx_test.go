package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWithCORSAllowsAudioRangeHeaders(t *testing.T) {
	handler := WithCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodOptions, "/api/music/stream", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	resp := rec.Result()
	defer resp.Body.Close()

	allowed := resp.Header.Get("Access-Control-Allow-Headers")
	if !strings.Contains(allowed, "Range") {
		t.Fatalf("Access-Control-Allow-Headers = %q", allowed)
	}
	exposed := resp.Header.Get("Access-Control-Expose-Headers")
	if !strings.Contains(exposed, "Content-Range") {
		t.Fatalf("Access-Control-Expose-Headers = %q", exposed)
	}
}
