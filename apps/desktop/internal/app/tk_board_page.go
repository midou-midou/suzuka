package app

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"suzuka/apps/desktop/internal/i18n"
	"suzuka/apps/desktop/internal/theme"
)

// tkBoardPage renders the full-screen multi-task kanban board at /tasks,
// with a top filter bar, live-status lanes, and an optional right-side
// conversation drawer.
func (a *App) tkBoardPage(c *ui.Context, p *theme.Palette) {
	a.tkInit()
	st := &a.tkb
	now := c.Now()

	// Escape closes the card menu or drawer.
	if c.Shortcut(0, ui.KeyEscape) {
		if st.menuOpen {
			st.menuOpen = false
		} else if st.drawerThreadID != "" {
			a.tkCloseDrawer()
		}
	}
	// If the drawer's thread was deleted, close the drawer.
	if st.drawerThreadID != "" && a.threadByID(st.drawerThreadID) == nil {
		st.drawerThreadID = ""
	}

	lanes, total := a.tkBuildLanes(now)

	root := ui.Column(c.Key("tk-board-page")).Grow(1).MinHeight(0).MinWidth(0).FillWidth()
	root.Children(func() {
		a.tkFilterBar(c, p, total)
		ui.Box(c).FillWidth().Height(1).Background(p.Border.Alpha(0.6)).Shrink(0)
		ui.Row(c.Key("tk-board-split")).Grow(1).MinHeight(0).MinWidth(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
			a.tkLanesArea(c, p, lanes, now)
			if st.drawerThreadID != "" {
				a.tkBoardDrawer(c, p, st.drawerThreadID)
			}
		})
	})

	a.tkCardContextMenu(c, p)
}

// tkFilterBar renders the top toolbar: title + count, workspace picker (ux72),
// project folder picker, time window segments, search input, and toggles.
func (a *App) tkFilterBar(c *ui.Context, p *theme.Palette, total int) {
	st := &a.tkb
	ui.Row(c.Key("tk-filter-bar")).Shrink(0).FillWidth().MinHeight(42).Padding(6, 14).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
		// Title & card count
		ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, tkIKanban).Size(15, 15).TextColor(p.Foreground)
			ui.Text(c, i18n.T("taskBoard.title", "Task Board")).FontSize(13.5).FontWeight(600).LineHeight(1.3).TextColor(p.Foreground).NoWrap()
			ui.Box(c).Padding(1, 6).Radius(9).Background(p.Muted).Children(func() {
				ui.Text(c, strconv.Itoa(total)).FontSize(textXs).FontWeight(500).LineHeight(lhXs).TextColor(p.MutedForeground)
			})
		})

		ui.Box(c).Size(1, 16).Background(p.Border.Alpha(0.7)).Shrink(0)

		// Workspace (ux72 Space) dropdown
		a.tkSpaceDropdown(c, p)

		// Project folder multi-select dropdown
		a.tkProjectDropdown(c, p)

		// Time window segmented control (24h / 7d / 30d / All)
		a.tkTimeSegments(c, p)

		// Search input
		ui.Row(c.Key("tk-search-wrap")).Width(180).Height(26).Padding(0, 7).Gap(5).Radius(radiusMd).
			Border(1, p.Border.Alpha(0.85)).Background(p.Background).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Icon(c, luSearch).Size(12, 12).TextColor(p.MutedForeground).Shrink(0)
			ph := i18n.T("taskBoard.searchPlaceholder", "Search tasks…")
			ui.TextInputBase(c.Key("tk-search-inp"), &st.query).PlainSelection().
				Placeholder(ph).PlaceholderColor(p.MutedForeground).Label(ph).
				FontSize(textXs).LineHeight(lhXs).TextColor(p.Foreground).
				Grow(1).MinWidth(0).Height(24).Padding(0).Background(ui.Transparent).BorderWidth(0)
			if st.query != "" {
				clr := ui.ButtonBase(c.Key("tk-search-clr")).Size(16, 16).Radius(8).AlignItems(ui.Center).Justify(ui.Center).Label("Clear")
				if clr.Hovered() {
					clr.Background(p.Muted)
				}
				clr.Children(func() {
					ui.Icon(c, luX).Size(10, 10).TextColor(p.MutedForeground)
				})
				if clr.Clicked() {
					st.query = ""
				}
			}
		})

		if a.tkHasActiveFilters() {
			clr := ui.ButtonBase(c.Key("tk-clear-all")).Height(26).Padding(0, 8).Radius(radiusMd).AlignItems(ui.Center).
				Label(i18n.T("taskBoard.clearFilters", "Clear filters"))
			fg := p.MutedForeground
			if clr.Hovered() {
				clr.Background(rowHover(p))
				fg = p.Foreground
			}
			clr.Children(func() {
				ui.Text(c, i18n.T("taskBoard.clearFilters", "Clear")).FontSize(textXs).LineHeight(lhXs).TextColor(fg).NoWrap()
			})
			if clr.Clicked() {
				a.tkClearFilters()
			}
		}

		ui.Spacer(c).Grow(1)

		// Toggle: collapse empty lanes
		a.tkToolbarToggle(c, p, "tk-tog-collapse", tkICollapse,
			i18n.T("taskBoard.collapseEmpty", "Collapse empty lanes"), st.collapseEmpty, func() {
				st.collapseEmpty = !st.collapseEmpty
				a.tkSavePrefs()
			})

		// Toggle: show archived lane
		a.tkToolbarToggle(c, p, "tk-tog-archived", tkIArchive,
			i18n.T("taskBoard.showArchived", "Show archived"), st.showArchived, func() {
				st.showArchived = !st.showArchived
				a.tkSavePrefs()
			})

		// Refresh threads
		ref := ui.ButtonBase(c.Key("tk-refresh")).Size(26, 26).Radius(radiusMd).AlignItems(ui.Center).Justify(ui.Center).
			Label(i18n.T("common.refresh", "Refresh")).Tooltip(i18n.T("common.refresh", "Refresh"))
		if ref.Hovered() {
			ref.Background(rowHover(p))
		}
		ref.Children(func() {
			ui.Icon(c, tkIRefresh).Size(13, 13).TextColor(p.MutedForeground)
		})
		if ref.Clicked() {
			a.fetchThreads()
			a.sbFetchWorkspaces()
		}
	})
}

