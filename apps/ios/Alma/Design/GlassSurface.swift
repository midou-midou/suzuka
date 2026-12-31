// Shared card / glass surface helpers used by composers, headers, and message bubbles.

import SwiftUI

enum GlassWeight {
    /// Cards, controls, the composer.
    case regular
    /// The reader's own bubble: quieter than cards.
    case light
}

private struct SurfaceGlass<S: InsettableShape>: ViewModifier {
    let shape: S
    let weight: GlassWeight
    var shadow = true

    func body(content: Content) -> some View {
        content.background {
            if weight == .regular {
                shape.fill(Theme.Personal.glass)
                    .overlay { shape.strokeBorder(Theme.Personal.glassEdge, lineWidth: 0.5) }
            } else {
                shape.fill(Theme.Personal.glassLight)
            }
        }
    }
}

/// Whether the composer's bar can be pieces of glass that flow together.
enum ComposerGlass {
    static let available: Bool = {
        if #available(iOS 26.1, *) { return true }
        return false
    }()
}

extension View {
    func personalGlass<S: InsettableShape>(_ shape: S, _ weight: GlassWeight = .regular, shadow: Bool = true) -> some View {
        modifier(SurfaceGlass(shape: shape, weight: weight, shadow: shadow))
    }

    /// One piece of the composer's glass, worn by the view it holds: the
    /// field, +, send, or the whole bar as a card.
    func composerGlassPiece<S: InsettableShape>(_ shape: S, id: String, in space: Namespace.ID,
                                                tint: Color? = nil, interactive: Bool = false,
                                                on: Bool = true) -> AnyView {
        if #available(iOS 26.1, *) {
            var glass: Glass = on ? .regular : .identity
            if on, let tint { glass = glass.tint(tint) }
            if on, interactive { glass = glass.interactive() }
            return AnyView(glassEffect(glass, in: shape).glassEffectID(id, in: space))
        }
        return on ? AnyView(personalGlass(shape)) : AnyView(self)
    }

    /// Where the composer's glass pieces blend: closer than `spacing`,
    /// two pieces join by a neck of glass. Only on iOS 26.1+.
    func composerGlassContainer(spacing: CGFloat) -> AnyView {
        if #available(iOS 26.1, *) {
            return AnyView(GlassEffectContainer(spacing: spacing) { self })
        }
        return AnyView(self)
    }
}
