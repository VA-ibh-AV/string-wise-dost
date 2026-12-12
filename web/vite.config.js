import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// In dev, Vite serves the app and forwards /api to the Go server.
// Start Go with DOST_DEV=1 so the session cookie works over plain http.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8095',
    },
  },
})