func (a *App) tkToolbarToggle(c *ui.Context, p *theme.Palette, key string, icon *ui.SVG, tip string, on bool, toggle func()) {
	b := ui.ButtonBase(c.Key(key)).Size(26, 26).Radius(radiusMd).AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip)
	fg := p.MutedForeground
	if on {
		b.Background(p.Muted)
		fg = p.Foreground
	} else if b.Hovered() {
		b.Background(rowHover(p))
		fg = p.Foreground
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(13, 13).TextColor(fg)
	})
	if b.Clicked() {
		toggle()
	}
}

func (a *App) tkSpaceDropdown(c *ui.Context, p *theme.Palette) {
	st := &a.tkb
	spaces := a.ux72Spaces()
	label := i18n.T("taskBoard.allWorkspaces", "All Workspaces")
	active := st.spaceID != ""
	for _, sp := range spaces {
		if sp.ID == st.spaceID {
			label = sp.Name
			break
		}
	}
	b := ui.ButtonBase(c.Key("tk-space-btn")).Height(26).Padding(0, 8).Gap(4).Radius(radiusMd).
		Border(1, p.Border.Alpha(0.85)).AlignItems(ui.Center).Label(label)
	if active || st.spaceMenuOpen {
		b.Background(p.Muted)
	} else if b.Hovered() {
		b.Background(rowHover(p))
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(textXs).LineHeight(lhXs).FontWeight(500).TextColor(p.Foreground).MaxWidth(120).MaxLines(1).Ellipsis("…")
		ui.Icon(c, bdIChevron).Size(11, 11).TextColor(p.MutedForeground)
	})
	if b.Clicked() {
		st.spaceMenuOpen = !st.spaceMenuOpen
		st.projMenuOpen = false
	}
	if !st.spaceMenuPres.shown(st.spaceMenuOpen) {
		return
	}
	shown := true
	ui.PopoverBase(c, b, &shown, func(panel ui.Element) {
		panel.AttachTo(b, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0, 0)
		st.spaceMenuPres.radix(panel, st.spaceMenuOpen, 0, -slide, 1, 0)
		popShadow(panel.MinWidth(180).MaxWidth(240).Padding(4).Radius(radiusMd).Background(p.Popover).Border(1, p.Border), p)
		panel.Children(func() {
			a.tkMenuOption(c, p, "tk-sp-all", i18n.T("taskBoard.allWorkspaces", "All Workspaces"), st.spaceID == "", func() {
				st.spaceID = ""
				st.spaceMenuOpen = false
			})
			if len(spaces) > 0 {
				ui.Box(c).FillWidth().Height(1).Margin(3, 0).Background(p.Border.Alpha(0.6))
			}
			for _, sp := range spaces {
				spID, spName := sp.ID, sp.Name
				a.tkMenuOption(c, p, "tk-sp-"+spID, spName, st.spaceID == spID, func() {
					st.spaceID = spID
					st.projectIDs = nil
					st.spaceMenuOpen = false
				})
			}
		})
		if st.spaceMenuOpen && (panel.PressedOutside() || panel.OverlayShortcut(0, ui.KeyEscape)) {
			st.spaceMenuOpen = false
		}
	})
}

