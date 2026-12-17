package cmd

import (
	"net"
	"testing"

	"github.com/bwl21/zupfmanager/pkg/api"
)

func TestNextLocalPort(t *testing.T) {
	busy, err := api.ListenLocal(0)
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	first := busy.Addr().(*net.TCPAddr).Port
	if first == 65535 {
		t.Skip("no higher port available")
	}
	next, err := nextLocalPort(first)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	addr := next.Addr().(*net.TCPAddr)
	if addr.Port <= first || !addr.IP.IsLoopback() {
		t.Fatalf("unexpected address %v after busy port %d", addr, first)
	}
}
