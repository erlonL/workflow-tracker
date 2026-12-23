import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// index.html and decisions/index.html only redirect to the language pages.
export default defineConfig({
  plugins: [svelte()],
  build: {
    rollupOptions: {
      input: ['index.html', 'decisions/index.html', 'en/index.html', 'en/decisions/index.html', 'br/index.html', 'br/decisions/index.html'],
    },
  },
});
