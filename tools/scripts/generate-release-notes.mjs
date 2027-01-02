#!/usr/bin/env node

/**
 * Generate structured Chinese Release Notes (Markdown) and `release-notes.json`
 * for Suzuka GitHub Releases (`midou-midou/suzuka`).
 *
 * Strictly scoped to `<prev-tag>..HEAD` (or the Suzuka monorepo baseline for
 * the first v0.1.0 release), combining:
 *   1. `docs/changes/` highlights touched in the range
 *   2. Conventional Commit grouped Changelist (preserving reporter credits)
 *   3. Built artifact table with file sizes & signing status
 *   4. GitHub Compare link
 *
 * Zero external dependencies — runs with plain Node 20+.
 */

import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const DEFAULT_REPO = 'midou-midou/suzuka';
// Checkpoint right before Suzuka's monorepo restructure so v0.1.0 lists only
// Suzuka's own commits instead of 15,000+ upstream Alma commits.
export const DEFAULT_INITIAL_BASE = 'd5497fdb5';

const GROUP_ORDER = [
    { key: 'feat', title: '✨ 新功能' },
    { key: 'fix', title: '🐛 问题修复' },
    { key: 'refactor', title: '♻️ 重构与体验优化' },
    { key: 'chore', title: '📦 打包、构建与工程' },
    { key: 'docs', title: '📝 文档' },
    { key: 'other', title: '🔹 其他变更' },
];

const TYPE_TO_GROUP = {
    feat: 'feat',
    fix: 'fix',
    refactor: 'refactor',
    perf: 'refactor',
    style: 'refactor',
    build: 'chore',
    ci: 'chore',
    chore: 'chore',
    test: 'chore',
    revert: 'fix',
    docs: 'docs',
};

function git(args, cwd) {
    return execFileSync('git', args, {
        cwd,
        encoding: 'utf-8',
        stdio: ['ignore', 'pipe', 'pipe'],
    }).trim();
}

function tryGit(args, cwd) {
    try {
        return git(args, cwd);
    } catch {
        return '';
    }
}

export function isSemverTag(tag) {
    return /^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/.test(tag);
}

/**
 * Resolve the previous release baseline for `<since>..<head>`.
 */
export function resolveSinceRef({ cwd, currentTag, headRef = 'HEAD', explicitSince = '' }) {
    if (explicitSince) {
        return { ref: explicitSince, isTag: isSemverTag(explicitSince), label: explicitSince };
    }

    // 1. Prefer the newest semver tag reachable from headRef (excluding currentTag).
    const mergedTags = tryGit(['tag', '--merged', headRef, '--sort=-version:refname', 'v*'], cwd)
        .split('\n')
        .map(s => s.trim())
        .filter(t => t && t !== currentTag && isSemverTag(t));
    if (mergedTags.length > 0) {
        return { ref: mergedTags[0], isTag: true, label: mergedTags[0] };
    }

    // 2. Fallback to any v* semver tag in the repo (excluding currentTag).
    const allTags = tryGit(['tag', '--sort=-version:refname', 'v*'], cwd)
        .split('\n')
        .map(s => s.trim())
        .filter(t => t && t !== currentTag && isSemverTag(t));
    if (allTags.length > 0) {
        return { ref: allTags[0], isTag: true, label: allTags[0] };
    }

    // 3. First Suzuka release: anchor at the pre-monorepo checkpoint if reachable.
    const isAncestor = tryGit(['merge-base', '--is-ancestor', DEFAULT_INITIAL_BASE, headRef], cwd);
    const baseExists = tryGit(['rev-parse', '--verify', `${DEFAULT_INITIAL_BASE}^{commit}`], cwd);
    if (baseExists && isAncestor === '') {
        try {
            execFileSync('git', ['merge-base', '--is-ancestor', DEFAULT_INITIAL_BASE, headRef], {
                cwd,
                stdio: 'ignore',
            });
            return { ref: DEFAULT_INITIAL_BASE, isTag: false, label: `${DEFAULT_INITIAL_BASE} (首个 Suzuka 发版基线)` };
        } catch {
            // fall through
        }
    }

    // 4. Shallow clone fallback: at most last 30 commits or root commit.
    const fallback = tryGit(['rev-parse', '--short', `${headRef}~30`], cwd);
    if (fallback) {
        return { ref: fallback, isTag: false, label: fallback };
    }
    return { ref: '', isTag: false, label: '初始提交' };
}

