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
        server: {
            proxy: {
                '/sse': 'http://localhost:8080',
                '/api': 'http://localhost:8080',
            }
        }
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
