// Intentionally (almost) empty: @analogjs/vite-plugin-angular auto-initializes
// the Angular TestBed environment for each spec, so we don't call
// getTestBed().initTestEnvironment(...) here.
//
// ⚠️ TEST ISOLATION NOTE (read if specs start failing with
// "Cannot configure the test module when the test module has already been
// instantiated"):
//
// Angular's TestBed environment is a per-realm global. Whether two spec files
// collide on it depends on the Vitest `pool` (see vite.config.base.ts):
//   - 'vmThreads' — leaked TestBed across files in a shared worker → REMOVED.
//   - 'threads'   — current. worker_threads + per-file module isolation; fast.
//   - 'forks'     — process-per-file; slowest but bulletproof isolation.
//
// These failures only surface under low parallelism (few CPU cores), e.g. CI —
// NOT on a high-core dev machine. If they reappear, the fix is to set
// `pool: 'forks'` in vite.config.base.ts (do NOT just chase it in this file).

export {};
