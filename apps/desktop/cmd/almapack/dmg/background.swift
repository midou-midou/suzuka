// Draws the Suzuka macOS disk image window background:
//   background.png    (760x440 @1x)
//   background@2x.png (1520x880 @2x)
//
// Usage:
//   cd apps/desktop/cmd/almapack/dmg && swift background.swift
//   cd apps/desktop/cmd/almapack/dmg && swift background.swift --preview /tmp/dmg-preview.png
//
// Coordinates MUST stay in sync with apps/desktop/cmd/almapack/dmg_dsstore.go:
//   dmgWindowWidth = 760, dmgWindowHeight = 440, dmgIconSize = 128
//   Suzuka.app   center = (190, 272)
//   Applications center = (570, 272)
import AppKit
import Foundation

let w: CGFloat = 760
let h: CGFloat = 440
let appCenter = CGPoint(x: 190, y: 272)
let appsCenter = CGPoint(x: 570, y: 272)

let cs = CGColorSpace(name: CGColorSpace.sRGB)!

func rgba(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat, _ a: CGFloat = 1.0) -> CGColor {
    CGColor(colorSpace: cs, components: [r / 255.0, g / 255.0, b / 255.0, a])!
}

func nsRGBA(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat, _ a: CGFloat = 1.0) -> NSColor {
    NSColor(srgbRed: r / 255.0, green: g / 255.0, blue: b / 255.0, alpha: a)
}

func loadImage(_ path: String) -> CGImage? {
    guard let nsImg = NSImage(contentsOfFile: path) else { return nil }
    var rect = CGRect(origin: .zero, size: nsImg.size)
    return nsImg.cgImage(forProposedRect: &rect, context: nil, hints: nil)
}

func drawRoundedRect(_ ctx: CGContext, _ rect: CGRect, _ radius: CGFloat) {
    let path = CGPath(roundedRect: rect, cornerWidth: radius, cornerHeight: radius, transform: nil)
    ctx.addPath(path)
}

func drawFourPointStar(_ ctx: CGContext, center: CGPoint, outerR: CGFloat, innerR: CGFloat, fill: CGColor) {
    ctx.saveGState()
    ctx.setFillColor(fill)
    let path = CGMutablePath()
    for i in 0..<8 {
        let angle = CGFloat(i) * .pi / 4.0 - .pi / 2.0
        let r = (i % 2 == 0) ? outerR : innerR
        let pt = CGPoint(x: center.x + cos(angle) * r, y: center.y + sin(angle) * r)
        if i == 0 {
            path.move(to: pt)
        } else {
            path.addLine(to: pt)
        }
    }
    path.closeSubpath()
    ctx.addPath(path)
    ctx.fillPath()
    ctx.restoreGState()
}

