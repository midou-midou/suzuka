// Run on macOS with: bun tools/icons/build.mjs
// Uses Apple Icon Composer's ictool (--design-generation 27), sharp, and iconutil.
import { execFileSync } from "node:child_process";
import {
    copyFileSync,
    existsSync,
    mkdirSync,
    mkdtempSync,
    readFileSync,
    rmSync,
    writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import sharp from "sharp";

process.chdir(fileURLToPath(new URL("../..", import.meta.url)));

const shared = "assets/app-icons";
const desktop = "apps/desktop";
const menus = desktop + "/internal/app/menus_assets";
const android = "apps/android/app/src/main/res";
const ios = "apps/ios/Alma/Resources";
const catalog = ios + "/Assets.xcassets";

const ictoolCandidates = [
    "/Applications/Xcode.app/Contents/Applications/Icon Composer.app/Contents/Executables/ictool",
    "/Applications/Icon Composer.app/Contents/Executables/ictool",
];
const ictool = ictoolCandidates.find((p) => existsSync(p));
if (!ictool) {
    throw new Error(
        "Icon Composer ictool not found. Install Xcode / Icon Composer to build Liquid Glass icons.",
    );
}

// 1. Prepare clean 1024x1024 multi-layer assets from tools/icons/suzuka.png
const { data, info } = await sharp("tools/icons/suzuka.png")
    .ensureAlpha()
    .raw()
    .toBuffer({ resolveWithObject: true });
for (let alpha = 3; alpha < data.length; alpha += 4) {
    if (data[alpha] < 12) data[alpha] = 0;
}
const portrait = await sharp(data, { raw: info }).png().toBuffer();
const glyph = readFileSync("tools/icons/glyph.svg");
const face = readFileSync("tools/icons/face.svg", "utf8");

const colors = { default: "#D6FAEF", alt1: "#FFDA89", dark: "#0E1012" };
const save = (path, buf) => writeFileSync(path + ".png", buf);

async function layer(source, size, ratio) {
    const width = Math.round(size * ratio);
    const input = await sharp(source, { density: 144 })
        .resize(width, width)
        .png()
        .toBuffer();
    return {
        input,
        // Optical center of suzuka.png
        left: Math.round(size / 2 - width * (605 / 1254)),
        top: Math.round(size / 2 - width * (615 / 1254)),
    };
}

async function generateComposerLayers() {
    mkdirSync("tools/icons/layers", { recursive: true });
    const size = 1024;
    const ratio = 0.88;
    const width = Math.round(size * ratio);
    const left = Math.round(size / 2 - width * (605 / 1254));
    const top = Math.round(size / 2 - width * (615 / 1254));
    const transparent = {
        width: size,
        height: size,
        channels: 4,
        background: { r: 0, g: 0, b: 0, alpha: 0 },
    };

    const resizedPortrait = await sharp(portrait)
        .resize(width, width)
        .png()
        .toBuffer();
    await sharp({ create: transparent })
        .composite([{ input: resizedPortrait, left, top }])
        .png()
        .toFile("tools/icons/layers/suzuka-portrait.png");

    // Layer 1: Smooth neutral-frosted glass inner plate (Apple 27 safe area 840x840)
    // Neutral pearlescent white keeps both Mint Light and Near-Black Dark looking crisp and sleek.
    const haloSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">
  <defs>
    <linearGradient id="glassPlate" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#FFFFFF" stop-opacity="0.34"/>
      <stop offset="50%" stop-color="#F2F6F8" stop-opacity="0.14"/>
      <stop offset="100%" stop-color="#DCE4E8" stop-opacity="0.20"/>
    </linearGradient>
  </defs>
  <rect x="92" y="92" width="840" height="840" rx="210" ry="210" fill="url(#glassPlate)"/>
</svg>`;
    await sharp(Buffer.from(haloSvg))
        .png()
        .toFile("tools/icons/layers/glass-halo.png");

    // Layer 3: Foreground luminous 4-point star sparkle aligned with Suzuka's hair highlight
    const sx = Math.round(left + width * (315 / 1254));
    const sy = Math.round(top + width * (475 / 1254));
    const sparkleSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">
  <defs>
    <radialGradient id="starGlow" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="#FFFFFF" stop-opacity="0.90"/>
      <stop offset="45%" stop-color="#E6FFF7" stop-opacity="0.38"/>
      <stop offset="100%" stop-color="#FFFFFF" stop-opacity="0.0"/>
    </radialGradient>
  </defs>
  <circle cx="${sx}" cy="${sy}" r="82" fill="url(#starGlow)"/>
  <path d="M ${sx} ${sy - 66} Q ${sx + 10} ${sy - 10} ${sx + 66} ${sy} Q ${sx + 10} ${sy + 10} ${sx} ${sy + 66} Q ${sx - 10} ${sy + 10} ${sx - 66} ${sy} Q ${sx - 10} ${sy - 10} ${sx} ${sy - 66} Z" fill="#FFFFFF" fill-opacity="0.95"/>
</svg>`;
    await sharp(Buffer.from(sparkleSvg))
        .png()
        .toFile("tools/icons/layers/sparkle-accent.png");
}

function writeIconBundle(dir, { lightGrad, darkGrad }) {
    mkdirSync(dir + "/Assets", { recursive: true });
    for (const f of ["glass-halo.png", "suzuka-portrait.png", "sparkle-accent.png"]) {
        copyFileSync("tools/icons/layers/" + f, dir + "/Assets/" + f);
    }
    const iconJson = {
        "fill-specializations": [
            { value: { "linear-gradient": lightGrad } },
            { appearance: "dark", value: { "linear-gradient": darkGrad } },
        ],
        groups: [
            {
                layers: [
                    {
                        name: "Sparkle Accent",
                        "image-name": "sparkle-accent.png",
                        glass: true,
                    },
                ],
                shadow: { kind: "neutral", opacity: 0.18 },
                translucency: { enabled: true, value: 0.35 },
                specular: true,
            },
            {
                layers: [
                    {
                        name: "Silence Suzuka",
                        "image-name": "suzuka-portrait.png",
                        glass: true,
                    },
                ],
                shadow: { kind: "layer-color", opacity: 0.42 },
                translucency: { enabled: false, value: 0.0 },
                specular: true,
            },
            {
                layers: [
                    {
                        name: "Glass Halo",
                        "image-name": "glass-halo.png",
                        glass: true,
                    },
                ],
                shadow: { kind: "neutral", opacity: 0.22 },
                translucency: { enabled: true, value: 0.55 },
                specular: true,
            },
        ],
        "supported-platforms": { squares: "shared" },
    };
    writeFileSync(dir + "/icon.json", JSON.stringify(iconJson, null, 2) + "\n");
}

function renderWithIctool(bundle, platform, rendition, size = 1024) {
    const tmp = mkdtempSync(join(tmpdir(), "suzuka-ictool-"));
    const out = join(tmp, "out.png");
    try {
        execFileSync(
            ictool,
            [
                bundle,
                "--export-image",
                "--output-file",
                out,
                "--platform",
                platform,
                "--rendition",
                rendition,
                "--width",
                String(size / 2),
                "--height",
                String(size / 2),
                "--scale",
                "2",
                "--design-generation",
                "27",
            ],
            { stdio: "pipe" },
        );
        return readFileSync(out);
    } finally {
        rmSync(tmp, { recursive: true, force: true });
    }
}

async function renderMonoOrPortrait(size, { bg, ratio = 0.94, mono } = {}) {
    const scale = Math.max(size, 1024);
    const layers = [await layer(mono ? glyph : portrait, scale, ratio)];
    if (mono) {
        const cut = await layer(Buffer.from(face), scale, ratio);
        if (mono === "lit") {
            const rim = face
                .replace(/Z\s*M[^"]+/, "Z")
                .replace(
                    "fill-rule",
                    'stroke="white" stroke-width="72" stroke-linejoin="round" fill-rule',
                );
            layers.push(
                {
                    ...(await layer(Buffer.from(rim), scale, ratio)),
                    blend: "dest-out",
                },
                cut,
            );
        } else {
            layers.push({ ...cut, blend: "dest-out" });
        }
    }
    const transparent = {
        width: scale,
        height: scale,
        channels: 4,
        background: "#00000000",
    };
    const fg = await sharp({ create: transparent })
        .composite(layers)
        .png()
        .toBuffer();
    const canvas = await sharp({
        create: { ...transparent, background: bg || "#00000000" },
    })
        .composite([{ input: fg }])
        .png()
        .toBuffer();
    const output = sharp(canvas).resize(size);
    if (bg) output.removeAlpha();
    return output.png().toBuffer();
}

// Pad a 1024x1024 macOS squircle into the standard 824/1024 macOS .icns tile grid
async function padMacTile(srcPng, size, tile = 824 / 1024) {
    const side = Math.round(size * tile);
    const pad = Math.floor((size - side) / 2);
    const rem = size - side - pad;
    return sharp(srcPng)
        .resize(side, side)
        .extend({
            top: pad,
            bottom: rem,
            left: pad,
            right: rem,
            background: { r: 0, g: 0, b: 0, alpha: 0 },
        })
        .png()
        .toBuffer();
}

// A PNG-compressed Windows icon directory, including the taskbar sizes.
function ico(images) {
    const header = Buffer.alloc(6 + images.size * 16);
    header.writeUInt16LE(1, 2);
    header.writeUInt16LE(images.size, 4);
    let pos = 6,
        offset = header.length;
    for (const [size, png] of images) {
        header[pos] = header[pos + 1] = size % 256;
        header.writeUInt16LE(1, pos + 4);
        header.writeUInt16LE(32, pos + 6);
        header.writeUInt32LE(png.length, pos + 8);
        header.writeUInt32LE(offset, pos + 12);
        pos += 16;
        offset += png.length;
    }
    return Buffer.concat([header, ...images.values()]);
}

// Build Icon Composer bundles
await generateComposerLayers();

const mainBundleSpec = {
    lightGrad: [
        "extended-srgb:0.90588,1.00000,0.96863,1.00000",
        "extended-srgb:0.71765,0.96078,0.89020,1.00000",
    ],
    // Near-pure-black obsidian gradient (#1B1D21 -> #090A0C)
    darkGrad: [
        "extended-srgb:0.10588,0.11373,0.12941,1.00000",
        "extended-srgb:0.03529,0.03922,0.04706,1.00000",
    ],
};
const alt1BundleSpec = {
    lightGrad: [
        "extended-srgb:1.00000,0.94118,0.74510,1.00000",
        "extended-srgb:1.00000,0.78824,0.40000,1.00000",
    ],
    darkGrad: [
        "extended-srgb:0.21176,0.15294,0.07059,1.00000",
        "extended-srgb:0.11765,0.08235,0.03922,1.00000",
    ],
};

writeIconBundle("tools/icons/Suzuka.icon", mainBundleSpec);
writeIconBundle("tools/icons/SuzukaAlt1.icon", alt1BundleSpec);
// Sync source .icon bundle to iOS resources directory (iOS app is not built)
writeIconBundle(ios + "/AppIcon.icon", mainBundleSpec);

// Render master 1024x1024 Liquid Glass PNGs using Icon Composer Gen 27
const masters = {
    default: {
        name: "alma",
        mac: renderWithIctool("tools/icons/Suzuka.icon", "macOS", "Default", 1024),
        ios: renderWithIctool("tools/icons/Suzuka.icon", "iOS", "Default", 1024),
    },
    alt1: {
        name: "alma-alt1",
        mac: renderWithIctool("tools/icons/SuzukaAlt1.icon", "macOS", "Default", 1024),
        ios: renderWithIctool("tools/icons/SuzukaAlt1.icon", "iOS", "Default", 1024),
    },
    dark: {
        name: "alma-dark",
        mac: renderWithIctool("tools/icons/Suzuka.icon", "macOS", "Dark", 1024),
        ios: renderWithIctool("tools/icons/Suzuka.icon", "iOS", "Dark", 1024),
    },
};

// 2. Desktop icons (macOS .icns + .iconset + Windows .ico + in-app 512px PNGs)
for (const [key, { name, mac }] of Object.entries(masters)) {
    const tmp = mkdtempSync(join(tmpdir(), "suzuka-icons-"));
    const dir = (key === "default" ? shared : tmp) + "/AppIcon.iconset";
    mkdirSync(dir, { recursive: true });
    for (const size of [16, 32, 64, 128, 256, 512, 1024]) {
        const png = await padMacTile(mac, size, 824 / 1024);
        if (size !== 64 && size !== 1024)
            save(dir + "/icon_" + size + "x" + size, png);
        if (size !== 16 && size !== 128)
            save(dir + "/icon_" + size / 2 + "x" + size / 2 + "@2x", png);
        if (key === "default") {
            save(
                shared + "/Assets.xcassets/AppIcon.appiconset/" + size + "-mac",
                png,
            );
            if (size === 512) {
                save(shared + "/icon", png);
                save(desktop + "/resources/icon", png);
                save(desktop + "/internal/theme/assets/alma-icon", png);
                save(desktop + "/internal/app/hds_assets/alma-icon", png);
            }
        }
        if (size === 512) {
            save(shared + "/" + name, png);
            save(menus + "/" + name, png);
            // In-app settings preview & avatar use full-bleed squircle for crispness
            const full512 = await sharp(mac).resize(512, 512).png().toBuffer();
            save(desktop + "/internal/theme/assets/appicon-" + key, full512);
        }
    }
    execFileSync("iconutil", [
        "-c",
        "icns",
        dir,
        "-o",
        shared + "/" + name + ".icns",
    ]);
    rmSync(tmp, { recursive: true, force: true });

    // Windows .ico uses full-bleed squircle for sharp taskbar rendering
    const images = new Map();
    for (const size of [16, 24, 32, 48, 64, 128, 256]) {
        images.set(size, await sharp(mac).resize(size, size).png().toBuffer());
    }
    writeFileSync(shared + "/" + name + ".ico", ico(images));
}

// 3. Store & Android adaptive icons (Default, Alt1, Dark)
save(shared + "/appstore", masters.default.ios);
save(
    shared + "/playstore",
    await sharp(masters.default.ios)
        .resize(512, 512)
        .ensureAlpha()
        .withIccProfile("srgb")
        .png()
        .toBuffer(),
);

// Keep iOS asset catalog PNGs in sync without building iOS
save(catalog + "/AppIcon.appiconset/AppIcon-512@2x", masters.default.ios);
save(catalog + "/AppIcon.appiconset/AppIcon-dark", masters.dark.ios);
const tinted = await renderMonoOrPortrait(1024, { bg: "#161616", mono: "lit" });
save(
    catalog + "/AppIcon.appiconset/AppIcon-tinted",
    await sharp(tinted).toColourspace("b-w").png().toBuffer(),
);

// Build Android adaptive foregrounds (432x432 = 108dp @ xxxhdpi)
// Scale the 1024x1024 Liquid Glass iOS master to 312x312 (72% safe viewport) centered on 432x432
// with the matching solid background filling the outer parallax overscan seamlessly.
for (const [key, bg] of Object.entries(colors)) {
    const suffix = { default: "", alt1: "Alt1", dark: "Dark" }[key];
    const full = masters[key].ios;
    if (suffix) {
        save(
            catalog + "/AppIcon" + suffix + ".appiconset/AppIcon" + suffix,
            full,
        );
    }
    const display = await sharp(full).resize(512, 512).png().toBuffer();
    save(catalog + "/AppIcon" + suffix + "-Display.imageset/icon", display);

    const res = android + "/drawable-nodpi/";
    save(
        res +
            {
                default: "app_icon_display",
                alt1: "app_icon_alt1_display",
                dark: "app_icon_display_dark",
            }[key],
        display,
    );

    // Adaptive icon foreground: Liquid Glass macOS badge centered in safe zone (72% of 432px)
    // using the full-bleed iOS Liquid Glass art scaled cleanly into 432x432 so any launcher mask
    // (circle, squircle, rounded square) clips cleanly with zero visible inner seams.
    const safeSize = 316;
    const pad = Math.floor((432 - safeSize) / 2);
    const rem = 432 - safeSize - pad;
    const inner = await sharp(full).resize(safeSize, safeSize).png().toBuffer();
    // Soft radial vignette mask on the inner tile so its gradient melts into the adaptive background
    const maskSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="${safeSize}" height="${safeSize}" viewBox="0 0 ${safeSize} ${safeSize}">
  <defs>
    <radialGradient id="m" cx="50%" cy="50%" r="50%">
      <stop offset="78%" stop-color="#FFFFFF" stop-opacity="1"/>
      <stop offset="100%" stop-color="#FFFFFF" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="${safeSize}" height="${safeSize}" fill="url(#m)"/>
</svg>`;
    const maskedInner = await sharp(inner)
        .ensureAlpha()
        .composite([{ input: Buffer.from(maskSvg), blend: "dest-in" }])
        .png()
        .toBuffer();
    const adaptiveFg = await sharp({
        create: {
            width: 432,
            height: 432,
            channels: 4,
            background: { r: 0, g: 0, b: 0, alpha: 0 },
        },
    })
        .composite([{ input: maskedInner, left: pad, top: pad }])
        .png()
        .toBuffer();

    const launcher = res + "ic_launcher" + (suffix ? "_" + key : "");
    save(launcher + "_foreground", adaptiveFg);
}

save(
    catalog + "/AppIcon-Display.imageset/icon-dark",
    await sharp(masters.dark.ios).resize(512, 512).png().toBuffer(),
);
save(
    android + "/drawable-nodpi/ic_launcher_monochrome",
    await renderMonoOrPortrait(432, { ratio: 0.534, mono: "ink" }),
);

// 4. Android notification status icons & Desktop menu bar tray icons (preserved)
for (const [density, size] of Object.entries({
    mdpi: 24,
    hdpi: 36,
    xhdpi: 48,
    xxhdpi: 72,
    xxxhdpi: 96,
})) {
    save(
        android + "/drawable-" + density + "/ic_stat_alma",
        await renderMonoOrPortrait(size, { mono: "ink", ratio: 0.86 }),
    );
}
for (const scale of [1, 2]) {
    const suffix = scale === 1 ? "" : "@2x";
    const color = await renderMonoOrPortrait(20 * scale, { ratio: 0.92 });
    save(shared + "/almaTray" + suffix, color);
    if (scale === 2) save(menus + "/almaTray@2x", color);
    const ink = await renderMonoOrPortrait(16 * scale, {
        mono: "ink",
        ratio: 0.92,
    });
    save(
        shared + "/almaTrayTemplate" + suffix,
        await sharp(ink).linear(0, 0).png().toBuffer(),
    );
}
for (const mono of ["ink", "lit"]) {
    const template = await renderMonoOrPortrait(36, { mono, ratio: 0.92 });
    save(
        menus + "/almaTrayTemplate" + (mono === "lit" ? "Dark" : "") + "@2x",
        template,
    );
}

console.log("Successfully built Liquid Glass Gen 27 icons for macOS, Windows, and Android.");
