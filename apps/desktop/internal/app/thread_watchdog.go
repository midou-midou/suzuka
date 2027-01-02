package app

import (
	"github.com/egoist/mygo"
	"strings"
	"sync/atomic"
	"time"
)

func gb1AppVersion() (v string) { defer func() { _ = recover() }(); return mygo.App.Version() }
func (a *App) gb1Frame() {
	g := &a.gb1
	r := a.cvRoute()
	if g.seen && r == g.route {
		return
	}
	g.seen, g.route = true, r
	a.gb1Watch(r)
}

type gb1State struct {
	seen       bool
	route      string
	watch      int // the watchdog's generation; a route change bumps it
	watchTimer atomic.Pointer[time.Timer]
}

// gb1StopTimer cancels any pending loading-watchdog timer for a.
func (a *App) gb1StopTimer() {
	if old := a.gb1.watchTimer.Swap(nil); old != nil {
		old.Stop()
	}
}

// gb1WatchEvery is ChatLayout's LOADING WATCHDOG interval: the first check;
// later ones back off (gb1WatchDelay) up to gb1WatchMax apart.
var (
	gb1WatchEvery = 4 * time.Second
	gb1WatchMax   = 30 * time.Second
	// gb1WatchGiveUp: past this with no thread, the watchdog stops and the
	// pane says so, with Retry — it no longer spins forever.
	gb1WatchGiveUp = 2 * time.Minute
)

// gb1WatchDelay is the wait before check n (1-based): 4s, 8s, 16s, 30s, 30s…
func gb1WatchDelay(n int) time.Duration {
	d := gb1WatchEvery
	for i := 1; i < n && d < gb1WatchMax; i++ {
		d *= 2
	}
	return min(d, gb1WatchMax)
}

// gb1Watch arms ChatLayout's loading watchdog for a thread route: while the
// thread has no state, capture thread_loading_watchdog_triggered and force a
// stamped refetch (fetchThread goes through the ledger). A fetch still in
// flight is waited for, not doubled: a large thread can take the server
// longer than 4s, and a refetch every 4s on top of it piled requests onto a
// busy server until nothing loaded (one user: 222 attempts in 15 minutes).
// Checks back off, and after gb1WatchGiveUp the pane shows why with Retry.
func (a *App) gb1Watch(r string) {
	a.gb1.watch++
	a.gb1StopTimer()
	if r == "" || strings.HasPrefix(r, "/") {
		return
	}
	if a.ctx != nil && a.ctx.Err() != nil {
		return
	}
	gen, id, n := a.gb1.watch, r, 0
	start := time.Now()
	if ts := a.states[id]; ts != nil {
		ts.slow, ts.gaveUp = false, false
	}
	var tick func()
	schedule := func(d time.Duration) {
		if a.ctx != nil && a.ctx.Err() != nil {
			return
		}
		t := time.AfterFunc(d, tick)
		if old := a.gb1.watchTimer.Swap(t); old != nil {
			old.Stop()
		}
		if a.ctx != nil && a.ctx.Err() != nil {
			a.gb1StopTimer()
		}
	}
	tick = func() {
		if a.ctx != nil && a.ctx.Err() != nil {
			return
		}
		a.update(func() {
			if (a.ctx != nil && a.ctx.Err() != nil) || a.gb1.watch != gen || a.current != id || a.goneThreads[id] {
				return
			}
			ts := a.states[id]
			if ts != nil && ts.data != nil && (len(ts.data.Messages) > 0 || ts.err == "") {
				return
			}
			if ts != nil {
				ts.slow = true
				if time.Since(start) >= gb1WatchGiveUp {
					ts.gaveUp = true
					return
				}
			}
			if a.connected && a.client != nil && (ts == nil || ts.fetching == 0) {
				a.fetchThread(id)
			}
			n++
			schedule(gb1WatchDelay(n + 1))
		})
	}
	n++
	schedule(gb1WatchDelay(n))
}