func drawFallbackTrack(_ ctx: CGContext) {
    // Procedural daylight Tracen turf backdrop if track-base@2x.png is missing.
    let sky = CGGradient(colorsSpace: cs, colors: [rgba(166, 217, 252), rgba(226, 245, 255)] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(sky, start: CGPoint(x: 0, y: 0), end: CGPoint(x: 0, y: 185), options: [])

    let turf = CGGradient(colorsSpace: cs, colors: [rgba(110, 192, 108), rgba(79, 165, 86)] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(turf, start: CGPoint(x: 0, y: 185), end: CGPoint(x: 0, y: h), options: [])

    // Alternating mowed turf stripes.
    for i in 0..<12 {
        if i % 2 == 0 {
            ctx.setFillColor(rgba(255, 255, 255, 0.08))
            let x = CGFloat(i) * (w / 12.0)
            ctx.fill(CGRect(x: x, y: 192, width: w / 12.0, height: 210))
        }
    }
    // Upper and lower white rails.
    ctx.setFillColor(rgba(255, 255, 255, 0.92))
    ctx.fill(CGRect(x: 0, y: 188, width: w, height: 8))
    ctx.fill(CGRect(x: 0, y: 392, width: w, height: 10))
}

func drawBackdropImage(_ ctx: CGContext, baseImage: CGImage?) {
    guard let img = baseImage else {
        drawFallbackTrack(ctx)
        return
    }
    let iw = CGFloat(img.width)
    let ih = CGFloat(img.height)
    // Scale slightly larger (~1.06x) and shift upward slightly so the upper rail sits near y=182
    // and the lower rail sits near y=396, giving a wide uncluttered turf runway for the icons.
    let scale = max(w / iw, h / ih) * 1.07
    let dw = iw * scale
    let dh = ih * scale
    let dx = (w - dw) * 0.5
    let dy: CGFloat = -22.0

    ctx.saveGState()
    // Flip back locally so CGContext.draw renders the image right-side up in our top-down canvas.
    ctx.translateBy(x: 0, y: h)
    ctx.scaleBy(x: 1, y: -1)
    let flippedY = h - (dy + dh)
    ctx.interpolationQuality = .high
    ctx.draw(img, in: CGRect(x: dx, y: flippedY, width: dw, height: dh))
    ctx.restoreGState()

    // Subtle luminous sunlit veil on the top sky to guarantee crisp title contrast.
    let topVeil = CGGradient(
        colorsSpace: cs,
        colors: [rgba(235, 248, 255, 0.30), rgba(235, 248, 255, 0.0)] as CFArray,
        locations: [0, 1]
    )!
    ctx.drawLinearGradient(topVeil, start: CGPoint(x: 0, y: 0), end: CGPoint(x: 0, y: 130), options: [])
}

func drawStartZone(_ ctx: CGContext) {
    // Subtle translucent white starting line running strictly between the inner rail (y=206)
    // and the foreground rail (y=374) so it sits naturally on the turf.
    ctx.saveGState()
    let startLineGrad = CGGradient(
        colorsSpace: cs,
        colors: [rgba(255, 255, 255, 0.0), rgba(255, 255, 255, 0.56), rgba(255, 255, 255, 0.56), rgba(255, 255, 255, 0.0)] as CFArray,
        locations: [0.0, 0.14, 0.86, 1.0]
    )!
    ctx.saveGState()
    let linePath = CGMutablePath()
    linePath.move(to: CGPoint(x: appCenter.x - 4, y: 206))
    linePath.addLine(to: CGPoint(x: appCenter.x + 2, y: 206))
    linePath.addLine(to: CGPoint(x: appCenter.x - 10, y: 374))
    linePath.addLine(to: CGPoint(x: appCenter.x - 16, y: 374))
    linePath.closeSubpath()
    ctx.addPath(linePath)
    ctx.clip()
    ctx.drawLinearGradient(startLineGrad, start: CGPoint(x: 0, y: 206), end: CGPoint(x: 0, y: 374), options: [])
    ctx.restoreGState()

    // Soft mint halo pad under Suzuka.app icon.
    let halo = CGGradient(
        colorsSpace: cs,
        colors: [rgba(232, 255, 244, 0.62), rgba(220, 252, 236, 0.24), rgba(220, 252, 236, 0.0)] as CFArray,
        locations: [0, 0.55, 1]
    )!
    ctx.drawRadialGradient(halo, startCenter: appCenter, startRadius: 10, endCenter: appCenter, endRadius: 96, options: [])

    // Subtle circular dashed starting ring with comfortable breathing room around the 128pt icon.
    ctx.setStrokeColor(rgba(255, 255, 255, 0.56))
    ctx.setLineWidth(1.5)
    ctx.setLineDash(phase: 0, lengths: [5, 5])
    ctx.strokeEllipse(in: CGRect(x: appCenter.x - 78, y: appCenter.y - 78, width: 156, height: 156))
    ctx.setLineDash(phase: 0, lengths: [])

    // Compact "GATE 1 · START" badge mounted cleanly above the inner rail.
    let badgeRect = CGRect(x: appCenter.x - 60, y: 162, width: 120, height: 23)
    ctx.setShadow(offset: CGSize(width: 0, height: -2), blur: 6, color: rgba(18, 66, 40, 0.24))
    drawRoundedRect(ctx, badgeRect, 11.5)
    ctx.setFillColor(rgba(255, 255, 255, 0.94))
    ctx.fillPath()
    ctx.setShadow(offset: .zero, blur: 0, color: nil)

    drawRoundedRect(ctx, badgeRect, 11.5)
    ctx.setStrokeColor(rgba(46, 155, 94, 0.55))
    ctx.setLineWidth(1.2)
    ctx.strokePath()

    // Small emerald dot with clear separation from the text.
    ctx.setFillColor(rgba(46, 155, 94, 1.0))
    ctx.fillEllipse(in: CGRect(x: badgeRect.minX + 11, y: badgeRect.midY - 3.5, width: 7, height: 7))

    NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
    let para = NSMutableParagraphStyle()
    para.alignment = .center
    NSString(string: "GATE 1 · START").draw(
        in: CGRect(x: badgeRect.minX + 22, y: badgeRect.minY + 4.5, width: badgeRect.width - 28, height: 16),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 9.5, weight: .bold),
            .foregroundColor: nsRGBA(27, 107, 63),
            .paragraphStyle: para,
            .kern: 0.5,
        ]
    )
    NSGraphicsContext.current = nil
    ctx.restoreGState()
}

