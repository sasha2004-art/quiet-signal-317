package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckEmbeddable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		status     int
		headers    map[string]string
		want       bool
		headStatus int
	}{
		{name: "open", status: http.StatusOK, want: true},
		{name: "xfo sameorigin", status: http.StatusOK, headers: map[string]string{"X-Frame-Options": "SAMEORIGIN"}, want: false},
		{name: "xfo deny", status: http.StatusOK, headers: map[string]string{"X-Frame-Options": "DENY"}, want: false},
		{name: "csp self", status: http.StatusOK, headers: map[string]string{"Content-Security-Policy": "frame-ancestors 'self'"}, want: false},
		{name: "csp star", status: http.StatusOK, headers: map[string]string{"Content-Security-Policy": "frame-ancestors *"}, want: true},
		{name: "not found", status: http.StatusNotFound, want: false},
		{name: "head not allowed", status: http.StatusOK, headStatus: http.StatusMethodNotAllowed, want: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.headStatus != 0 && r.Method == http.MethodHead {
					w.WriteHeader(tc.headStatus)
					return
				}
				for key, value := range tc.headers {
					w.Header().Set(key, value)
				}
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			client := &http.Client{Timeout: 2 * time.Second}
			if got := checkEmbeddable(context.Background(), client, srv.URL); got != tc.want {
				t.Fatalf("checkEmbeddable = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAnnotateEmbeddable(t *testing.T) {
	t.Parallel()

	blocked := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.WriteHeader(http.StatusOK)
	}))
	defer blocked.Close()
	open := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer open.Close()

	cat, err := newCatalog([]Game{
		{ID: "blocked", Title: "Blocked", LaunchURL: blocked.URL},
		{ID: "open", Title: "Open", LaunchURL: open.URL},
	})
	if err != nil {
		t.Fatal(err)
	}
	cat.AnnotateEmbeddable(context.Background())

	if game, _ := cat.Get("blocked"); game.Embeddable {
		t.Fatal("blocked game marked embeddable")
	}
	if game, _ := cat.Get("open"); !game.Embeddable {
		t.Fatal("open game not marked embeddable")
	}
}
