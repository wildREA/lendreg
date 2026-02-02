// @ts-check
import { defineConfig } from 'astro/config';
import node from '@astrojs/node';

export default defineConfig({
    vite: {
        resolve: {
            alias: {
                '@lib': '/src/lib',
            },
        },
    },
    experimental: {
        csp: {
            algorithm: 'SHA-256',
        },
    },
    devToolbar: { enabled: false },
    adapter: node({ mode: 'standalone' }),
    output: 'server',
});
