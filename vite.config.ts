import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import { wgslVitePlugin } from '@vgpu/wgsl/loader-vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        // SSR entry: resources/js/app.tsx (the plugin wraps it with the SSR server).
        // Bound to loopback: only the Go app (INERTIA_SSR_URL) talks to it.
        inertia({ ssr: { host: '127.0.0.1', port: 13714 } }),
        react(),
        tailwindcss(),
        wgslVitePlugin(),
        {
            // The VPS runs `node bootstrap/ssr/app.js` without node_modules, so the
            // SSR build bundles React and Inertia instead of importing them.
            name: 'omnia-standalone-ssr-build',
            config: (_config, { command, isSsrBuild }) =>
                command === 'build' && isSsrBuild ? { ssr: { noExternal: true } } : undefined,
        },
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
