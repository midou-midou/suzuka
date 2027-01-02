package server

import (
	"context"
	"suzuka/apps/server-go/internal/herdr"
)

// herdrIdle is the idle child's environment for herdr's info and setup
// (herdr/g22idle.go). Kill switch ALMA_NODE_GEN_LAZY_HERDRINFO=1.
func (s *Server) herdrIdle(ctx context.Context) (herdr.IdleEnv, bool) {
	if !s.idleFor("HERDRINFO") || s.Health == nil {
		return herdr.IdleEnv{}, false
	}
	home := s.nodeHome()
	if home == "" {
		return herdr.IdleEnv{}, false
	}
	return herdr.IdleEnv{Env: s.nodeGetenv, Home: home, Host: s.Health.Name(ctx)}, true
}