/**
 * Parse a conventional commit subject + optional body credit.
 */
export function parseCommit({ sha, shortSha, subject, body = '' }) {
    const cleanSubject = (subject || '').trim();
    const match = /^([a-zA-Z]+)(?:\(([^)]+)\))?(!)?:\s*(.+)$/.exec(cleanSubject);
    let type = 'other';
    let scope = '';
    let breaking = false;
    let description = cleanSubject;

    if (match) {
        const rawType = match[1].toLowerCase();
        type = TYPE_TO_GROUP[rawType] ?? 'other';
        scope = (match[2] || '').trim();
        breaking = Boolean(match[3]);
        description = match[4].trim();
    }

    // Preserve reporter credits from body if not already in subject.
    const credits = [];
    const reportedRe = /^Reported by\s+(.+?)\.?$/gim;
    let m;
    while ((m = reportedRe.exec(body)) !== null) {
        const credit = m[1].trim();
        if (credit && !description.includes(credit)) {
            credits.push(`感谢 ${credit} 反馈`);
        }
    }

    return {
        sha,
        shortSha,
        type,
        scope,
        breaking,
        description,
        credits,
    };
}

export function collectCommits({ cwd, sinceRef, headRef = 'HEAD' }) {
    const range = sinceRef ? `${sinceRef}..${headRef}` : headRef;
    const sepField = '\x1f';
    const sepRecord = '\x1e';
    const format = `%H${sepField}%h${sepField}%s${sepField}%b${sepRecord}`;
    const raw = tryGit(['log', '--no-merges', `--pretty=format:${format}`, range], cwd);
    if (!raw) return [];

    return raw
        .split(sepRecord)
        .map(rec => rec.trim())
        .filter(Boolean)
        .map(rec => {
            const [sha = '', shortSha = '', subject = '', body = ''] = rec.split(sepField);
            return parseCommit({ sha: sha.trim(), shortSha: shortSha.trim(), subject, body });
        })
        .filter(c => c.sha && c.description);
}

export function groupCommits(commits) {
    const map = new Map(GROUP_ORDER.map(g => [g.key, []]));
    for (const c of commits) {
        const bucket = map.get(c.type) ?? map.get('other');
        bucket.push(c);
    }
    return GROUP_ORDER.map(g => ({
        key: g.key,
        title: g.title,
        items: map.get(g.key) || [],
    })).filter(g => g.items.length > 0);
}

/**
 * Parse `docs/changes/README.md` table rows into `{ folder, date, title, status, relPath }`.
 */
export function parseChangesIndex(markdown) {
    const rows = [];
    for (const line of markdown.split(/\r?\n/)) {
        const trimmed = line.trim();
        if (!trimmed.startsWith('|')) continue;
        const cells = trimmed
            .slice(1, trimmed.endsWith('|') ? -1 : undefined)
            .split('|')
            .map(c => c.trim());
        if (cells.length < 4) continue;
        if (cells[0] === '日期' || /^[-:\s]+$/.test(cells[0])) continue;
        const linkMatch = /\[[^\]]+\]\(\.\/([^)]+)\)/.exec(cells[3]);
        if (!linkMatch) continue;
        const relPath = linkMatch[1].replace(/^\.\//, '');
        const folder = relPath.split('/')[0];
        rows.push({
            date: cells[0],
            title: cells[1],
            status: cells[2],
            relPath: `docs/changes/${relPath}`,
            folder,
        });
    }
    return rows;
}

/**
 * Find `docs/changes/<folder>` entries touched in `<sinceRef>..<headRef>`.
 */
export function collectChangeHighlights({ cwd, sinceRef, headRef = 'HEAD' }) {
    const indexPath = path.join(cwd, 'docs', 'changes', 'README.md');
    if (!fs.existsSync(indexPath)) return [];

    const range = sinceRef ? `${sinceRef}..${headRef}` : headRef;
    const changedFiles = tryGit(['diff', '--name-only', range, '--', 'docs/changes/'], cwd)
        .split('\n')
        .map(s => s.trim())
        .filter(Boolean);

    const touchedFolders = new Set();
    for (const file of changedFiles) {
        const m = /^docs\/changes\/([^/]+)\//.exec(file);
        if (m) touchedFolders.add(m[1]);
    }
    if (touchedFolders.size === 0) return [];

    const indexContent = fs.readFileSync(indexPath, 'utf-8');
    const allRows = parseChangesIndex(indexContent);
    return allRows.filter(r => touchedFolders.has(r.folder));
}

