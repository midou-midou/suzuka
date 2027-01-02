// Generates 24-bit uncompressed Windows BMP assets for the Suzuka NSIS installer:
//   welcome.bmp (328x628, 2x 164x314 for HiDPI AspectFitHeight)
//   header.bmp  (300x114, 2x 150x57 for HiDPI AspectFitHeight, MUI_HEADERIMAGE_RIGHT)
//
// Usage:
//   cd apps/desktop/cmd/almapack/win && swift generate.swift
//   cd apps/desktop/cmd/almapack/win && swift generate.swift --preview /tmp/win-preview.png
import AppKit
import Foundation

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
    ctx.addPath(CGPath(roundedRect: rect, cornerWidth: radius, cornerHeight: radius, transform: nil))
}

func drawStar(_ ctx: CGContext, center: CGPoint, outerR: CGFloat, innerR: CGFloat, fill: CGColor) {
    ctx.saveGState()
    ctx.setFillColor(fill)
    let path = CGMutablePath()
    for i in 0..<8 {
        let a = CGFloat(i) * .pi / 4.0 - .pi / 2.0
        let r = (i % 2 == 0) ? outerR : innerR
        let pt = CGPoint(x: center.x + cos(a) * r, y: center.y + sin(a) * r)
        if i == 0 { path.move(to: pt) } else { path.addLine(to: pt) }
    }
    path.closeSubpath()
    ctx.addPath(path)
    ctx.fillPath()
    ctx.restoreGState()
}

// Writes a strict 24-bit uncompressed Windows DIB (BITMAPFILEHEADER + BITMAPINFOHEADER)
// for maximum compatibility with NSIS LoadImage across all Windows versions.
func writeBMP24(_ image: CGImage, to path: String) throws {
    let width = image.width
    let height = image.height
    var rgbaBytes = [UInt8](repeating: 0, count: width * height * 4)
    let ctx = CGContext(
        data: &rgbaBytes,
        width: width,
        height: height,
        bitsPerComponent: 8,
        bytesPerRow: width * 4,
        space: cs,
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
    )!
    ctx.setFillColor(rgba(255, 255, 255))
    ctx.fill(CGRect(x: 0, y: 0, width: width, height: height))
    ctx.draw(image, in: CGRect(x: 0, y: 0, width: width, height: height))

    let rowStride = ((width * 3 + 3) / 4) * 4
    let pixelBytes = rowStride * height
    let fileSize = 14 + 40 + pixelBytes

    var data = Data(capacity: fileSize)
    func appendLE16(_ v: UInt16) {
        var le = v.littleEndian
        data.append(Data(bytes: &le, count: 2))
    }
    func appendLE32(_ v: UInt32) {
        var le = v.littleEndian
        data.append(Data(bytes: &le, count: 4))
    }

    // BITMAPFILEHEADER (14 bytes)
    data.append(0x42) // 'B'
    data.append(0x4D) // 'M'
    appendLE32(UInt32(fileSize))
    appendLE16(0)
    appendLE16(0)
    appendLE32(54)

    // BITMAPINFOHEADER (40 bytes)
    appendLE32(40)
    appendLE32(UInt32(width))
    appendLE32(UInt32(height)) // positive = bottom-up DIB
    appendLE16(1)              // planes
    appendLE16(24)             // bits per pixel
    appendLE32(0)              // BI_RGB (uncompressed)
    appendLE32(UInt32(pixelBytes))
    appendLE32(3780)           // 96 DPI (~3780 px/m)
    appendLE32(3780)
    appendLE32(0)
    appendLE32(0)

    var rowBuf = [UInt8](repeating: 0, count: rowStride)
    for y in (0..<height).reversed() {
        let srcRow = y * width * 4
        for x in 0..<width {
            let i = srcRow + x * 4
            rowBuf[x * 3 + 0] = rgbaBytes[i + 2] // B
            rowBuf[x * 3 + 1] = rgbaBytes[i + 1] // G
            rowBuf[x * 3 + 2] = rgbaBytes[i + 0] // R
        }
        for p in (width * 3)..<rowStride {
            rowBuf[p] = 0
        }
        data.append(contentsOf: rowBuf)
    }

    try data.write(to: URL(fileURLWithPath: path))
}

