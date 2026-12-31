package server

import (
	"context"

	"github.com/yetone/alma/server-go/internal/herdr"
)

// herdrGoAvailable is herdrAvailable() (electron/herdr/index.ts) where
// herdr runs on Go; ok is false where it does not.
func (s *Server) herdrGoAvailable(ctx context.Context) (available, ok bool) {
	rt := s.herdrRT
	if rt == nil {
		return false, false
	}
	// Settings → General → Use Herdr off (service.herdrWanted()).
	if !herdrEnabledStored(ctx, s.DB()) {
		return false, true
	}
	if rt.Hub != nil && rt.Hub.Online() {
		return true, true
	}
	// A core that failed to start last time: the work is done here instead.
	return herdrSetupReady(rt.Setup), true
}

// herdrSetupReady is !!setup?.binary() && !setup.state().error.
func herdrSetupReady(setup herdr.MigrationSetup) bool {
	return setup != nil && setup.Binary() != "" && setup.State().Error == ""
}
