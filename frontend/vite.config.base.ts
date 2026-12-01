import { ViteUserConfig } from 'vitest/config';
import angular from '@analogjs/vite-plugin-angular';
import { nxViteTsPaths } from '@nx/vite/plugins/nx-tsconfig-paths.plugin';
import { join } from 'path';

export interface BaseViteConfigOptions {
  dirname: string;
  name: string;
  reportsDirectory?: string;
}

export function createBaseViteConfig(
  options: BaseViteConfigOptions,
): ViteUserConfig {
  const { dirname, name, reportsDirectory } = options;

  const rootPath = process.cwd();
  const relativeToRoot = join(
    dirname,
    Array(dirname.replace(rootPath, '').split('/').filter(Boolean).length)
      .fill('..')
      .join('/'),
    'node_modules/.vite',
    dirname.replace(rootPath, ''),
  );
  const coverageDir = join(
    dirname,
    Array(dirname.replace(rootPath, '').split('/').filter(Boolean).length)
      .fill('..')
      .join('/'),
    'coverage',
    dirname.replace(rootPath, ''),
  );

  return {
    root: dirname,
    cacheDir: relativeToRoot,
    resolve: {
      // Vite's resolver reaches the installed @sneat/core (which has no
      // ./testing export) before nxViteTsPaths() maps the tsconfig alias.
      alias: {
        '@sneat/core/testing': join(rootPath, 'libs/testing/src/test-setup.ts'),
      },
      dedupe: [
        '@angular/core',
        '@angular/common',
        '@angular/common/http',
        '@angular/platform-browser',
        '@angular/platform-browser-dynamic',
        '@angular/router',
        'firebase',
        'rxjs',
      ],
    },
    plugins: [
      angular({
        jit: true,
        // Absolute: nx 24's inferred vitest target runs from the workspace root.
        tsconfig: join(dirname, 'tsconfig.spec.json'),
      }),
      nxViteTsPaths(),
    ],
    test: {
      name,
      watch: false,
      globals: true,
      // TEST ISOLATION — do not change this without reading the following.
      // Angular's TestBed is a per-realm global; if spec files share a worker,
      // the 2nd+ file crashes with "Cannot configure the test module ... already
      // instantiated". This only surfaces under low parallelism (few CPU cores),
      // i.e. CI — NOT on a high-core dev machine (~1 file/worker there).
      //
      // Pools tried (do NOT re-try the broken ones):
      //   - 'vmThreads' — leaks TestBed across VM contexts in a shared thread. BROKEN (69/71 failed in CI).
      //   - 'threads'   — worker_threads. Still leaks across per-file module resets
      //                   and was much slower here. BROKEN (71/71 failed, ~250s in CI).
      //   - 'forks'     — process-per-file. Fresh realm per file. WORKS. Chosen.
      // 'forks' is slower than vmThreads but is the only one that reliably isolates here.
      // See also src/test-setup.ts.
      pool: 'forks',
      environment: 'happy-dom',
      include: ['src/**/*.spec.ts'],
      setupFiles: [join(dirname, 'src/test-setup.ts')],
      reporters: ['default'],
      printConsoleTrace: false,
      coverage: {
        enabled: true,
        reportsDirectory: reportsDirectory || coverageDir,
        provider: 'v8' as const,
        reporter: ['text', 'json', 'json-summary', 'html', 'lcov'],
        all: true,
        include: ['src/**/*.ts'],
        exclude: [
          'src/**/*.spec.ts',
          'src/**/test-setup.ts',
          'src/**/*.stories.ts',
          'src/**/index.ts',
        ],
      },
      server: {
        deps: {
          inline: [
            '@ionic/angular',
            '@ionic/angular',
            'firebase',
            /@angular\//,
            /@sneat\//,
            /@stencil\//,
            /tslib/,
          ],
        },
      },
    },
  } as ViteUserConfig;
}
