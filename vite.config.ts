import { defineConfig } from 'vite';

// In `npm run dev` the server serves the pages on :3000 and loads the scripts from here.
export default defineConfig({
  server: { port: 5173, strictPort: true, origin: 'http://localhost:5173' },
  build: { outDir: 'dist/client' },
});
