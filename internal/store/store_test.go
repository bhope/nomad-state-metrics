package store

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	nomadapi "github.com/hashicorp/nomad/api"
)

func newTestStore(t *testing.T, h http.Handler, interval time.Duration) *NomadStore {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	cfg := nomadapi.DefaultConfig()
	cfg.Address = srv.URL
	client, err := nomadapi.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return New(client, interval, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
}

func TestPollRequestsNodeResources(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/nodes", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("resources") != "true" {
			_, _ = io.WriteString(w, `[{"ID":"n1"}]`)
			return
		}
		_, _ = io.WriteString(w, `[{"ID":"n1","NodeResources":{"Cpu":{"CpuShares":4000},"Memory":{"MemoryMB":8192}}}]`)
	})
	mux.HandleFunc("/v1/agent/members", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"Members":[]}`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `[]`)
	})

	s := newTestStore(t, mux, time.Second)
	s.poll(context.Background())

	nodes := s.ListNodes()
	if len(nodes) != 1 || nodes[0].NodeResources == nil {
		t.Fatalf("expected node with resources, got %+v", nodes)
	}
	if got := nodes[0].NodeResources.Cpu.CpuShares; got != 4000 {
		t.Errorf("cpu = %d, want 4000", got)
	}
}

func TestPollTimesOut(t *testing.T) {
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })

	h := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	})

	s := newTestStore(t, h, 50*time.Millisecond)

	done := make(chan struct{})
	go func() {
		s.poll(context.Background())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("poll did not return after the timeout")
	}
}