func (a *App) tkProjectDropdown(c *ui.Context, p *theme.Palette) {
	st := &a.tkb
	label := i18n.T("taskBoard.allProjects", "All Projects")
	if len(st.projectIDs) == 1 {
		if st.projectIDs[0] == sbUncat {
			label = i18n.T("sidebar.uncategorized", "Uncategorized")
		} else if ws := a.sbWorkspace(st.projectIDs[0]); ws != nil {
			label = sbWsName(ws)
		}
	} else if len(st.projectIDs) > 1 {
		label = i18n.T("taskBoard.projectsCount", "{{count}} Projects", "count", strconv.Itoa(len(st.projectIDs)))
	}
	b := ui.ButtonBase(c.Key("tk-proj-btn")).Height(26).Padding(0, 8).Gap(4).Radius(radiusMd).
		Border(1, p.Border.Alpha(0.85)).AlignItems(ui.Center).Label(label)
	if len(st.projectIDs) > 0 || st.projMenuOpen {
		b.Background(p.Muted)
	} else if b.Hovered() {
		b.Background(rowHover(p))
	}
	b.Children(func() {
		ui.Icon(c, bdIFolder).Size(12, 12).TextColor(p.MutedForeground)
		ui.Text(c, label).FontSize(textXs).LineHeight(lhXs).FontWeight(500).TextColor(p.Foreground).MaxWidth(130).MaxLines(1).Ellipsis("…")
		ui.Icon(c, bdIChevron).Size(11, 11).TextColor(p.MutedForeground)
	})
	if b.Clicked() {
		st.projMenuOpen = !st.projMenuOpen
		st.spaceMenuOpen = false
		if st.projMenuOpen {
			st.projSearch = ""
		}
	}
	if !st.projMenuPres.shown(st.projMenuOpen) {
		return
	}
	shown := true
	ui.PopoverBase(c, b, &shown, func(panel ui.Element) {
		panel.AttachTo(b, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0, 0)
		st.projMenuPres.radix(panel, st.projMenuOpen, 0, -slide, 1, 0)
		popShadow(panel.Width(220).MaxHeight(320).Padding(4).Radius(radiusMd).Background(p.Popover).Border(1, p.Border), p)
		panel.Children(func() {
			// Search box inside project dropdown
			ui.Row(c.Key("tk-proj-search-box")).FillWidth().Height(24).Padding(0, 6).Margin(0, 0, 4, 0).Radius(radiusSm).
				Border(1, p.Border.Alpha(0.7)).Background(p.Background).AlignItems(ui.Center).Children(func() {
				ph := i18n.T("taskBoard.filterProjects", "Filter projects…")
				ui.TextInputBase(c.Key("tk-proj-search-inp"), &st.projSearch).PlainSelection().
					Placeholder(ph).PlaceholderColor(p.MutedForeground).Label(ph).
					FontSize(textXs).LineHeight(lhXs).TextColor(p.Foreground).
					Grow(1).MinWidth(0).Height(22).Padding(0).Background(ui.Transparent).BorderWidth(0)
			})
			ui.Scroll(c.Key("tk-proj-scroll")).FillWidth().MaxHeight(260).Children(func() {
				ui.Column(c).FillWidth().Gap(1).Children(func() {
					a.tkMenuOption(c, p, "tk-pr-all", i18n.T("taskBoard.allProjects", "All Projects"), len(st.projectIDs) == 0, func() {
						st.projectIDs = nil
						st.projMenuOpen = false
					})
					a.tkMenuOption(c, p, "tk-pr-uncat", i18n.T("sidebar.uncategorized", "Uncategorized"), slices.Contains(st.projectIDs, sbUncat), func() {
						a.tkToggleProjectFilter(sbUncat)
					})
					projs := a.ux42Projects(st.projSearch)
					// If a workspace (space) is selected, restrict visible project options to it.
					var spaceAllowed []string
					if st.spaceID != "" {
						for _, sp := range a.ux72Spaces() {
							if sp.ID == st.spaceID {
								spaceAllowed = sp.Projects
								break
							}
						}
					}
					if len(projs) > 0 {
						ui.Box(c).FillWidth().Height(1).Margin(3, 0).Background(p.Border.Alpha(0.6))
					}
					for _, ws := range projs {
						if st.spaceID != "" && !slices.Contains(spaceAllowed, ws.ID) {
							continue
						}
						wsID, wsName := ws.ID, sbWsName(ws)
						a.tkMenuOption(c, p, "tk-pr-"+wsID, wsName, slices.Contains(st.projectIDs, wsID), func() {
							a.tkToggleProjectFilter(wsID)
						})
					}
				})
			})
		})
		if st.projMenuOpen && (panel.PressedOutside() || panel.OverlayShortcut(0, ui.KeyEscape)) {
			st.projMenuOpen = false
		}
	})
}

