import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte()],
  // With VITE_MOCK=false the GUI calls the Go local service (cmd/client).
  server: { proxy: { '/api': 'http://localhost:8081' } },
})
