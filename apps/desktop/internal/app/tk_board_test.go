package app

import (
	"encoding/json"
	"testing"
	"time"

	"suzuka/apps/desktop/internal/api"
)

func TestTkBoardLanesAndSideChats(t *testing.T) {
	oldSides := ux34Sides
	ux34Sides = map[string]*ux34Side{
		"side-1": {Parent: "t-done", Base: 2, Title: "Ask about caching"},
		"side-2": {Parent: "t-done", Base: 2, Title: "Check edge case"},
	}
	defer func() { ux34Sides = oldSides }()

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	wsA := "ws-a"
	wsB := "ws-b"
	archMeta, _ := json.Marshal(map[string]any{"gtdStatus": "archived"})

	a := &App{
		generating:  map[string]bool{"t-run": true},
		unread:      map[string]bool{"t-review": true},
		states:      map[string]*threadState{},
		goneThreads: map[string]bool{},
		msgPend: &msgPendState{
			approvals: []api.ApprovalRequest{{ThreadID: "t-need"}},
		},
		threads: []api.Thread{
			{ID: "t-need", Title: "Approve bash", WorkspaceID: &wsA, UpdatedAt: now.Add(-1 * time.Minute).Format(time.RFC3339)},
			{ID: "t-run", Title: "Running refactor", WorkspaceID: &wsA, UpdatedAt: now.Add(-2 * time.Minute).Format(time.RFC3339)},
			{ID: "t-review", Title: "Unread reply", WorkspaceID: &wsB, UpdatedAt: now.Add(-3 * time.Minute).Format(time.RFC3339)},
			{ID: "t-done", Title: "Completed task", WorkspaceID: &wsA, UpdatedAt: now.Add(-4 * time.Hour).Format(time.RFC3339)},
			{ID: "t-old", Title: "Old task", WorkspaceID: &wsA, UpdatedAt: now.Add(-10 * 24 * time.Hour).Format(time.RFC3339)},
			{ID: "t-arch", Title: "Archived task", WorkspaceID: &wsA, Metadata: archMeta, UpdatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339)},
			{ID: "side-1", Title: "Side chat 1", WorkspaceID: &wsA, UpdatedAt: now.Add(-1 * time.Minute).Format(time.RFC3339)},
		},
	}
	a.sb.workspaces = []api.Workspace{
		{ID: wsA, Name: "Suzuka", Path: "/code/suzuka"},
		{ID: wsB, Name: "Other", Path: "/code/other"},
	}
	a.tkb.inited = true
	a.tkb.timeWindow = tkWin7d

	lanes, total := a.tkBuildLanes(now)
	// t-old (>7d) and t-arch (showArchived=false) and side-1 (side chat) are excluded.
	if total != 4 {
		t.Fatalf("total = %d, want 4", total)
	}
	if len(lanes[tkLaneNeedsInput]) != 1 || lanes[tkLaneNeedsInput][0].Thread.ID != "t-need" {
		t.Fatalf("needs_input = %+v", lanes[tkLaneNeedsInput])
	}
	if len(lanes[tkLaneRunning]) != 1 || lanes[tkLaneRunning][0].Thread.ID != "t-run" {
		t.Fatalf("running = %+v", lanes[tkLaneRunning])
	}
	if len(lanes[tkLaneReview]) != 1 || lanes[tkLaneReview][0].Thread.ID != "t-review" {
		t.Fatalf("review = %+v", lanes[tkLaneReview])
	}
	if len(lanes[tkLaneDone]) != 1 || lanes[tkLaneDone][0].Thread.ID != "t-done" {
		t.Fatalf("done = %+v", lanes[tkLaneDone])
	}
	if got := lanes[tkLaneDone][0].Side.Count; got != 2 {
		t.Fatalf("t-done side chat count = %d, want 2", got)
	}

	// Project filter keeps only ws-b
	a.tkb.projectIDs = []string{wsB}
	lanesB, totalB := a.tkBuildLanes(now)
	if totalB != 1 || len(lanesB[tkLaneReview]) != 1 || lanesB[tkLaneReview][0].Thread.ID != "t-review" {
		t.Fatalf("project filter wsB: total=%d review=%+v", totalB, lanesB[tkLaneReview])
	}

	// Clear project filter, expand time window to All, and show archived
	a.tkb.projectIDs = nil
	a.tkb.timeWindow = tkWinAll
	a.tkb.showArchived = true
	lanesAll, totalAll := a.tkBuildLanes(now)
	if totalAll != 6 || len(lanesAll[tkLaneDone]) != 2 || len(lanesAll[tkLaneArchived]) != 1 {
		t.Fatalf("all window + archived: total=%d done=%d archived=%d", totalAll, len(lanesAll[tkLaneDone]), len(lanesAll[tkLaneArchived]))
	}
}