func (a *App) tkMenuOption(c *ui.Context, p *theme.Palette, key, label string, checked bool, onClick func()) {
	row := ui.ButtonBase(c.Key(key)).FillWidth().Padding(4.5, 7).Gap(6).Radius(radiusSm).
		AlignItems(ui.Center).Justify(ui.Start).Label(label)
	if row.Hovered() {
		row.Background(rowHover(p))
	}
	row.Children(func() {
		ui.Box(c).Size(12, 12).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
			if checked {
				ui.Icon(c, tkICheck).Size(11, 11).TextColor(p.Primary)
			}
		})
		ui.Text(c, label).FontSize(textXs).LineHeight(lhXs).TextColor(p.PopoverForeground).MaxLines(1).Ellipsis("…").Grow(1).MinWidth(0)
	})
	if row.Clicked() {
		onClick()
	}
}

func (a *App) tkTimeSegments(c *ui.Context, p *theme.Palette) {
	st := &a.tkb
	ui.Row(c.Key("tk-time-seg")).Height(26).Padding(2).Radius(radiusMd).
		Border(1, p.Border.Alpha(0.85)).AlignItems(ui.Center).Gap(1).Shrink(0).Children(func() {
		for _, win := range tkTimeWindows {
			w := win
			on := st.timeWindow == w
			lbl := tkWinLabel(w)
			seg := ui.ButtonBase(c.Key("tk-win-"+string(w))).Height(20).Padding(0, 7).Radius(radiusXs).
				AlignItems(ui.Center).Justify(ui.Center).Label(lbl)
			fg := p.MutedForeground
			if on {
				seg.Background(p.Muted)
				fg = p.Foreground
			} else if seg.Hovered() {
				seg.Background(rowHover(p))
				fg = p.Foreground
			}
			seg.Children(func() {
				ui.Text(c, lbl).FontSize(textXs).FontWeight(500).LineHeight(1).TextColor(fg).NoWrap()
			})
			if seg.Clicked() {
				st.timeWindow = w
				a.tkSavePrefs()
			}
		}
	})
}

func (a *App) tkLanesArea(c *ui.Context, p *theme.Palette, lanes map[tkLaneID][]tkCard, now time.Time) {
	st := &a.tkb
	order := tkActiveLaneOrder
	if st.showArchived {
		order = tkAllLaneOrder
	}
	ui.ScrollHorizontal(c.Key("tk-lanes-hscroll")).Grow(1).MinWidth(0).MinHeight(0).FillHeight().Children(func() {
		ui.Row(c.Key("tk-lanes-row")).FillHeight().Padding(12, 14).Gap(10).AlignItems(ui.Stretch).Children(func() {
			for _, lid := range order {
				cards := lanes[lid]
				if st.collapseEmpty && len(cards) == 0 {
					a.tkCollapsedLane(c, p, lid)
				} else {
					a.tkLaneColumn(c, p, lid, cards, now)
				}
			}
		})
	})
}

