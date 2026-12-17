package api

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) ShutdownRequested() <-chan struct{} { return s.shutdown }

func (s *Server) requestShutdown(c *gin.Context) {
	// Use the socket peer, never a forwarded client address. Even a tab
	// left open on a port later reused by another folder must not stop it.
	peer, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	host, _, _ := net.SplitHostPort(c.Request.Host)
	if !net.ParseIP(peer).IsLoopback() || (host != "127.0.0.1" && host != "localhost") ||
		c.GetHeader("Origin") != "http://"+c.Request.Host ||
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
