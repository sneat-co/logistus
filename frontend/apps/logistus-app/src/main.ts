import { bootstrapApplication } from '@angular/platform-browser';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideAnimationsAsync } from '@angular/platform-browser/animations/async';
import { provideRouter, RouteReuseStrategy } from '@angular/router';
import { IonicRouteStrategy } from '@ionic/angular/common';
import { provideIonicAngular } from '@ionic/angular/provide';
import { DefaultSneatAppApiBaseUrl, SneatApiBaseUrl } from '@sneat/api';
import { TelegramAuthService } from '@sneat/auth-core';
import { authRoutes } from '@sneat/auth-ui';
import {
  APP_INFO,
  EnvConfigToken,
  LOGGER_FACTORY,
  loggerFactory,
  TopMenuService,
} from '@sneat/core';
import {
  provideErrorLogger,
  provideSentryAppInitializer,
  provideSneatAnalytics,
} from '@sneat/logging';
import { RANDOM_ID_OPTIONS } from '@sneat/random';
import { provideSneatFirebase } from '@sneat/app-auth';
import { provideAssetus } from '@sneat/extension-assetus';
import { provideCalendarius } from '@sneat/extension-calendarius';
import { provideContactus } from '@sneat/extension-contactus';
import { routes } from './app/logist-app-routing.module';
import { LogistAppComponent } from './app/logist-app.component';
import { contactRolesByType } from './app/contact-roles-by-type';
import { CONTACT_ROLES_BY_TYPE } from './contact-extensions';
import { logistAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

const posthog = logistAppEnvironmentConfig.posthog;
if (posthog) {
  void import('./register-posthog')
    .then(({ registerPosthog }) => registerPosthog(posthog))
    .catch((err) => console.error('PostHog initialization failed', err));
}

bootstrapApplication(LogistAppComponent, {
  providers: [
    provideZonelessChangeDetection(),
    provideHttpClient(),
    provideErrorLogger(),
    provideIonicAngular(),
    provideAnimationsAsync(),
    { provide: LOGGER_FACTORY, useValue: loggerFactory },
    { provide: RouteReuseStrategy, useClass: IonicRouteStrategy },
    {
      provide: SneatApiBaseUrl,
      useValue: logistAppEnvironmentConfig.firebaseConfig.emulator
        ? 'http://localhost:4300/v0/'
        : DefaultSneatAppApiBaseUrl,
    },
    { provide: RANDOM_ID_OPTIONS, useValue: { len: 9 } },
    provideSneatFirebase(logistAppEnvironmentConfig.firebaseConfig),
    provideSneatAnalytics(logistAppEnvironmentConfig),
    TopMenuService,
    TelegramAuthService,
    // App-specific providers
    {
      provide: APP_INFO,
      useValue: { appId: 'logist', appTitle: 'Logistus.app', requiredSpaceType: 'company' },
    },
    { provide: EnvConfigToken, useValue: logistAppEnvironmentConfig },
    { provide: CONTACT_ROLES_BY_TYPE, useValue: contactRolesByType },
    // Bind split-extension DI tokens to their concrete services so components
    // that inject by token (ContactInputComponent/ContactsSelectorService →
    // CONTACT_SERVICE, asset/calendar tokens, etc.) resolve instead of NG0201.
    ...provideAssetus(),
    ...provideContactus(),
    ...provideCalendarius(),
    provideRouter([...routes, ...authRoutes]),
    ...(logistAppEnvironmentConfig.sentry
      ? [provideSentryAppInitializer(logistAppEnvironmentConfig.sentry)]
      : []),
  ],
}).catch((err) => console.error(err));

registerIonicons();
