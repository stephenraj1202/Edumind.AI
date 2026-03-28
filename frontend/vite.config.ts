import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/auth/google': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        configure: (proxy) => {
          proxy.on('proxyRes', (proxyRes, req, res) => {
            // If backend redirects to the frontend (auth callback), let the browser handle it
            const location = proxyRes.headers['location'];
            if (location && location.includes('/auth/callback')) {
              res.writeHead(proxyRes.statusCode ?? 302, { location });
              res.end();
            }
          });
        },
      },
      '/auth/register': 'http://localhost:8080',
      '/auth/login': 'http://localhost:8080',
      '/auth/refresh': 'http://localhost:8080',
      '/dashboard': 'http://localhost:8080',
      '/curriculum': 'http://localhost:8080',
      '/chat': 'http://localhost:8080',
      '/tests': 'http://localhost:8080',
      '/spoken': 'http://localhost:8080',
      '/career': 'http://localhost:8080',
      '/bookmarks': 'http://localhost:8080',
      '/notes': 'http://localhost:8080',
      '/analytics': 'http://localhost:8080',
      '/gamification': 'http://localhost:8080',
      '/notifications': 'http://localhost:8080',
      '/health': 'http://localhost:8080',
      '/api/books': 'http://localhost:8080',
      '/books': 'http://localhost:8080',
    },
  },
})
