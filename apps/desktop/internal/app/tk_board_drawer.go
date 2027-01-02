package app

import (
	"github.com/egoist/mygo/ui"

	"suzuka/apps/desktop/internal/api"
	"suzuka/apps/desktop/internal/i18n"
	"suzuka/apps/desktop/internal/theme"
)

// tkDrawerBuilding reports whether the task board's right-side conversation
// drawer is currently building its embedded chat list / composer.
func (a *App) tkDrawerBuilding() bool {
	return a.tkb.drawerBuilding
}

func (a *App) tkDrawerPane(id string) *cvSplitPane {
	if a.tkb.panes == nil {
		a.tkb.panes = map[string]*cvSplitPane{}
	}
	pc := a.tkb.panes[id]
	if pc == nil {
		pc = &cvSplitPane{}
		a.tkb.panes[id] = pc
	}
	return pc
}

func (a *App) tkDrawerList(ts *threadState) *ui.ListState {
	if a.tkb.lists == nil {
		a.tkb.lists = map[string]*ui.ListState{}
	}
	ls := a.tkb.lists[ts.id]
	if ls == nil {
		ls = &ui.ListState{
			FollowEnd:       true,
			FollowAnimation: &ui.Smooth,
			FollowFrameRate: sfStreamFPS,
			Estimate:        cvRowEstimate,
		}
		a.tkb.lists[ts.id] = ls
	}
	if ls.Key == nil {
		ls.Key = func(i int) any { return ts.rowKey(i) }
	}
	return ls
}

// tkBoardDrawer renders the right-side conversation drawer when a card is
// clicked on the task board:
//   - Minimal header: title, project label, side-chat badge (if any),
//     "Open full chat" button, and Close button.
//   - Explicitly omits normal top-bar tools (Open in VS Code, Changes, Files,
//     Terminal, etc.).
//   - Full chat history + full composer (streaming, approvals, questions,
//     slash commands, skills, model/effort/fast pickers, attachments, etc.).
func (a *App) tkBoardDrawer(c *ui.Context, p *theme.Palette, threadID string) {
	st := &a.tkb
	cp := canvasPalette(p)
	t := a.threadByID(threadID)
	if t == nil {
		st.drawerThreadID = ""
		return
	}

	// Ensure thread messages are loaded and marked read while open in drawer.
	a.rsRead(threadID)
	pc := a.tkDrawerPane(threadID)
	if pc.ts == nil || a.states[threadID] != pc.ts {
		ts := a.state(threadID)
		if ts.data == nil && ts.fetching == 0 {
			ts.raiseEntryFence()
			a.fetchThread(threadID)
		}
		pc.ts = ts
	}
	ts := pc.ts
	ts.usedAt = nowMs()

	if st.drawerWidth < tkDrawerMinW || st.drawerWidth > tkDrawerMaxW {
		st.drawerWidth = tkDrawerDefaultW
	}

	// Left-edge resize handle + drawer container
	ui.Row(c.Key("tk-drawer-wrap")).Width(st.drawerWidth).FillHeight().Shrink(0).AlignItems(ui.Stretch).Children(func() {
		// Drag handle on left border
		grip := ui.Box(c.Key("tk-drawer-grip")).Width(5).FillHeight().Shrink(0).Cursor(ui.CursorResizeColumn).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Border.Alpha(0.8))
		if grip.Pressed() && !st.drawerResizing {
			st.drawerResizing = true
			x, _, _ := grip.PointerPosition()
			st.drawerDragX = grip.Bounds().X + x
			st.drawerDragW = st.drawerWidth
		}
		if st.drawerResizing {
			if !grip.Pressed() {
				st.drawerResizing = false
				a.tkSavePrefs()
			} else {
				x, _, _ := grip.PointerPosition()
				curX := grip.Bounds().X + x
				delta := st.drawerDragX - curX
				nextW := st.drawerDragW + delta
				if nextW < tkDrawerMinW {
					nextW = tkDrawerMinW
				}
				if nextW > tkDrawerMaxW {
					nextW = tkDrawerMaxW
				}
				st.drawerWidth = nextW
			}
		}

		// Drawer body
		ui.Column(c.Key("tk-drawer-col")).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Background(cp.Background).Clip().Children(func() {
			a.tkDrawerHeader(c, cp, t)
			ui.Box(c).FillWidth().Height(1).Background(cp.Border.Alpha(0.6)).Shrink(0)

			// Embedded live chat + full composer via cvSplitSwap
			ui.Column(c.Key("tk-drawer-chat")).Grow(1).FillWidth().MinHeight(0).MinWidth(0).Background(cp.Background).Children(func() {
				routed := a.current
				a.cvSplitSwap(pc, threadID)
				prevRouted := a.routed
				a.routed = routed
				st.drawerBuilding = true

				a.chat(c, cp, ts)
				ui.Column(c.Key("tk-drawer-cmp")).Shrink(0).FillWidth().Padding(0, 10, 10, 10).Children(func() {
					a.a1GenErrorBanner(c, cp, ts)
					a.cvIndAbove(c, cp, ts)
					a.msgAboveComposer(c, cp, ts)
					a.composer(c, cp, false)
				})

				st.drawerBuilding = false
				a.routed = prevRouted
				moved := a.current
				a.cvSplitSwap(pc, routed)
				if moved != threadID {
					a.current = moved
				}
			})
		})
	})
}

