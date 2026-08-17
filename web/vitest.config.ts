import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  test: {
    environment: 'jsdom',
    // jsdom does not implement TextEncoder/TextDecoder in some Node versions;
    // vitest provides them as globals so tests don't need to polyfill.
    globals: true,
    // Run tests in-band (sequentially) so localStorage mutations in one test
    // don't leak into the next via module-level state.
    pool: 'forks',
    singleFork: true,
    include: ['src/**/*.test.ts'],
    setupFiles: ['test/setup.ts'],
  },
})
