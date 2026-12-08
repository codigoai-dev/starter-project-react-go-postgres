// npm run dev: builds the wiring, keeps it current, and runs Vite (scripts) beside the Go server (pages, API).
// Restart it after changing Go files or a manifest.
import { spawn, spawnSync } from 'node:child_process';
import { watch } from 'node:fs';
import { resolve } from 'node:path';
import { register } from './registry.mjs';

const refresh = () => register().catch(e => console.error(e.message));
await refresh();
let timer;
for (const dir of ['core', 'features']) {
  watch(dir, { recursive: true }, () => {
    clearTimeout(timer);
    timer = setTimeout(refresh, 300);
  });
}
// Built first and run directly, so stopping this stops the server too.
const server = resolve('bin', process.platform === 'win32' ? 'dev.exe' : 'dev');
if (spawnSync('go', ['build', '-o', server, './app/backend'], { stdio: 'inherit' }).status !== 0) process.exit(1);
const children = [
  spawn(process.execPath, ['node_modules/vite/bin/vite.js', '--logLevel', 'warn'], { stdio: 'inherit' }),
  spawn(server, [], { stdio: 'inherit', env: { ...process.env, APP_DEV: '1', STATIC_DIR: 'public' } }),
];
const stop = code => { for (const child of children) child.kill(); process.exit(code ?? 0); };
for (const child of children) child.on('exit', stop);
process.on('SIGINT', () => stop(0));
process.on('SIGTERM', () => stop(0));
