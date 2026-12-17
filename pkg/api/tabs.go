package api

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/websocket"
)

// One socket represents one open document, even in a duplicated browser tab.
type tabInfo struct {
	ID      int    `json:"id"`
	Browser string `json:"browser"`
	Name    string `json:"name"`
	View    string `json:"view"`
	Visible bool   `json:"visible"`
}

type tabUpdate struct {
	Instance string `json:"instance"`
	Name     string `json:"name"`
	View     string `json:"view"`
	Visible  bool   `json:"visible"`
}

type tabList struct {
	Self int       `json:"self"`
	Tabs []tabInfo `json:"tabs"`
}

type tabRegistry struct {
	mu      sync.Mutex
	next    int
	clients map[chan struct{}]tabInfo
	stopped bool
	writers sync.WaitGroup
}

func browserName(agent string) string {
	switch {
	case strings.Contains(agent, "Edg/"):
		return "Edge"
	case strings.Contains(agent, "Firefox/"):
		return "Firefox"
	case strings.Contains(agent, "OPR/"):
		return "Opera"
	case strings.Contains(agent, "Chrome/"):
		return "Chrome"
	case strings.Contains(agent, "Safari/"):
		return "Safari"
	default:
		return "Browser"
	}
}

// Coalesce changes for slow readers. Never write to the network while locked.
func (r *tabRegistry) notifyLocked() {
	for updates := range r.clients {
		select {
		case updates <- struct{}{}:
		default:
		}
	}
}

func (r *tabRegistry) update(updates chan struct{}, browser string, msg tabUpdate) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return false
	}
	if r.clients == nil {
		r.clients = make(map[chan struct{}]tabInfo)
	}
	tab, exists := r.clients[updates]
	if !exists {
		r.next++
		tab = tabInfo{ID: r.next, Browser: browser}
		r.writers.Add(1)
	}
	tab.Name = strings.Join(strings.Fields(msg.Name), " ")
	tab.View = msg.View
	tab.Visible = msg.Visible
	r.clients[updates] = tab
	r.notifyLocked()
	return true
}

func (r *tabRegistry) snapshot(updates chan struct{}) tabList {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := tabList{Self: r.clients[updates].ID}
	for _, tab := range r.clients {
		list.Tabs = append(list.Tabs, tab)
	}
	slices.SortFunc(list.Tabs, func(a, b tabInfo) int { return a.ID - b.ID })
	return list
}

func (r *tabRegistry) remove(updates chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.clients[updates]; ok {
		delete(r.clients, updates)
		close(updates)
		r.notifyLocked()
	}
}

// HTTP shutdown does not manage upgraded connections.
func (r *tabRegistry) stop() {
	r.mu.Lock()
	r.stopped = true
	for updates := range r.clients {
		close(updates)
	}
	r.clients = nil
	r.mu.Unlock()
	r.writers.Wait()
}

func (s *Server) connectTab(c *gin.Context) {
	if !localUIRequest(c.Request) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if !strings.EqualFold(c.GetHeader("Upgrade"), "websocket") {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	websocket.Handler(s.serveTab).ServeHTTP(c.Writer, c.Request)
}

func (s *Server) serveTab(ws *websocket.Conn) {
	ws.MaxPayloadBytes = 1024
	updates := make(chan struct{}, 1)
	browser := browserName(ws.Request().UserAgent())
	_ = ws.SetReadDeadline(time.Now().Add(10 * time.Second))
	defer s.tabs.remove(updates)
	for first := true; ; first = false {
		var msg tabUpdate
		if websocket.JSON.Receive(ws, &msg) != nil {
			return
		}
		if msg.Instance != s.instanceID {
			_ = ws.SetWriteDeadline(time.Now().Add(time.Second))
			_ = websocket.JSON.Send(ws, map[string]bool{"changed": true})
			return
		}
		if len([]rune(msg.Name)) > 32 || len(msg.View) > 32 || !s.tabs.update(updates, browser, msg) {
			return
		}
		if first {
			_ = ws.SetReadDeadline(time.Time{})
			go s.tabs.write(ws, updates)
		}
	}
}

func (r *tabRegistry) write(ws *websocket.Conn, updates chan struct{}) {
	defer r.writers.Done()
	defer ws.Close()
	for range updates {
		list := r.snapshot(updates)
		if list.Self == 0 {
			break
		}
		_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if websocket.JSON.Send(ws, list) != nil {
			return
		}
	}
	r.mu.Lock()
	stopped := r.stopped
	r.mu.Unlock()
	if stopped {
		_ = ws.SetWriteDeadline(time.Now().Add(time.Second))
		_ = websocket.JSON.Send(ws, map[string]bool{"stopped": true})
	}
}
