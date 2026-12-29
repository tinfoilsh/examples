package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestProxyAssignsOneIDPerAttempt(t *testing.T) {
	t.Setenv("TINFOIL_API_KEY", "test-key")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	var forwarded []string
	http.DefaultTransport = transportFunc(func(r *http.Request) (*http.Response, error) {
		forwarded = append(forwarded, r.Header.Get(clientRequestIDHeader))
		if r.Header.Get(usageMetricsRequestHeader) != "true" || r.Header.Get("Ehbp-Encapsulated-Key") != "sealed" {
			t.Fatal("missing usage or encryption header")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{clientRequestIDHeader: {"upstream-value"}},
			Body:       io.NopCloser(strings.NewReader("ciphertext")),
		}, nil
	})
	clientID := uuid.NewString()
	send := func(origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
		r.Header.Set(enclaveURLHeader, origin)
		r.Header.Set(clientRequestIDHeader, clientID)
		r.Header.Set("Ehbp-Encapsulated-Key", "sealed")
		w := httptest.NewRecorder()
		proxyHandler(w, r)
		return w
	}
	for i, origin := range []string{routerOrigin, routerZeroOrigin} {
		w := send(origin)
		id := w.Header().Get(clientRequestIDHeader)
		if w.Code != http.StatusOK || w.Body.String() != "ciphertext" || len(forwarded) != i+1 || id != forwarded[i] {
			t.Fatalf("response ID %q, forwarded %v, HTTP %d", id, forwarded, w.Code)
		}
		if err := uuid.Validate(id); err != nil || id == clientID {
			t.Fatalf("expected a proxy-generated UUID, got %q", id)
		}
	}
	if forwarded[0] == forwarded[1] {
		t.Fatal("reused the request ID on retry")
	}
	if w := send(routerOrigin + ".example.org"); w.Code != http.StatusBadRequest || len(forwarded) != 2 {
		t.Fatal("unapproved router was not rejected before dispatch")
	}
}