func (a *App) tkCollapsedLane(c *ui.Context, p *theme.Palette, lid tkLaneID) {
	ui.Column(c.Key("tk-lane-col-"+string(lid))).Width(tkLaneCollapsedW).FillHeight().Shrink(0).
		Radius(radiusXl).Border(1, p.Border.Alpha(0.55)).Background(p.Muted.Alpha(0.28)).
		Padding(10, 4).Gap(8).AlignItems(ui.Center).Children(func() {
		a.tkLaneDot(c, p, lid, 8)
		ui.Text(c, "0").FontSize(textXs).LineHeight(lhXs).TextColor(p.MutedForeground)
		ui.Text(c, tkLaneTitle(lid)).FontSize(textXs).LineHeight(lhXs).TextColor(p.MutedForeground).TextAlign(ui.Center).MaxLines(3).Ellipsis("…")
	})
}

func (a *App) tkLaneColumn(c *ui.Context, p *theme.Palette, lid tkLaneID, cards []tkCard, now time.Time) {
	ui.Column(c.Key("tk-lane-"+string(lid))).Width(tkLaneW).FillHeight().Shrink(0).
		Radius(radiusXl).Border(1, p.Border.Alpha(0.65)).Background(p.Muted.Alpha(0.25)).Clip().Children(func() {
		// Lane header
		ui.Row(c.Key("tk-lane-hd-"+string(lid))).FillWidth().Height(36).Padding(0, 10).Gap(7).
			AlignItems(ui.Center).Shrink(0).Children(func() {
			a.tkLaneDot(c, p, lid, 9)
			ui.Text(c, tkLaneTitle(lid)).FontSize(textSm).FontWeight(600).LineHeight(lhSm).TextColor(p.Foreground).NoWrap()
			ui.Box(c).Padding(1, 5.5).Radius(8).Background(p.Muted).Children(func() {
				ui.Text(c, strconv.Itoa(len(cards))).FontSize(textXs).FontWeight(500).LineHeight(1.2).TextColor(p.MutedForeground)
			})
			ui.Spacer(c).Grow(1)
		})
		ui.Box(c).FillWidth().Height(1).Background(p.Border.Alpha(0.45)).Shrink(0)

		// Cards list
		if len(cards) == 0 {
			ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Padding(20).Children(func() {
				ui.Text(c, i18n.T("taskBoard.laneEmpty", "No tasks")).FontSize(textXs).LineHeight(lhXs).TextColor(p.MutedForeground.Alpha(0.7))
			})
			return
		}
		ui.Scroll(c.Key("tk-lane-scroll-"+string(lid))).Grow(1).MinHeight(0).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(8).Gap(7).Children(func() {
				for i := range cards {
					a.tkTaskCard(c, p, &cards[i], now)
				}
			})
		})
	})
}

func (a *App) tkLaneDot(c *ui.Context, p *theme.Palette, lid tkLaneID, size float32) {
	switch lid {
	case tkLaneNeedsInput:
		ui.Icon(c, bdIAlert).Size(size+3, size+3).TextColor(hdsOrange500).Shrink(0)
	case tkLaneRunning:
		ui.Spinner(c).FontSize(size + 2).TextColor(p.Primary).Shrink(0)
	case tkLaneReview:
		ui.Box(c).Size(size, size).Radius(size / 2).Background(sbSky).Shrink(0)
	case tkLaneArchived:
		ui.Icon(c, tkIArchive).Size(size+2, size+2).TextColor(p.MutedForeground).Shrink(0)
	default:
		ui.Box(c).Size(size, size).Radius(size / 2).Background(p.MutedForeground.Alpha(0.4)).Shrink(0)
	}
}