func drawFinishLineZone(_ ctx: CGContext) {
    ctx.saveGState()

    // Perspective-aligned checkered finish line strip bounded strictly between
    // the inner rail lower edge (y=206) and foreground rail upper edge (y=375).
    let topY: CGFloat = 206
    let botY: CGFloat = 375
    let stripWidth: CGFloat = 22
    let cols = 2
    let rows = 15
    let topCenterX = appsCenter.x + 6
    let botCenterX = appsCenter.x - 8

    for row in 0..<rows {
        let t0 = CGFloat(row) / CGFloat(rows)
        let t1 = CGFloat(row + 1) / CGFloat(rows)
        let y0 = topY + (botY - topY) * t0
        let y1 = topY + (botY - topY) * t1
        let cx0 = topCenterX + (botCenterX - topCenterX) * t0
        let cx1 = topCenterX + (botCenterX - topCenterX) * t1
        let halfW0 = stripWidth * (0.45 + 0.12 * t0)
        let halfW1 = stripWidth * (0.45 + 0.12 * t1)

        for col in 0..<cols {
            let f0 = CGFloat(col) / CGFloat(cols)
            let f1 = CGFloat(col + 1) / CGFloat(cols)
            let x00 = (cx0 - halfW0) + (2 * halfW0) * f0
            let x01 = (cx0 - halfW0) + (2 * halfW0) * f1
            let x10 = (cx1 - halfW1) + (2 * halfW1) * f0
            let x11 = (cx1 - halfW1) + (2 * halfW1) * f1

            let isWhite = (row + col) % 2 == 0
            ctx.setFillColor(isWhite ? rgba(255, 255, 255, 0.88) : rgba(32, 118, 69, 0.84))
            let cell = CGMutablePath()
            cell.move(to: CGPoint(x: x00, y: y0))
            cell.addLine(to: CGPoint(x: x01, y: y0))
            cell.addLine(to: CGPoint(x: x11, y: y1))
            cell.addLine(to: CGPoint(x: x10, y: y1))
            cell.closeSubpath()
            ctx.addPath(cell)
            ctx.fillPath()
        }
    }

    // Crisp gold-white border lines edging the finish line strip.
    ctx.setStrokeColor(rgba(248, 224, 128, 0.85))
    ctx.setLineWidth(1.5)
    for side in [-1.0, 1.0] as [CGFloat] {
        let halfWTop = stripWidth * 0.45
        let halfWBot = stripWidth * 0.57
        ctx.move(to: CGPoint(x: topCenterX + side * halfWTop, y: topY))
        ctx.addLine(to: CGPoint(x: botCenterX + side * halfWBot, y: botY))
    }
    ctx.strokePath()

    // Tracen Goal Post standing cleanly behind the inner rail aligned with the finish line.
    let postX = topCenterX
    ctx.setShadow(offset: CGSize(width: 1, height: -2), blur: 5, color: rgba(16, 54, 34, 0.28))
    drawRoundedRect(ctx, CGRect(x: postX - 3.5, y: 150, width: 7, height: 48), 3.5)
    ctx.setFillColor(rgba(255, 255, 255, 0.96))
    ctx.fillPath()
    ctx.setShadow(offset: .zero, blur: 0, color: nil)

    // Gold/emerald racing bands on the post above the inner rail.
    ctx.setFillColor(rgba(46, 155, 94, 0.95))
    ctx.fill(CGRect(x: postX - 3.5, y: 179, width: 7, height: 5))
    ctx.setFillColor(rgba(242, 209, 91, 0.95))
    ctx.fill(CGRect(x: postX - 3.5, y: 185, width: 7, height: 4))

    // Elegant Tracen emerald & gold "GOAL" finish plaque atop the finish post.
    let goalRect = CGRect(x: postX - 58, y: 146, width: 116, height: 28)
    ctx.setShadow(offset: CGSize(width: 0, height: -3), blur: 10, color: rgba(16, 62, 38, 0.30))
    drawRoundedRect(ctx, goalRect, 14)
    ctx.saveGState()
    ctx.clip()
    let goalGrad = CGGradient(
        colorsSpace: cs,
        colors: [rgba(40, 148, 88), rgba(29, 118, 70)] as CFArray,
        locations: [0, 1]
    )!
    ctx.drawLinearGradient(goalGrad, start: CGPoint(x: goalRect.minX, y: goalRect.minY), end: CGPoint(x: goalRect.minX, y: goalRect.maxY), options: [])
    ctx.restoreGState()
    ctx.setShadow(offset: .zero, blur: 0, color: nil)

    drawRoundedRect(ctx, goalRect, 14)
    ctx.setStrokeColor(rgba(248, 224, 128, 0.95))
    ctx.setLineWidth(1.8)
    ctx.strokePath()

    drawFourPointStar(ctx, center: CGPoint(x: goalRect.minX + 16, y: goalRect.midY), outerR: 5.5, innerR: 2.0, fill: rgba(248, 224, 128, 1.0))
    drawFourPointStar(ctx, center: CGPoint(x: goalRect.maxX - 16, y: goalRect.midY), outerR: 5.5, innerR: 2.0, fill: rgba(248, 224, 128, 1.0))

    NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
    let para = NSMutableParagraphStyle()
    para.alignment = .center
    NSString(string: "GOAL").draw(
        in: CGRect(x: goalRect.minX, y: goalRect.minY + 5.5, width: goalRect.width, height: 18),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 13.0, weight: .heavy),
            .foregroundColor: nsRGBA(255, 255, 255),
            .paragraphStyle: para,
            .kern: 2.2,
        ]
    )
    NSGraphicsContext.current = nil

    // Soft bright landing spotlight around Applications folder so it pops cleanly over the finish line.
    let landingGlow = CGGradient(
        colorsSpace: cs,
        colors: [rgba(255, 255, 255, 0.78), rgba(235, 255, 245, 0.34), rgba(235, 255, 245, 0.0)] as CFArray,
        locations: [0, 0.52, 1]
    )!
    ctx.drawRadialGradient(landingGlow, startCenter: appsCenter, startRadius: 12, endCenter: appsCenter, endRadius: 96, options: [])

    // Subtle frosted target ring framing the Applications icon with comfortable breathing room.
    let targetRing = CGRect(x: appsCenter.x - 78, y: appsCenter.y - 78, width: 156, height: 156)
    ctx.setStrokeColor(rgba(255, 255, 255, 0.80))
    ctx.setLineWidth(2.2)
    ctx.strokeEllipse(in: targetRing)
    ctx.setStrokeColor(rgba(242, 209, 91, 0.72))
    ctx.setLineWidth(1.2)
    ctx.strokeEllipse(in: targetRing.insetBy(dx: -4, dy: -4))

    ctx.restoreGState()
}

