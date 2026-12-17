package api

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) ShutdownRequested() <-chan struct{} { return s.shutdown }

// Use the socket peer, never a forwarded client address.
func localUIRequest(r *http.Request) bool {
	peer, _, _ := net.SplitHostPort(r.RemoteAddr)
	host, _, _ := net.SplitHostPort(r.Host)
	return net.ParseIP(peer).IsLoopback() && (host == "127.0.0.1" || host == "localhost") &&
		r.Header.Get("Origin") == "http://"+r.Host
}

func (s *Server) requestShutdown(c *gin.Context) {
	// A tab left open on a port later reused by another folder must not stop it.
	if !localUIRequest(c.Request) ||
		s.instanceID == "" || c.GetHeader("X-Zupfmanager-Instance") != s.instanceID {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if !s.services.Project.PrepareShutdown() {
		c.AbortWithStatus(http.StatusConflict)
		return
	}
	c.Status(http.StatusAccepted)
	select {
	case s.shutdown <- struct{}{}:
	default:
	}
}