func (a *App) tkTaskCard(c *ui.Context, p *theme.Palette, card *tkCard, now time.Time) {
	st := &a.tkb
	id := card.Thread.ID
	selected := st.drawerThreadID == id

	borderCol := p.Border.Alpha(0.75)
	bgCol := p.Background
	if selected {
		borderCol = p.Primary.Alpha(0.85)
		bgCol = p.Primary.Alpha(0.06)
	}

	btn := ui.ButtonBase(c.Key("tk-card-"+id)).FillWidth().Radius(radiusMd).
		Border(1, borderCol).Background(bgCol).Padding(9, 10).Label(a.threadName(&card.Thread))
	if btn.Hovered() && !selected {
		btn.Border(1, p.Border)
		btn.Background(p.Muted.Alpha(0.35))
	}
	btn.Transition(colorFade(hoverDuration))

	btn.Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			// Row 1: status dot + title + relative time
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Padding(3, 0, 0, 0).Shrink(0).Children(func() {
					if card.LastError != "" && card.Lane == tkLaneReview {
						ui.Box(c).Size(8, 8).Radius(4).Background(p.Destructive)
					} else {
						a.tkLaneDot(c, p, card.Lane, 8)
					}
				})
				title := a.threadName(&card.Thread)
				if title == "" {
					title = i18n.T("chat.newChat", "New Chat")
				}
				ui.Text(c, title).FontSize(textSm).FontWeight(500).LineHeight(1.35).TextColor(p.Foreground).
					MaxLines(2).Ellipsis("…").Grow(1).MinWidth(0).TextAlign(ui.Start)
				if rel := tkFormatRelative(card.UpdatedAt, now); rel != "" {
					ui.Text(c, rel).FontSize(10.5).LineHeight(1.35).TextColor(p.MutedForeground).NoWrap().Shrink(0)
				}
			})

			// Row 2: Needs input / Error status banner
			if card.HasApproval || card.HasQuestion {
				hint := i18n.T("taskBoard.waitingApproval", "Waiting for tool approval")
				if card.HasQuestion && !card.HasApproval {
					hint = i18n.T("taskBoard.waitingQuestion", "Waiting for your answer")
				}
				ui.Row(c).FillWidth().Padding(3, 6).Radius(radiusXs).Background(hdsOrange500.Alpha(0.12)).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, bdIAlert).Size(11, 11).TextColor(hdsOrange500).Shrink(0)
					ui.Text(c, hint).FontSize(10.5).LineHeight(1.25).TextColor(hdsOrange500).MaxLines(1).Ellipsis("…")
				})
			} else if card.LastError != "" {
				ui.Row(c).FillWidth().Padding(3, 6).Radius(radiusXs).Background(p.Destructive.Alpha(0.1)).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, card.LastError).FontSize(10.5).LineHeight(1.25).TextColor(p.Destructive).MaxLines(1).Ellipsis("…")
				})
			}

			// Row 3: Meta chips (Project, Branch, Model, Side Chat indicator)
			ui.Row(c).FillWidth().Gap(5).Wrap().AlignItems(ui.Center).Children(func() {
				if card.ProjectName != "" {
					ui.Row(c).Padding(1.5, 5.5).Radius(radiusXs).Background(p.Muted.Alpha(0.75)).Gap(3).AlignItems(ui.Center).Children(func() {
						ic := bdIFolder
						if card.IsWorktree {
							ic = tkIBranch
						}
						ui.Icon(c, ic).Size(10, 10).TextColor(p.MutedForeground).Shrink(0)
						lbl := card.ProjectName
						if card.Branch != "" {
							lbl += " · " + card.Branch
						}
						ui.Text(c, lbl).FontSize(10.5).LineHeight(1.25).TextColor(p.MutedForeground).MaxWidth(130).MaxLines(1).Ellipsis("…")
					})
				}
				if card.ModelShort != "" {
					ui.Box(c).Padding(1.5, 5.5).Radius(radiusXs).Background(p.Muted.Alpha(0.55)).Children(func() {
						ui.Text(c, card.ModelShort).FontSize(10).LineHeight(1.25).TextColor(p.MutedForeground).MaxWidth(100).MaxLines(1).Ellipsis("…")
					})
				}
				if card.Side.Count > 0 {
					tip := tkSideBadgeText(card.Side.Count)
					if len(card.Side.Titles) > 0 {
						tip += "\n" + strings.Join(card.Side.Titles, "\n")
					}
					sideBg := p.Primary.Alpha(0.12)
					sideFg := p.Primary
					ui.Row(c).Padding(1.5, 5.5).Radius(radiusXs).Background(sideBg).Gap(3.5).AlignItems(ui.Center).Tooltip(tip).Children(func() {
						ui.Icon(c, piMessagesSquare).Size(10, 10).TextColor(sideFg).Shrink(0)
						ui.Text(c, tkSideBadgeText(card.Side.Count)).FontSize(10.5).FontWeight(500).LineHeight(1.25).TextColor(sideFg).NoWrap()
						if card.Side.Running || card.Side.Unread {
							ui.Box(c).Size(5, 5).Radius(2.5).Background(sideFg).Shrink(0)
						}
					})
				}
			})
		})
	})

	if btn.Clicked() {
		a.tkOpenDrawer(id)
	}
	if btn.RightClicked() {
		b := btn.Bounds()
		x, y, _ := btn.PointerPosition()
		st.menuThreadID = id
		st.menuX, st.menuY = b.X+x, b.Y+y
		st.menuOpen = true
	}
}

