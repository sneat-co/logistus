// Intentionally (almost) empty: @analogjs/vite-plugin-angular auto-initializes
// the Angular TestBed environment for each spec, so we don't call
// getTestBed().initTestEnvironment(...) here.
//
// ⚠️ TEST ISOLATION NOTE (read if specs start failing with
// "Cannot configure the test module when the test module has already been
// instantiated"):
//
// Angular's TestBed environment is a per-realm global. Whether two spec files
// collide on it depends on the Vitest `pool` (set in vite.config.base.ts).
// Empirically, in CI (low CPU cores → many files per worker):
//   - 'vmThreads' → BROKEN (leaks TestBed across VM contexts in a shared thread)
//   - 'threads'   → BROKEN (zone.js global patches survive the per-file module
//                   reset; also much slower here)
//   - 'forks'     → WORKS (process-per-file: fresh realm AND fresh zone.js patches)
//
// These failures only show under low parallelism, NOT on a high-core dev box.
// If they reappear, keep/restore `pool: 'forks'` in vite.config.base.ts — do
// NOT chase it here, and do NOT re-try 'threads'/'vmThreads'.

export {};
