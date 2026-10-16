// Place the app shell for Cloudflare static assets (no Worker script).
//
// The app shell is the placeholder public/index.app.html. It must be served as
// `dist/index.html`: that is the SPA fallback that
// assets.not_found_handling "single-page-application" returns (200, URL kept)
// for every path without a file, so no app-route list is needed. The landing
// home Astro wrote as `dist/index.html` moves to `dist/landing.html`, and
// public/_redirects rewrites exactly `/` to `/landing`.
//
// Run AFTER `astro build` (writes dist/, copies public/ into it).
import { access, rename } from 'node:fs/promises';

const DIST = './dist';

for (const f of ['index.html', 'index.app.html']) {
  try {
    await access(`${DIST}/${f}`);
  } catch {
    throw new Error(`${DIST}/${f} not found — run astro build first.`);
  }
}

// Assemble exactly once per astro build: a second run would move the app shell
// over the landing home.
let assembled = true;
try {
  await access(`${DIST}/landing.html`);
} catch {
  assembled = false;
}
if (assembled) {
  throw new Error(`${DIST}/landing.html already exists — rerun astro build first.`);
}

await rename(`${DIST}/index.html`, `${DIST}/landing.html`);
await rename(`${DIST}/index.app.html`, `${DIST}/index.html`);

console.log(
  'Assembled app shell (SPA shell: dist/index.html, landing home: dist/landing.html).',
);
