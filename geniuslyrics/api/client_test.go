package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/darui3018823/geniuslyrics/geniuslyrics/api"
)

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	cloned.URL.Scheme = t.target.Scheme
	cloned.URL.Host = t.target.Host
	cloned.Host = t.target.Host
	return t.base.RoundTrip(cloned)
}

func withMockGenius(t *testing.T, handler http.HandlerFunc) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	oldTransport := http.DefaultTransport
	http.DefaultTransport = rewriteTransport{
		target: target,
		base:   oldTransport,
	}
	t.Cleanup(func() {
		http.DefaultTransport = oldTransport
	})
}

func TestSuccessfulRequestReturnsParsedResponse(t *testing.T) {
	withMockGenius(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); got != "kendrick" {
			t.Fatalf("unexpected query: %s", got)
		}
		fmt.Fprint(w, `{"meta":{"status":200},"response":{"hits":[{"id":1,"title":"DNA."}]}}`)
	})

	client := api.NewClient("token", api.WithSleepTime(0))
	resp, err := client.Search(context.Background(), "kendrick", 10, 2)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}

	hits, ok := resp["hits"].([]any)
	if !ok {
		t.Fatalf("hits was %T, want []any", resp["hits"])
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
}

func TestTooManyRequestsRetriesAndEventuallySucceeds(t *testing.T) {
	var calls int32
	withMockGenius(t, func(w http.ResponseWriter, r *http.Request) {
		call := atomic.AddInt32(&calls, 1)
		if call == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"meta":{"status":429,"message":"rate limited"},"response":{}}`)
			return
		}
		fmt.Fprint(w, `{"meta":{"status":200},"response":{"ok":true}}`)
	})

	client := api.NewClient("token", api.WithSleepTime(0), api.WithRetries(1))
	resp, err := client.Search(context.Background(), "retry", 0, 0)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("calls = %d, want 2", got)
	}
	if resp["ok"] != true {
		t.Fatalf("ok = %v, want true", resp["ok"])
	}
}

func TestNonOKMetaStatusReturnsAPIError(t *testing.T) {
	withMockGenius(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"meta":{"status":401,"message":"invalid token"},"response":{}}`)
	})

	client := api.NewClient("bad-token", api.WithSleepTime(0), api.WithRetries(0))
	_, err := client.Search(context.Background(), "auth", 0, 0)
	if err == nil {
		t.Fatal("Search returned nil error")
	}

	var apiErr *api.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, want *api.APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", apiErr.StatusCode, http.StatusUnauthorized)
	}
	if apiErr.Message != "invalid token" {
		t.Fatalf("message = %q, want invalid token", apiErr.Message)
	}
}

func TestBearerTokenAndUserAgentHeadersAreSet(t *testing.T) {
	const userAgent = "geniuslyrics-test/1.0"

	withMockGenius(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token" {
			t.Fatalf("Authorization = %q, want Bearer secret-token", got)
		}
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Fatalf("User-Agent = %q, want %q", got, userAgent)
		}
		fmt.Fprint(w, `{"meta":{"status":200},"response":{"ok":true}}`)
	})

	client := api.NewClient("secret-token", api.WithSleepTime(0), api.WithUserAgent(userAgent))
	if _, err := client.Search(context.Background(), "headers", 0, 0); err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
}