func (a *App) tkDrawerHeader(c *ui.Context, p *theme.Palette, t *api.Thread) {
	lane, _, _, _, _, _ := a.tkClassifyThread(t)
	_, projName, _, _ := a.tkThreadRootProject(t)
	side := a.tkSideChatMap()[t.ID]

	ui.Row(c.Key("tk-drawer-hd")).FillWidth().Height(44).Padding(0, 12).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		a.tkLaneDot(c, p, lane, 9)

		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			title := a.threadName(t)
			if title == "" {
				title = i18n.T("chat.newChat", "New Chat")
			}
			ui.Text(c, title).FontSize(textSm).FontWeight(600).LineHeight(1.3).TextColor(p.Foreground).
				MaxLines(1).Ellipsis("…")
			if projName != "" {
				ui.Text(c, projName).FontSize(10.5).LineHeight(1.2).TextColor(p.MutedForeground).
					MaxLines(1).Ellipsis("…")
			}
		})

		// If this main thread has side chats, show a clickable badge that opens
		// the full chat with the Side chat dock tab expanded.
		if side.Count > 0 {
			sb := ui.ButtonBase(c.Key("tk-drawer-side")).Height(24).Padding(0, 7).Gap(4).Radius(radiusSm).
				Background(p.Primary.Alpha(0.12)).AlignItems(ui.Center).
				Label(tkSideBadgeText(side.Count)).
				Tooltip(i18n.T("taskBoard.openWithSideChat", "Open full chat and show side chats"))
			if sb.Hovered() {
				sb.Background(p.Primary.Alpha(0.2))
			}
			sb.Children(func() {
				ui.Icon(c, piMessagesSquare).Size(11, 11).TextColor(p.Primary).Shrink(0)
				ui.Text(c, tkSideBadgeText(side.Count)).FontSize(10.5).FontWeight(500).TextColor(p.Primary).NoWrap()
			})
			if sb.Clicked() {
				a.tkOpenFullThread(t.ID)
			}
		}

		// Prominent "Open full chat" button
		openLbl := i18n.T("taskBoard.openFullChat", "Open full chat")
		openBtn := ui.ButtonBase(c.Key("tk-drawer-open-full")).Height(26).Padding(0, 9).Gap(5).Radius(radiusMd).
			Border(1, p.Border.Alpha(0.85)).AlignItems(ui.Center).Label(openLbl).Tooltip(openLbl)
		if openBtn.Hovered() {
			openBtn.Background(rowHover(p))
		}
		openBtn.Children(func() {
			ui.Icon(c, tkIExternalLink).Size(12, 12).TextColor(p.Foreground).Shrink(0)
			ui.Text(c, openLbl).FontSize(textXs).FontWeight(500).LineHeight(lhXs).TextColor(p.Foreground).NoWrap()
		})
		if openBtn.Clicked() {
			a.tkOpenFullThread(t.ID)
		}

		// Close drawer button
		closeBtn := ui.ButtonBase(c.Key("tk-drawer-close")).Size(26, 26).Radius(radiusMd).
			AlignItems(ui.Center).Justify(ui.Center).Label(i18n.T("common.close", "Close"))
		if closeBtn.Hovered() {
			closeBtn.Background(rowHover(p))
		}
		closeBtn.Children(func() {
			ui.Icon(c, luX).Size(13, 13).TextColor(p.MutedForeground)
		})
		if closeBtn.Clicked() {
			a.tkCloseDrawer()
		}
	})
}
