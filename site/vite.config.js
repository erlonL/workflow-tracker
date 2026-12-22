import { defineConfig } from 'vite';

// index.html and decisions/index.html only redirect to the language pages.
export default defineConfig({
  build: {
    rollupOptions: {
      input: ['index.html', 'decisions/index.html', 'en/index.html', 'en/decisions/index.html', 'br/index.html', 'br/decisions/index.html'],
    },
  },
});
