package server

import (
	"testing"

	"github.com/yetone/alma/server-go/internal/nodechild"
	"github.com/yetone/alma/server-go/internal/router"
	"github.com/yetone/alma/server-go/internal/routetest"
)

// TestG238ParkNode: parkNode parks only a woken lazy child.
func TestG238ParkNode(t *testing.T) {
	t.Setenv("ALMA_USER_DATA_DIR", t.TempDir())
	db := routetest.DB(t, `CREATE TABLE chat_threads (id TEXT PRIMARY KEY, title TEXT, metadata TEXT);`)
	s := &Server{Child: nodechild.New(nodechild.Config{Lazy: true, Logf: t.Logf}), db: db, Registry: router.New("")}
	if s.parkNode("never woken") {
		t.Fatal("parked a child never woken")
	}

	s.Child.Demand("test")
	if !s.parkNode("idle") {
		t.Fatal("park refused")
	}
	if !s.nodeIdle() {
		t.Fatal("child still active after parking")
	}
	if s.parkNode("again") {
		t.Fatal("parked twice")
	}
}