export function formatBytes(bytes) {
    if (!Number.isFinite(bytes) || bytes < 0) return '-';
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function sha256File(filePath) {
    const hash = createHash('sha256');
    hash.update(fs.readFileSync(filePath));
    return hash.digest('hex');
}

function describeAsset(name, signingStatus = {}) {
    const lower = name.toLowerCase();
    if (lower.endsWith('-mac-arm64.dmg')) {
        const sig = signingStatus.macos === 'signed' ? '已签名并公证' : 'Ad-hoc 签名（首次打开需右键打开或解除隔离）';
        return { platform: 'macOS (Apple Silicon)', note: `DMG 安装镜像 · ${sig}`, order: 1 };
    }
    if (lower.endsWith('-mac-arm64.zip')) {
        return { platform: 'macOS (Apple Silicon)', note: '桌面端应用内自动更新压缩包', order: 2 };
    }
    if (lower.endsWith('-win-x64.exe')) {
        const sig = signingStatus.windows === 'signed' ? '已代码签名' : '未签名安装包（SmartScreen 提示时点击「仍要运行」）';
        return { platform: 'Windows (x64)', note: `NSIS 安装程序 · ${sig}`, order: 3 };
    }
    if (lower.endsWith('-win-x64.zip')) {
        return { platform: 'Windows (x64)', note: '便携 / 自动更新压缩包', order: 4 };
    }
    if (lower.endsWith('.apk')) {
        const sig = signingStatus.android === 'release' ? 'Release 正式签名' : 'Debug 签名（未配置正式 keystore Secret）';
        return { platform: 'Android (arm64-v8a)', note: `移动端安装包 · ${sig}`, order: 5 };
    }
    if (name === 'SHA256SUMS.txt') {
        return { platform: '校验文件', note: '所有发版产物 SHA-256 校验清单', order: 6 };
    }
    return null;
}

export function collectAssets(assetsDir, signingStatus = {}) {
    if (!assetsDir || !fs.existsSync(assetsDir)) return [];
    const entries = fs.readdirSync(assetsDir);
    const items = [];
    for (const name of entries) {
        const full = path.join(assetsDir, name);
        const stat = fs.statSync(full);
        if (!stat.isFile()) continue;
        const meta = describeAsset(name, signingStatus);
        if (!meta) continue;
        items.push({
            name,
            size: stat.size,
            sha256: sha256File(full),
            ...meta,
        });
    }
    items.sort((a, b) => a.order - b.order || a.name.localeCompare(b.name));
    return items;
}

function formatDateTimeUTC8(date = new Date()) {
    const utc8 = new Date(date.getTime() + 8 * 60 * 60 * 1000);
    const yyyy = utc8.getUTCFullYear();
    const mm = String(utc8.getUTCMonth() + 1).padStart(2, '0');
    const dd = String(utc8.getUTCDate()).padStart(2, '0');
    const hh = String(utc8.getUTCHours()).padStart(2, '0');
    const mi = String(utc8.getUTCMinutes()).padStart(2, '0');
    return `${yyyy}-${mm}-${dd} ${hh}:${mi} (UTC+8)`;
}

export function formatReleaseNotes({
    version,
    tag,
    repo = DEFAULT_REPO,
    headSha = '',
    sinceInfo = { ref: '', isTag: false, label: '' },
    extraNotes = '',
    highlights = [],
    commits = [],
    assets = [],
    now = new Date(),
}) {
    const lines = [];
    const shortHead = headSha ? headSha.slice(0, 9) : '';
    const headLink = shortHead ? `[\`${shortHead}\`](https://github.com/${repo}/commit/${headSha})` : '';

    lines.push(`## ${version}`);
    lines.push('');

    const metaParts = [`**发布时间**：${formatDateTimeUTC8(now)}`];
    if (headLink) metaParts.push(`**构建提交**：${headLink}`);
    if (sinceInfo.label) metaParts.push(`**变更基线**：\`${sinceInfo.label}\``);
    lines.push(`> ${metaParts.join(' · ')}`);
    lines.push('');

    if (extraNotes && extraNotes.trim()) {
        lines.push('### 📌 本次发布说明');
        lines.push('');
        lines.push(extraNotes.trim());
        lines.push('');
    }

    if (highlights.length > 0) {
        lines.push('### 🌟 功能与修复亮点');
        lines.push('');
        for (const h of highlights) {
            const docUrl = `https://github.com/${repo}/blob/${tag}/${h.relPath}`;
            lines.push(`- ${h.title}（[详情](${docUrl})）`);
        }
        lines.push('');
    }

    lines.push('### 📋 更新明细 (Changelist)');
    lines.push('');
    const groups = groupCommits(commits);
    if (groups.length === 0) {
        lines.push('- 本次发版相对于基线无新增代码提交（仅构建与发版打包）。');
        lines.push('');
    } else {
        for (const g of groups) {
            lines.push(`#### ${g.title}`);
            lines.push('');
            for (const c of g.items) {
                const scopePrefix = c.scope ? `**${c.scope}**: ` : '';
                const breakPrefix = c.breaking ? '⚠️ **[Breaking]** ' : '';
                const creditSuffix = c.credits.length > 0 ? `（${c.credits.join('；')}）` : '';
                const commitLink = `[\`${c.shortSha}\`](https://github.com/${repo}/commit/${c.sha})`;
                lines.push(`- ${breakPrefix}${scopePrefix}${c.description}${creditSuffix} (${commitLink})`);
            }
            lines.push('');
        }
    }

    lines.push('### 📦 安装包与支持平台');
    lines.push('');
    if (assets.length > 0) {
        lines.push('| 平台 | 文件名 | 大小 | 说明 |');
        lines.push('| --- | --- | --- | --- |');
        for (const a of assets) {
            const dlUrl = `https://github.com/${repo}/releases/download/${tag}/${a.name}`;
            lines.push(`| ${a.platform} | [\`${a.name}\`](${dlUrl}) | ${formatBytes(a.size)} | ${a.note} |`);
        }
        lines.push('');
    } else {
        lines.push(`- **macOS (Apple Silicon / arm64)**：\`suzuka-${version}-mac-arm64.dmg\` / \`suzuka-${version}-mac-arm64.zip\``);
        lines.push(`- **Windows (x64)**：\`suzuka-${version}-win-x64.exe\` / \`suzuka-${version}-win-x64.zip\``);
        lines.push(`- **Android (arm64-v8a)**：\`suzuka-${version}-android-arm64.apk\``);
        lines.push('');
    }
    lines.push('> 注：当前发版覆盖 **macOS (Apple Silicon)**、**Windows (x64)** 与 **Android (arm64-v8a)**；Intel Mac (`darwin/amd64`) 与 iOS 暂不在当前发版范围内。');
    lines.push('');

    if (sinceInfo.ref) {
        lines.push('### 🔗 完整提交对比');
        lines.push('');
        lines.push(`https://github.com/${repo}/compare/${sinceInfo.ref}...${tag}`);
        lines.push('');
    }

    return lines.join('\n').trimEnd() + '\n';
}

/**
 * Merge the current release into an existing `release-notes.json` array
 * (shape read by `apps/desktop/internal/nupdate/notes.go`), keeping at most 30 entries.
 */
export function mergeReleaseNotesJson({ existing = [], tag, body, prerelease = false, limit = 30 }) {
    const entry = {
        tag_name: tag,
        body,
        draft: false,
        prerelease: Boolean(prerelease),
    };
    const filtered = (Array.isArray(existing) ? existing : [])
        .filter(r => r && typeof r.tag_name === 'string' && r.tag_name !== tag && !r.draft)
        .map(r => ({
            tag_name: r.tag_name,
            body: typeof r.body === 'string' ? r.body : '',
            draft: false,
            prerelease: Boolean(r.prerelease),
        }));
    return [entry, ...filtered].slice(0, limit);
}

function parseCliArgs(argv) {
    const opts = {
        version: '',
        tag: '',
        head: 'HEAD',
        since: '',
        repo: DEFAULT_REPO,
        extraNotes: '',
        assetsDir: '',
        signingStatus: {},
        outMd: '',
        outJson: '',
        existingNotesJson: '',
        prerelease: false,
    };

    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        const next = () => {
            const v = argv[++i];
            if (v === undefined) throw new Error(`${arg} requires a value`);
            return v;
        };
        switch (arg) {
            case '--version':
                opts.version = next().replace(/^v/, '');
                break;
            case '--tag':
                opts.tag = next();
                break;
            case '--head':
                opts.head = next();
                break;
            case '--since':
                opts.since = next();
                break;
            case '--repo':
                opts.repo = next();
                break;
            case '--extra-notes':
                opts.extraNotes = next();
                break;
            case '--assets-dir':
                opts.assetsDir = next();
                break;
            case '--signing-status':
                opts.signingStatus = JSON.parse(next());
                break;
            case '--out-md':
                opts.outMd = next();
                break;
            case '--out-json':
                opts.outJson = next();
                break;
            case '--existing-notes-json':
                opts.existingNotesJson = next();
                break;
            case '--prerelease':
                opts.prerelease = true;
                break;
            case '-h':
            case '--help':
                console.log(
                    [
                        'Usage: node tools/scripts/generate-release-notes.mjs [options]',
                        '',
                        '  --version <X.Y.Z>           Release version (default: package.json)',
                        '  --tag <vX.Y.Z>              Release tag (default: v<version>)',
                        '  --head <ref>                Target commit ref (default: HEAD)',
                        '  --since <ref>               Previous baseline ref/tag (auto-detected if omitted)',
                        '  --repo <owner/name>         GitHub repo (default: midou-midou/suzuka)',
                        '  --extra-notes <text>        Optional pinned notes',
                        '  --assets-dir <dir>          Staged assets directory for download table',
                        '  --signing-status <json>     JSON signing status per platform',
                        '  --out-md <file>             Write Markdown notes to file (default: stdout)',
                        '  --out-json <file>           Write nupdate-compatible release-notes.json',
                        '  --existing-notes-json <f>   Existing releases JSON to merge into release-notes.json',
                        '  --prerelease                Mark release as prerelease in JSON output',
                    ].join('\n')
                );
                process.exit(0);
            default:
                throw new Error(`Unknown argument: ${arg}`);
        }
    }
    return opts;
}

