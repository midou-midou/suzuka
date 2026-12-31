import { defineConfig } from 'vitest/config';

export default defineConfig({
    test: {
        include: ['packages/shared/src/**/*.test.ts', 'apps/server/src/**/*.test.ts', 'apps/tui/src/**/*.test.ts'],
        // tools/scripts/ contains standalone manual harnesses (they drive a live app
        // and call process.exit), not vitest suites.
        exclude: ['**/node_modules/**', 'tools/scripts/**', 'apps/relay/**', 'apps/status/**'],
    },
});
