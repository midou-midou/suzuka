import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vitest/config';

const serverRoot = path.dirname(fileURLToPath(import.meta.url));

/**
 * Native-runtime test config — for tests that load real native SQLite bindings
 * (`better-sqlite3`) under Node.js (`pnpm test:native`).
 */
export default defineConfig({
    root: serverRoot,
    test: {
        include: ['src/**/*.etest.ts'],
        // One fork: these tests open real SQLite files; keep lifecycles serial
        // and deterministic instead of racing worker threads over tmpdirs.
        pool: 'forks',
        poolOptions: { forks: { singleFork: true } },
        testTimeout: 30000,
    },
});
