package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bwl21/zupfmanager/pkg/core"
)

type shutdownProject struct {
	core.ProjectService
	busy bool
}

func (p shutdownProject) PrepareShutdown() bool { return !p.busy }

func TestShutdownRequest(t *testing.T) {
	const host = "127.0.0.1:18765"
	const origin = "http://" + host
	const local = "127.0.0.1:45123"
	for _, tc := range []struct {
		name, host, origin, peer, id string
		busy                         bool
		want                         int
	}{
		{"current tab", host, origin, local, "current", false, 202},
		{"old tab", host, origin, local, "previous", false, 403},
		{"missing header", host, origin, local, "", false, 403},
		{"another folder", host, "http://127.0.0.1:18766", local, "current", false, 403},
		{"foreign site", "example.org:18765", "http://example.org:18765", local, "current", false, 403},
		{"remote", host, origin, "192.0.2.1:49800", "current", false, 403},
		{"build in progress", host, origin, local, "current", true, 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := NewServer(&core.Services{Project: shutdownProject{busy: tc.busy}})
			server.instanceID = "current"
			server.RegisterRoutes()
			req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/api/shutdown", nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("X-Zupfmanager-Instance", tc.id)
			res := httptest.NewRecorder()
			server.Router().ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("got %d want %d", res.Code, tc.want)
			}
			select {
			case <-server.ShutdownRequested():
				if tc.want != http.StatusAccepted {
					t.Fatal("unexpected shutdown")
				}
			default:
				if tc.want == http.StatusAccepted {
					t.Fatal("shutdown not signalled")
				}
			}
		})
	}
}
