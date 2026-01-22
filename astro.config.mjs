// @ts-check
import { defineConfig } from 'astro/config';
import node from '@astrojs/node';

export default defineConfig({
    devToolbar: { enabled: false },
    vite: {
        resolve: {
            alias: {
                '@lib': '/src/lib',
            },
        },
    },
    output: 'server',
    adapter: node({ mode: 'standalone' })
});
