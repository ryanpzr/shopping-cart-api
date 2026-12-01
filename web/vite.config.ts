import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// In dev the API is reached through the same-origin /api proxy, like nginx does in Docker.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': { target: process.env.API_URL ?? 'http://localhost:8080', changeOrigin: true },
    },
  },
  test: { environment: 'node', include: ['src/**/*.test.ts'] },
});
