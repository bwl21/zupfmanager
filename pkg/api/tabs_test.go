package api

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bwl21/zupfmanager/pkg/core"
	"golang.org/x/net/websocket"
)

func TestConnectedTabs(t *testing.T) {
	server := NewServer(&core.Services{})
	server.RegisterRoutes()
	httpServer := httptest.NewServer(server.Router())
	defer httpServer.Close()
	defer server.tabs.stop()
	endpoint := "ws" + strings.TrimPrefix(httpServer.URL, "http") + "/api/tabs"
	dial := func() *websocket.Conn {
		t.Helper()
		ws, err := websocket.Dial(endpoint, "", httpServer.URL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ws.Close() })
		if err := ws.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		return ws
	}
	send := func(ws *websocket.Conn, msg tabUpdate) {
		t.Helper()
		if err := websocket.JSON.Send(ws, msg); err != nil {
			t.Fatal(err)
		}
	}
	read := func(ws *websocket.Conn) tabList {
		t.Helper()
		var result tabList
		if err := websocket.JSON.Receive(ws, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if ws, err := websocket.Dial(endpoint, "", "http://localhost:9000"); err == nil {
		ws.Close()
		t.Fatal("foreign origin accepted")
	}
	stale := dial()
	send(stale, tabUpdate{Instance: "old"})
	var notice map[string]bool
	if err := websocket.JSON.Receive(stale, &notice); err != nil || !notice["changed"] {
		t.Fatalf("expected instance change, got %v, %v", notice, err)
	}
	a, b := dial(), dial()
	send(a, tabUpdate{Instance: server.instanceID, View: "dashboard", Visible: true})
	first := read(a)
	if len(first.Tabs) != 1 || first.Tabs[0].ID != first.Self {
		t.Fatalf("first: %+v", first)
	}
	send(b, tabUpdate{Instance: server.instanceID, View: "songs", Name: "  Zweiter  Tab  "})
	left, right := read(a), read(b)
	if left.Self == right.Self || len(left.Tabs) != 2 || len(right.Tabs) != 2 || left.Tabs[1].Name != "Zweiter Tab" || left.Tabs[1].ID != right.Self {
		t.Fatalf("unexpected peers: %+v and %+v", left, right)
	}
	send(b, tabUpdate{Instance: server.instanceID, View: "projects", Visible: true})
	updated := read(a)
	if len(updated.Tabs) != 2 || updated.Tabs[1].ID != right.Self || updated.Tabs[1].View != "projects" || updated.Tabs[1].Name != "" || !updated.Tabs[1].Visible {
		t.Fatalf("update: %+v", updated)
	}
	b.Close()
	if left = read(a); len(left.Tabs) != 1 || left.Self != first.Self {
		t.Fatalf("disconnect: %+v", left)
	}
	server.tabs.stop()
	if err := websocket.JSON.Receive(a, &notice); err != nil || !notice["stopped"] {
		t.Fatalf("expected stop notice: %v, %v", notice, err)
	}
}
