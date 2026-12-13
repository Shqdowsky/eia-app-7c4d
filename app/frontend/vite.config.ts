import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// Object form on purpose: the string shorthand rewrites the Host header, which would
// break the backend's Origin check.
const backend = { target: 'http://localhost:8080' };

export default defineConfig({
	plugins: [react(), tailwindcss()],
	resolve: {
		alias: { '@shared': fileURLToPath(new URL('../shared', import.meta.url)) },
	},
	server: {
		proxy: {
			'/api': backend,
			'/banners': backend,
			'/healthz': backend,
			'/ws': { ...backend, ws: true },
		},
		fs: { allow: ['.', '../shared'] },
	},
	build: { outDir: 'dist' },
	test: {
		environment: 'jsdom',
		setupFiles: './src/test/setup.ts',
	},
});