func (a *App) tkCardContextMenu(c *ui.Context, p *theme.Palette) {
	st := &a.tkb
	if !st.menuPres.shown(st.menuOpen) || st.menuThreadID == "" {
		return
	}
	t := a.threadByID(st.menuThreadID)
	if t == nil {
		st.menuOpen = false
		return
	}
	id := t.ID
	shown := true
	ui.Overlay(c, func() {
		panel := popShadow(ui.Column(c.Key("tk-card-menu")).Absolute().Left(st.menuX).Top(st.menuY).
			MinWidth(176).Padding(4).Radius(radiusMd).Background(p.Popover).Border(1, p.Border), p)
		st.menuPres.radix(panel, st.menuOpen, 0, -slide, 1, 0)
		item := func(key string, icon *ui.SVG, label string, fg ui.Color, run func()) {
			row := ui.ButtonBase(c.Key("tk-cm-"+key)).FillWidth().Padding(5, 7).Gap(7).Radius(radiusSm).
				AlignItems(ui.Center).Justify(ui.Start).Label(label)
			if row.Hovered() {
				row.Background(rowHover(p))
			}
			row.Children(func() {
				ui.Icon(c, icon).Size(12.5, 12.5).TextColor(fg).Shrink(0)
				ui.Text(c, label).FontSize(textXs).LineHeight(lhXs).TextColor(fg).NoWrap()
			})
			if row.Clicked() {
				st.menuOpen = false
				run()
			}
		}
		panel.Children(func() {
			item("open-full", tkIExternalLink, i18n.T("taskBoard.openFullChat", "Open full chat"), p.Foreground, func() {
				a.tkOpenFullThread(id)
			})
			if a.generating[id] {
				item("stop", tkIStop, i18n.T("chat.stop", "Stop"), p.Destructive, func() {
					a.ux1Stop(id)
				})
			}
			if a.threadUnread(id) {
				item("read", tkICheck, i18n.T("taskBoard.markRead", "Mark as read"), p.Foreground, func() {
					a.rsRead(id)
				})
			}
			if projID, projName, _, _ := a.tkThreadRootProject(t); projID != sbUncat && projName != "" {
				item("filter-proj", bdIFolder, i18n.T("sidebar.contextMenu.filterByProject", "Filter by {{name}}", "name", projName), p.Foreground, func() {
					st.projectIDs = []string{projID}
				})
			}
			ui.Box(c).FillWidth().Height(1).Margin(3, 0).Background(p.Border.Alpha(0.6))
			if ux38Archived(t) {
				item("unarchive", tkIArchive, i18n.T("sidebar.contextMenu.unarchive", "Unarchive"), p.Foreground, func() {
					a.ux38Unarchive(id)
				})
			} else {
				item("archive", tkIArchive, i18n.T("sidebar.contextMenu.archive", "Archive"), p.Foreground, func() {
					a.ux38Archive(id)
				})
			}
			item("delete", bdITrash, i18n.T("common.delete", "Delete"), p.Destructive, func() {
				if st.drawerThreadID == id {
					st.drawerThreadID = ""
				}
				a.deleteThread(id)
			})
		})
		if st.menuOpen && (panel.PressedOutside() || panel.OverlayShortcut(0, ui.KeyEscape)) {
			st.menuOpen = false
		}
		_ = shown
	})
}
