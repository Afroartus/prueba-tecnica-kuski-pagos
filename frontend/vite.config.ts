import { fileURLToPath } from 'node:url';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig, loadEnv } from 'vite';
import { developmentServer } from './config/server.ts';

export default defineConfig(({ command, mode }) => {
  const root = fileURLToPath(new URL('../', import.meta.url));
  const serve = command === 'serve' && mode !== 'test';

  return {
    plugins: [tailwindcss(), sveltekit()],
    server: serve
      ? developmentServer(loadEnv(mode, root, ['APP_HOST', 'APP_PORT', 'WEB_PORT']))
      : undefined
  };
});