func drawSprintTrail(_ ctx: CGContext) {
    // Dynamic emerald-gold speed arc leading from Suzuka.app to Applications.
    ctx.saveGState()
    let from = CGPoint(x: 286, y: 274)
    let to = CGPoint(x: 472, y: 270)
    let ctrl = CGPoint(x: 378, y: 244)

    func quadPoint(_ t: CGFloat, yOffset: CGFloat = 0) -> CGPoint {
        let u = 1 - t
        return CGPoint(
            x: u * u * from.x + 2 * u * t * ctrl.x + t * t * to.x,
            y: u * u * from.y + 2 * u * t * ctrl.y + t * t * to.y + yOffset
        )
    }

    // Two delicate wind-slipstream ribbons above & below the main trail.
    for (dy, alpha, width) in [(-14.0 as CGFloat, 0.36 as CGFloat, 1.8 as CGFloat), (14.0 as CGFloat, 0.30 as CGFloat, 1.5 as CGFloat)] {
        let wind = CGMutablePath()
        wind.move(to: quadPoint(0.06, yOffset: dy))
        for i in 1...24 {
            let t = 0.06 + 0.76 * (CGFloat(i) / 24.0)
            wind.addLine(to: quadPoint(t, yOffset: dy))
        }
        ctx.setStrokeColor(rgba(255, 255, 255, alpha))
        ctx.setLineWidth(width)
        ctx.setLineCap(.round)
        ctx.addPath(wind)
        ctx.strokePath()
    }

    // Growing luminous sprint dots transitioning from emerald mint -> white -> Suzuka gold.
    let count = 11
    for i in 0..<count {
        let t = CGFloat(i) / CGFloat(count - 1) * 0.86
        let p = quadPoint(t)
        let r = 2.4 + 2.4 * t
        // Soft drop shadow for legibility over sunlit grass.
        ctx.setFillColor(rgba(20, 74, 44, 0.24))
        ctx.fillEllipse(in: CGRect(x: p.x - r, y: p.y - r + 1.5, width: 2 * r, height: 2 * r))

        let col: CGColor = (t > 0.62)
            ? rgba(252, 232, 146, 0.82 + 0.18 * t)
            : rgba(255, 255, 255, 0.55 + 0.42 * t)
        ctx.setFillColor(col)
        ctx.fillEllipse(in: CGRect(x: p.x - r, y: p.y - r, width: 2 * r, height: 2 * r))
    }

    // Crisp double chevron arrowhead at the tip.
    let tip = quadPoint(1.0)
    let tangent = atan2(to.y - ctrl.y, to.x - ctrl.x)
    let armLen: CGFloat = 14
    let spread: CGFloat = 0.60

    func drawChevron(at pt: CGPoint, scale: CGFloat, stroke: CGColor, lineWidth: CGFloat) {
        let l = armLen * scale
        ctx.setStrokeColor(stroke)
        ctx.setLineWidth(lineWidth)
        ctx.setLineCap(.round)
        ctx.setLineJoin(.round)
        ctx.move(to: CGPoint(x: pt.x - l * cos(tangent - spread), y: pt.y - l * sin(tangent - spread)))
        ctx.addLine(to: pt)
        ctx.addLine(to: CGPoint(x: pt.x - l * cos(tangent + spread), y: pt.y - l * sin(tangent + spread)))
        ctx.strokePath()
    }

    ctx.setShadow(offset: CGSize(width: 0, height: -2), blur: 6, color: rgba(18, 72, 42, 0.34))
    drawChevron(at: tip, scale: 1.0, stroke: rgba(255, 255, 255, 0.98), lineWidth: 4.2)
    drawChevron(at: tip, scale: 0.96, stroke: rgba(248, 224, 128, 0.95), lineWidth: 2.0)
    ctx.setShadow(offset: .zero, blur: 0, color: nil)

    // Sparkle accents echoing Silence Suzuka's hair starlight.
    drawFourPointStar(ctx, center: CGPoint(x: 344, y: 238), outerR: 7.0, innerR: 2.2, fill: rgba(255, 255, 255, 0.92))
    drawFourPointStar(ctx, center: CGPoint(x: 422, y: 242), outerR: 5.0, innerR: 1.7, fill: rgba(252, 232, 146, 0.95))
    drawFourPointStar(ctx, center: CGPoint(x: 392, y: 294), outerR: 4.2, innerR: 1.4, fill: rgba(255, 255, 255, 0.80))

    ctx.restoreGState()
}

