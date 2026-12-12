import solid from '@solidjs/vite-plugin';
import { viteSingleFile } from 'vite-plugin-singlefile';
import { defineConfig } from 'vitest/config';
import { thirdPartyNotices } from './build/notices.ts';

// The build writes one self-contained index.html into the Go viewer
// package, which embeds it. Commit the result: Go builds need no Node.
export default defineConfig({
  plugins: [solid(), thirdPartyNotices(), viteSingleFile()],
  build: {
    outDir: '../../internal/viewer/dist',
    emptyOutDir: true,
    target: 'es2022',
    reportCompressedSize: false,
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
