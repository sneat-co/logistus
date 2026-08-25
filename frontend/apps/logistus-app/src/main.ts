import { bootstrapApplication } from '@angular/platform-browser';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideAnimationsAsync } from '@angular/platform-browser/animations/async';
import { provideRouter, RouteReuseStrategy } from '@angular/router';
import { IonicRouteStrategy, provideIonicAngular } from '@ionic/angular';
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
import { provideAssetusInternal } from '@sneat/extension-assetus-internal';
import { provideCalendariusInternal } from '@sneat/extension-calendarius-internal';
import { provideContactus } from '@sneat/extension-contactus';
import { routes } from './app/logist-app-routing.module';
import { LogistAppComponent } from './app/logist-app.component';
import { contactRolesByType } from './app/contact-roles-by-type';
import { CONTACT_ROLES_BY_TYPE } from './contact-extensions';
import { logistAppEnvironmentConfig } from './environments/environment';
import { getAngularFireProviders } from './init-firebase';
import { registerIonicons } from './register-ionicons';
import { registerPosthog } from './register-posthog';

if (logistAppEnvironmentConfig.posthog) {
  registerPosthog(logistAppEnvironmentConfig.posthog);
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
    ...getAngularFireProviders(logistAppEnvironmentConfig.firebaseConfig),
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
    ...provideAssetusInternal(),
    ...provideContactus(),
    ...provideCalendariusInternal(),
    provideRouter([...routes, ...authRoutes]),
    ...(logistAppEnvironmentConfig.sentry
      ? [provideSentryAppInitializer(logistAppEnvironmentConfig.sentry)]
      : []),
  ],
}).catch((err) => console.error(err));

registerIonicons();