function main() {
    const cwd = process.cwd();
    const opts = parseCliArgs(process.argv.slice(2));

    let version = opts.version;
    if (!version) {
        const pkg = JSON.parse(fs.readFileSync(path.join(cwd, 'package.json'), 'utf-8'));
        version = String(pkg.version || '0.1.0').replace(/^v/, '');
    }
    const tag = opts.tag || `v${version}`;
    const headSha = tryGit(['rev-parse', opts.head], cwd);
    const sinceInfo = resolveSinceRef({
        cwd,
        currentTag: tag,
        headRef: opts.head,
        explicitSince: opts.since,
    });

    const commits = collectCommits({ cwd, sinceRef: sinceInfo.ref, headRef: opts.head });
    const highlights = collectChangeHighlights({ cwd, sinceRef: sinceInfo.ref, headRef: opts.head });
    const assets = collectAssets(opts.assetsDir, opts.signingStatus);

    const markdown = formatReleaseNotes({
        version,
        tag,
        repo: opts.repo,
        headSha,
        sinceInfo,
        extraNotes: opts.extraNotes,
        highlights,
        commits,
        assets,
    });

    if (opts.outMd) {
        fs.mkdirSync(path.dirname(path.resolve(opts.outMd)), { recursive: true });
        fs.writeFileSync(opts.outMd, markdown, 'utf-8');
    } else {
        process.stdout.write(markdown);
    }

    if (opts.outJson) {
        let existing = [];
        if (opts.existingNotesJson && fs.existsSync(opts.existingNotesJson)) {
            try {
                existing = JSON.parse(fs.readFileSync(opts.existingNotesJson, 'utf-8'));
            } catch {
                existing = [];
            }
        }
        const merged = mergeReleaseNotesJson({
            existing,
            tag,
            body: markdown,
            prerelease: opts.prerelease,
        });
        fs.mkdirSync(path.dirname(path.resolve(opts.outJson)), { recursive: true });
        fs.writeFileSync(opts.outJson, JSON.stringify(merged, null, 2) + '\n', 'utf-8');
    }
}

const isDirectRun = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isDirectRun) {
    main();
}
