import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [tailwindcss()],
  build: {
    outDir: 'internal/assets/static/dist',
    emptyOutDir: true,
    rolldownOptions: {
      input: fileURLToPath(new URL('./internal/assets/styles/tailwind.css', import.meta.url)),
      output: {
        assetFileNames: 'tailwind.css',
      },
    },
  },
});
