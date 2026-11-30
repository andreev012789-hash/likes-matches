package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID(t *testing.T) {
	tests := []struct {
		name     string
		incoming string
		wantKeep bool
	}{
		{name: "client id", incoming: "serega-1", wantKeep: true},
		{name: "exactly 64", incoming: strings.Repeat("a", 64), wantKeep: true},
		{name: "empty", incoming: "", wantKeep: false},
		{name: "too long", incoming: strings.Repeat("a", 65), wantKeep: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var inContext string
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				inContext = requestIDFrom(r.Context())
			})

			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			req.Header.Set(requestIDHeader, tt.incoming)
			rec := httptest.NewRecorder()

			requestID(next).ServeHTTP(rec, req)

			got := rec.Header().Get(requestIDHeader)
			if got == "" {
				t.Fatal("response id is empty")
			}
			if inContext != got {
				t.Errorf("context id = %q, response id = %q", inContext, got)
			}
			if kept := got == tt.incoming; kept != tt.wantKeep {
				t.Errorf("kept = %v, want %v", kept, tt.wantKeep)
			}
		})
	}
}