func drawIconLabelPlates(_ ctx: CGContext) {
    // Finder renders dark text under icons in Light Mode and white text with a soft shadow in Dark Mode.
    // A translucent neutral frosted-mint pill centered around y=354 keeps both Light and Dark labels legible
    // while harmonizing softly with the turf grass.
    ctx.saveGState()
    for cx in [appCenter.x, appsCenter.x] {
        let plate = CGRect(x: cx - 64, y: 343, width: 128, height: 24)
        drawRoundedRect(ctx, plate, 12)
        ctx.setFillColor(rgba(246, 253, 249, 0.72))
        ctx.fillPath()
        drawRoundedRect(ctx, plate, 12)
        ctx.setStrokeColor(rgba(255, 255, 255, 0.65))
        ctx.setLineWidth(1.0)
        ctx.strokePath()
    }
    ctx.restoreGState()
}

func drawTitleBanner(_ ctx: CGContext) {
    ctx.saveGState()
    let pill = CGRect(x: (w - 436) / 2.0, y: 22, width: 436, height: 64)

    // Soft glassmorphic frosted pill floating in the sunlit sky.
    ctx.setShadow(offset: CGSize(width: 0, height: -4), blur: 16, color: rgba(30, 88, 122, 0.16))
    drawRoundedRect(ctx, pill, 20)
    ctx.saveGState()
    ctx.clip()
    let glass = CGGradient(
        colorsSpace: cs,
        colors: [rgba(255, 255, 255, 0.86), rgba(240, 253, 247, 0.78)] as CFArray,
        locations: [0, 1]
    )!
    ctx.drawLinearGradient(glass, start: CGPoint(x: pill.minX, y: pill.minY), end: CGPoint(x: pill.minX, y: pill.maxY), options: [])
    ctx.restoreGState()
    ctx.setShadow(offset: .zero, blur: 0, color: nil)

    // Specular liquid-glass border.
    drawRoundedRect(ctx, pill, 20)
    ctx.setStrokeColor(rgba(255, 255, 255, 0.94))
    ctx.setLineWidth(1.4)
    ctx.strokePath()

    // Subtle emerald-gold accent stripe along top inner edge.
    let accent = CGRect(x: pill.midX - 52, y: pill.minY + 1.5, width: 104, height: 2.5)
    drawRoundedRect(ctx, accent, 1.25)
    ctx.saveGState()
    ctx.clip()
    let stripe = CGGradient(
        colorsSpace: cs,
        colors: [rgba(46, 155, 94, 0.85), rgba(242, 209, 91, 0.92), rgba(46, 155, 94, 0.85)] as CFArray,
        locations: [0, 0.5, 1]
    )!
    ctx.drawLinearGradient(stripe, start: CGPoint(x: accent.minX, y: accent.midY), end: CGPoint(x: accent.maxX, y: accent.midY), options: [])
    ctx.restoreGState()

    NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
    let para = NSMutableParagraphStyle()
    para.alignment = .center

    NSString(string: "将 Suzuka 拖向终点线即可安装").draw(
        in: CGRect(x: pill.minX, y: pill.minY + 12, width: pill.width, height: 24),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 16.5, weight: .semibold),
            .foregroundColor: nsRGBA(20, 62, 42, 0.94),
            .paragraphStyle: para,
        ]
    )
    NSString(string: "Drag Suzuka to Applications (Finish Line) to install").draw(
        in: CGRect(x: pill.minX, y: pill.minY + 37, width: pill.width, height: 18),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 11.5, weight: .medium),
            .foregroundColor: nsRGBA(42, 102, 72, 0.78),
            .paragraphStyle: para,
        ]
    )
    NSGraphicsContext.current = nil
    ctx.restoreGState()
}

