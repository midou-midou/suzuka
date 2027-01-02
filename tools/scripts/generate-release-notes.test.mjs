import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import {
    collectAssets,
    formatReleaseNotes,
    groupCommits,
    isSemverTag,
    mergeReleaseNotesJson,
    parseChangesIndex,
    parseCommit,
} from './generate-release-notes.mjs';

test('isSemverTag accepts vX.Y.Z and prerelease tags', () => {
    assert.equal(isSemverTag('v0.1.0'), true);
    assert.equal(isSemverTag('v1.2.3-rc.1'), true);
    assert.equal(isSemverTag('android-v10.54'), false);
    assert.equal(isSemverTag('0.1.0'), false);
});

test('parseCommit classifies conventional commits and preserves reporter credit', () => {
    const c1 = parseCommit({
        sha: '1234567890abcdef',
        shortSha: '123456789',
        subject: 'feat(desktop): add multitask kanban board',
        body: 'Reported by Alice on Discord.',
    });
    assert.equal(c1.type, 'feat');
    assert.equal(c1.scope, 'desktop');
    assert.equal(c1.description, 'add multitask kanban board');
    assert.deepEqual(c1.credits, ['感谢 Alice on Discord 反馈']);

    const c2 = parseCommit({
        sha: 'abcdef1234567890',
        shortSha: 'abcdef123',
        subject: 'fix(macos)!: localize menubar',
    });
    assert.equal(c2.type, 'fix');
    assert.equal(c2.breaking, true);
    assert.equal(c2.scope, 'macos');

    const c3 = parseCommit({
        sha: 'fedcba0987654321',
        shortSha: 'fedcba098',
        subject: 'misc cleanup without prefix',
    });
    assert.equal(c3.type, 'other');
});

test('parseChangesIndex extracts docs/changes rows', () => {
    const md = [
        '# 变更任务目录',
        '',
        '| 日期 | 任务 | 状态 | 详情 |',
        '| --- | --- | --- | --- |',
        '| 2027-01-02 | 修复 macOS 菜单栏中英文混合 | 已打正式包 | [2027-01-02-menubar/README.md](./2027-01-02-menubar/README.md) |',
    ].join('\n');
    const rows = parseChangesIndex(md);
    assert.equal(rows.length, 1);
    assert.equal(rows[0].folder, '2027-01-02-menubar');
    assert.equal(rows[0].relPath, 'docs/changes/2027-01-02-menubar/README.md');
    assert.equal(rows[0].title, '修复 macOS 菜单栏中英文混合');
});

test('formatReleaseNotes renders structured Chinese release page with assets and compare link', () => {
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'suzuka-relnotes-'));
    try {
        fs.writeFileSync(path.join(tmp, 'suzuka-0.1.0-mac-arm64.dmg'), Buffer.alloc(2048));
        fs.writeFileSync(path.join(tmp, 'suzuka-0.1.0-win-x64.exe'), Buffer.alloc(4096));
        fs.writeFileSync(path.join(tmp, 'suzuka-0.1.0-android-arm64.apk'), Buffer.alloc(1024));
        fs.writeFileSync(path.join(tmp, 'SHA256SUMS.txt'), 'abc  suzuka-0.1.0-mac-arm64.dmg\n');

        const assets = collectAssets(tmp, { macos: 'ad-hoc', windows: 'unsigned', android: 'debug' });
        assert.equal(assets.length, 4);
        assert.equal(assets[0].name, 'suzuka-0.1.0-mac-arm64.dmg');

        const commits = [
            parseCommit({ sha: 'aaaa1111bbbb', shortSha: 'aaaa1111b', subject: 'feat(desktop): kanban board' }),
            parseCommit({ sha: 'cccc2222dddd', shortSha: 'cccc2222d', subject: 'fix(macos): menubar zh-Hans' }),
        ];
        assert.equal(groupCommits(commits).length, 2);

        const md = formatReleaseNotes({
            version: '0.1.0',
            tag: 'v0.1.0',
            headSha: 'aaaa1111bbbbcccc',
            sinceInfo: { ref: 'd5497fdb5', isTag: false, label: 'd5497fdb5 (首个 Suzuka 发版基线)' },
            extraNotes: '首个 Suzuka 正式版本。',
            highlights: [{ title: '桌面端多任务看板', relPath: 'docs/changes/2027-01-02-multitask-board/README.md' }],
            commits,
            assets,
            now: new Date('2027-01-02T07:00:00Z'),
        });

        assert.match(md, /^## 0\.1\.0/m);
        assert.match(md, /2027-01-02 15:00 \(UTC\+8\)/);
        assert.match(md, /首个 Suzuka 正式版本。/);
        assert.match(md, /桌面端多任务看板/);
        assert.match(md, /#### ✨ 新功能/);
        assert.match(md, /#### 🐛 问题修复/);
        assert.match(md, /suzuka-0\.1\.0-mac-arm64\.dmg/);
        assert.match(md, /Intel Mac \(`darwin\/amd64`\) 与 iOS 暂不在当前发版范围内/);
        assert.match(md, /https:\/\/github\.com\/midou-midou\/suzuka\/compare\/d5497fdb5\.\.\.v0\.1\.0/);
    } finally {
        fs.rmSync(tmp, { recursive: true, force: true });
    }
});

test('mergeReleaseNotesJson prepends latest tag, deduplicates, skips drafts and caps count', () => {
    const existing = [
        { tag_name: 'v0.1.0', body: 'old body', draft: false, prerelease: false },
        { tag_name: 'v0.0.9', body: 'older', draft: false, prerelease: false },
        { tag_name: 'v0.0.8', body: 'draft', draft: true, prerelease: false },
    ];
    const merged = mergeReleaseNotesJson({ existing, tag: 'v0.1.0', body: 'new body', prerelease: false, limit: 30 });
    assert.equal(merged.length, 2);
    assert.equal(merged[0].tag_name, 'v0.1.0');
    assert.equal(merged[0].body, 'new body');
    assert.equal(merged[1].tag_name, 'v0.0.9');
});
