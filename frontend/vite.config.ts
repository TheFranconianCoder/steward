import process from 'node:process';
import { fileURLToPath } from 'node:url';

import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

const libraryEntry = fileURLToPath(new URL('../../tool-roll/src/lib/index.ts', import.meta.url));
const libraryStyles = fileURLToPath(
    new URL('../../tool-roll/src/lib/styles/tool-roll.css', import.meta.url)
);

const devServerURL = process.env.FRONTEND_DEVSERVER_URL ?? '';
const parsedDevServer = devServerURL ? new URL(devServerURL) : null;
const devHost = parsedDevServer?.hostname || '127.0.0.1';
const devPort = Number(process.env.WAILS_VITE_PORT) || Number(parsedDevServer?.port) || 9245;
const hmrProtocol = parsedDevServer?.protocol === 'https:' ? 'wss' : 'ws';

export default defineConfig(({ command }) => {
    const alias: Record<string, string> =
        command === 'serve'
            ? {
                  'tool-roll/style.css': libraryStyles,
                  'tool-roll': libraryEntry,
              }
            : {};

    return {
        plugins: [svelte()],
        resolve: {
            alias,
            dedupe: ['svelte'],
        },
        optimizeDeps: {
            // Tool Roll is consumed as source with rune modules (.svelte.ts). Vite's
            // dependency pre-bundler does not run TypeScript stripping before the
            // Svelte module compiler, so keep it in the normal dev transform path.
            exclude: ['tool-roll'],
        },
        server: {
            host: devHost,
            port: devPort,
            strictPort: true,
            hmr: {
                host: devHost,
                port: devPort,
                protocol: hmrProtocol,
            },
            fs: {
                allow: [fileURLToPath(new URL('../..', import.meta.url))],
            },
        },
        build: {
            outDir: '../internal/infrastructure/web/dist',
            emptyOutDir: false,
            target: process.env.WAILS_VITE_BUILD_TARGET ?? 'es2022',
        },
    };
});
