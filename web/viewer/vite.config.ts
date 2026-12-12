import solid from '@solidjs/vite-plugin';
import { defineConfig } from 'vitest/config';
import { thirdPartyNotices } from './build/notices.ts';

// The build writes the page and its content-named assets into the Go
// viewer package. A diskbench that is built with the viewer tag embeds
// them. The directory is not committed.
export default defineConfig({
  plugins: [solid(), thirdPartyNotices()],
  build: {
    outDir: '../../internal/viewer/dist',
    emptyOutDir: true,
    target: 'es2022',
    reportCompressedSize: false,
    // The polyfill would fetch chunks, which the page may not do: its
    // security policy forbids every connection. The browsers that run
    // the page preload modules themselves.
    modulePreload: { polyfill: false },
  },
  server: {
    // The dev server loads the run document fixture of the Go tests.
    fs: { allow: ['../..'] },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
  },
});
