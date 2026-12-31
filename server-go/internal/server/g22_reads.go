package server

// G22: state a lazy Node child would only build when it starts, answered
// while it is idle.
//
//   - GET /api/activity-recorder/config: with no settings.activityRecorder
//     (a section makes Node start at boot, lazyBootNeed) the recorder a
//     Node started now builds holds normalizeConfig(DEFAULT_CONFIG), its
//     outputDir under the child's HOME. Kill switch
//     ALMA_NODE_GEN_LAZY_ACTIVITY=1 (with G19b's status answer).

import (
	"context"
	"runtime"

	"github.com/yetone/alma/server-go/internal/activity"
	"github.com/yetone/alma/server-go/internal/herdr"
	"github.com/yetone/alma/server-go/internal/jsonx"
)

func (s *Server) activityConfigIdle(ctx context.Context) (*jsonx.Object, bool) {
	if runtime.GOOS == "windows" || !s.idleFor("ACTIVITY") || s.recOwned() { // G24: Go's recorder answers
		return nil, false
	}
	if lazyIdleOn("ACTIVITYSVC") { // G23: the recorder Go stands in for
		cfg, ok := s.activityIdleConfig(ctx)
		if ok {
			s.activityOwed.Store(true) // Node's GET /config runs ensureActivityServices()
		}
		return cfg, ok
	}
	home := s.nodeHome()
	if home == "" {
		return nil, false
	}
	st, err := s.Settings.Stored(ctx)
	if err != nil {
		return nil, false
	}
	var section any
	if st != nil { // nil: no settings row yet, Node's default too
		section = st.Val("activityRecorder")
	}
	if section != nil {
		return nil, false // Node's config is the section's
	}
	cfg, ok := activity.RecorderConfig(home, section)
	if !ok {
		return nil, false
	}
	s.activityOwed.Store(true) // Node's GET /config runs ensureActivityServices()
	return cfg, true
}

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