func renderWelcome(sidebar: CGImage?, icon: CGImage?) -> CGImage {
    let w: CGFloat = 164
    let h: CGFloat = 314
    let scale: CGFloat = 2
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
    ctx.translateBy(x: 0, y: h)
    ctx.scaleBy(x: 1, y: -1)

    if let img = sidebar {
        let iw = CGFloat(img.width), ih = CGFloat(img.height)
        let s = max(w / iw, h / ih)
        let dw = iw * s, dh = ih * s
        let dx = (w - dw) * 0.5
        let dy = (h - dh) * 0.5
        ctx.saveGState()
        ctx.translateBy(x: 0, y: h)
        ctx.scaleBy(x: 1, y: -1)
        ctx.interpolationQuality = .high
        ctx.draw(img, in: CGRect(x: dx, y: h - (dy + dh), width: dw, height: dh))
        ctx.restoreGState()
    } else {
        let bg = CGGradient(colorsSpace: cs, colors: [rgba(182, 228, 255), rgba(82, 174, 102)] as CFArray, locations: [0, 1])!
        ctx.drawLinearGradient(bg, start: .zero, end: CGPoint(x: 0, y: h), options: [])
    }

    // Soft top glow & bottom emerald vignette for badge legibility.
    let topGlow = CGGradient(colorsSpace: cs, colors: [rgba(255, 255, 255, 0.42), rgba(255, 255, 255, 0.0)] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(topGlow, start: .zero, end: CGPoint(x: 0, y: 120), options: [])
    let botGrad = CGGradient(colorsSpace: cs, colors: [rgba(18, 74, 42, 0.0), rgba(16, 62, 36, 0.62)] as CFArray, locations: [0, 1])!
    ctx.drawLinearGradient(botGrad, start: CGPoint(x: 0, y: 215), end: CGPoint(x: 0, y: h), options: [])

    // Subtle right-edge seam line separating sidebar from the white wizard body.
    ctx.setFillColor(rgba(46, 155, 94, 0.22))
    ctx.fill(CGRect(x: w - 1, y: 0, width: 1, height: h))

    // Top frosted glass icon emblem.
    let iconSize: CGFloat = 72
    let iconCenter = CGPoint(x: w / 2, y: 66)
    let halo = CGGradient(colorsSpace: cs, colors: [rgba(255, 255, 255, 0.72), rgba(255, 255, 255, 0.0)] as CFArray, locations: [0, 1])!
    ctx.drawRadialGradient(halo, startCenter: iconCenter, startRadius: 8, endCenter: iconCenter, endRadius: 56, options: [])

    if let icon = icon {
        ctx.saveGState()
        ctx.setShadow(offset: CGSize(width: 0, height: -4), blur: 12, color: rgba(20, 74, 46, 0.28))
        ctx.translateBy(x: 0, y: h)
        ctx.scaleBy(x: 1, y: -1)
        ctx.interpolationQuality = .high
        ctx.draw(icon, in: CGRect(x: iconCenter.x - iconSize / 2, y: h - (iconCenter.y + iconSize / 2), width: iconSize, height: iconSize))
        ctx.restoreGState()
    }

    // Subtle frosted emerald-white pill behind the SUZUKA brand title for crisp legibility over sunlit clouds.
    let brandPill = CGRect(x: (w - 102) / 2, y: 108, width: 102, height: 22)
    ctx.setShadow(offset: CGSize(width: 0, height: -2), blur: 6, color: rgba(20, 74, 46, 0.22))
    drawRoundedRect(ctx, brandPill, 11)
    ctx.setFillColor(rgba(28, 122, 70, 0.86))
    ctx.fillPath()
    ctx.setShadow(offset: .zero, blur: 0, color: nil)
    drawRoundedRect(ctx, brandPill, 11)
    ctx.setStrokeColor(rgba(248, 224, 128, 0.88))
    ctx.setLineWidth(1.0)
    ctx.strokePath()

    NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
    let para = NSMutableParagraphStyle()
    para.alignment = .center
    NSString(string: "SUZUKA").draw(
        in: CGRect(x: brandPill.minX, y: brandPill.minY + 3.5, width: brandPill.width, height: 16),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 12.0, weight: .heavy),
            .foregroundColor: nsRGBA(255, 255, 255, 0.98),
            .paragraphStyle: para,
            .kern: 2.2,
        ]
    )
    NSGraphicsContext.current = nil

    // Bottom Tracen finish checker & emerald-gold ribbon badge.
    let stripY: CGFloat = h - 42
    let cellSize: CGFloat = 5.5
    let cols = Int(ceil(w / cellSize))
    for r in 0..<2 {
        for c in 0..<cols {
            let isWhite = (r + c) % 2 == 0
            ctx.setFillColor(isWhite ? rgba(255, 255, 255, 0.78) : rgba(46, 155, 94, 0.75))
            ctx.fill(CGRect(x: CGFloat(c) * cellSize, y: stripY + CGFloat(r) * cellSize, width: cellSize, height: cellSize))
        }
    }
    ctx.setFillColor(rgba(242, 209, 91, 0.92))
    ctx.fill(CGRect(x: 0, y: stripY - 2, width: w, height: 2))

    NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: true)
    NSString(string: "TRACEN TRACK · SETUP").draw(
        in: CGRect(x: 0, y: h - 24, width: w, height: 14),
        withAttributes: [
            .font: NSFont.systemFont(ofSize: 8.5, weight: .bold),
            .foregroundColor: nsRGBA(244, 255, 249, 0.94),
            .paragraphStyle: para,
            .kern: 1.2,
        ]
    )
    NSGraphicsContext.current = nil

    drawStar(ctx, center: CGPoint(x: 34, y: 40), outerR: 4.5, innerR: 1.5, fill: rgba(255, 255, 255, 0.92))
    drawStar(ctx, center: CGPoint(x: 132, y: 84), outerR: 3.8, innerR: 1.3, fill: rgba(248, 224, 128, 0.95))

    return ctx.makeImage()!
}

