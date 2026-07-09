import { IEnvironmentConfig } from '@sneat/core';

export const logistAppEnvironmentConfig: IEnvironmentConfig = {
  production: true,
  agents: {},
  // Google Analytics 4 for the deployed app (logistus.app).
  // provideSneatAnalytics activates the gtag GA4 backend when this
  // measurementId is present (@sneat/* >= 0.22).
  googleAnalytics: { measurementId: 'G-JQ9HEJ8YCG' },
  firebaseConfig: {
    projectId: 'sneat-eur3-1',
    appId: '1:588648831063:web:303af7e0c5f8a7b10d6b12',
    apiKey: 'AIzaSyCeQu1WC182yD0VHrRm4nHUxVf27fY-MLQ',
    authDomain: 'sneat.app',
    messagingSenderId: '588648831063',
    measurementId: 'G-TYBDTV738R',
  },
};
