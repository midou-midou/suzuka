import { AsyncLocalStorage } from 'node:async_hooks';

/**
 * Keep each Bash call’s environment in its own async context. Tool call IDs
 * can repeat across concurrent turns.
 */
const store = new AsyncLocalStorage<Record<string, string>>();

export function withBashCallEnv<T>(env: unknown, run: () => T): T {
    if (!env || typeof env !== 'object' || Array.isArray(env)) return run();
    return store.run(Object.fromEntries(Object.entries(env).filter((e): e is [string, string] => typeof e[1] === 'string')), run);
}

export function bashCallEnv(): Record<string, string> {
    return store.getStore() ?? {};
}