func render(scale: CGFloat, baseImage: CGImage?, previewMockup: Bool = false) -> CGImage {
    let ctx = CGContext(
        data: nil,
        width: Int(w * scale),
        height: Int(h * scale),
        bitsPerComponent: 8,
        bytesPerRow: 0,
        space: cs,
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
    )!
    ctx.scaleBy(x: scale, y: scale)
    // Finder's coordinates run top-down.
    ctx.translateBy(x: 0, y: h)
    ctx.scaleBy(x: 1, y: -1)

    drawBackdropImage(ctx, baseImage: baseImage)
    drawStartZone(ctx)
    drawFinishLineZone(ctx)
    drawSprintTrail(ctx)
    drawIconLabelPlates(ctx)
    drawTitleBanner(ctx)

    if previewMockup {
        // Optional visual mockup overlaying real Suzuka icon & system Applications icon for design review.
        let iconSize: CGFloat = 128
        let suzukaIconPath = "../../../../../tools/icons/preview/mac-default.png"
        let appsIconPath = "/System/Library/CoreServices/CoreTypes.bundle/Contents/Resources/ApplicationsFolderIcon.icns"

        func drawMockIcon(_ img: CGImage?, center: CGPoint, label: String) {
            if let img = img {
                ctx.saveGState()
                ctx.translateBy(x: 0, y: h)
                ctx.scaleBy(x: 1, y: -1)
                let rect = CGRect(x: center.x - iconSize / 2, y: h - (center.y + iconSize / 2), width: iconSize, height: iconSize)
                ctx.draw(img, in: rect)
                ctx.restoreGState()
            }
            NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
            let para = NSMutableParagraphStyle()
            para.alignment = .center
            NSString(string: label).draw(
                in: CGRect(x: center.x - 64, y: 347, width: 128, height: 18),
                withAttributes: [
                    .font: NSFont.systemFont(ofSize: 13, weight: .medium),
                    .foregroundColor: nsRGBA(28, 28, 30, 0.92),
                    .paragraphStyle: para,
                ]
            )
            NSGraphicsContext.current = nil
        }

        drawMockIcon(loadImage(suzukaIconPath), center: appCenter, label: "Suzuka.app")
        drawMockIcon(loadImage(appsIconPath), center: appsCenter, label: "Applications")
    }

    return ctx.makeImage()!
}

func savePNG(_ image: CGImage, to path: String) {
    let rep = NSBitmapImageRep(cgImage: image)
    rep.size = NSSize(width: w, height: h) // 72 dpi at 1x, 144 dpi at 2x
    let data = rep.representation(using: .png, properties: [:])!
    try! data.write(to: URL(fileURLWithPath: path))
}

let baseImage = loadImage("track-base@2x.png")
savePNG(render(scale: 1, baseImage: baseImage), to: "background.png")
savePNG(render(scale: 2, baseImage: baseImage), to: "background@2x.png")

if let idx = CommandLine.arguments.firstIndex(of: "--preview"), idx + 1 < CommandLine.arguments.count {
    let out = CommandLine.arguments[idx + 1]
    savePNG(render(scale: 2, baseImage: baseImage, previewMockup: true), to: out)
}
