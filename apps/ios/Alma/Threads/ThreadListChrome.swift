// Thread list routes, layout tabs, activity indicator, and bottom search fade.

import SwiftUI

enum ThreadRoute {
    /// Background sessions kept off the main list.
    static let sessions = "alma-route:sessions"
    /// Deleted chats, kept on the Mac for 30 days.
    static let trash = "alma-route:trash"
    /// Chats archived on the computer (`metadata.gtdStatus` "archived").
    static let archived = "alma-route:archived"

    static func isThreadPage(_ id: String) -> Bool {
        id == sessions || id == trash || id == archived
    }
}

/// Clean underline tab strip for Recents | Projects | GTD beside a page
/// (iPad, Duo), matching `SideSwitch`'s calm typographic language instead
/// of a heavy capsule segmented control. Supports tap and interactive
/// horizontal drag across all tabs.
struct LayoutTabBar: View {
    @Binding var selection: ThreadsLayout

    @State private var dragX: CGFloat? = nil
    @State private var hoveredIndex: Int? = nil

    private static let barSize = CGSize(width: 24, height: 2.5)
    private var items: [ThreadsLayout] { ThreadsLayout.allCases }
    private var activeIndex: Int { items.firstIndex(of: selection) ?? 0 }

    var body: some View {
        let tabs = items
        let count = max(1, tabs.count)
        let currentIdx = activeIndex
        GeometryReader { geo in
            let segW = max(1, geo.size.width) / CGFloat(count)
            let maxX = max(0, geo.size.width - segW)
            let restingX = CGFloat(currentIdx) * segW
            let barX = min(max(dragX ?? restingX, 0), maxX)
            let highlightedIdx = hoveredIndex ?? currentIdx

            ZStack(alignment: .bottomLeading) {
                HStack(spacing: 0) {
                    ForEach(Array(tabs.enumerated()), id: \.element) { idx, tab in
                        let selected = tab == selection
                        let highlighted = idx == highlightedIdx
                        Button {
                            guard !selected else { return }
                            selection = tab
                        } label: {
                            Text(tab.label)
                                .font(.subheadline.weight(highlighted ? .semibold : .regular))
                                .foregroundStyle(highlighted ? Theme.Text.primary : Theme.Text.secondary)
                                .lineLimit(1)
                                .animation(.easeOut(duration: 0.15), value: highlighted)
                                .frame(maxWidth: .infinity, maxHeight: .infinity)
                                .padding(.bottom, 6)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityLabel(Text(tab.label))
                        .accessibilityAddTraits(selected ? .isSelected : [])
                    }
                }

                Capsule()
                    .fill(Theme.Text.primary)
                    .frame(width: Self.barSize.width, height: Self.barSize.height)
                    .offset(x: barX + (segW - Self.barSize.width) / 2, y: -1)
                    .animation(dragX == nil ? Motion.snappy : nil, value: currentIdx)
                    .allowsHitTesting(false)
            }
            .contentShape(Rectangle())
            .simultaneousGesture(
                DragGesture(minimumDistance: 8, coordinateSpace: .local)
                    .onChanged { value in
                        let clampedX = min(max(value.location.x - segW / 2, 0), maxX)
                        dragX = clampedX
                        let idx = min(max(Int(value.location.x / segW), 0), count - 1)
                        if hoveredIndex != idx {
                            hoveredIndex = idx
                            Haptics.selection()
                        }
                    }
                    .onEnded { value in
                        let idx = min(max(Int(value.location.x / segW), 0), count - 1)
                        let target = tabs[idx]
                        withAnimation(Motion.snappy) {
                            dragX = nil
                            hoveredIndex = nil
                        }
                        if target != selection {
                            selection = target
                        }
                    }
            )
        }
        .frame(height: 36)
        .accessibilityElement(children: .contain)
    }
}

/// Quiet teal pulse for a working chat.
struct ActivityPulseDot: View {
    var body: some View {
        BreathingDot(color: Theme.Personal.teal, size: 6.5, breathing: true)
    }
}

/// Smooth eased fade placed behind the floating bottom search capsule so
/// scrolling thread rows dissolve completely above the search bar instead
/// of ghosting behind the translucent search glass.
struct ListSearchBottomFade: View {
    let color: Color

    var body: some View {
        VStack(spacing: 0) {
            LinearGradient(
                stops: [
                    .init(color: color.opacity(0), location: 0),
                    .init(color: color.opacity(0.38), location: 0.35),
                    .init(color: color.opacity(0.82), location: 0.72),
                    .init(color: color, location: 1),
                ],
                startPoint: .top,
                endPoint: .bottom
            )
            .frame(height: 28)
            color
        }
        .padding(.top, -20)
        .padding(.bottom, -60)
        .ignoresSafeArea(edges: [.bottom, .horizontal])
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}