func renderHeader(track: CGImage?, icon: CGImage?) -> CGImage {
    let w: CGFloat = 150
    let h: CGFloat = 57
    let scale: CGFloat = 2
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
    ctx.translateBy(x: 0, y: h)
    ctx.scaleBy(x: 1, y: -1)

    // Clean white base matching NSIS header bar.
    ctx.setFillColor(rgba(255, 255, 255))
    ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))

    if let img = track {
        let iw = CGFloat(img.width), ih = CGFloat(img.height)
        let s = max(w / iw, h / ih) * 1.15
        let dw = iw * s, dh = ih * s
        ctx.saveGState()
        ctx.translateBy(x: 0, y: h)
        ctx.scaleBy(x: 1, y: -1)
        ctx.interpolationQuality = .high
        ctx.draw(img, in: CGRect(x: w - dw + 24, y: h - dh + 6, width: dw, height: dh))
        ctx.restoreGState()
    }

    // Subtle checkered finish accent along bottom edge (drawn BEFORE the left white fade
    // so it smoothly emerges into the right-aligned banner without a hard cutoff).
    let cell: CGFloat = 4
    for r in 0..<2 {
        for c in 0..<30 {
            let x = w - CGFloat(30 - c) * cell
            let y = h - CGFloat(2 - r) * cell
            let isWhite = (r + c) % 2 == 0
            ctx.setFillColor(isWhite ? rgba(255, 255, 255, 0.85) : rgba(46, 155, 94, 0.82))
            ctx.fill(CGRect(x: x, y: y, width: cell, height: cell))
        }
    }

    // Smooth white fade from left edge so the right-aligned banner melts seamlessly into the wizard header.
    let fade = CGGradient(
        colorsSpace: cs,
        colors: [rgba(255, 255, 255, 1.0), rgba(255, 255, 255, 0.90), rgba(255, 255, 255, 0.0)] as CFArray,
        locations: [0.0, 0.24, 0.66]
    )!
    ctx.drawLinearGradient(fade, start: CGPoint(x: 0, y: 0), end: CGPoint(x: w, y: 0), options: [])

    // Crisp Suzuka app icon on the right side of the header banner.
    if let icon = icon {
        let sz: CGFloat = 38
        let rect = CGRect(x: w - sz - 12, y: (h - sz) / 2 - 2, width: sz, height: sz)
        ctx.saveGState()
        ctx.setShadow(offset: CGSize(width: 0, height: -2), blur: 6, color: rgba(20, 74, 46, 0.25))
        ctx.translateBy(x: 0, y: h)
        ctx.scaleBy(x: 1, y: -1)
        ctx.interpolationQuality = .high
        ctx.draw(icon, in: CGRect(x: rect.minX, y: h - rect.maxY, width: sz, height: sz))
        ctx.restoreGState()
    }

    return ctx.makeImage()!
}

let sidebarImg = loadImage("sidebar-base.png")
let trackImg = loadImage("../dmg/track-base@2x.png")
let iconImg = loadImage("../../../../../tools/icons/preview/mac-default.png")

let welcomeCG = renderWelcome(sidebar: sidebarImg, icon: iconImg)
let headerCG = renderHeader(track: trackImg, icon: iconImg)

try! writeBMP24(welcomeCG, to: "welcome.bmp")
try! writeBMP24(headerCG, to: "header.bmp")

if let idx = CommandLine.arguments.firstIndex(of: "--preview"), idx + 1 < CommandLine.arguments.count {
    // Composite preview showing both welcome sidebar and header banner side by side.
    let pw = 560, ph = 360
    let pctx = CGContext(data: nil, width: pw * 2, height: ph * 2, bitsPerComponent: 8, bytesPerRow: 0, space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    pctx.scaleBy(x: 2, y: 2)
    pctx.setFillColor(rgba(244, 247, 245))
    pctx.fill(CGRect(x: 0, y: 0, width: pw, height: ph))
    // Draw welcome BMP (left)
    pctx.draw(welcomeCG, in: CGRect(x: 24, y: 23, width: 164, height: 314))
    // Draw mock right wizard pane + header BMP (top-right)
    pctx.setFillColor(rgba(255, 255, 255))
    pctx.fill(CGRect(x: 214, y: 23, width: 322, height: 314))
    pctx.draw(headerCG, in: CGRect(x: 386, y: 280, width: 150, height: 57))
    let rep = NSBitmapImageRep(cgImage: pctx.makeImage()!)
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: CommandLine.arguments[idx + 1]))
}
